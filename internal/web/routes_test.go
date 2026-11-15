package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"c4015/internal/domain/users"
)

func TestRegistrationIntegration(t *testing.T) {
	app := newTestApplication(t)
	guest := newBrowser(app.handler)
	response := guest.request("POST", "/register", url.Values{"email": {studentEmail}, "password": {testPassword}})
	if response.Header().Get("Location") != "/form-error" || app.count(t, "users") != 0 {
		t.Fatal("missing CSRF accepted")
	}
	guest.submit(t, "/register", "/register", url.Values{"email": {"bad"}, "password": {"short"}}, "/register")
	assertText(t, guest, "/register", "Enter a valid email address.")
	guest.submit(t, "/register", "/register", url.Values{"username": {""}, "email": {studentEmail}, "password": {testPassword}}, "/register")
	assertText(t, guest, "/register", "Enter a username.")
	guest.submit(t, "/register", "/register", url.Values{"username": {"Remember me"}, "email": {"bad"}, "password": {testPassword}}, "/register")
	preserved := guest.request("GET", "/register", nil).Body.String()
	if !strings.Contains(preserved, `value="Remember me"`) || strings.Contains(preserved, testPassword) {
		t.Fatal("non-secret fields were not preserved safely")
	}
	owner := newBrowser(app.handler)
	owner.submit(t, "/register", "/register", url.Values{"username": {" Student "}, "email": {" STUDENT@example.com "}, "password": {testPassword}}, "/posts")
	user, err := users.NewRepository(app.db).ByEmail(app.ctx, studentEmail)
	if err != nil || user.Username != "Student" {
		t.Fatal("registration did not save account", user, err)
	}
	if app.count(t, "jobs") != 0 || app.count(t, "email_verifications") != 0 {
		t.Fatal("registration queued verification before the exercise is implemented")
	}
	if response := owner.request("GET", "/login", nil); response.Header().Get("Location") != "/posts" {
		t.Fatal("authenticated user reached guest page")
	}
	guest.submit(t, "/register", "/register", url.Values{"username": {"Student"}, "email": {studentEmail}, "password": {testPassword}}, "/register")
	assertText(t, guest, "/register", "That email is already registered.")
	if app.count(t, "users") != 1 || app.count(t, "jobs") != 0 {
		t.Fatal("duplicate registration changed data")
	}
}

func TestLoginAndLogoutIntegration(t *testing.T) {
	app := newTestApplication(t)
	app.account(t, "Student")
	guest := newBrowser(app.handler)
	if response := guest.request("GET", "/account", nil); response.Header().Get("Location") != "/login" {
		t.Fatal("guest accessed account")
	}
	login(t, guest, "wrong-password", "/login")
	assertText(t, guest, "/login", "Invalid email or password.")
	login(t, guest, testPassword, "/posts")
	assertText(t, guest, "/account", "Student")
	guest.submit(t, "/account", "/logout", url.Values{}, "/posts")
	if response := guest.request("GET", "/account", nil); response.Header().Get("Location") != "/login" {
		t.Fatal("logout did not invalidate session")
	}
}

func TestPasswordChangeIntegration(t *testing.T) {
	app := newTestApplication(t)
	owner := app.account(t, "Student")
	otherSession := newBrowser(app.handler)
	login(t, otherSession, testPassword, "/posts")
	nextPassword := "updated-password-456"
	owner.submit(t, "/account", "/account/password", url.Values{"current_password": {"wrong"}, "password": {nextPassword}}, "/account")
	assertText(t, owner, "/account", "Your current password is incorrect.")
	owner.submit(t, "/account", "/account/password", url.Values{"current_password": {testPassword}, "password": {nextPassword}}, "/account")
	assertText(t, owner, "/account", "Your password has been updated.")
	if response := otherSession.request("GET", "/account", nil); response.Code != http.StatusOK {
		t.Fatal("another session was unexpectedly invalidated")
	}
	guest := newBrowser(app.handler)
	login(t, guest, testPassword, "/login")
	login(t, guest, nextPassword, "/posts")
}

func TestStaticAndErrorPagesIntegration(t *testing.T) {
	app := newTestApplication(t)
	guest := newBrowser(app.handler)
	for _, path := range []string{"/favicon.ico", "/static/favicon.ico"} {
		response := guest.request("GET", path, nil)
		if response.Code != 200 || !strings.Contains(response.Header().Get("Cache-Control"), "immutable") {
			t.Fatal("static asset unavailable", path)
		}
	}
	assertText(t, guest, "/form-error", "Unable to submit form")
	assertText(t, guest, "/error", "Internal Server Error")
}

func TestCustomErrorPagesIntegration(t *testing.T) {
	app := newTestApplication(t)
	guest := newBrowser(app.handler)
	for _, path := range []string{"/missing-page", "/static/missing.css", "/posts/invalid"} {
		response := guest.request("GET", path, nil)
		if response.Code != http.StatusNotFound || !strings.Contains(response.Body.String(), "Page Not Found") || !strings.Contains(response.Body.String(), path) {
			t.Fatalf("custom 404 missing for %s: %d %s", path, response.Code, response.Body.String())
		}
		if response.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("error page was cached")
		}
	}
	guest.submitError(t, "/register", "/missing-page", url.Values{}, http.StatusNotFound)
	// A real repository failure should show its cause and original URL in debug mode.
	app.db.Close()
	response := guest.request("GET", "/posts/00000000-0000-0000-0000-000000000000", nil)
	body := response.Body.String()
	if response.Code != http.StatusInternalServerError || !strings.Contains(body, "Internal Server Error") || !strings.Contains(body, "find post:") {
		t.Fatalf("custom development 500 missing: %d %s", response.Code, body)
	}
}
