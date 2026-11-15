package session

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/redis/go-redis/v9"
)

func TestSessionCookieConfiguration(t *testing.T) {
	for _, secure := range []bool{true, false} {
		client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
		manager := NewManager(client, secure)
		if manager.Cookie.Secure != secure || !manager.Cookie.HttpOnly || manager.Cookie.SameSite != http.SameSiteLaxMode || !manager.HashTokenInStore {
			t.Fatal("unsafe session defaults")
		}
		client.Close()
	}
}

func TestFlashLifetime(t *testing.T) {
	manager := scs.New()
	handler := manager.LoadAndSave(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		AddFlash(ctx, manager, Flash{Message: "saved", Values: map[string]string{"name": "Student"}})
		flash := PopFlash(ctx, manager)
		if flash.Message != "saved" || flash.Values["name"] != "Student" {
			t.Fatal(flash)
		}
		if PopFlash(ctx, manager).Message != "" {
			t.Fatal("flash reused")
		}
		AddFlash(ctx, manager, Flash{Message: "cleared"})
		ClearFlash(ctx, manager)
		if PopFlash(ctx, manager).Message != "" {
			t.Fatal("clear failed")
		}
		manager.Put(ctx, flashSessionKey, storedFlash{Flash: Flash{Message: "expired"}, ExpiresAt: time.Now().Add(-time.Second)})
		if PopFlash(ctx, manager).Message != "" {
			t.Fatal("expired flash shown")
		}
	}))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil).WithContext(context.Background()))
}

func TestValkeySessionIntegration(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("requires Valkey")
	}
	client := redis.NewClient(&redis.Options{Addr: os.Getenv("VALKEY_ADDR")})
	defer client.Close()
	manager := NewManager(client, false)
	// A first request writes the session; another loads it from Valkey.
	first := manager.LoadAndSave(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		manager.Put(r.Context(), "userID", "test-user")
	}))
	response := httptest.NewRecorder()
	first.ServeHTTP(response, httptest.NewRequest("GET", "/", nil))
	cookies := response.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("session cookie missing")
	}
	second := manager.LoadAndSave(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if manager.GetString(r.Context(), "userID") != "test-user" {
			t.Fatal("Valkey session did not persist")
		}
		if err := manager.RenewToken(r.Context()); err != nil {
			t.Fatal(err)
		}
	}))
	request := httptest.NewRequest("GET", "/", nil)
	request.AddCookie(cookies[0])
	rotated := httptest.NewRecorder()
	second.ServeHTTP(rotated, request)
	rotatedCookies := rotated.Result().Cookies()
	if len(rotatedCookies) == 0 || rotatedCookies[0].Value == cookies[0].Value {
		t.Fatal("session ID not rotated")
	}
	cleanup := manager.LoadAndSave(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := manager.Destroy(r.Context()); err != nil {
			t.Fatal(err)
		}
	}))
	request = httptest.NewRequest("GET", "/", nil)
	request.AddCookie(rotatedCookies[0])
	cleanup.ServeHTTP(httptest.NewRecorder(), request)
}
