package indicators

import "github.com/shopspring/decimal"

type Indicator[InputData any, IndicateImpl any, IndicatorValue any] interface {
	// 根据 data 生成下一个指标
	Next(data InputData) (IndicateImpl, bool)

	CurrentValue() IndicatorValue
	CurrentPrice() decimal.Decimal
	CurrentTimestamp() uint64
	LastValue() IndicatorValue
	LastPrice() decimal.Decimal
	LastTimestamp() uint64
}
