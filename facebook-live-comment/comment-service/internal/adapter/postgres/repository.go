package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/trungdq2295/comment-service/internal/domain"
)

type CommentRepository struct {
	pool *pgxpool.Pool
}

func NewCommentRepository(pool *pgxpool.Pool) *CommentRepository {
	return &CommentRepository{pool: pool}
}

func (r *CommentRepository) Create(ctx context.Context, c *domain.Comment) error {
	return r.pool.QueryRow(ctx,
		`INSERT INTO comments (video_id, author_id, content) VALUES ($1, $2, $3) RETURNING id, created_at`,
		c.VideoID, c.AuthorID, c.Content,
	).Scan(&c.ID, &c.CreatedAt)
}

func (r *CommentRepository) ListAfter(ctx context.Context, videoID string, afterID int64, limit int) ([]domain.Comment, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, video_id, author_id, content, created_at
		   FROM comments
		  WHERE video_id = $1 AND id > $2
		  ORDER BY id
		  LIMIT $3`,
		videoID, afterID, limit,
	)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Comment, error) {
		var c domain.Comment
		err := row.Scan(&c.ID, &c.VideoID, &c.AuthorID, &c.Content, &c.CreatedAt)
		return c, err
	})
}
