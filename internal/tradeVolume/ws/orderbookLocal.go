package ws

import (
	"strconv"
	"sync"
)

type OrderBookLocal struct {
	ob map[string]*OrderBookL2
	m  sync.Mutex
}

func (o *OrderBookLocal) GetOrderBook() (ob OrderBook) {
	for _, v := range o.ob {
		bid := make([]float64, 0)
		ask := make([]float64, 0)
		priceBid, _ := strconv.ParseFloat(v.Bid[0][0], 64)
		amountBid, _ := strconv.ParseFloat(v.Bid[0][1], 64)
		bid = append(bid, priceBid)
		bid = append(bid, amountBid)

		priceAsk, _ := strconv.ParseFloat(v.Ask[0][0], 64)
		amountAsk, _ := strconv.ParseFloat(v.Ask[0][1], 64)
		ask = append(ask, priceAsk)
		ask = append(ask, amountAsk)

		ob.Bids = append(ob.Bids, Item{
			Price:  bid[0],
			Amount: bid[1],
		})
		ob.Asks = append(ob.Asks, Item{
			Price:  ask[0],
			Amount: ask[1],
		})
	}

	return ob

}

func NewOrderBookLocal() *OrderBookLocal {
	o := &OrderBookLocal{
		ob: make(map[string]*OrderBookL2),
	}
	return o
}

func (o *OrderBookLocal) LoadSnapshot(newOrderbook []*OrderBookL2) error {
	o.m.Lock()
	defer o.m.Unlock()

	o.ob = make(map[string]*OrderBookL2)

	for _, v := range newOrderbook {
		o.ob[v.Key()] = v
	}

	return nil
}

func (o *OrderBookLocal) Update(delta *OrderBookL2Delta) {
	o.m.Lock()
	defer o.m.Unlock()

	for _, v := range o.ob {
		if v.Symbol == delta.Symbol {
			if len(delta.Bid) != 0 {
				v.Bid = delta.Bid
			}

			if len(delta.Ask) != 0 {
				v.Ask = delta.Ask
			}
		}
	}

	return
}
