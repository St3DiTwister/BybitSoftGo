package ws

func (b *ByBitWS) processOrderBookSnapshot(symbol string, ob ...*OrderBookL2) { // ob []*OrderBookL2
	var value *OrderBookLocal
	var ok bool

	value, ok = b.orderBookLocals[symbol]
	if !ok {
		value = NewOrderBookLocal()
		b.orderBookLocals[symbol] = value
	}
	err := value.LoadSnapshot(ob)
	if err != nil {
	}

	b.Emit(OrderBookL1, symbol, value.GetOrderBook(), b.cfg.LocalOrderBook)
}

func (b *ByBitWS) processOrderBookDelta(symbol string, delta *OrderBookL2Delta) {
	value, ok := b.orderBookLocals[symbol]
	if !ok {
		return
	}
	value.Update(delta)

	b.Emit(OrderBookL1, symbol, value.GetOrderBook(), b.cfg.LocalOrderBook)
}
