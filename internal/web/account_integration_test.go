package web

import (
	"net/http"
	"net/url"
	"testing"
)

func requestReset(t *testing.T, app *testApplication, guest *browser) string {
	t.Helper()
	guest.submit(t, "/forgot-password", "/forgot-password", url.Values{"email": {studentEmail}}, "/forgot-password")
	return app.latestLink(t, "/reset-password")
}

func TestPasswordResetIntegration(t *testing.T) {
	app := newTestApplication(t)
	owner := app.account(t, "Student")
	guest := newBrowser(app.handler)
	before := app.count(t, "jobs")
	guest.submit(t, "/forgot-password", "/forgot-password", url.Values{"email": {"unknown@example.com"}}, "/forgot-password")
	assertText(t, guest, "/forgot-password", "If that email is registered")
	if app.count(t, "jobs") != before {
		t.Fatal("unknown account queued reset")
	}
	expired := requestReset(t, app, guest)
	app.exec(t, `UPDATE password_resets SET expires_at=now()-interval '1 second'`)
	nextPassword := "reset-password-789"
	guest.submit(t, expired, expired, url.Values{"password": {nextPassword}}, "/forgot-password")
	previous := requestReset(t, app, guest)
	link := requestReset(t, app, guest)
	guest.submit(t, previous, previous, url.Values{"password": {nextPassword}}, "/forgot-password")
	guest.submit(t, link, link, url.Values{"password": {"short"}}, link)
	assertText(t, guest, link, "Use a password of 12-128 characters.")
	guest.submit(t, link, link, url.Values{"password": {nextPassword}}, "/login")
	guest.submit(t, link, link, url.Values{"password": {nextPassword}}, "/forgot-password")
	if response := owner.request("GET", "/account", nil); response.Code != http.StatusOK {
		t.Fatal("reset unexpectedly invalidated another session")
	}
	login(t, guest, testPassword, "/login")
	login(t, guest, nextPassword, "/posts")
}
