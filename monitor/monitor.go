package monitor

import (
	"context"

	"github.com/CrazyThursdayV50/indicators/indicators"

	"github.com/CrazyThursdayV50/pkgo/log"
	"github.com/CrazyThursdayV50/pkgo/monitor"
)

type Monitor[I indicators.Indicator[Input, Data, Value], Input any, Data any, Value any] struct {
	dataStream <-chan Input
	i          I
	logger     log.Logger
	triggerFn  func(Data)
}

func NewMonitor[I indicators.Indicator[Input, Data, Value], Input any, Data any, Value any](logger log.Logger, i I, dataStream <-chan Input) *Monitor[I, Input, Data, Value] {
	return &Monitor[I, Input, Data, Value]{
		dataStream: dataStream,
		i:          i,
		logger:     logger,
	}
}

func (m *Monitor[I, Input, Data, Value]) SetTriggerFn(fn func(Data)) {
	m.triggerFn = fn
}

func (m *Monitor[I, Input, Data, Value]) Start(ctx context.Context) {
	monitor := monitor.New(ctx, "Indicator Monitor")
	monitor.SetLogger(m.logger)
	monitor.OnExit(func() {
		m.logger.Warn("indicator monitor exited")
	})
	monitor.Run(func(ctx context.Context) {
		for {
			select {
			case <-ctx.Done():
				return

			case data := <-m.dataStream:
				next, _ := m.i.Next(data)
				m.triggerFn(next)
			}
		}
	})
}
