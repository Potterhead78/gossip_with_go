package model

import "time"

type Comment struct {
	CommentID  int
	PostID     int
	AuthorID   *int
	AuthorName *string
	ParentID   *int
	Body       string
	CreatedAt  time.Time
	Updated    bool
	DeletedAt  *time.Time
	NumVotes   int
	UserVote   int
}
