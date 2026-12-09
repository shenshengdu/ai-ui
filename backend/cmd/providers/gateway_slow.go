package providers

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// 免费模型网关的“太慢”保护。
//
// idleWatchdog 只管“完全没数据”；免费模型有时虽然一直在出数据，但慢到没法用
// （实测 Gemini 免费额度 3 分 47 秒只出了 782 字节）。slowGuard 在以下两种情况
// 中断这一次请求，并返回带 503 的错误，交给 sendWithErrorRetry 自动重试：
//
//  1. 开始后 GATEWAY_FIRST_OUTPUT_TIMEOUT 秒（默认 45）还没有任何输出；
//  2. 已过 GATEWAY_SLOW_AFTER 秒（默认 90），平均输出低于
//     GATEWAY_SLOW_MIN_BPS 字节/秒（默认 20）。
//
// 任一项设为 0 即关闭该项。重试时请求体带 free_rank_slow=true，LiteLLM 的
// free_rank 会把刚才那个模型记为失败并换下一个模型。

var errGatewaySlow = errors.New("503 免费模型响应太慢")

func envSeconds(key string, def int) time.Duration {
	if n, err := strconv.Atoi(strings.TrimSpace(os.Getenv(key))); err == nil && n >= 0 {
		return time.Duration(n) * time.Second
	}
	return time.Duration(def) * time.Second
}

func gatewayFirstOutputTimeout() time.Duration { return envSeconds("GATEWAY_FIRST_OUTPUT_TIMEOUT", 45) }
func gatewaySlowAfter() time.Duration          { return envSeconds("GATEWAY_SLOW_AFTER", 90) }

func gatewaySlowMinBPS() float64 {
	if f, err := strconv.ParseFloat(strings.TrimSpace(os.Getenv("GATEWAY_SLOW_MIN_BPS")), 64); err == nil && f >= 0 {
		return f
	}
	return 20
}

// slowVerdict 返回中断原因；空字符串表示正常。
func slowVerdict(elapsed time.Duration, bytes int64, first, after time.Duration, minBPS float64) string {
	if bytes == 0 && first > 0 && elapsed >= first {
		return fmt.Sprintf("%.0f 秒没有任何输出", elapsed.Seconds())
	}
	if after > 0 && minBPS > 0 && elapsed >= after {
		if bps := float64(bytes) / elapsed.Seconds(); bps < minBPS {
			return fmt.Sprintf("%.0f 秒只输出了 %d 字节", elapsed.Seconds(), bytes)
		}
	}
	return ""
}

type slowGuard struct {
	start  time.Time
	bytes  atomic.Int64
	reason atomic.Pointer[string]
	stop   chan struct{}
	once   sync.Once
}

func newSlowGuard(parent context.Context) (context.Context, *slowGuard) {
	ctx, cancel := context.WithCancel(parent)
	g := &slowGuard{start: time.Now(), stop: make(chan struct{})}
	first, after, minBPS := gatewayFirstOutputTimeout(), gatewaySlowAfter(), gatewaySlowMinBPS()
	go func() {
		defer cancel()
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for {
			select {
			case <-g.stop:
				return
			case <-ctx.Done():
				return
			case <-t.C:
				if r := slowVerdict(time.Since(g.start), g.bytes.Load(), first, after, minBPS); r != "" {
					g.reason.Store(&r)
					return
				}
			}
		}
	}()
	return ctx, g
}

// Add 记录收到的有效输出（正文、推理、工具调用参数）字节数。nil 安全。
func (g *slowGuard) Add(n int) {
	if g != nil && n > 0 {
		g.bytes.Add(int64(n))
	}
}

// Fired 返回是否因太慢而中断，以及原因。nil 安全。
func (g *slowGuard) Fired() (string, bool) {
	if g == nil {
		return "", false
	}
	if r := g.reason.Load(); r != nil {
		return *r, true
	}
	return "", false
}

func (g *slowGuard) Stop() {
	if g != nil {
		g.once.Do(func() { close(g.stop) })
	}
}
