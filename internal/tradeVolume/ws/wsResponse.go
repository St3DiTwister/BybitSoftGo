package ws

import (
	"strconv"
)

type OrderBookL2 struct {
	ID     int64      `json:"u"`
	Ask    [][]string `json:"a"`
	Bid    [][]string `json:"b"`
	Symbol string     `json:"s"`
}

type OrderBookL2Delta struct {
	OrderBookL2
}

func (o *OrderBookL2) Key() string {
	return strconv.FormatInt(o.ID, 10)
}
