package kline

import (
	"github.com/shopspring/decimal"
)

// 移动平均线对于使用技术分析获利的交易者来说非常有用。然而，重要的是要识别并意识到它们的缺点，因为所有移动平均线往往会出现反复出现的滞后。有时很难修改移动平均线以使其对您有利，通常在移动平均线甚至显示趋势变化或价格变动之前，进入或退出市场通道的首选时间。

// https://cn.tradingview.com/support/solutions/43000592270/
//
// Exponential Moving Average
type EMA struct {
	interval Interval
	count    int
	alpha    decimal.Decimal
	alpha1   decimal.Decimal

	// lastTimestamp uint64
	lastValue decimal.Decimal
	lastData  *EMAInputData
	// lastPrice     decimal.Decimal

	currentData *EMAInputData
	// currentTimestamp uint64
	currentValue decimal.Decimal
	// currentPrice     decimal.Decimal
}

type EMAInputData struct {
	timestamp uint64
	price     decimal.Decimal
}

func NewInputDataEMA(timestamp uint64, price decimal.Decimal) *EMAInputData {
	return &EMAInputData{timestamp: timestamp, price: price}
}

func (e EMAInputData) Timestamp() uint64 {
	return e.timestamp
}

func (e EMAInputData) Data() decimal.Decimal {
	return e.price
}

type emaBuilder struct {
	interval       Interval
	period         int
	startTimestamp uint64
	prices         []decimal.Decimal
}

func newEmaBuilder(interval Interval, period int, startTimestamp uint64) *emaBuilder {
	return &emaBuilder{interval: interval, period: period, startTimestamp: startTimestamp}
}

func (b *emaBuilder) Prices(prices []decimal.Decimal) *emaBuilder {
	if len(prices) >= b.period {
		b.prices = prices
	}
	return b
}

var smoothingFactor = decimal.NewFromInt(2)

func SetEmaSmoothingFactor(factor decimal.Decimal) {
	smoothingFactor = factor
}

func (b *emaBuilder) Build() *EMA {
	// 检查是否有足够的 klines
	if len(b.prices) == 0 {
		return nil
	}

	var ema = new(EMA)
	ema.interval = b.interval
	ema.count = b.period
	ema.alpha = smoothingFactor.Div(decimal.NewFromInt(int64(b.period + 1)))
	ema.alpha1 = decimal.NewFromInt(1).Sub(ema.alpha)

	ema.init(b.startTimestamp, b.prices[:b.period])
	if b.period < len(b.prices) {
		currentTimestamp := ema.CurrentData().Timestamp()
		for _, price := range b.prices[b.period:] {
			currentTimestamp += ema.interval.Timestamp()
			ema, _ = ema.Next(NewInputDataEMA(currentTimestamp, price))
		}
	}

	return ema
}

func (e *EMA) init(startTimestamp uint64, prices []decimal.Decimal) {
	var lastPrice decimal.Decimal
	var lastEMA decimal.Decimal
	var lastTimestamp uint64
	var currentPrice = prices[0]
	var currentEMA = currentPrice
	var currentTimeStamp = startTimestamp
	for _, price := range prices[1:] {
		lastPrice = currentPrice
		lastTimestamp = currentTimeStamp

		currentPrice = price
		currentTimeStamp += e.interval.Timestamp()

		lastEMA = currentEMA
		currentEMA = calculateNextEma(lastEMA, e.alpha, e.alpha1, currentPrice)
	}

	e.currentValue = currentEMA
	e.lastValue = lastEMA
	e.currentData = NewInputDataEMA(currentTimeStamp, currentPrice)
	e.lastData = NewInputDataEMA(lastTimestamp, lastPrice)
}

func calculateNextEma(currentEMA, alpha, alpha1, currentPrice decimal.Decimal) decimal.Decimal {
	return currentPrice.Mul(alpha).Add(currentEMA.Mul(alpha1))
}

// Next 计算下一个 Kline 对应的 EMA
// true：返回的是下一个时段 ema
// false: 返回的是当前时段 ema
func (e *EMA) Next(input *EMAInputData) (*EMA, bool) {
	if input.Timestamp() <= e.CurrentData().Timestamp() {
		return nil, false
	}

	var ema EMA
	ema.interval = e.interval
	ema.count = e.count
	ema.alpha = e.alpha
	ema.alpha1 = e.alpha1

	ema.lastValue = e.currentValue
	ema.lastData = e.currentData

	ema.currentData = input
	ema.currentValue = calculateNextEma(
		ema.lastValue,
		ema.alpha,
		ema.alpha1,
		ema.CurrentData().Data(),
	)

	return &ema, true
}

func (e *EMA) CurrentData() *EMAInputData    { return e.currentData }
func (e *EMA) CurrentValue() decimal.Decimal { return e.currentValue }

func (e *EMA) LastData() *EMAInputData    { return e.lastData }
func (e *EMA) LastValue() decimal.Decimal { return e.lastValue }
