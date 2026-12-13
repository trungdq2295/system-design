package redispubsub

import (
	"context"
	"encoding/json"

	"github.com/redis/go-redis/v9"

	"github.com/trungdq2295/comment-service/internal/domain"
)

const channelPrefix = "comments:"

type Publisher struct {
	rdb *redis.Client
}

func NewPublisher(rdb *redis.Client) *Publisher {
	return &Publisher{rdb: rdb}
}

func (p *Publisher) Publish(ctx context.Context, c domain.Comment) error {
	payload, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return p.rdb.Publish(ctx, channelPrefix+c.VideoID, payload).Err()
}
