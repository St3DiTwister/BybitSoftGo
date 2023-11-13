package ws

import (
	"strconv"
)

type OrderBookL2 struct {
	ID  int64       `json:"u"`
	Ask [][]float64 `json:"a,string"`
	Bid [][]float64 `json:"b,string"`
	//Price float64     `json:"price,string"`
	//Side   string  `json:"side"`
	//Size   int64  `json:"size"`
	Symbol string `json:"s"`
}

type OrderBookL2Delta struct {
	Delete []*OrderBookL2 `json:"delete"`
	Update []*OrderBookL2 `json:"update"`
	Insert []*OrderBookL2 `json:"insert"`
}

func (o *OrderBookL2) Key() string {
	return strconv.FormatInt(o.ID, 10)
}
