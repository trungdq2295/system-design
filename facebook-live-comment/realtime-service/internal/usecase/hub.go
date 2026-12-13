package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/trungdq2295/realtime-service/internal/domain"
)

const viewerBuffer = 64

type Viewer struct {
	VideoID  string
	Comments <-chan domain.Comment
	send     chan domain.Comment
}

// Hub holds the videoId -> viewers map of this instance and subscribes to a video's channel
// only while at least one viewer of that video is connected here.
type Hub struct {
	sub     domain.Subscriber
	history domain.CommentHistory
	log     *slog.Logger

	mu      sync.Mutex
	viewers map[string]map[*Viewer]struct{}
}

func NewHub(sub domain.Subscriber, history domain.CommentHistory, log *slog.Logger) *Hub {
	return &Hub{sub: sub, history: history, log: log, viewers: make(map[string]map[*Viewer]struct{})}
}

// Join registers a viewer and returns the comments after lastEventID that it missed.
// The viewer is registered before history is loaded, so a comment can arrive both ways;
// callers drop duplicates by ID.
func (h *Hub) Join(ctx context.Context, videoID string, lastEventID int64) (*Viewer, []domain.Comment, error) {
	send := make(chan domain.Comment, viewerBuffer)
	v := &Viewer{VideoID: videoID, Comments: send, send: send}

	h.mu.Lock()
	set, ok := h.viewers[videoID]
	if !ok {
		if err := h.sub.Subscribe(ctx, videoID); err != nil {
			h.mu.Unlock()
			return nil, nil, fmt.Errorf("subscribe %s: %w", videoID, err)
		}
		set = make(map[*Viewer]struct{})
		h.viewers[videoID] = set
		h.log.Info("subscribed", "videoId", videoID)
	}
	set[v] = struct{}{}
	h.mu.Unlock()

	if lastEventID <= 0 {
		return v, nil, nil
	}
	missed, err := h.history.ListAfter(ctx, videoID, lastEventID)
	if err != nil {
		h.Leave(v)
		return nil, nil, fmt.Errorf("load missed comments: %w", err)
	}
	return v, missed, nil
}

func (h *Hub) Leave(v *Viewer) {
	h.mu.Lock()
	defer h.mu.Unlock()

	set, ok := h.viewers[v.VideoID]
	if !ok {
		return
	}
	delete(set, v)
	if len(set) > 0 {
		return
	}
	delete(h.viewers, v.VideoID)
	if err := h.sub.Unsubscribe(context.Background(), v.VideoID); err != nil {
		h.log.Warn("unsubscribe failed", "videoId", v.VideoID, "err", err)
		return
	}
	h.log.Info("unsubscribed", "videoId", v.VideoID)
}

// Broadcast fans a comment out to every local viewer of its video. A viewer whose buffer
// is full misses the comment instead of slowing everyone else down.
func (h *Hub) Broadcast(c domain.Comment) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for v := range h.viewers[c.VideoID] {
		select {
		case v.send <- c:
		default:
			h.log.Warn("viewer too slow, dropped comment", "videoId", c.VideoID, "commentId", c.ID)
		}
	}
}
