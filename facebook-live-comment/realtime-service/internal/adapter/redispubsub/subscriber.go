package redispubsub

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"

	"github.com/redis/go-redis/v9"

	"github.com/trungdq2295/realtime-service/internal/domain"
)

const channelPrefix = "comments:"

// Subscriber uses one Redis connection per instance and changes its channel set as videos
// gain their first viewer or lose their last one.
type Subscriber struct {
	ps  *redis.PubSub
	log *slog.Logger
}

func NewSubscriber(ctx context.Context, rdb *redis.Client, log *slog.Logger) *Subscriber {
	return &Subscriber{ps: rdb.Subscribe(ctx), log: log}
}

func (s *Subscriber) Subscribe(ctx context.Context, videoID string) error {
	return s.ps.Subscribe(ctx, channelPrefix+videoID)
}

func (s *Subscriber) Unsubscribe(ctx context.Context, videoID string) error {
	return s.ps.Unsubscribe(ctx, channelPrefix+videoID)
}

// Run delivers every received comment to handle until ctx is cancelled.
func (s *Subscriber) Run(ctx context.Context, handle func(domain.Comment)) {
	msgs := s.ps.Channel()
	for {
		select {
		case <-ctx.Done():
			_ = s.ps.Close()
			return
		case msg, ok := <-msgs:
			if !ok {
				return
			}
			var c domain.Comment
			if err := json.Unmarshal([]byte(msg.Payload), &c); err != nil {
				s.log.Warn("bad comment message", "channel", msg.Channel, "err", err)
				continue
			}
			if c.VideoID == "" {
				c.VideoID = strings.TrimPrefix(msg.Channel, channelPrefix)
			}
			handle(c)
		}
	}
}
