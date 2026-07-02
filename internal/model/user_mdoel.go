package model

import "time"

type User struct {
	ID           int64
	Email        string
	PasswordHash string // never serialize this out
	CreatedAt    time.Time
}
