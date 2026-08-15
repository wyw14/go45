package stock

import "errors"

var ErrInvalid = errors.New("invalid stockreserve value")

func Validate(e StockHold) error {
	if e.ID == "" { return ErrInvalid }
	if e.Priority <= 0 { return ErrInvalid }
	return nil
}
