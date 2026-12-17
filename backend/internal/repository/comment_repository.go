package repository

import (
	"context"

	"naveena/gossip_with_go/internal/model"
)

const commentQuery = `
SELECT c.commentID, c.postID, c.authorID, u.username, c.parentID, c.body, c.createdAt, c.updated, c.deletedAt,
COALESCE(
	(SELECT SUM(CASE WHEN v.value = TRUE THEN 1 ELSE -1 END)
	FROM comment_vote v 
	WHERE v.commentID = c.commentID),
	0
),
COALESCE(
	(SELECT SUM(CASE WHEN v.value = TRUE THEN 1 ELSE -1 END) 
	FROM comment_vote v 
	WHERE v.commentID = c.commentID AND v.userID = $1s),
	0
)
FROM comment c 
LEFT JOIN users u ON u.userID = c.authorID
`

func scanComment(row scanner) (model.Comment, error) {
	var c model.Comment
	err := row.Scan(c.CommentID, c.PostID, c.AuthorID, c.AuthorName, c.ParentID, c.Body, c.CreatedAt, c.Updated, c.DeletedAt, c.NumVotes, c.UserVote)

	if err != nil {
		return model.Comment{}, err
	}

	return c, nil
}

func (s *Store) Comments(ctx context.Context, postID, viewer int) ([]model.Comment, error) {
	rows, err := s.db.QueryContext(ctx, commentQuery+` WHERE c.postID = $2 ORDER BY c.createdAt DESC`, viewer, postID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()
	var items []model.Comment

	for rows.Next() {
		item, err := scanComment(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) GetComment(ctx context.Context, id, viewer int) (model.Comment, error) {
	return scanComment(s.db.QueryRowContext(ctx, commentQuery+` WHERE c.commentID = $2`, viewer, id))
}

func (s *Store) CreateComment(ctx context.Context, postID, userID int, parentID *int, body string) (int, error) {
	var id int
	query := `INSERT INTO comment (postID, authorID, parentID, body) VALUES ($1, $2, $3, $4) RETURNING commentID`
	err := s.db.QueryRowContext(ctx, query, postID, userID, parentID, body).Scan(&id)
	return id, err
}

func (s *Store) UpdateComment(ctx context.Context, id int, body string) error {
	query := `UPDATE comment SET body = $2, updated = TRUE WHERE commentID = $1`
	_, err := s.db.ExecContext(ctx, query, id, body)
	return err
}

func (s *Store) DeleteComment(ctx context.Context, id int) error {
	query := `UPDATE comment SET authorID = NULL, body = '', deletedAt = NOW() where commentID = $1`
	_, err := s.db.ExecContext(ctx, query, id)
	return err
}
