package ema

// import (
// 	"github.com/CrazyThursdayV50/indicators"
// 	"github.com/CrazyThursdayV50/indicators/indicators/sma"
// 	"github.com/shopspring/decimal"
// )

// var places int32 = 4

// func SetPlaces(p int32) {
// 	places = p
// }

// type EMA struct {
// 	k     decimal.Decimal
// 	close decimal.Decimal
// 	last  *EMA
// }

// func k(days uint32) decimal.Decimal {
// 	return indicators.EMA_Smoothing().Div(decimal.NewFromInt(int64(days) + 1))
// }

// func FirstFromSMA(sma *sma.SMA) *EMA {
// 	return &EMA{
// 		k:     k(sma.Days()),
// 		close: sma.Calculate(),
// 	}
// }

// func (e *EMA) Calculate() decimal.Decimal {
// 	if e.last == nil {
// 		return e.close
// 	}

// 	return e.close.Mul(e.k).Add(e.last.Calculate()).Mul(decimal.NewFromInt(1).Sub(e.k))
// }

// func (e *EMA) String() string {
// 	return e.Calculate().StringFixed(places)
// }

// func (e *EMA) Next(price decimal.Decimal) *EMA {
// 	return &EMA{
// 		k:     e.k,
// 		close: price,
// 		last:  e,
// 	}
// }

// type EMAs []*EMA

// func (es EMAs) Calculate() decimal.Decimal {
// 	if len(es) == 0 {
// 		return decimal.Zero
// 	}

// 	return es[len(es)-1].Calculate()
// }

// func (es EMAs) String() string {
// 	if len(es) == 0 {
// 		return "0"
// 	}

// 	return es[len(es)-1].String()
// }

// func (emas EMAs) Strings() []string {
// 	if len(emas) == 0 {
// 		return []string{"0"}
// 	}

// 	strings := make([]string, len(emas))
// 	for i, ema := range emas {
// 		strings[i] = ema.String()
// 	}

// 	return strings
// }

// func (emas EMAs) Last() *EMA {
// 	return emas[len(emas)-1]
// }

// func (emas EMAs) Add(price decimal.Decimal) EMAs {
// 	next := emas.Last().Next(price)
// 	return append(emas, next)
// }

// func NewLine(days uint32, prices []decimal.Decimal) EMAs {
// 	sma := sma.First(prices[:days])
// 	next := FirstFromSMA(sma)
// 	var line = make([]*EMA, 0, len(prices)-int(days)+1)
// 	line = append(line, next)

// 	for _, close := range prices[days:] {
// 		next = next.Next(close)
// 		line = append(line, next)
// 	}
// 	return line
// }
//
