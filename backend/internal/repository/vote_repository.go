package repository

import "context"

func (s *Store) SetPostVote(ctx context.Context, postID, userID, value int) error {
	query := `INSERT INTO post_vote (postID, userID , value) VALUES ($1, $2, $3) ON CONFLICT (postID, userID) DO UPDATE SET value = EXCLUDED.value`
	_, err := s.db.ExecContext(ctx, query, postID, userID, value)
	return err
}

func (s *Store) RemovePostVote(ctx context.Context, postID, userID int) error {
	query := `DELETE FROM post_vote WHERE postID = $1 AND userID = $2`
	_, err := s.db.ExecContext(ctx, query, postID, userID)
	return err
}

func (s *Store) SetCommentVote(ctx context.Context, commentID, userID, value int) error {
	query := `INSERT INTO comment_vote (commentID, userID , value) VALUES ($1, $2, $3) ON CONFLICT (commentID, userID) DO UPDATE SET value = EXCLUDED.value`
	_, err := s.db.ExecContext(ctx, query, commentID, userID, value)
	return err
}

func (s *Store) RemoveCommentVote(ctx context.Context, commentID, userID int) error {
	query := `DELETE FROM comment_vote WHERE commentID = $1 AND userID = $2`
	_, err := s.db.ExecContext(ctx, query, commentID, userID)
	return err
}
