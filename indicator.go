package indicators

type IndicatorInputData[Data any] interface {
	Timestamp() uint64
	Data() Data
}

// InputData: 一般情况下指的是 kline
// IndicateImpl: 实现指标的结构体
// IndicatorValue: 指标值的类型
type Indicator[Input IndicatorInputData[Data], Data any, IndicateImpl any, OutputValue any] interface {
	// 根据 data 生成下一个指标
	Next(Input) (IndicateImpl, bool)

	CurrentData() Input
	CurrentValue() OutputValue

	LastData() Input
	LastValue() OutputValue
}
