package kline

import (
	"github.com/CrazyThursdayV50/indicators"
	"github.com/shopspring/decimal"
)

// func NewSMAFrom(prices []decimal.Decimal) Indicator[decimal.Decimal, *sma.SMA, decimal.Decimal] {
// 	return sma.First(prices)
// }

// ===== EMA implement
type IndicatorEMA = indicators.Indicator[*EMAInputData, decimal.Decimal, *EMA, decimal.Decimal]

var _ IndicatorEMA = (*EMA)(nil)

func NewEMAFrom(period int, prices []*EMAInputData) IndicatorEMA {
	return NewBuilderEMA(period).Prices(prices).Build()
}

// ===== MACD implement
type IndicatorMACD = indicators.Indicator[*MACDInputData, *MACDInputData, *MACD, MACDValue]

var _ IndicatorMACD = (*MACD)(nil)

func NewMACDFrom(fast, slow, signal *EMA) IndicatorMACD {
	return NewBuilderMACD(fast, slow, signal).Build()
}
