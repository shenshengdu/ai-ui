package tools

import "github.com/google/uuid"

// finance_fundamental: the platform's five-dimension fundamental model on its own.
// US reports get the same model inside finance_stock; HK / A-share reports have no
// finance_stock data, so they read the model details here.
func financeFundamentalTools() []*Tool {
	return []*Tool{{
		ID:   uuid.New().String(),
		Name: "finance_fundamental",
		Description: "获取指定股票的 Quant Fundamental 基本面量化模型：综合分与状态（strong/good/fair/weak）、五个维度（盈利能力、成长、经营效率、现金流、偿债）的分数、状态、趋势和各指标原值与口径。" +
			"主要用于港股、A 股（如 0700.HK、600519.SH）：数据来自东方财富财报，period_type 与 basis_glossary 说明口径（年初至今累计、与去年同期同样月数比较；ROE 按 12/月数年化），引用时写明报告期与口径；" +
			"金融类公司（银行、保险、券商等）的经营效率、现金流、偿债维度为 not_applicable，写“不适用”并说明是金融类公司，不要写成缺失或零分；data_quality 里的 missing / notes 要在数据说明里写出。" +
			"美股的同一模型已包含在 finance_stock 里，美股报告不需要再调用本工具。只引用模型返回的分数、状态和数值，不得自行重算或改写。",
		InputSchema: `{"type":"object","properties":{"symbol":{"type":"string","description":"股票代码：港股 0700.HK；A 股 600519.SH / 000001.SZ；美股 AAPL"}},"required":["symbol"],"additionalProperties":false}`,
		IsEnabled:   true,
	}}
}
