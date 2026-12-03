package main

import "time"

var dataForDay = make([]itemHistory, 0, 5000)

var profitibleItems = make([]goodItem, 0, 500)

var priceMap = make(map[string][]itemHistory)

var item_cache itemCache

var trader_cache traderCache

type config struct {
	mode string
	rate time.Duration
	price_history_limit int
	profitMargin int
	retainRate int
}

var newConfig = config {
	mode: "",
	rate: 0,
	price_history_limit: 0,
	profitMargin: 0,
	retainRate: 0,
}

// add a variable that filters profit amount and a function to configure it.