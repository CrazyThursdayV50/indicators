package kline

import (
	"errors"
	"time"

	"github.com/CrazyThursdayV50/indicators/interval"
	jsoniter "github.com/json-iterator/go"
	"github.com/shopspring/decimal"
)

type Model struct {
	Symbol         string
	Interval       interval.Interval
	OpenTs         uint64
	CloseTs        uint64
	Open           decimal.Decimal
	Close          decimal.Decimal
	Low            decimal.Decimal
	High           decimal.Decimal
	Volume         decimal.Decimal
	Amount         decimal.Decimal
	TakerBuyVolume decimal.Decimal
	TakerBuyAmount decimal.Decimal
	Average        decimal.Decimal
	TradeCount     int
}

func (k *Model) IsCurrent(kline *Model) bool {
	return k.OpenTs == kline.OpenTs && k.CloseTs == kline.CloseTs
}

// is k before kline
func (k *Model) IsBefore(kline *Model) bool {
	diffK := k.CloseTs - k.OpenTs
	diffKline := kline.CloseTs - kline.OpenTs
	return k.CloseTs+1 == kline.OpenTs && diffK == diffKline
}

// is k after kline
func (s *Model) IsAfter(kline *Model) bool {
	return kline.IsBefore(s)
}

var j = jsoniter.ConfigDefault

func SetJson(jsonAPI jsoniter.API) { j = jsonAPI }

func (k *Model) MarshalBinary() ([]byte, error) {
	if k == nil {
		return nil, errors.New("invalid receiver")
	}

	return j.Marshal(k)
}

func (k *Model) UnmarshalBinary(data []byte) error {
	if k == nil {
		return errors.New("invalid receiver")
	}

	return j.Unmarshal(data, k)
}

// PositionKline 记录每个 K 线出现时的资产情况
type PositionKline struct {
	// K 线时间
	Time time.Time
	// K 线数据
	Kline *Model
	// 当前持仓数量
	PositionAmount decimal.Decimal
	// 当前持仓成本
	PositionCost decimal.Decimal
	// 当前余额
	Balance decimal.Decimal
	// 当前资产总值（持仓市值 + 余额）
	TotalValue decimal.Decimal
	// 当前持仓盈亏（绝对值）
	ProfitAbsolute decimal.Decimal
	// 当前持仓盈亏（百分比）
	ProfitPercentage decimal.Decimal
	// 当前回撤（相对于最高资产值的百分比）
	Drawdown decimal.Decimal
	// 最高资产值
	PeakValue decimal.Decimal
}

func ConvertMin1ToAny(min1 *Model, interval interval.Interval) *Model {
	k := *min1
	intervalDuration := interval.Duration()
	k.OpenTs = uint64(time.Duration(k.OpenTs) / intervalDuration * intervalDuration * time.Millisecond)
	k.CloseTs = uint64(k.OpenTs) + uint64(intervalDuration-time.Millisecond)
	return &k
}
