package models

import (
	"errors"
	"time"
)

const (
	Reserved  = "RESERVED"
	Paid      = "PAID"
	Cancelled = "CANCELLED"
	Expired   = "EXPIRED"
)

var (
	ErrSeatTaken     = errors.New("место уже занято")
	ErrTicketLimit   = errors.New("превышен лимит билетов")
	ErrInvalidOrder  = errors.New("некорректный заказ")
	ErrOrderInactive = errors.New("бронь не активна")
)

type OrderInfo struct {
	ID        int64
	UserID    int64
	EventID   int64
	SeatIDs   []int64
	Amount    int64 // Сумма в копейках
	Status    string
	LockToken string
	ExpiresAt time.Time
	CreatedAt time.Time
}

func (o *OrderInfo) CheckSeats() error {
	if o == nil || o.UserID <= 0 || o.EventID <= 0 || len(o.SeatIDs) == 0 {
		return ErrInvalidOrder
	}

	seen := make(map[int64]bool)

	for _, id := range o.SeatIDs {
		if id <= 0 || seen[id] {
			return ErrInvalidOrder
		}

		seen[id] = true
	}

	return nil
}
