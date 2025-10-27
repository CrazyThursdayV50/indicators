package indicators

import (
	"context"

	"github.com/CrazyThursdayV50/pkgo/log"
	"github.com/CrazyThursdayV50/pkgo/monitor"
)

type Monitor[I Indicator[IndicatorInputData[Input], Input, Impl, Output], Input any, Impl any, Output any] struct {
	dataStream  <-chan IndicatorInputData[Input]
	i           I
	logger      log.Logger
	dataHandler func(Impl)
	monitor     *monitor.Monitor
}

func NewMonitor[I Indicator[IndicatorInputData[Input], Input, Data, Value], Input any, Data any, Value any](logger log.Logger, i I, dataStream <-chan IndicatorInputData[Input]) *Monitor[I, Input, Data, Value] {
	var m = Monitor[I, Input, Data, Value]{
		dataStream: dataStream,
		i:          i,
		logger:     logger,
		monitor:    monitor.New("Indicator Monitor"),
	}

	m.monitor.OnExit(func() {
		m.logger.Warn("EXIT")
	})
	return &m
}

func (m *Monitor[I, Input, Impl, Output]) SetHandler(fn func(Impl)) {
	m.dataHandler = fn
}

func (m *Monitor[I, Input, Impl, Output]) SetLogger(logger log.Logger) {
	m.monitor.SetLogger(m.logger)
}

func (m *Monitor[I, Input, Impl, Output]) Start(ctx context.Context) {
	m.monitor.Run(ctx, func(ctx context.Context) {
		for {
			select {
			case <-ctx.Done():
				return

			case data := <-m.dataStream:
				next, _ := m.i.Next(data)
				m.dataHandler(next)
			}
		}
	})
}
