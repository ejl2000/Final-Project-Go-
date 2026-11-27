package web

import (
	"net/http"
	"net/url"
	"testing"
)

func TestUpdatePost(t *testing.T) {
	app := newTestApplication(t)

	owner := app.account(t, "Student")
	postID := app.post(t, owner)

	// The owner can update their post.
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

	var title, body string
	if err := app.db.QueryRow(
		app.ctx,
		`SELECT title, body FROM posts WHERE id = $1`,
		postID,
	).Scan(&title, &body); err != nil {
		t.Fatal(err)
	}

	if title != "Updated title" {
		t.Errorf("title = %q, want %q", title, "Updated title")
	}
	if body != "Updated post body" {
		t.Errorf("body = %q, want %q", body, "Updated post body")
	}

	assertText(t, owner, "/posts", "Post updated successfully.")

	// Another user cannot update the owner's post.
	anotherUser := app.account(t, "AnotherStudent")

	response := anotherUser.submitForm(
		t,
		"/posts",
		"/posts/"+postID+"/edit",
		url.Values{
			"title": {"Unauthorized title"},
			"body":  {"Unauthorized body"},
		},
	)

	if response.Code != http.StatusNotFound {
		t.Fatalf("unauthorized update status = %d, want %d: %s",
			response.Code, http.StatusNotFound, response.Body.String())
	}

	// Confirm the original owner's post was not changed.
	if err := app.db.QueryRow(
		app.ctx,
		`SELECT title, body FROM posts WHERE id = $1`,
		postID,
	).Scan(&title, &body); err != nil {
		t.Fatal(err)
	}

	if title != "Updated title" || body != "Updated post body" {
		t.Errorf("unauthorized update changed post: title=%q body=%q", title, body)
	}
}

func TestDeletePost(t *testing.T) {
	app := newTestApplication(t)

	owner := app.account(t, "Student")
	postID := app.post(t, owner)

	// Another user cannot delete the owner's post.
	anotherUser := app.account(t, "AnotherStudent")

	response := anotherUser.submitForm(
		t,
		"/posts",
		"/posts/"+postID+"/delete",
		url.Values{},
	)

	if response.Code != http.StatusNotFound {
		t.Fatalf("unauthorized delete status = %d, want %d: %s",
			response.Code, http.StatusNotFound, response.Body.String())
	}

	// Confirm the post still exists.
	var count int
	if err := app.db.QueryRow(
		app.ctx,
		`SELECT count(*) FROM posts WHERE id = $1`,
		postID,
	).Scan(&count); err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatalf("post count after unauthorized delete = %d, want 1", count)
	}

	// The owner can delete their post.
	owner.submit(
		t,
		"/posts",
		"/posts/"+postID+"/delete",
		url.Values{},
		"/posts",
	)

	if err := app.db.QueryRow(
		app.ctx,
		`SELECT count(*) FROM posts WHERE id = $1`,
		postID,
	).Scan(&count); err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Errorf("post count after owner deletion = %d, want 0", count)
	}

	assertText(t, owner, "/posts", "Post deleted successfully.")
}

//make changes