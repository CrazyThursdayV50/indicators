package sma

import "github.com/shopspring/decimal"

var places int32 = 4

func SetPlaces(p int32) {
	places = p
}

type SMA struct {
	prices []decimal.Decimal
	last   *SMA
}

func First(prices []decimal.Decimal) *SMA {
	return &SMA{prices: prices}
}

func (sma *SMA) Calculate() decimal.Decimal {
	sum := decimal.Zero
	for _, close := range sma.prices {
		sum = sum.Add(close)
	}
	return sum.Div(decimal.NewFromInt(int64(len(sma.prices))))
}

func (sma *SMA) String() string {
	return sma.Calculate().StringFixed(places)
}

func (sma *SMA) Days() uint32 {
	return uint32(len(sma.prices))
}

func (sma *SMA) Next(price decimal.Decimal) *SMA {
	var closes = make([]decimal.Decimal, len(sma.prices)-1)
	copy(closes, sma.prices[1:])
	closes = append(closes, price)
	return &SMA{prices: closes, last: sma}
}

type SMAs []*SMA

func (smas SMAs) Strings() []string {
	if len(smas) == 0 {
		return []string{"0"}
	}
	var strs = make([]string, len(smas))
	for i := range len(smas) {
		strs[i] = smas[i].String()
	}
	return strs
}

func (smas SMAs) Last() *SMA {
	return smas[len(smas)-1]
}

func (smas SMAs) Add(price decimal.Decimal) SMAs {
	next := smas.Last().Next(price)
	return append(smas, next)
}

func NewLine(days uint32, prices []decimal.Decimal) SMAs {
	var line = make([]*SMA, 0, len(prices)-int(days)+1)
	next := First(prices[:days])
	line = append(line, next)
	for _, close := range prices[days:] {
		next = next.Next(close)
		line = append(line, next)
	}
	return line
}
