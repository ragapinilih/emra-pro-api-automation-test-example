// Package postgres stores posts and likes in PostgreSQL.
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"emra_pro/services/post-service/internal/posts"
)

const selectPost = `
	SELECT p.seq, p.id::text, p.author_id, p.text, p.created_at,
	       (SELECT count(*) FROM likes l WHERE l.post_id = p.id)
	FROM posts p `

type Store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func (s *Store) Create(ctx context.Context, authorID, text string) (posts.Post, error) {
	p := posts.Post{AuthorID: authorID, Text: text}
	err := s.pool.QueryRow(ctx,
		`INSERT INTO posts (author_id, text) VALUES ($1, $2) RETURNING seq, id::text, created_at`,
		authorID, text).Scan(&p.Seq, &p.ID, &p.CreatedAt)
	return p, err
}

func (s *Store) Get(ctx context.Context, id string) (posts.Post, error) {
	rows, err := s.pool.Query(ctx, selectPost+`WHERE p.id = $1::text::uuid AND NOT p.hidden`, id)
	if err != nil {
		return posts.Post{}, notFound(err)
	}
	p, err := pgx.CollectExactlyOneRow(rows, scanPost)
	return p, notFound(err)
}

func (s *Store) Delete(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM posts WHERE id = $1::text::uuid`, id)
	if err == nil && tag.RowsAffected() == 0 {
		return posts.ErrNotFound
	}
	return notFound(err)
}

func (s *Store) Like(ctx context.Context, postID, userID string) error {
	if _, err := s.Get(ctx, postID); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx,
		`INSERT INTO likes (post_id, user_id) VALUES ($1::text::uuid, $2) ON CONFLICT DO NOTHING`,
		postID, userID)
	return notFound(err)
}

func (s *Store) Unlike(ctx context.Context, postID, userID string) error {
	if _, err := s.Get(ctx, postID); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx,
		`DELETE FROM likes WHERE post_id = $1::text::uuid AND user_id = $2`, postID, userID)
	return err
}

func (s *Store) CreateReport(ctx context.Context, postID string) (string, error) {
	var id string
	err := s.pool.QueryRow(ctx,
		`INSERT INTO reports (post_id) VALUES ($1::text::uuid) RETURNING id::text`, postID).Scan(&id)
	return id, notFound(err)
}

func (s *Store) DeleteReport(ctx context.Context, reportID string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM reports WHERE id = $1::text::uuid`, reportID)
	return err
}

func (s *Store) SetResult(ctx context.Context, reportID string, result posts.Result) (posts.Result, error) {
	var saved posts.Result
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// The update locks the row, so of two callbacks at once only one is first.
		var postID string
		err := tx.QueryRow(ctx,
			`UPDATE reports SET result = COALESCE(result, $2) WHERE id = $1::text::uuid
			 RETURNING result, post_id::text`, reportID, string(result)).Scan(&saved, &postID)
		if err != nil {
			return err
		}
		if saved == posts.Rejected {
			_, err = tx.Exec(ctx, `UPDATE posts SET hidden = true WHERE id = $1::text::uuid`, postID)
		}
		return err
	})
	if errors.Is(notFound(err), posts.ErrNotFound) {
		return "", posts.ErrReportNotFound
	}
	return saved, err
}

func (s *Store) Timeline(ctx context.Context, authorIDs []string, before int64, limit int) ([]posts.Post, error) {
	rows, err := s.pool.Query(ctx,
		selectPost+`WHERE p.author_id = ANY($1) AND p.seq < $2 AND NOT p.hidden ORDER BY p.seq DESC LIMIT $3`,
		authorIDs, before, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanPost)
}

func scanPost(row pgx.CollectableRow) (posts.Post, error) {
	var p posts.Post
	err := row.Scan(&p.Seq, &p.ID, &p.AuthorID, &p.Text, &p.CreatedAt, &p.LikeCount)
	return p, err
}

// notFound maps "no such row", "not a UUID" and "post does not exist" to ErrNotFound.
func notFound(err error) error {
	var pgErr *pgconn.PgError
	if errors.Is(err, pgx.ErrNoRows) {
		return posts.ErrNotFound
	}
	if errors.As(err, &pgErr) && (pgErr.Code == "22P02" || pgErr.Code == "23503") {
		return posts.ErrNotFound
	}
	return err
}
