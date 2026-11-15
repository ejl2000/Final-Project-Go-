package database

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Config validates and explicitly constructs connection settings for every process.
func Config() (*pgxpool.Config, error) {
	for _, name := range []string{"PGHOST", "PGPORT", "PGDATABASE", "PGUSER", "PGPASSWORD", "PGSSLMODE"} {
		if strings.TrimSpace(os.Getenv(name)) == "" {
			return nil, fmt.Errorf("%s environment variable is required", name)
		}
	}

	// Build the connection string explicitly, escaping credentials and settings.
	connectionURL := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(os.Getenv("PGUSER"), os.Getenv("PGPASSWORD")),
		Host:   net.JoinHostPort(os.Getenv("PGHOST"), os.Getenv("PGPORT")),
		Path:   "/" + os.Getenv("PGDATABASE"),
		RawQuery: url.Values{
			"sslmode": {os.Getenv("PGSSLMODE")},
		}.Encode(),
	}

	return pgxpool.ParseConfig(connectionURL.String())
}
