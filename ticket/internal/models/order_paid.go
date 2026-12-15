package models

import "time"

// OrderPaid — сообщение для Ticket. Повторную доставку распознаём по OrderID.
type OrderPaid struct {
	OrderID   int64     `json:"order_id"`
	UserID    int64     `json:"user_id"`
	EventID   int64     `json:"event_id"`
	SeatIDs   []int64   `json:"seat_ids"`
	PaymentID int64     `json:"payment_id"`
	Amount    int64     `json:"amount"`
	PaidAt    time.Time `json:"paid_at"`
}
