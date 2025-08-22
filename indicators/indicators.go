package indicators

import (
	"github.com/CrazyThursdayV50/indicators/indicators/ema"
	"github.com/CrazyThursdayV50/indicators/kline"

	"github.com/shopspring/decimal"
)

// func NewSMAFrom(prices []decimal.Decimal) Indicator[decimal.Decimal, *sma.SMA, decimal.Decimal] {
// 	return sma.First(prices)
// }

type Kline = kline.Model

// ===== EMA implement
type IndicatorEMA = Indicator[*Kline, *ema.EMA, decimal.Decimal]

var _ IndicatorEMA = (*ema.EMA)(nil)

func NewEMAFrom(klines []*Kline) IndicatorEMA {
	return ema.New(len(klines)).Klines(klines).Build()
}
