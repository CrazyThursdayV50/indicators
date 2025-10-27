// Package kline 提供K线相关的指标计算
package kline

import (
	"github.com/shopspring/decimal"
)

// MACD 默认参数常量
const (
	DefaultMACDFastPeriod   = 12 // 默认快线周期
	DefaultMACDSlowPeriod   = 26 // 默认慢线周期
	DefaultMACDSignalPeriod = 9  // 默认信号线周期
)

// MACDInputData 表示MACD的输入数据，包含三个EMA
type MACDInputData struct {
	fastEma   IndicatorEMA
	slowEma   IndicatorEMA
	signalEma IndicatorEMA
}

func NewInputDataMACD(fast, slow, signal IndicatorEMA) *MACDInputData {
	return &MACDInputData{
		fastEma:   fast,
		slowEma:   slow,
		signalEma: signal,
	}
}

func (m *MACDInputData) FastEMA() IndicatorEMA {
	return m.fastEma
}

func (m *MACDInputData) SlowEMA() IndicatorEMA {
	return m.slowEma
}

func (m *MACDInputData) SignalEMA() IndicatorEMA {
	return m.signalEma
}

func (m *MACDInputData) Timestamp() uint64 {
	return m.signalEma.CurrentData().Timestamp()
}

func (m *MACDInputData) Data() *MACDInputData {
	return m
}

// MACDValue 表示MACD指标的值
type MACDValue struct {
	MACD      decimal.Decimal // MACD线的值
	Signal    decimal.Decimal // 信号线的值
	Histogram decimal.Decimal // 直方图的值
}

// 移动平均收敛散度
// MACD是一种趋势跟踪动量指标，显示了两种移动平均线之间的关系。
type MACD struct {
	interval Interval

	lastValue MACDValue // 上一个MACD值
	lastData  *MACDInputData

	currentValue MACDValue      // 当前MACD值
	currentData  *MACDInputData // 当前EMA输入数据
}

// macdBuilder 用于构建MACD实例
type macdBuilder struct {
	input *MACDInputData
}

// NewBuilderMACD 创建一个新的MACD构建器
func NewBuilderMACD(fast, slow, signal IndicatorEMA) *macdBuilder {
	return &macdBuilder{
		input: NewInputDataMACD(fast, slow, signal),
	}
}

// Build 构建MACD实例
func (b *macdBuilder) Build() *MACD {
	if b.input == nil {
		return nil
	}

	data := b.input
	if data.fastEma == nil || data.slowEma == nil || data.signalEma == nil {
		return nil
	}

	var macd MACD
	macd.currentData = b.input

	// 计算当前MACD值
	currentMACD := data.fastEma.CurrentValue().Sub(data.slowEma.CurrentValue())
	currentSignal := data.signalEma.CurrentValue()

	macd.currentValue = MACDValue{
		MACD:      currentMACD,
		Signal:    currentSignal,
		Histogram: currentMACD.Sub(currentSignal),
	}

	// 计算上一个MACD值
	lastMACD := data.fastEma.LastValue().Sub(data.slowEma.LastValue())
	lastSignal := data.signalEma.LastValue()
	macd.lastValue = MACDValue{
		MACD:      lastMACD,
		Signal:    lastSignal,
		Histogram: lastMACD.Sub(lastSignal),
	}

	return &macd
}

// Next 计算下一个MACDInputData对应的MACD
// 返回true：返回的是下一个时段的MACD
// 返回false：返回的是当前时段的MACD
func (m *MACD) Next(input *MACDInputData) (*MACD, bool) {
	if input.Timestamp() <= m.CurrentData().Timestamp() {
		return nil, false
	}

	// 创建下一个
	var macd MACD
	macd.lastValue = m.currentValue
	macd.lastData = m.currentData

	// 计算当前MACD值
	currentMACD := input.fastEma.CurrentValue().Sub(input.slowEma.CurrentValue())
	currentSignal := input.fastEma.CurrentValue()
	macd.currentValue = MACDValue{
		MACD:      currentMACD,
		Signal:    currentSignal,
		Histogram: currentMACD.Sub(currentSignal),
	}

	return &macd, true
}

func (m *MACD) CurrentValue() MACDValue     { return m.currentValue }
func (m *MACD) CurrentData() *MACDInputData { return m.currentData }
func (m *MACD) LastValue() MACDValue        { return m.lastValue }
func (m *MACD) LastData() *MACDInputData    { return m.lastData }
