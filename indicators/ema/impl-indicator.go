package ema

import "github.com/shopspring/decimal"

// Next 计算下一个 Kline 对应的 EMA
// true：返回的是下一个时段 ema
// false: 返回的是当前时段 ema
func (e EMA) Next(kline *Kline) (*EMA, bool) {
	if kline.IsBefore(e.lastKline) {
		return nil, false
	}

	ok := e.Update(kline)
	if ok {
		return &e, false
	}

	var ema EMA
	ema.count = e.count
	ema.alpha = e.alpha
	ema.alpha1 = e.alpha1
	ema.setLastKline(kline)
	ema.lastValue = e.value
	ema.value = nextEMA(ema.lastValue, ema.alpha, ema.alpha1, kline.Close)
	return &ema, true
}

// Update 用于更新当前 Kline
func (e *EMA) Update(kline *Kline) bool {
	if !e.lastKline.IsCurrent(kline) {
		return false
	}

	e.setLastKline(kline)
	e.value = nextEMA(e.lastValue, e.alpha, e.alpha1, kline.Close)
	return true
}

func (e *EMA) CurrentTimestamp() uint64      { return e.timestamp }
func (e *EMA) CurrentPrice() decimal.Decimal { return e.currentPrice }
func (e *EMA) CurrentValue() decimal.Decimal { return e.value }
func (e *EMA) LastTimestamp() uint64         { return e.lastKline.CloseTs }
func (e *EMA) LastPrice() decimal.Decimal    { return e.lastKline.Close }
func (e *EMA) LastValue() decimal.Decimal    { return e.lastValue }
