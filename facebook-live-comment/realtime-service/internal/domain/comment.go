package domain

import (
	"context"
	"time"
)

type Comment struct {
	ID        int64     `json:"id"`
	VideoID   string    `json:"videoId"`
	AuthorID  string    `json:"authorId"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}

// Subscriber manages this instance's subscriptions to per-video comment channels.
type Subscriber interface {
	Subscribe(ctx context.Context, videoID string) error
	Unsubscribe(ctx context.Context, videoID string) error
}

// CommentHistory loads comments a viewer missed while disconnected.
type CommentHistory interface {
	ListAfter(ctx context.Context, videoID string, afterID int64) ([]Comment, error)
}
