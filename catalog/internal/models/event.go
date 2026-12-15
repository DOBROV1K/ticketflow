package models

import "time"

type EventInfo struct {
	ID          int64
	Name        string
	Description string
	HallID      int64
	StartTime   time.Time
	Price       int64
	Status      string
}
