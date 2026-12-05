package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// TODO: Test successful username updates and username validation.
func TestUpdateUsername(t *testing.T) {

	// TODO: Initialize the test application and create an authenticated user.
	app := newTestApplication(t)
	owner := app.account(t, "Student")

	// TODO: Submit a valid username update as a signed-in user.
	owner.submit(
		t,
		"/account",
		"/account/username",
		url.Values{"username": {"Updated Student"}},
		"/account",
	)

	// TODO: Retrieve the updated username from the database.
	var username string
	err := app.db.QueryRow(
		app.ctx,
		`SELECT username FROM users WHERE email = $1`,
		studentEmail,
	).Scan(&username)

	// TODO: Fail the test if the database query returns an error.
	if err != nil {
		t.Fatal(err)
	}

	// TODO: Verify that the username was successfully updated.
	if username != "Updated Student" {
		t.Fatalf("username = %q, want %q", username, "Updated Student")
	}

	// TODO: Confirm that the account page displays a success message.
	assertText(t, owner, "/account", "Your username has been updated successfully.")

	// TODO: Submit a blank username to test input validation.
	owner.submit(
		t,
		"/account",
		"/account/username",
		url.Values{"username": {""}},
		"/account",
	)

	// TODO: Verify that a validation error is displayed.
	assertText(t, owner, "/account", "Enter a username.")

	// TODO: Retrieve the username again to confirm database integrity.
	err = app.db.QueryRow(
		app.ctx,
		`SELECT username FROM users WHERE email = $1`,
		studentEmail,
	).Scan(&username)

	if err != nil {
		t.Fatal(err)
	}

	// TODO: Ensure invalid input does not overwrite the existing username.
	if username != "Updated Student" {
		t.Fatalf("blank username changed database value to %q", username)
	}
}

// TODO: Test account deactivation, data preservation, and authentication restrictions.
func TestDeactivateAccount(t *testing.T) {

	// TODO: Initialize the test application and create an authenticated user.
	app := newTestApplication(t)
	owner := app.account(t, "Student")

	// TODO: Create a post before deactivating the account.
	postID := app.post(t, owner)

	// TODO: Submit the account deactivation form.
	// Verify that the user is redirected to the homepage.
	owner.submit(
		t,
		"/account",
		"/account/deactivate",
		url.Values{},
		"/",
	)

	// TODO: Query the database to confirm that deleted_at has been set.
	var deleted bool
	err := app.db.QueryRow(
		app.ctx,
		`SELECT deleted_at IS NOT NULL FROM users WHERE email = $1`,
		studentEmail,
	).Scan(&deleted)

	if err != nil {
		t.Fatal(err)
	}

	// TODO: Verify that the account has been soft-deleted.
	if !deleted {
		t.Fatal("account was not marked as deleted")
	}

	// TODO: Check whether existing posts remain in the database.
	var postCount int
	err = app.db.QueryRow(
		app.ctx,
		`SELECT count(*) FROM posts WHERE id = $1`,
		postID,
	).Scan(&postCount)

	if err != nil {
		t.Fatal(err)
	}

	// TODO: Ensure account deactivation preserves existing posts.
	if postCount != 1 {
		t.Fatalf("post count = %d, want 1; deactivation should preserve posts", postCount)
	}

	// TODO: Verify that the deactivated user's current session
	// can no longer access the protected account page.
	response := owner.request(http.MethodGet, "/account", nil)

	if response.Code == http.StatusOK {
		t.Fatal("deactivated user still has access to the account page")
	}

	// TODO: Create a new browser session to test future login attempts.
	guest := newBrowser(app.handler)

	// TODO: Attempt to authenticate using the deactivated account.
	response = guest.submitForm(
		t,
		"/login",
		"/login",
		url.Values{
			"email":    {studentEmail},
			"password": {testPassword},
		},
	)

	// TODO: Verify that authentication is rejected and the user
	// is redirected back to the login page.
	if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/login" {
		t.Fatalf(
			"login for deactivated account: status=%d location=%s, want redirect to /login",
			response.Code,
			response.Header().Get("Location"),
		)
	}
}

// TODO: Test email verification requests, token storage, and background email jobs.
func TestRequestVerification(t *testing.T) {

	// TODO: Initialize the test application and create an authenticated user.
	app := newTestApplication(t)
	owner := app.account(t, "Student")

	// TODO: Record the initial number of jobs and verification records.
	beforeJobs := app.count(t, "jobs")
	beforeVerifications := app.count(t, "email_verifications")

	// TODO: Submit a request for an email verification link.
	owner.submit(
		t,
		"/account",
		"/account/verification",
		url.Values{},
		"/account",
	)

	// TODO: Verify that the account page displays a confirmation message.
	assertText(t, owner, "/account", "A verification link has been sent to your email address.")

	// TODO: Confirm that exactly one verification token record was created.
	if got := app.count(t, "email_verifications"); got != beforeVerifications+1 {
		t.Fatalf("email_verifications count = %d, want %d", got, beforeVerifications+1)
	}

	// TODO: Confirm that exactly one background email job was created.
	if got := app.count(t, "jobs"); got != beforeJobs+1 {
		t.Fatalf("jobs count = %d, want %d", got, beforeJobs+1)
	}

	// TODO: Retrieve the verification link from the queued email.
	link := app.latestLink(t, "/verify-email")

	// TODO: Extract the raw verification token from the URL.
	token := strings.TrimPrefix(link, "http://example.com/verify-email/")

	// TODO: Fail the test if the verification token cannot be extracted.
	if token == link {
		t.Fatalf("could not extract verification token from %q", link)
	}

	// TODO: Retrieve the stored verification token hash from the database.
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

	// TODO: Ensure the raw verification token is not stored in plaintext.
	if storedHash == token {
		t.Fatal("verification token was stored in plaintext instead of as a hash")
	}

	// TODO: Query the jobs table to confirm that the queued email
	// contains the correct verification link.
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

	// TODO: Verify that exactly one matching email job exists.
	if matchingJobs != 1 {
		t.Fatalf("matching email jobs = %d, want 1", matchingJobs)
	}
}

// TODO: Test successful email verification, token reuse prevention,
// and expired token rejection.
func TestVerifyEmail(t *testing.T) {

	// TODO: Initialize the test application and create an authenticated user.
	app := newTestApplication(t)
	owner := app.account(t, "Student")

	// TODO: Request an email verification link.
	owner.submit(
		t,
		"/account",
		"/account/verification",
		url.Values{},
		"/account",
	)

	// TODO: Retrieve the generated verification link.
	link := app.latestLink(t, "/verify-email")

	// TODO: Submit a valid verification token.
	// Verify that the user is redirected to the verification result page.
	owner.submit(t, link, link, url.Values{}, "/verification-result")

	// TODO: Confirm that the successful verification message is displayed.
	assertText(
		t,
		owner,
		"/verification-result",
		"Your email address has been verified successfully.",
	)

	// TODO: Query the database to check whether the user's email
	// verification timestamp has been set.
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

	// TODO: Ensure the user's email is marked as verified.
	if !verified {
		t.Fatal("email_verified_at was not set")
	}

	// TODO: Confirm that the verification token has been removed
	// after successful use to prevent token reuse.
	if got := app.count(t, "email_verifications"); got != 0 {
		t.Fatalf("email_verifications count = %d after verification, want 0", got)
	}

	// TODO: Attempt to reuse the same verification token.
	owner.submit(t, link, link, url.Values{}, "/verification-result")

	// TODO: Verify that the previously consumed token is rejected.
	assertText(
		t,
		owner,
		"/verification-result",
		"This verification link is invalid or has expired.",
	)

	// TODO: Create a separate authenticated account
	// to test expired verification tokens.
	expiredOwner := app.account(t, "Expired")

	// TODO: Request a verification link for the second account.
	expiredOwner.submit(
		t,
		"/account",
		"/account/verification",
		url.Values{},
		"/account",
	)

	// TODO: Retrieve the second account's verification link.
	expiredLink := app.latestLink(t, "/verify-email")

	// TODO: Manually expire the verification token in the database
	// by setting its expiration timestamp to a time in the past.
	app.exec(
		t,
		`UPDATE email_verifications
		 SET expires_at = NOW() - INTERVAL '1 second'
		 WHERE user_id = (SELECT id FROM users WHERE email = $1)`,
		"expired@example.com",
	)

	// TODO: Attempt to verify the email using the expired token.
	expiredOwner.submit(
		t,
		expiredLink,
		expiredLink,
		url.Values{},
		"/verification-result",
	)

	// TODO: Verify that the expired token is rejected
	// and the appropriate error message is displayed.
	assertText(
		t,
		expiredOwner,
		"/verification-result",
		"This verification link is invalid or has expired.",
	)
}
