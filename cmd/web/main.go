package main

import (
	"c4015/internal/cache"
	"c4015/internal/database"
	"c4015/internal/domain/posts"
	"c4015/internal/domain/users"
	"c4015/internal/session"
	"c4015/internal/web"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const port = 9000

func main() {
	ctx := context.Background()

	logger, closeLog, err := newLogger("logs/server.log")
	if err != nil {
		fmt.Println("Failed to open log file:", err)
		os.Exit(1)
	}
	defer closeLog()

	slog.SetDefault(logger)
	slog.Info("Server starting")

	dbConfig, err := database.Config()
	if err != nil {
		slog.Error("Configure database", "error", err)
		os.Exit(1)
	}

	dbpool, err := pgxpool.NewWithConfig(ctx, dbConfig)
	if err != nil {
		slog.Error("Create database pool", "error", err)
		os.Exit(1)
	}
	defer dbpool.Close()

	if err := dbpool.Ping(ctx); err != nil {
		slog.Error("Connect to database", "error", err)
		os.Exit(1)
	}

	addr := strings.TrimSpace(os.Getenv("VALKEY_ADDR"))
	if addr == "" {
		slog.Error("VALKEY_ADDR environment variable is required")
		os.Exit(1)
	}
	secure := true
	if value := os.Getenv("SESSION_COOKIE_SECURE"); value != "" {
		secure, err = strconv.ParseBool(value)
		if err != nil {
			slog.Error("Invalid SESSION_COOKIE_SECURE", "error", err)
			os.Exit(1)
		}
	}
	valkey := redis.NewClient(&redis.Options{Addr: addr, Password: os.Getenv("VALKEY_PASSWORD")})
	defer valkey.Close()
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	err = valkey.Ping(pingCtx).Err()
	cancel()
	if err != nil {
		slog.Error("Connect to Valkey", "error", err)
		os.Exit(1)
	}
	baseURL := strings.TrimRight(os.Getenv("APP_URL"), "/")
	if baseURL == "" {
		baseURL = "http://localhost:9000"
	}
	parsedURL, err := url.Parse(baseURL)
	if err != nil || parsedURL.Host == "" || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		slog.Error("APP_URL must be an absolute HTTP or HTTPS URL")
		os.Exit(1)
	}
	sessions := session.NewManager(valkey, secure)
	userRepository := users.NewRepository(dbpool)
	postRepository := posts.NewPostRepository(dbpool)
	listingStore := cache.NewValkeyStore(valkey)
	listing := posts.NewListingCache(postRepository, listingStore, time.Minute)

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", port),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
		Handler:           web.Routes(postRepository, userRepository, sessions, baseURL, listing),
	}

	fmt.Printf("Listening for connections at http://localhost:%d\n", port)
	slog.Info("Listening for connections", "port", port)

	if err := srv.ListenAndServe(); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			slog.Info("Server closed")
			return
		}

		slog.Error("Server error", "error", err)
		os.Exit(1)
	}
}

func newLogger(path string) (*slog.Logger, func(), error) {
	logFile, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return nil, nil, err
	}

	logger := slog.New(slog.NewJSONHandler(logFile, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	return logger, func() {
		if err := logFile.Close(); err != nil {
			slog.Error("Failed to close log file", "error", err)
		}
	}, nil
}
