package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestUpdateUsername(t *testing.T) {
	app := newTestApplication(t)
	owner := app.account(t, "Student")

	// A signed-in user can update their username.
	owner.submit(
		t,
		"/account",
		"/account/username",
		url.Values{"username": {"Updated Student"}},
		"/account",
	)

	var username string
	err := app.db.QueryRow(
		app.ctx,
		`SELECT username FROM users WHERE email = $1`,
		studentEmail,
	).Scan(&username)
	if err != nil {
		t.Fatal(err)
	}

	if username != "Updated Student" {
		t.Fatalf("username = %q, want %q", username, "Updated Student")
	}

	assertText(t, owner, "/account", "Your username has been updated successfully.")

	// A blank username must be rejected.
	owner.submit(
		t,
		"/account",
		"/account/username",
		url.Values{"username": {""}},
		"/account",
	)

	assertText(t, owner, "/account", "Enter a username.")

	err = app.db.QueryRow(
		app.ctx,
		`SELECT username FROM users WHERE email = $1`,
		studentEmail,
	).Scan(&username)
	if err != nil {
		t.Fatal(err)
	}

	if username != "Updated Student" {
		t.Fatalf("blank username changed database value to %q", username)
	}
}

func TestDeactivateAccount(t *testing.T) {
	app := newTestApplication(t)
	owner := app.account(t, "Student")

	// Create a post before deactivating the account.
	postID := app.post(t, owner)

	owner.submit(
		t,
		"/account",
		"/account/deactivate",
		url.Values{},
		"/",
	)

	// The account must be marked as deleted.
	var deleted bool
	err := app.db.QueryRow(
		app.ctx,
		`SELECT deleted_at IS NOT NULL FROM users WHERE email = $1`,
		studentEmail,
	).Scan(&deleted)
	if err != nil {
		t.Fatal(err)
	}

	if !deleted {
		t.Fatal("account was not marked as deleted")
	}

	// Existing posts must remain in the database.
	var postCount int
	err = app.db.QueryRow(
		app.ctx,
		`SELECT count(*) FROM posts WHERE id = $1`,
		postID,
	).Scan(&postCount)
	if err != nil {
		t.Fatal(err)
	}

	if postCount != 1 {
		t.Fatalf("post count = %d, want 1; deactivation should preserve posts", postCount)
	}

	// Deactivation must destroy the signed-in session.
	response := owner.request(http.MethodGet, "/account", nil)
	if response.Code == http.StatusOK {
		t.Fatal("deactivated user still has access to the account page")
	}

	// The deactivated account must not be able to log in again.
	guest := newBrowser(app.handler)
	response = guest.submitForm(
		t,
		"/login",
		"/login",
		url.Values{
			"email":    {studentEmail},
			"password": {testPassword},
		},
	)

	if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/login" {
		t.Fatalf(
			"login for deactivated account: status=%d location=%s, want redirect to /login",
			response.Code,
			response.Header().Get("Location"),
		)
	}
}

func TestRequestVerification(t *testing.T) {
	app := newTestApplication(t)
	owner := app.account(t, "Student")

	beforeJobs := app.count(t, "jobs")
	beforeVerifications := app.count(t, "email_verifications")

	owner.submit(
		t,
		"/account",
		"/account/verification",
		url.Values{},
		"/account",
	)

	assertText(t, owner, "/account", "A verification link has been sent to youremail address.")

	// A verification request must create one token record.
	if got := app.count(t, "email_verifications"); got != beforeVerifications+1 {
		t.Fatalf("email_verifications count = %d, want %d", got, beforeVerifications+1)
	}

	// It must also queue one email job.
	if got := app.count(t, "jobs"); got != beforeJobs+1 {
		t.Fatalf("jobs count = %d, want %d", got, beforeJobs+1)
	}

	link := app.latestLink(t, "/verify-email")

	// Confirm the token is stored as a hash, not as the raw token.
	token := strings.TrimPrefix(link, "http://example.com/verify-email/")
	if token == link {
		t.Fatalf("could not extract verification token from %q", link)
	}

	var storedHash string
	err := app.db.QueryRow(
		app.ctx,
		`SELECT token_hash
		 FROM email_verifications
		 WHERE user_id = (SELECT id FROM users WHERE email = $1)`,
		studentEmail,
	).Scan(&storedHash)
	if err != nil {
		t.Fatal(err)
	}

	if storedHash == token {
		t.Fatal("verification token was stored in plaintext instead of as a hash")
	}

	// Confirm that the queued email contains the verification link.
	var matchingJobs int
	err = app.db.QueryRow(
		app.ctx,
		`SELECT count(*)
		 FROM jobs
		 WHERE type = 'email'
		   AND payload::text LIKE '%' || $1 || '%'`,
		link,
	).Scan(&matchingJobs)
	if err != nil {
		t.Fatal(err)
	}

	if matchingJobs != 1 {
		t.Fatalf("matching email jobs = %d, want 1", matchingJobs)
	}
}

func TestVerifyEmail(t *testing.T) {
	app := newTestApplication(t)
	owner := app.account(t, "Student")

	// Request a verification email and extract its link.
	owner.submit(
		t,
		"/account",
		"/account/verification",
		url.Values{},
		"/account",
	)

	link := app.latestLink(t, "/verify-email")

	// A valid token must verify the user's email.
	owner.submit(t, link, link, url.Values{}, "/verification-result")

	assertText(
		t,
		owner,
		"/verification-result",
		"Your email address has been verified successfully.",
	)

	var verified bool
	err := app.db.QueryRow(
		app.ctx,
		`SELECT email_verified_at IS NOT NULL
		 FROM users
		 WHERE email = $1`,
		studentEmail,
	).Scan(&verified)
	if err != nil {
		t.Fatal(err)
	}

	if !verified {
		t.Fatal("email_verified_at was not set")
	}

	// The successfully used token must be removed.
	if got := app.count(t, "email_verifications"); got != 0 {
		t.Fatalf("email_verifications count = %d after verification, want 0", got)
	}

	// Reusing the same token must be rejected.
	owner.submit(t, link, link, url.Values{}, "/verification-result")

	assertText(
		t,
		owner,
		"/verification-result",
		"This verification link isinvalid or has expired.",
	)

	// A separate account lets us test an expired token.
	expiredOwner := app.account(t, "Expired")

	expiredOwner.submit(
		t,
		"/account",
		"/account/verification",
		url.Values{},
		"/account",
	)

	expiredLink := app.latestLink(t, "/verify-email")

	app.exec(
		t,
		`UPDATE email_verifications
		 SET expires_at = NOW() - INTERVAL '1 second'
		 WHERE user_id = (SELECT id FROM users WHERE email = $1)`,
		"expired@example.com",
	)

	// An expired token must also be rejected.
	expiredOwner.submit(
		t,
		expiredLink,
		expiredLink,
		url.Values{},
		"/verification-result",
	)

	assertText(
		t,
		expiredOwner,
		"/verification-result",
		"This verification link isinvalid or has expired.",
	)
}
