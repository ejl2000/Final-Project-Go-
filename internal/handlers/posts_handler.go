package handlers

import (
	"c4015/internal/auth"
	"c4015/internal/domain/posts"
	"c4015/internal/httpkit"
	"c4015/internal/session"
	postsui "c4015/internal/ui/posts"
	"c4015/internal/validator"
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"

	"github.com/jackc/pgx/v5/pgtype"
)

type postRepository interface {
	All(context.Context) ([]posts.Post, error)
	Search(context.Context, string) ([]posts.Post, error)
	Find(context.Context, string) (posts.Post, error)
	Create(context.Context, posts.Post) error
	Update(context.Context, posts.Post) error
	Delete(context.Context, string, string) (bool, error)
}

type ListingCache interface {
	All(context.Context) ([]posts.Post, error)
	Invalidate(context.Context) error
}

type PostsHandlerDependencies struct {
	Posts    postRepository
	Listing  ListingCache
	Sessions *scs.SessionManager
}

type PostsHandler struct {
	posts    postRepository
	sessions *scs.SessionManager
	listing  ListingCache
}

func NewPostsHandler(dependencies PostsHandlerDependencies) *PostsHandler {
	return &PostsHandler{
		posts:    dependencies.Posts,
		sessions: dependencies.Sessions,
		listing:  dependencies.Listing,
	}
}

func (handler *PostsHandler) Store(c *gin.Context) {
	r := c.Request
	form, err := postRequestFromForm(r)
	if err != nil {
		session.AddFlash(r.Context(), handler.sessions, session.Flash{
			Values:  map[string]string{"title": form.Title, "body": form.Body},
			Message: "Unable to read the form. Please try again.",
		})
		c.Redirect(http.StatusSeeOther, "/posts/new")
		return
	}

	validation := validatePostRequest(form)
	if !validation.Valid() {
		session.AddFlash(r.Context(), handler.sessions, session.Flash{
			Values:      map[string]string{"title": form.Title, "body": form.Body},
			FieldErrors: validation.FieldErrors,
		})
		c.Redirect(http.StatusSeeOther, "/posts/new")
		return
	}

	if err := handler.posts.Create(r.Context(), posts.Post{Title: form.Title, Body: form.Body, UserID: auth.CurrentUser(r.Context()).ID}); err != nil {
		httpkit.ServerError(c, err)
		return
	}

	if err := handler.listing.Invalidate(r.Context()); err != nil {
		httpkit.ServerError(c, err)
		return
	}
	session.AddFlash(r.Context(), handler.sessions, session.Flash{Kind: session.Success, Message: "Post saved successfully."})
	c.Redirect(http.StatusSeeOther, "/posts")
}

func (handler *PostsHandler) Show(c *gin.Context) {
	r := c.Request
	id := c.Param("id")
	if !validPostID(id) {
		httpkit.NotFound(c)
		return
	}

	post, err := handler.posts.Find(r.Context(), id)
	if errors.Is(err, posts.ErrNotFound) {
		httpkit.NotFound(c)
		return
	}
	if err != nil {
		httpkit.ServerError(c, err)
		return
	}

	httpkit.Render(c, postsui.Detail(post))
}

func (handler *PostsHandler) Edit(c *gin.Context) {
	r := c.Request
	id := c.Param("id")
	if !validPostID(id) {
		httpkit.NotFound(c)
		return
	}
	post, err := handler.posts.Find(r.Context(), id)
	if errors.Is(err, posts.ErrNotFound) {
		httpkit.NotFound(c)
		return
	}
	if err != nil {
		httpkit.ServerError(c, err)
		return
	}

	if !auth.IsOwner(r.Context(), post.UserID) {
		httpkit.NotFound(c)
		return
	}
	data := editPostFormData(post)
	data.Flash = session.PopFlash(r.Context(), handler.sessions)
	if values := data.Flash.Values; values != nil {
		if _, ok := values["title"]; ok {
			data.Form = postsui.Request{Title: values["title"], Body: values["body"]}
		}
	}
	httpkit.Render(c, postsui.Form(data))
}

// Delete handles a post deletion request and tells the user the outcome.
// Delete handles a post deletion request and tells the user the outcome.
func (handler *PostsHandler) Delete(c *gin.Context) {
	r := c.Request
	id := c.Param("id")

	if !validPostID(id) {
		httpkit.NotFound(c)
		return
	}

	user := auth.CurrentUser(r.Context())

	deleted, err := handler.posts.Delete(r.Context(), id, user.ID)
	if err != nil {
		httpkit.ServerError(c, err)
		return
	}

	if !deleted {
		httpkit.NotFound(c)
		return
	}

	if err := handler.listing.Invalidate(r.Context()); err != nil {
		httpkit.ServerError(c, err)
		return
	}

	session.AddFlash(r.Context(), handler.sessions, session.Flash{
		Kind:    session.Success,
		Message: "Post deleted successfully.",
	})

	c.Redirect(http.StatusSeeOther, "/posts")
}

// Update handles an edit form submission so an owner can change their post.
// Update handles an edit form submission so an owner can change their post.
func (handler *PostsHandler) Update(c *gin.Context) {
	r := c.Request
	id := c.Param("id")

	if !validPostID(id) {
		httpkit.NotFound(c)
		return
	}

	form, err := postRequestFromForm(r)
	if err != nil {
		session.AddFlash(r.Context(), handler.sessions, session.Flash{
			Values: map[string]string{
				"title": form.Title,
				"body":  form.Body,
			},
			Message: "Unable to read the form. Please try again.",
		})

		c.Redirect(http.StatusSeeOther, "/posts/"+id+"/edit")
		return
	}

	validation := validatePostRequest(form)

	if !validation.Valid() {
		session.AddFlash(r.Context(), handler.sessions, session.Flash{
			Values: map[string]string{
				"title": form.Title,
				"body":  form.Body,
			},
			FieldErrors: validation.FieldErrors,
		})

		c.Redirect(http.StatusSeeOther, "/posts/"+id+"/edit")
		return
	}

	post, err := handler.posts.Find(r.Context(), id)

	if errors.Is(err, posts.ErrNotFound) {
		httpkit.NotFound(c)
		return
	}

	if err != nil {
		httpkit.ServerError(c, err)
		return
	}

	user := auth.CurrentUser(r.Context())

	if !auth.IsOwner(r.Context(), post.UserID) {
		httpkit.NotFound(c)
		return
	}

	updatedPost := posts.Post{
		ID:     post.ID,
		UserID: user.ID,
		Title:  strings.TrimSpace(form.Title),
		Body:   strings.TrimSpace(form.Body),
	}

	if err := handler.posts.Update(r.Context(), updatedPost); err != nil {
		if errors.Is(err, posts.ErrNotFound) {
			httpkit.NotFound(c)
			return
		}

		httpkit.ServerError(c, err)
		return
	}

	if err := handler.listing.Invalidate(r.Context()); err != nil {
		httpkit.ServerError(c, err)
		return
	}

	session.AddFlash(r.Context(), handler.sessions, session.Flash{
		Kind:    session.Success,
		Message: "Post updated successfully.",
	})

	c.Redirect(http.StatusSeeOther, "/posts")
}

func (handler *PostsHandler) Index(c *gin.Context) {
	r := c.Request
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	var postList []posts.Post
	var err error
	if search == "" {
		postList, err = handler.posts.All(r.Context())
	} else {
		postList, err = handler.posts.Search(r.Context(), search)
	}
	if err != nil {
		httpkit.ServerError(c, err)
		return
	}

	data := postsui.IndexData{
		Posts:  postList,
		Search: search,
		Flash:  session.PopFlash(r.Context(), handler.sessions),
	}
	httpkit.Render(c, postsui.Index(data))
}

func (handler *PostsHandler) Create(c *gin.Context) {
	r := c.Request
	flash := session.PopFlash(r.Context(), handler.sessions)

	form := postsui.Request{Title: flash.Values["title"], Body: flash.Values["body"]}
	data := newPostFormData(form)

	data.Flash = flash
	page := postsui.Form(data)

	httpkit.Render(c, page)
}

func validPostID(id string) bool {
	var uuid pgtype.UUID
	return uuid.Scan(id) == nil
}

func newPostFormData(form postsui.Request) postsui.FormData {
	return postsui.FormData{
		Title:       "Create Post",
		Description: "Submit a new post on the website about anything you like!",
		Action:      "/posts",
		SubmitLabel: "Create Post",
		Form:        form,
	}
}

func editPostFormData(post posts.Post) postsui.FormData {
	return postsui.FormData{
		Title:       "Edit Post",
		Description: "Update this post.",
		Action:      "/posts/" + post.ID + "/edit",
		SubmitLabel: "Update Post",
		Form: postsui.Request{
			Title: post.Title,
			Body:  post.Body,
		},
	}
}

func postRequestFromForm(r *http.Request) (postsui.Request, error) {
	if err := r.ParseForm(); err != nil {
		return postsui.Request{}, err
	}
	return postsui.Request{
		Title: r.PostForm.Get("title"),
		Body:  r.PostForm.Get("body"),
	}, nil
}

func validatePostRequest(form postsui.Request) validator.Validator {
	var v validator.Validator
	v.CheckField(validator.NotBlank(form.Title), "title", "Title cannot be blank")
	v.CheckField(validator.MaxChars(form.Title, 100), "title", "Title cannot be more than 100 characters")
	v.CheckField(validator.NotBlank(form.Body), "body", "Body cannot be blank")
	v.CheckField(validator.MaxChars(form.Body, 1000), "body", "Body cannot be more than 1000 characters")
	return v
}
