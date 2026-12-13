package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/trungdq2295/comment-service/internal/domain"
)

const maxListLimit = 100

type CommentService struct {
	repo domain.CommentRepository
	pub  domain.CommentPublisher
	log  *slog.Logger
}

func NewCommentService(repo domain.CommentRepository, pub domain.CommentPublisher, log *slog.Logger) *CommentService {
	return &CommentService{repo: repo, pub: pub, log: log}
}

func (s *CommentService) Post(ctx context.Context, videoID, authorID, content string) (domain.Comment, error) {
	content = strings.TrimSpace(content)
	if videoID == "" || authorID == "" || content == "" {
		return domain.Comment{}, fmt.Errorf("%w: videoId, authorId and content are required", domain.ErrInvalidComment)
	}

	c := domain.Comment{VideoID: videoID, AuthorID: authorID, Content: content}
	if err := s.repo.Create(ctx, &c); err != nil {
		return domain.Comment{}, fmt.Errorf("save comment: %w", err)
	}

	// Live delivery is best effort: the comment is already saved, and viewers that miss it
	// recover it through Last-Event-ID on reconnect.
	if err := s.pub.Publish(ctx, c); err != nil {
		s.log.Warn("publish comment failed", "commentId", c.ID, "videoId", c.VideoID, "err", err)
	}
	return c, nil
}

func (s *CommentService) ListAfter(ctx context.Context, videoID string, afterID int64, limit int) ([]domain.Comment, error) {
	if limit <= 0 || limit > maxListLimit {
		limit = maxListLimit
	}
	return s.repo.ListAfter(ctx, videoID, afterID, limit)
}
