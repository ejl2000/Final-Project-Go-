package cache

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

type ValkeyStore struct {
	client *redis.Client
}

func NewValkeyStore(client *redis.Client) *ValkeyStore {
	return &ValkeyStore{client: client}
}

// Get distinguishes a missing key from a Valkey connection or command error.
func (store *ValkeyStore) Get(ctx context.Context, key string) ([]byte, bool, error) {
	value, err := store.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return value, true, nil
}

// Set stores a value and its TTL together so Valkey manages expiration.
func (store *ValkeyStore) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return store.client.Set(ctx, key, value, ttl).Err()
}

func (store *ValkeyStore) Delete(ctx context.Context, key string) error {
	return store.client.Del(ctx, key).Err()
}
