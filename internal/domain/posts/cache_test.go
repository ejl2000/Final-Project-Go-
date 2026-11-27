package posts

import (
	"context"
	"errors"
	"testing"
	"time"
)

type listingStoreStub struct {
	value       []byte
	getErr      error
	setErr      error
	deleteErr   error
	setCalls    int
	deleteCalls int
	ttl         time.Duration
}

func (store *listingStoreStub) Get(
	_ context.Context,
	_ string,
) ([]byte, bool, error) {
	if store.getErr != nil {
		return nil, false, store.getErr
	}

	return store.value, store.value != nil, nil
}

func (store *listingStoreStub) Set(
	_ context.Context,
	_ string,
	value []byte,
	ttl time.Duration,
) error {
	store.setCalls++
	store.ttl = ttl

	if store.setErr != nil {
		return store.setErr
	}

	store.value = value
	return nil
}

func (store *listingStoreStub) Delete(
	_ context.Context,
	_ string,
) error {
	store.deleteCalls++

	if store.deleteErr != nil {
		return store.deleteErr
	}

	store.value = nil
	return nil
}

type listingRepositoryStub struct {
	posts []Post
	err   error
	calls int
}

func (repo *listingRepositoryStub) All(
	_ context.Context,
) ([]Post, error) {
	repo.calls++

	if repo.err != nil {
		return nil, repo.err
	}

	return repo.posts, nil
}

func TestListingCacheHit(t *testing.T) {
	store := &listingStoreStub{
		value: []byte(`[{"title":"News"}]`),
	}
	repo := &listingRepositoryStub{}

	cache := NewListingCache(repo, store, time.Minute)

	posts, err := cache.All(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if len(posts) != 1 || posts[0].Title != "News" {
		t.Fatalf("unexpected cached posts: %+v", posts)
	}

	if repo.calls != 0 {
		t.Fatalf("expected no repository calls, got %d", repo.calls)
	}

	if store.setCalls != 0 {
		t.Fatalf("expected no cache writes, got %d", store.setCalls)
	}
}

func TestListingCacheMiss(t *testing.T) {
	store := &listingStoreStub{}
	repo := &listingRepositoryStub{
		posts: []Post{{Title: "News"}},
	}

	ttl := 5 * time.Minute
	cache := NewListingCache(repo, store, ttl)

	posts, err := cache.All(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if len(posts) != 1 || posts[0].Title != "News" {
		t.Fatalf("unexpected posts: %+v", posts)
	}

	if repo.calls != 1 {
		t.Fatalf("expected one repository call, got %d", repo.calls)
	}

	if store.setCalls != 1 {
		t.Fatalf("expected one cache write, got %d", store.setCalls)
	}

	if store.ttl != ttl {
		t.Fatalf("expected TTL %v, got %v", ttl, store.ttl)
	}

	if len(store.value) == 0 {
		t.Fatal("expected posts to be stored in cache")
	}
}

func TestListingCacheInvalidJSON(t *testing.T) {
	store := &listingStoreStub{
		value: []byte(`invalid JSON`),
	}
	repo := &listingRepositoryStub{
		posts: []Post{{Title: "Fresh News"}},
	}

	cache := NewListingCache(repo, store, time.Minute)

	posts, err := cache.All(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if len(posts) != 1 || posts[0].Title != "Fresh News" {
		t.Fatalf("unexpected posts: %+v", posts)
	}

	if repo.calls != 1 {
		t.Fatalf("expected repository fallback, got %d calls", repo.calls)
	}

	if store.setCalls != 1 {
		t.Fatalf("expected invalid cache to be replaced, got %d writes", store.setCalls)
	}
}

func TestListingCacheInvalidate(t *testing.T) {
	store := &listingStoreStub{
		value: []byte(`[{"title":"News"}]`),
	}

	cache := NewListingCache(nil, store, time.Minute)

	if err := cache.Invalidate(context.Background()); err != nil {
		t.Fatal(err)
	}

	if store.value != nil {
		t.Fatal("invalidation did not delete cached listing")
	}

	if store.deleteCalls != 1 {
		t.Fatalf("expected one delete call, got %d", store.deleteCalls)
	}
}

func TestListingCacheGetError(t *testing.T) {
	expectedErr := errors.New("cache unavailable")
	store := &listingStoreStub{getErr: expectedErr}
	repo := &listingRepositoryStub{}

	cache := NewListingCache(repo, store, time.Minute)

	_, err := cache.All(context.Background())

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected cache error, got %v", err)
	}

	if repo.calls != 0 {
		t.Fatal("repository should not be called when cache Get returns an error")
	}
}

func TestListingCacheRepositoryError(t *testing.T) {
	expectedErr := errors.New("database unavailable")
	store := &listingStoreStub{}
	repo := &listingRepositoryStub{err: expectedErr}

	cache := NewListingCache(repo, store, time.Minute)

	_, err := cache.All(context.Background())

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected repository error, got %v", err)
	}

	if store.setCalls != 0 {
		t.Fatal("cache should not be populated when repository retrieval fails")
	}
}

func TestListingCacheSetError(t *testing.T) {
	expectedErr := errors.New("cache write failed")
	store := &listingStoreStub{setErr: expectedErr}
	repo := &listingRepositoryStub{
		posts: []Post{{Title: "News"}},
	}

	cache := NewListingCache(repo, store, time.Minute)

	_, err := cache.All(context.Background())

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected cache write error, got %v", err)
	}
}

func TestListingCacheInvalidateError(t *testing.T) {
	expectedErr := errors.New("cache delete failed")
	store := &listingStoreStub{deleteErr: expectedErr}

	cache := NewListingCache(nil, store, time.Minute)

	err := cache.Invalidate(context.Background())

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected invalidation error, got %v", err)
	}
}
