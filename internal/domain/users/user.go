package users

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("user not found")
var ErrEmailTaken = errors.New("email already registered")

type User struct {
	ID              string
	Email           string
	Password        string `json:"-"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
	Username        string
	EmailVerifiedAt *time.Time
}

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

type Registration struct {
	Username     string
	Email        string
	PasswordHash string
}

func (repo *Repository) Create(ctx context.Context, registration Registration) (User, error) {
	user, err := scan(repo.db.QueryRow(ctx, `
		INSERT INTO users (username, email, password) VALUES ($1, $2, $3)
		RETURNING id::text, email, password, created_at, updated_at, username, email_verified_at
	`, registration.Username, registration.Email, registration.PasswordHash))
	if err != nil {
		var pgerr *pgconn.PgError
		if errors.As(err, &pgerr) && pgerr.Code == "23505" {
			return User{}, ErrEmailTaken
		}
		return User{}, fmt.Errorf("create user: %w", err)
	}
	return user, nil
}

func (repo *Repository) ByEmail(ctx context.Context, email string) (User, error) {
	return scan(repo.db.QueryRow(ctx, `SELECT id::text, email, password, created_at, updated_at, username, email_verified_at FROM users WHERE email=$1 AND deleted_at IS NULL`, email))
}

func (repo *Repository) ByID(ctx context.Context, id string) (User, error) {
	return scan(repo.db.QueryRow(ctx, `SELECT id::text, email, password, created_at, updated_at, username, email_verified_at FROM users WHERE id=$1 AND deleted_at IS NULL`, id))
}

func scan(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.Password, &u.CreatedAt, &u.UpdatedAt, &u.Username, &u.EmailVerifiedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return u, err
}
