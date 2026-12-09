package providers

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestSlowVerdict(t *testing.T) {
	s := time.Second
	cases := []struct {
		elapsed time.Duration
		bytes   int64
		slow    bool
	}{
		{10 * s, 0, false},
		{45 * s, 0, true},        // 45 秒没有任何输出
		{60 * s, 10, false},      // 有输出，还没到 90 秒
		{90 * s, 310, true},      // 实际那次：约 3.4 字节/秒
		{90 * s, 5000, false},    // 正常速度
		{300 * s, 100000, false}, // 长回答但很快
	}
	for _, c := range cases {
		if got := slowVerdict(c.elapsed, c.bytes, 45*s, 90*s, 20) != ""; got != c.slow {
			t.Errorf("elapsed=%v bytes=%d: slow=%v, want %v", c.elapsed, c.bytes, got, c.slow)
		}
	}
	if slowVerdict(999*s, 0, 0, 0, 20) != "" {
		t.Error("0 should disable both checks")
	}
}

func TestSlowGuardFiresAndIsRetriable(t *testing.T) {
	t.Setenv("GATEWAY_FIRST_OUTPUT_TIMEOUT", "1")
	ctx, g := newSlowGuard(context.Background())
	defer g.Stop()
	select {
	case <-ctx.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("guard did not fire")
	}
	r, ok := g.Fired()
	if !ok {
		t.Fatal("Fired() = false")
	}
	err := fmt.Errorf("%w（%s）", errGatewaySlow, r)
	if !errors.Is(err, errGatewaySlow) || !isRetriableStreamError(err) {
		t.Fatalf("slow error must be retriable: %v", err)
	}
}

func TestSlowGuardQuietWithOutput(t *testing.T) {
	t.Setenv("GATEWAY_FIRST_OUTPUT_TIMEOUT", "1")
	ctx, g := newSlowGuard(context.Background())
	g.Add(10)
	time.Sleep(1500 * time.Millisecond)
	if _, ok := g.Fired(); ok || ctx.Err() != nil {
		t.Fatal("guard fired despite output")
	}
	g.Stop()
	var n *slowGuard
	n.Add(1)
	n.Stop()
	if _, ok := n.Fired(); ok {
		t.Fatal("nil guard fired")
	}
}
