package domain

import (
	"context"
	"errors"
	"time"
)

var ErrInvalidComment = errors.New("invalid comment")

type Comment struct {
	ID        int64     `json:"id"`
	VideoID   string    `json:"videoId"`
	AuthorID  string    `json:"authorId"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}

type CommentRepository interface {
	Create(ctx context.Context, c *Comment) error
	ListAfter(ctx context.Context, videoID string, afterID int64, limit int) ([]Comment, error)
}

type CommentPublisher interface {
	Publish(ctx context.Context, c Comment) error
}
