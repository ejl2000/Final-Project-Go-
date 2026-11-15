package posts

import (
	"c4015/internal/domain/posts"
	"c4015/internal/session"
)

type IndexData struct {
	Posts  []posts.Post
	Search string
	Flash  session.Flash
}

type Request struct {
	Title string
	Body  string
}

type FormData struct {
	Title       string
	Description string
	Action      string
	SubmitLabel string
	Form        Request
	Flash       session.Flash
}
