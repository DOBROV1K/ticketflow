package models

import "time"

type PaymentInfo struct {
	Published bool
	ID        int64
	OrderID   int64
	Amount    int64
	PaidAt    time.Time
}
