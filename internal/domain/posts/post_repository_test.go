package posts

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRepositoryReportsDatabaseFailures(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, "postgres://localhost/test?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	pool.Close()
	repo := NewPostRepository(pool)
	for name, query := range map[string]func() error{
		"search": func() error { _, err := repo.Search(ctx, "news"); return err },
		"find":   func() error { _, err := repo.Find(ctx, "id"); return err },
		"create": func() error {
			err := repo.Create(ctx, Post{Title: "News", Body: "Body", UserID: "author"})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			if query() == nil {
				t.Fatal("database failure hidden")
			}
		})
	}
}
