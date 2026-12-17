package model

import "time"

type User struct {
	UserID       int
	Username     string
	PasswordHash string
	CreatedAt    time.Time
}
