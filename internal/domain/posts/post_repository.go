package posts

import (
	"c4015/internal/exercises"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("post not found")

type PostRepository struct {
	db *pgxpool.Pool
}

func NewPostRepository(db *pgxpool.Pool) *PostRepository {
	return &PostRepository{
		db: db,
	}
}

// Update changes an owner's post in posts while preventing edits to another user's post.
func (repository *PostRepository) Update(ctx context.Context, post Post) error {
	// TODO: Update title, body, and updated_at in posts for a post owned by post.UserID
	// using parameterized prepared statements; report a missing post.
	return exercises.ErrNotImplemented
}

// Delete removes an owner's post from posts and reports whether it existed and belonged to them.
func (repository *PostRepository) Delete(ctx context.Context, id, userID string) (bool, error) {
	// TODO: Delete from posts only when userID owns the post using parameterized prepared statements;
	// return whether a row was deleted.
	return false, exercises.ErrNotImplemented
}

func (repository *PostRepository) All(ctx context.Context) ([]Post, error) {
	const query = `
		SELECT p.id::text, p.title, p.body, p.user_id::text, u.username AS author, p.created_at, p.updated_at
		FROM posts p JOIN users u ON u.id=p.user_id
		ORDER BY p.created_at DESC
	`

	rows, err := repository.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list posts: %w", err)
	}
	defer rows.Close()

	posts, err := pgx.CollectRows(rows, pgx.RowToStructByName[Post])
	if err != nil {
		return nil, fmt.Errorf("scan posts: %w", err)
	}
	return posts, nil
}

// Search matches case-insensitive partial text in either title or body.
func (repository *PostRepository) Search(ctx context.Context, search string) ([]Post, error) {
	const query = `
		SELECT p.id::text, p.title, p.body, p.user_id::text, u.username AS author, p.created_at, p.updated_at
		FROM posts p JOIN users u ON u.id=p.user_id
		WHERE title ILIKE $1 OR body ILIKE $1
		ORDER BY p.created_at DESC
	`

	rows, err := repository.db.Query(ctx, query, "%"+search+"%")
	if err != nil {
		return nil, fmt.Errorf("search posts: %w", err)
	}
	defer rows.Close()

	posts, err := pgx.CollectRows(rows, pgx.RowToStructByName[Post])
	if err != nil {
		return nil, fmt.Errorf("scan posts: %w", err)
	}

	return posts, nil
}

func (repository *PostRepository) Find(ctx context.Context, id string) (Post, error) {
	const query = `
		SELECT p.id::text, p.title, p.body, p.user_id::text, u.username AS author, p.created_at, p.updated_at
		FROM posts p JOIN users u ON u.id=p.user_id
		WHERE p.id = $1
	`

	post, err := repository.queryPost(ctx, query, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Post{}, ErrNotFound
	}
	if err != nil {
		return Post{}, fmt.Errorf("find post: %w", err)
	}

	return post, nil
}

func (repository *PostRepository) Create(ctx context.Context, post Post) error {
	const query = `INSERT INTO posts (title, body, user_id) VALUES ($1, $2, $3)`
	_, err := repository.db.Exec(ctx, query, post.Title, post.Body, post.UserID)
	if err != nil {
		return fmt.Errorf("create post: %w", err)
	}
	return nil
}

func (repository *PostRepository) queryPost(ctx context.Context, query string, args ...any) (Post, error) {
	rows, err := repository.db.Query(ctx, query, args...)
	if err != nil {
		return Post{}, err
	}

	return pgx.CollectOneRow(rows, pgx.RowToStructByName[Post])
}
