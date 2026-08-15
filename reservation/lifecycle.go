package reservation

import (
	"time"
	"example.com/go45/warehouse"
)

func Expire(store *warehouse.Store, cutoff time.Time) int { return store.DeleteBefore(cutoff) }
