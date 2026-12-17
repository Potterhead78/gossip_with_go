package model

import "time"

type Topic struct {
	TopicID       int
	ModeratorID   int
	ModeratorName string
	Name          string
	Description   string
	CreatedAt     time.Time
	DeletedAt     *time.Time
}
