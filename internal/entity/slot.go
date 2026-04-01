package entity

import "time"

type Slot struct {
	ID        string
	RoomID    string
	StartAt   time.Time
	EndAt     time.Time
	CreatedAt *time.Time
}
