// Package kline 提供K线相关的指标计算
package kline

import (
	"github.com/CrazyThursdayV50/pkgo/builtin/collector"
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
	fastEma IndicatorEMA
	slowEma IndicatorEMA
}

func NewInputDataMACD(fast, slow IndicatorEMA) *MACDInputData {
	return &MACDInputData{
		fastEma: fast,
		slowEma: slow,
	}
}

func (m *MACDInputData) FastEMA() IndicatorEMA {
	return m.fastEma
}

func (m *MACDInputData) SlowEMA() IndicatorEMA {
	return m.slowEma
}

func (m *MACDInputData) Data() *MACDInputData {
	return m
}

func (m *MACDInputData) Timestamp() uint64 {
	return m.fastEma.CurrentData().Timestamp()
}

// MACDValue 表示MACD指标的值
type MACDValue struct {
	MACD      decimal.Decimal // MACD线的值
	Signal    *EMA            // 信号线的值
	Histogram decimal.Decimal // 直方图的值
}

// 移动平均收敛散度
// MACD是一种趋势跟踪动量指标，显示了两种移动平均线之间的关系。
type MACD struct {
	lastValue MACDValue // 上一个MACD值
	lastData  *MACDInputData

	currentValue MACDValue      // 当前MACD值
	currentData  *MACDInputData // 当前EMA输入数据
}

// macdBuilder 用于构建MACD实例
type macdBuilder struct {
	inputs []*MACDInputData
}

// NewBuilderMACD 创建一个新的MACD构建器
func NewBuilderMACD(inputs []*MACDInputData) *macdBuilder {
	return &macdBuilder{
		inputs: inputs,
	}
}

var signalEmaPeriod = 9

// Build 构建MACD实例
func (b *macdBuilder) Build() *MACD {
	if len(b.inputs) < signalEmaPeriod {
		return nil
	}

	data := b.inputs

	signalEMAInputs := collector.Slice(b.inputs, func(_ int, v *MACDInputData) (bool, *EMAInputData) {
		return true, NewInputDataEMA(v.Timestamp(), v.FastEMA().CurrentValue().Sub(v.SlowEMA().CurrentValue()))
	})
	signalEma := NewBuilderEMA(signalEmaPeriod).Prices(signalEMAInputs).Build()

	currentInput := data[len(data)-1]

	var macd MACD
	macd.currentData = currentInput
	// 计算当前MACD值
	currentMACD := currentInput.fastEma.CurrentValue().Sub(currentInput.slowEma.CurrentValue())

	macd.currentValue = MACDValue{
		MACD:      currentMACD,
		Signal:    signalEma,
		Histogram: currentMACD.Sub(signalEma.CurrentValue()),
	}

	return &macd
}

func (m *MACD) updateCurrent(input *MACDInputData) {
	m.currentData = input

	currentMACD := input.fastEma.CurrentValue().Sub(input.slowEma.CurrentValue())
	m.currentValue.MACD = currentMACD

	currentSignal, _ := m.currentValue.Signal.Next(NewInputDataEMA(input.Timestamp(), currentMACD))
	m.currentValue.Signal = currentSignal

	currentHist := currentMACD.Sub(currentSignal.CurrentValue())
	m.currentValue.Histogram = currentHist
}

// Next 计算下一个MACDInputData对应的MACD
// 返回true：返回的是下一个时段的MACD
// 返回false：返回的是当前时段的MACD
func (m *MACD) Next(input *MACDInputData) (*MACD, bool) {
	tsIn := input.Timestamp()
	tsCurr := m.CurrentData().Timestamp()

	if tsIn < tsCurr {
		return nil, false
	}

	if tsIn == tsCurr {
		m.updateCurrent(input)
		return m, false
	}

	// 创建下一个
	var macd MACD
	macd.lastValue = m.currentValue
	macd.lastData = m.currentData
	macd.currentData = input

	// 计算当前MACD值
	currentMACD := input.fastEma.CurrentValue().Sub(input.slowEma.CurrentValue())
	currentSignal, _ := macd.lastValue.Signal.Next(NewInputDataEMA(input.Timestamp(), currentMACD))
	macd.currentValue = MACDValue{
		MACD:      currentMACD,
		Signal:    currentSignal,
		Histogram: currentMACD.Sub(currentSignal.CurrentValue()),
	}

	return &macd, true
}

func (m *MACD) CurrentValue() MACDValue     { return m.currentValue }
func (m *MACD) CurrentData() *MACDInputData { return m.currentData }
func (m *MACD) LastValue() MACDValue        { return m.lastValue }
func (m *MACD) LastData() *MACDInputData    { return m.lastData }
