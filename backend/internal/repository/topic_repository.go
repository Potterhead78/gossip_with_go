package repository

import (
	"context"

	"naveena/gossip_with_go/internal/model"
)

const topicQuery = `
SELECT t.topicID, t.moderatorID, u.username, t.name, t.description, t.createdAt, t.deletedAt 
FROM topic t 
JOIN users u 
ON u.userID = t.moderatorID`

func scanTopic(row scanner) (model.Topic, error) {
	var t model.Topic
	err := row.Scan(&t.TopicID, &t.ModeratorID, &t.ModeratorName, &t.Name, &t.Description, &t.CreatedAt, &t.DeletedAt)

	if err != nil {
		return model.Topic{}, err
	}

	return t, nil
}

func (s *Store) Topics(ctx context.Context, limit, offset int) ([]model.Topic, error) {
	rows, err := s.db.QueryContext(ctx, topicQuery+` WHERE t.deletedAt IS NULL ORDER BY t.createdAt DESC, t.topicID DESC LIMIT $1 OFFSET $2`, limit, offset)

	if err != nil {
		return nil, err
	}

	defer rows.Close()
	var items []model.Topic

	for rows.Next() {
		item, err := scanTopic(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) GetTopic(ctx context.Context, id int) (model.Topic, error) {
	return scanTopic(s.db.QueryRowContext(ctx, topicQuery+` WHERE t.topicID = $1`, id))
}

func (s *Store) CreateTopic(ctx context.Context, userID int, name, description string) (int, error) {
	var id int
	query := `INSERT INTO topic (moderatorID, name, description) VALUES ($1, $2, $3) RETURNING topicID`
	err := s.db.QueryRowContext(ctx, query, userID, name, description).Scan(&id)
	return id, err
}

func (s *Store) UpdateTopic(ctx context.Context, id int, name, description string) error {
	query := `UPDATE topic SET name = $2, description = $3 WHERE topicID =  $1`
	_, err := s.db.ExecContext(ctx, query, id, name, description)
	return err
}

func (s *Store) DeleteTopic(ctx context.Context, id int) error {
	query := `UPDATE topic SET deletedAt = NOW() WHERE topicID = $1`
	_, err := s.db.ExecContext(ctx, query, id)
	return err
}
