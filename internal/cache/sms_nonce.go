package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

const smsNonceKeyPrefix = "sms:auth:nonce:"

type SmsNonceStore struct {
	client *redis.Client
}

func NewSmsNonceStore(client *redis.Client) *SmsNonceStore {
	return &SmsNonceStore{client: client}
}

func (s *SmsNonceStore) Use(
	ctx context.Context,
	apiKey string,
	nonce string,
	expiration time.Duration,
) (bool, error) {
	if s == nil || s.client == nil {
		return false, ErrRedisUnavailable
	}
	return s.client.SetNX(ctx, smsNonceKeyPrefix+apiKey+":"+nonce, "1", expiration).Result()
}
