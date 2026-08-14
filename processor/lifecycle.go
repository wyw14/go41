package processor

import (
	"example.com/go41/ledger"
	"time"
)

func Expire(store *ledger.Store, cutoff time.Time) int { return store.DeleteBefore(cutoff) }
