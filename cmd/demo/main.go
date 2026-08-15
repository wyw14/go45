package main

import (
	"context"
	"fmt"
	"time"
	"example.com/go45/stock"
	"example.com/go45/reservation"
)

func main() {
	v := stock.StockHold{ID:"demo", State:"new", UpdatedAt:time.Now()}
	err := reservation.Process(context.Background(), []stock.StockHold{v}, func(got stock.StockHold) error { fmt.Println(got.ID); return nil })
	if err != nil { panic(err) }
}
