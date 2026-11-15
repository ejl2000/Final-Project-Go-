package web

import "testing"

func TestUpdatePost(t *testing.T) {
	// Tests POST /posts/:id/edit: only the owner can change a post.
	// TODO: Submit an edit and check the row in posts and success feedback; reject another user's edit.
	t.Skip("Post update test is not implemented")
}

func TestDeletePost(t *testing.T) {
	// Tests POST /posts/:id/delete: only the owner can delete a post.
	// TODO: Delete a post and check its removal from posts and success feedback; reject another user's deletion.
	t.Skip("Post deletion test is not implemented")
}
