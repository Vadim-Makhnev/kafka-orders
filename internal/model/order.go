package model

import "time"

type Order struct {
	ID      string    `json:"id"`
	UserID  string    `json:"user_id"`
	Amount  float64   `json:"amount"`
	Status  string    `json:"status"`
	Created time.Time `json:"created"`
}
