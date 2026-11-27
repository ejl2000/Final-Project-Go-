package posts

import (
	"context"
	"encoding/json"
	"time"
)

type listingRepository interface {
	All(context.Context) ([]Post, error)
}

type listingStore interface {
	Get(context.Context, string) ([]byte, bool, error)
	Set(context.Context, string, []byte, time.Duration) error
	Delete(context.Context, string) error
}

const listingCacheKey = "posts:listing"

// ListingCache stores public post data, never session-specific rendered HTML.
type ListingCache struct {
	repository listingRepository
	store      listingStore
	ttl        time.Duration
}

func NewListingCache(repository listingRepository, store listingStore, ttl time.Duration) *ListingCache {
	return &ListingCache{
		repository: repository,
		store:      store,
		ttl:        ttl,
	}
}

// All retrieves posts from Valkey or loads them from the database on a cache miss.
func (cache *ListingCache) All(ctx context.Context) ([]Post, error) {
	cached, found, err := cache.store.Get(ctx, listingCacheKey)
	if err != nil {
		return nil, err
	}

	if found {
		var postList []Post
		if err := json.Unmarshal(cached, &postList); err == nil {
			return postList, nil
		}
		// Invalid cached JSON is treated as a cache miss.
	}

	postList, err := cache.repository.All(ctx)
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(postList)
	if err != nil {
		return nil, err
	}

	if err := cache.store.Set(ctx, listingCacheKey, data, cache.ttl); err != nil {
		return nil, err
	}

	return postList, nil
}

// Invalidate makes the next listing request reload posts after a mutation.
func (cache *ListingCache) Invalidate(ctx context.Context) error {
	return cache.store.Delete(ctx, listingCacheKey)
}
