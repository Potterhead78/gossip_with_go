package repository

import (
	"context"
	"time"

	"naveena/gossip_with_go/internal/model"
)

func (s *Store) CreateUser(ctx context.Context, username, hash string) (model.User, error) {
	var u model.User
	query := `INSERT INTO users (username, passwordHash) VALUES ($1, $2) RETURNING userID, username, createdAt`
	err := s.db.QueryRowContext(ctx, query, username, hash).Scan(&u.UserID, &u.Username, &u.CreatedAt)
	return u, err
}

func (s *Store) UserByName(ctx context.Context, username string) (model.User, error) {
	var u model.User
	query := `SELECT userID, username, passwordHash, createdAt FROM users WHERE LOWER(username) = LOWER($1)`
	err := s.db.QueryRowContext(ctx, query, username).Scan(&u.UserID, &u.Username, &u.PasswordHash, &u.CreatedAt)
	return u, err
}

func (s *Store) UserByID(ctx context.Context, id int) (model.User, error) {
	var u model.User
	query := `SELECT userID, username, passwordHash, createdAt FROM users WHERE userID = $1`
	err := s.db.QueryRowContext(ctx, query, id).Scan(&u.UserID, &u.Username, &u.PasswordHash, &u.CreatedAt)
	return u, err
}

func (s *Store) CreateSession(ctx context.Context, jti string, userID int, expires time.Time) error {
	query := `INSERT INTO auth_session (jti, userID, expiresAt) VALUES ($1, $2, $3)`
	_, err := s.db.ExecContext(ctx, query, jti, userID, expires)
	return err
}

func (s *Store) SessionActive(ctx context.Context, jti string, userID int) (bool, error) {
	var active bool
	query := `SELECT EXISTS(SELECT 1 FROM auth_session WHERE jti = $1 AND userID = $2 and revokedAt IS NULL AND expiresAt > NOW())`
	err := s.db.QueryRowContext(ctx, query, jti, userID).Scan(&active)
	return active, err
}

func (s *Store) RevokeSession(ctx context.Context, jti string, userID int) error {
	query := `UPDATE auth_session SET revokedAt = COALESCE(revokedAt, NOW())  WHERE jti = $1 AND userID = $2`
	_, err := s.db.ExecContext(ctx, query, jti, userID)
	return err
}
