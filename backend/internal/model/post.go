package model

import "time"

type Post struct {
	PostID         int
	TopicID        int
	AuthorID       *int
	AuthorName     *string
	Title          string
	Body           string
	CreatedAt      time.Time
	Updated        bool
	DeletedAt      *time.Time
	TopicName      string
	TopicDeletedAt *time.Time
	ModeratorID    int
	NumVotes       int
	UserVote       int
}
