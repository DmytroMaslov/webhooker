package webhookreceiver

import "time"

type Event struct {
	EventID     string
	OrderID     string
	UserID      string
	OrderStatus string
	IsFinal     bool
	CreateAt    time.Time
	UpdateAt    time.Time
}
