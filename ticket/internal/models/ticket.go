package models

import (
	"errors"
	"time"
)

const (
	Issued = "ISSUED"
	Used   = "USED"
)

var (
	ErrInvalidEvent   = errors.New("некорректное сообщение об оплате")
	ErrConflict       = errors.New("данные заказа или места конфликтуют с выпущенными билетами")
	ErrTicketInactive = errors.New("билет не найден или уже использован")
)

type TicketInfo struct {
	ID       int64
	OrderID  int64
	UserID   int64
	EventID  int64
	SeatID   int64
	Status   string
	Token    string
	QRCode   []byte
	IssuedAt time.Time
}
