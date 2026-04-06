// cache.go implements redis package logic for {{SERVICE}} (internal/adapters/outbound/redis/cache.go).
package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	domainErrors "{{MODULE}}/internal/domain/errors"
	// TODO: Import your cache port interface
	// cachePort "{{MODULE}}/internal/ports/outbound/cache"
	"gitlab.com/btaskee/go-services-model-v2/globalLib/redisCache"
	"go.uber.org/zap"
)

// RedisCacheAdapter implements the cache port using the btaskee shared Redis library.
type RedisCacheAdapter struct {
	client *redisCache.RedisCache
	prefix string
	logger *zap.Logger
}

// NewRedisCacheAdapter creates a new Redis cache adapter with a key prefix for namespace isolation.
// TODO: Update the return type to match your cache port interface.
func NewRedisCacheAdapter(client *redisCache.RedisCache, prefix string, logger *zap.Logger) *RedisCacheAdapter {
	return &RedisCacheAdapter{client: client, prefix: prefix, logger: logger}
}

func (r *RedisCacheAdapter) buildKey(key string) string {
	return fmt.Sprintf("%s:%s", r.prefix, key)
}

func (r *RedisCacheAdapter) Get(ctx context.Context, key string) (string, error) {
	if r.client == nil {
		return "", domainErrors.ErrInternalServer.WithError(fmt.Errorf("redis not connected"))
	}
	result := r.client.GetValueByKey(ctx, r.buildKey(key))
	if result == nil {
		return "", domainErrors.ErrInternalServer.WithError(fmt.Errorf("redis not connected"))
	}
	return result.Result()
}

func (r *RedisCacheAdapter) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if r.client == nil {
		return nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		return domainErrors.ErrInternalServer.WithError(err)
	}
	return r.client.SetValueByKey(ctx, r.buildKey(key), string(data), ttl)
}

func (r *RedisCacheAdapter) Delete(ctx context.Context, key string) error {
	if r.client == nil {
		return nil
	}
	result := r.client.DelValueByKey(ctx, r.buildKey(key))
	if result == nil {
		return nil
	}
	return result.Err()
}

func (r *RedisCacheAdapter) Exists(ctx context.Context, key string) (bool, error) {
	if r.client == nil {
		return false, nil
	}
	result := r.client.GetValueByKey(ctx, r.buildKey(key))
	if result == nil {
		return false, nil
	}
	val, err := result.Result()
	if err != nil {
		return false, nil // Key doesn't exist
	}
	return val != "", nil
}
