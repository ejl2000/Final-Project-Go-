//go:build acceptance

package posts

import (
	"context"
	"testing"
	"time"
)

type listingStoreStub struct {
	value []byte
}

func (store *listingStoreStub) Get(context.Context, string) ([]byte, bool, error) {
	return store.value, store.value != nil, nil
}

func (store *listingStoreStub) Set(_ context.Context, _ string, value []byte, _ time.Duration) error {
	store.value = value
	return nil
}

func (store *listingStoreStub) Delete(context.Context, string) error {
	store.value = nil
	return nil
}

func TestListingCache(t *testing.T) {
	store := &listingStoreStub{value: []byte(`[{"title":"News"}]`)}
	cache := NewListingCache(nil, store, time.Minute)

	posts, err := cache.All(context.Background())
	if err != nil || len(posts) != 1 || posts[0].Title != "News" {
		t.Fatalf("cache hit: posts=%v err=%v", posts, err)
	}

	if err := cache.Invalidate(context.Background()); err != nil {
		t.Fatal(err)
	}
	if store.value != nil {
		t.Fatal("invalidation did not delete the cached listing")
	}
}
