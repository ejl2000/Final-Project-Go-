package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"c4015/internal/database"
	"c4015/internal/domain/posts"
	"c4015/internal/domain/users"
	"c4015/internal/jobs"
	"github.com/alexedwards/scs/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type browser struct {
	handler http.Handler
	jar     http.CookieJar
}

func newBrowser(handler http.Handler) *browser {
	jar, _ := cookiejar.New(nil)
	return &browser{handler: handler, jar: jar}
}

func (b *browser) request(method, path string, form url.Values) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "http://example.com"+path, strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Origin", "http://example.com")
	for _, cookie := range b.jar.Cookies(request.URL) {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	b.handler.ServeHTTP(response, request)
	b.jar.SetCookies(request.URL, response.Result().Cookies())
	return response
}

func (b *browser) submitForm(t *testing.T, page, action string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	response := b.request(http.MethodGet, page, nil)
	token := regexp.MustCompile(`name="csrf_token" value="([^"]+)"`).FindStringSubmatch(response.Body.String())
	if len(token) != 2 {
		t.Fatalf("no CSRF token on %s: %s", page, response.Body.String())
	}
	form.Set("csrf_token", token[1])
	return b.request(http.MethodPost, action, form)
}

func (b *browser) submit(t *testing.T, page, action string, form url.Values, destination string) {
	t.Helper()
	response := b.submitForm(t, page, action, form)
	if response.Code != http.StatusSeeOther || response.Header().Get("Location") != destination {
		t.Fatalf("POST %s: status=%d location=%s, want 303 %s: %s", action, response.Code, response.Header().Get("Location"), destination, response.Body.String())
	}
}

func (b *browser) submitError(t *testing.T, page, action string, form url.Values, status int) {
	t.Helper()
	response := b.submitForm(t, page, action, form)
	if response.Code != status {
		t.Fatalf("POST %s: status=%d want %d: %s", action, response.Code, status, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), action) {
		t.Fatal("error page lost the original request path")
	}
}

const testPassword = "original-password-123"
const studentEmail = "student@example.com"

type testApplication struct {
	ctx        context.Context
	db         *pgxpool.Pool
	handler    http.Handler
	schemaName string
}

// uncachedListing keeps HTTP tests independent of Valkey while caching is unfinished.
type uncachedListing struct {
	repository *posts.PostRepository
}

func (listing uncachedListing) All(ctx context.Context) ([]posts.Post, error) {
	return listing.repository.All(ctx)
}

func (listing uncachedListing) Invalidate(context.Context) error {
	return nil
}

func newTestApplication(t *testing.T) *testApplication {
	t.Helper()
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("use make test")
	}
	ctx := context.Background()
	admin, err := jobs.OpenDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	schemaName := fmt.Sprintf("news_test_%d", time.Now().UnixNano())
	schema := pgx.Identifier{schemaName}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
		admin.Close()
	})
	config, err := database.Config()
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schemaName + ",public"
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	app := &testApplication{ctx: ctx, db: db, schemaName: schemaName}
	app.migrate(t, "up")
	sessions := scs.New()
	sessions.Cookie.Secure = false
	postRepository := posts.NewPostRepository(db)
	app.handler = Routes(postRepository, users.NewRepository(db), sessions, "http://example.com", uncachedListing{repository: postRepository})
	return app
}

func (app *testApplication) migrate(t *testing.T, direction string) {
	t.Helper()
	sql, err := os.ReadFile("../../migrations/000001_create_schema." + direction + ".sql")
	if err != nil {
		t.Fatal(err)
	}
	app.exec(t, string(sql))
}

func (app *testApplication) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := app.db.Exec(app.ctx, query, args...); err != nil {
		t.Fatal(err)
	}
}

func (app *testApplication) count(t *testing.T, table string) int {
	t.Helper()
	var count int
	if err := app.db.QueryRow(app.ctx, "SELECT count(*) FROM "+pgx.Identifier{table}.Sanitize()).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func (app *testApplication) account(t *testing.T, username string) *browser {
	t.Helper()
	b := newBrowser(app.handler)
	b.submit(t, "/register", "/register", url.Values{"username": {username}, "email": {strings.ToLower(username) + "@example.com"}, "password": {testPassword}}, "/posts")
	return b
}

func (app *testApplication) post(t *testing.T, owner *browser) string {
	t.Helper()
	owner.submit(t, "/posts/new", "/posts", url.Values{"title": {"News"}, "body": {"A news story"}, "user_id": {"00000000-0000-0000-0000-000000000000"}}, "/posts")
	var id string
	if err := app.db.QueryRow(app.ctx, `SELECT id::text FROM posts WHERE title='News'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func (app *testApplication) latestLink(t *testing.T, prefix string) string {
	t.Helper()
	var payload []byte
	if err := app.db.QueryRow(app.ctx, `SELECT payload FROM jobs ORDER BY id DESC LIMIT 1`).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	var email jobs.EmailPayload
	if err := json.Unmarshal(payload, &email); err != nil {
		t.Fatal(err)
	}
	link := regexp.MustCompile(prefix + `/[a-f0-9]{64}`).FindString(email.Body)
	if link == "" {
		t.Fatalf("missing %s email link", prefix)
	}
	return link
}

func assertText(t *testing.T, b *browser, path, text string) {
	t.Helper()
	response := b.request("GET", path, nil)
	if !strings.Contains(response.Body.String(), text) {
		t.Fatalf("%s missing %q: %s", path, text, response.Body.String())
	}
}

func login(t *testing.T, b *browser, password, destination string) {
	t.Helper()
	b.submit(t, "/login", "/login", url.Values{"email": {studentEmail}, "password": {password}}, destination)
}
