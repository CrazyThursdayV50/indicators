// Package ema
package ema

import (
	"github.com/CrazyThursdayV50/indicators/kline"
	"github.com/shopspring/decimal"
)

type Kline = kline.Model

// 移动平均线对于使用技术分析获利的交易者来说非常有用。然而，重要的是要识别并意识到它们的缺点，因为所有移动平均线往往会出现反复出现的滞后。有时很难修改移动平均线以使其对您有利，通常在移动平均线甚至显示趋势变化或价格变动之前，进入或退出市场通道的首选时间。

// https://cn.tradingview.com/support/solutions/43000592270/
//
// Exponential Moving Average
type EMA struct {
	count     int
	alpha     decimal.Decimal
	alpha1    decimal.Decimal
	lastKline *Kline
	lastValue decimal.Decimal

	value        decimal.Decimal
	timestamp    uint64
	currentPrice decimal.Decimal
}

type emaBuilder struct {
	period int
	klines []*Kline
}

func New(period int) *emaBuilder {
	return &emaBuilder{period: period}
}

func (b *emaBuilder) Klines(klines []*Kline) *emaBuilder {
	if len(klines) == b.period {
		b.klines = klines
	}
	return b
}

var smoothingFactor = decimal.NewFromInt(2)

func (b *emaBuilder) Build() *EMA {
	// 检查是否有足够的 klines
	if len(b.klines) == 0 {
		return nil
	}

	var ema EMA
	ema.count = b.period
	ema.alpha = smoothingFactor.Div(decimal.NewFromInt(int64(b.period + 1)))
	ema.alpha1 = decimal.NewFromInt(1).Sub(ema.alpha)
	ema.setLastKline(b.klines[len(b.klines)-1])
	ema.calculate(b.klines)
	return &ema
}

func (e *EMA) setLastKline(kline *Kline) {
	e.lastKline = kline
	e.timestamp = kline.OpenTs
	e.currentPrice = kline.Close
}

func (e *EMA) calculate(klines []*Kline) {
	var lastEMA decimal.Decimal
	var currentEMA = klines[0].Close
	for _, k := range klines[1:] {
		lastEMA = currentEMA
		currentEMA = nextEMA(lastEMA, e.alpha, e.alpha1, k.Close)
	}

	e.value = currentEMA
	e.lastValue = lastEMA
}

func nextEMA(currentEMA, alpha, alpha1, price decimal.Decimal) decimal.Decimal {
	return price.Mul(alpha).Add(currentEMA.Mul(alpha1))
}
