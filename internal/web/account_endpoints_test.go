package web

import "testing"

func TestUpdateUsername(t *testing.T) {
	// Tests POST /account/username: a signed-in user can change their public display name.
	// TODO: Submit a valid username and check users.username and success feedback; also reject a blank username.
	t.Skip("Username update test is not implemented")
}

func TestDeactivateAccount(t *testing.T) {
	// Tests POST /account/deactivate: account closure signs the user out and preserves their posts.
	// TODO: Deactivate an account and check users.deleted_at, retained rows in posts, and rejected login.
	t.Skip("Account deactivation test is not implemented")
}

func TestRequestVerification(t *testing.T) {
	// Tests POST /account/verification: an unverified user can request a verification email.
	// TODO: Request verification and check the token in email_verifications and the email payload in jobs.
	t.Skip("Verification email request test is not implemented")
}

func TestVerifyEmail(t *testing.T) {
	// Tests POST /verify-email/:token: a valid email link confirms ownership once.
	// TODO: Confirm a queued email link, check users.email_verified_at and token removal from email_verifications,
	// then check that expired and reused tokens are rejected.
	t.Skip("Email confirmation test is not implemented")
}
