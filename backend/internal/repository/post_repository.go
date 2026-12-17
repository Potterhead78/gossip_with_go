package repository

import (
	"context"

	"naveena/gossip_with_go/internal/model"
)

const postQuery = `
SELECT p.postID, p.topicID, p.authorID, u.username, p.title, p.body, p.createdAt, p.updated, p.deletedAt, t.name, t.deletedAt, t.moderatorID,
COALESCE(
    (SELECT SUM(CASE WHEN v.value = TRUE THEN 1 ELSE -1 END)
    FROM post_vote v
    WHERE v.postID = p.postID),
    0
),
COALESCE(
    (SELECT CASE WHEN v.value = TRUE THEN 1 ELSE -1 END
    FROM post_vote v
    WHERE v.postID = p.postID AND v.userID = $1),
    0
)
FROM post p
JOIN topic t ON t.topicID = p.topicID
LEFT JOIN users u ON u.userID = p.authorID
`

func scanPost(row scanner) (model.Post, error) {
	var p model.Post
	err := row.Scan(&p.PostID, &p.TopicID, &p.AuthorID, &p.AuthorName, &p.Title, &p.Body, &p.CreatedAt, &p.Updated, &p.DeletedAt, &p.TopicName, &p.TopicDeletedAt, &p.ModeratorID, &p.NumVotes, &p.UserVote)

	if err != nil {
		return model.Post{}, err
	}

	return p, nil
}

func (s *Store) Posts(ctx context.Context, viewer, topicID, limit, offset int) ([]model.Post, error) {
	rows, err := s.db.QueryContext(ctx, postQuery+` WHERE p.deletedAt IS NULL AND ($2::integer = 0 OR p.topicID = $2) ORDER BY p.createdAt DESC LIMIT $3 OFFSET $4`, viewer, topicID, limit, offset)

	if err != nil {
		return nil, err
	}

	defer rows.Close()
	var items []model.Post

	for rows.Next() {
		item, err := scanPost(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) GetPost(ctx context.Context, id, viewer int) (model.Post, error) {
	return scanPost(s.db.QueryRowContext(ctx, postQuery+` WHERE p.postID = $2`, viewer, id))
}

func (s *Store) CreatePost(ctx context.Context, topicID, userID int, title, body string) (int, error) {
	var id int
	query := `INSERT INTO post (topicID, authorID, title, body) VALUES ($1, $2, $3, $4) RETURNING postID`
	err := s.db.QueryRowContext(ctx, query, topicID, userID, title, body).Scan(&id)
	return id, err
}

func (s *Store) UpdatePost(ctx context.Context, id int, title, body string) error {
	query := `UPDATE post SET title = $2, body = $3, updatedAt = TRUE WHERE postID = $1`
	_, err := s.db.ExecContext(ctx, query, id, title, body)
	return err
}

func (s *Store) DeletePost(ctx context.Context, id int) error {
	query := `UPDATE post SET authorID = NULL, title='', body='', deletedAt = NOW() WHERE postID = $1`
	_, err := s.db.ExecContext(ctx, query, id)
	return err
}
