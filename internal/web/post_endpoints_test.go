package web

import (
	"net/http"
	"net/url"
	"testing"
)

// TODO: Test post updates and enforce post ownership restrictions.
func TestUpdatePost(t *testing.T) {

	// TODO: Initialize the test application.
	app := newTestApplication(t)

	// TODO: Create an authenticated user and a post owned by that user.
	owner := app.account(t, "Student")
	postID := app.post(t, owner)

	// TODO: Submit the edit form to update the owner's post.
	// Verify that the user is redirected to the posts page.
	owner.submit(
		t,
		"/posts/"+postID+"/edit",
		"/posts/"+postID+"/edit",
		url.Values{
			"title": {"Updated title"},
			"body":  {"Updated post body"},
		},
		"/posts",
	)

	// TODO: Retrieve the updated post title and body from the database.
	var title, body string
	if err := app.db.QueryRow(
		app.ctx,
		`SELECT title, body FROM posts WHERE id = $1`,
		postID,
	).Scan(&title, &body); err != nil {
		t.Fatal(err)
	}

	// TODO: Verify that the post title was successfully updated.
	if title != "Updated title" {
		t.Errorf("title = %q, want %q", title, "Updated title")
	}

	// TODO: Verify that the post body was successfully updated.
	if body != "Updated post body" {
		t.Errorf("body = %q, want %q", body, "Updated post body")
	}

	// TODO: Confirm that the success flash message is displayed.
	assertText(t, owner, "/posts", "Post updated successfully.")

	// TODO: Create another authenticated user to test unauthorized access.
	anotherUser := app.account(t, "AnotherStudent")

	// TODO: Attempt to update a post belonging to another user.
	response := anotherUser.submitForm(
		t,
		"/posts",
		"/posts/"+postID+"/edit",
		url.Values{
			"title": {"Unauthorized title"},
			"body":  {"Unauthorized body"},
		},
	)

	// TODO: Verify that the unauthorized update returns HTTP 404 Not Found.
	// This confirms that server-side ownership restrictions are enforced.
	if response.Code != http.StatusNotFound {
		t.Fatalf("unauthorized update status = %d, want %d: %s",
			response.Code, http.StatusNotFound, response.Body.String())
	}

	// TODO: Retrieve the original owner's post from the database again.
	if err := app.db.QueryRow(
		app.ctx,
		`SELECT title, body FROM posts WHERE id = $1`,
		postID,
	).Scan(&title, &body); err != nil {
		t.Fatal(err)
	}

	// TODO: Confirm that the unauthorized request did not modify
	// the original post title or body.
	if title != "Updated title" || body != "Updated post body" {
		t.Errorf("unauthorized update changed post: title=%q body=%q", title, body)
	}
}

// TODO: Test post deletion and enforce post ownership restrictions.
func TestDeletePost(t *testing.T) {

	// TODO: Initialize the test application.
	app := newTestApplication(t)

	// TODO: Create an authenticated user and a post owned by that user.
	owner := app.account(t, "Student")
	postID := app.post(t, owner)

	// TODO: Create another authenticated user to test unauthorized deletion.
	anotherUser := app.account(t, "AnotherStudent")

	// TODO: Attempt to delete a post belonging to another user.
	response := anotherUser.submitForm(
		t,
		"/posts",
		"/posts/"+postID+"/delete",
		url.Values{},
	)

	// TODO: Verify that the unauthorized deletion returns HTTP 404 Not Found.
	if response.Code != http.StatusNotFound {
		t.Fatalf("unauthorized delete status = %d, want %d: %s",
			response.Code, http.StatusNotFound, response.Body.String())
	}

	// TODO: Query the database to determine whether the post still exists.
	var count int
	if err := app.db.QueryRow(
		app.ctx,
		`SELECT count(*) FROM posts WHERE id = $1`,
		postID,
	).Scan(&count); err != nil {
		t.Fatal(err)
	}

	// TODO: Confirm that the unauthorized deletion did not remove the post.
	if count != 1 {
		t.Fatalf("post count after unauthorized delete = %d, want 1", count)
	}

	// TODO: Submit a deletion request as the authorized post owner.
	// Verify that the owner is redirected to the posts page.
	owner.submit(
		t,
		"/posts",
		"/posts/"+postID+"/delete",
		url.Values{},
		"/posts",
	)

	// TODO: Query the database again to confirm that the post was deleted.
	if err := app.db.QueryRow(
		app.ctx,
		`SELECT count(*) FROM posts WHERE id = $1`,
		postID,
	).Scan(&count); err != nil {
		t.Fatal(err)
	}

	// TODO: Verify that no matching post records remain in the database.
	if count != 0 {
		t.Errorf("post count after owner deletion = %d, want 0", count)
	}

	// TODO: Confirm that the successful deletion flash message is displayed.
	assertText(t, owner, "/posts", "Post deleted successfully.")
}

//make changes