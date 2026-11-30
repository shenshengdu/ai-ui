package chat

import (
	"os"
	"regexp"
	"strings"

	"github.com/Bajahaw/ai-ui/cmd/providers"
)

// 按模型调整推理强度。
//
// free-auto 只允许 none 或 low：
//   - 默认 none（设置为关闭 / 未设置 / none）
//   - 问股票相关（含 K 线页聊天）或本轮调用了工具 → low
//   - 设置里选了 minimal / low / medium / high … → low（封顶）
//
// FREE_AUTO_REASONING=low 可把默认改成 low。其他模型按用户设置原样使用。
func effectiveReasoning(setting, model string, stockRelated bool) string {
	s := strings.ToLower(strings.TrimSpace(setting))
	if !isFreeAutoModel(model) {
		return s
	}
	switch s {
	case "", "disabled", "none":
		if stockRelated {
			return "low"
		}
		if v := strings.ToLower(strings.TrimSpace(os.Getenv("FREE_AUTO_REASONING"))); v == "low" && s != "none" {
			return "low"
		}
		return "none"
	default:
		return "low"
	}
}

// 工具调用之后的后续请求：free-auto 若还是 none，提到 low，
// 让模型能把工具结果整理好再回答。
func reasoningAfterTools(p providers.RequestParams) providers.RequestParams {
	if isFreeAutoModel(p.Model) && (p.ReasoningEffort == "" || p.ReasoningEffort == "none") {
		p.ReasoningEffort = providers.ReasoningEffort("low")
	}
	return p
}

// isFreeModel：free-auto，或 OpenRouter 风格的 xxx:free / 名字以 free- 开头的模型
func isFreeModel(model string) bool {
	m := strings.ToLower(strings.TrimSpace(model))
	if i := strings.LastIndex(m, "/"); i >= 0 {
		m = m[i+1:]
	}
	return m == "free-auto" || strings.HasSuffix(m, ":free") || strings.HasPrefix(m, "free-")
}

// model 形如 "provider/free-auto"
func isFreeAutoModel(model string) bool {
	m := strings.ToLower(strings.TrimSpace(model))
	if i := strings.LastIndex(m, "/"); i >= 0 {
		m = m[i+1:]
	}
	return m == "free-auto"
}

var (
	stockWords = regexp.MustCompile(`(?i)(股票|个股|股价|股市|股份|股东|A股|港股|美股|中概|上证|深证|沪深|创业板|科创板|北交所|恒生|纳斯达克|纳指|标普|道琼斯|道指|大盘|指数|板块|题材|主线|龙头|涨停|跌停|涨跌|涨幅|跌幅|K线|k线|均线|MACD|KDJ|RSI|成交量|换手|市盈率|市净率|PE|PB|ROE|估值|财报|年报|季报|营收|净利润|分红|派息|回购|增持|减持|研报|目标价|评级|基金|ETF|期货|期权|仓位|建仓|加仓|减仓|止损|止盈|抄底|复盘|行情|\bstocks?\b|\bshares?\b|\bearnings\b|\bnasdaq\b|\bnyse\b|s&p|dow jones|wall street|\bdividends?\b|price target|market cap|\bipo\b)`)
	stockCode  = regexp.MustCompile(`(?i)(\b[036]\d{5}\b|\b(sh|sz|bj)\d{6}\b|\b\d{4,5}\.hk\b|\$[A-Za-z]{1,5}\b)`)
)

// looksStockRelated 粗略判断一句话是不是在问股票 / 行情。
func looksStockRelated(text string) bool {
	return stockWords.MatchString(text) || stockCode.MatchString(text)
}
