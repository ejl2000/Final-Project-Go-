package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"c4015/internal/auth"
	"c4015/internal/domain/users"
	"c4015/internal/session"
	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"
)

func TestMalformedForms(t *testing.T) {
	sessions := scs.New()
	account := NewAuthHandler(nil, sessions)
	posts := NewPostsHandler(PostsHandlerDependencies{Sessions: sessions})
	tests := []struct {
		name, path, destination string
		handler                 gin.HandlerFunc
		status                  int
	}{
		{"register", "/register", "/register", account.Register, http.StatusSeeOther},
		{"login", "/login", "/login", account.Authenticate, http.StatusSeeOther},
		{"password", "/account/password", "/account", account.UpdatePassword, http.StatusSeeOther},
		{"forgot", "/forgot-password", "/forgot-password", account.ForgotPassword, http.StatusSeeOther},
		{"reset", "/reset-password/token", "/reset-password/token", account.ResetPassword, http.StatusSeeOther},
		{"name", "/account/username", "", account.UpdateUsername, http.StatusNotImplemented},
		{"deactivate", "/account/deactivate", "", account.Deactivate, http.StatusNotImplemented},
		{"create post", "/posts", "/posts/new", posts.Store, http.StatusSeeOther},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest("POST", test.path, strings.NewReader("value=%zz"))
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			response := httptest.NewRecorder()
			sessions.LoadAndSave(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				c, _ := gin.CreateTestContext(w)
				c.Request = r
				c.Params = gin.Params{{Key: "token", Value: "token"}}
				test.handler(c)
				// Gin flushes pending headers when a real request finishes.
				c.Writer.WriteHeaderNow()
				flash := session.PopFlash(r.Context(), sessions)
				for key := range flash.Values {
					if strings.Contains(key, "password") {
						t.Fatal("password stored in flash")
					}
				}
			})).ServeHTTP(response, request)
			if response.Code != test.status || response.Header().Get("Location") != test.destination {
				t.Fatal(response.Code, response.Header())
			}
		})
	}
}

func TestPostValidation(t *testing.T) {
	for _, test := range []struct {
		title, body string
		valid       bool
	}{
		{"A title", "A body", true},
		{" ", "Body", false},
		{strings.Repeat("界", 101), "Body", false},
		{"Title", " ", false},
		{"Title", strings.Repeat("界", 1001), false},
	} {
		request := httptest.NewRequest("POST", "/posts", strings.NewReader(""))
		request.PostForm = map[string][]string{"title": {test.title}, "body": {test.body}}
		form, err := postRequestFromForm(request)
		if err != nil {
			t.Fatal(err)
		}
		validation := validatePostRequest(form)
		if validation.Valid() != test.valid {
			t.Fatal(test, validation)
		}
	}
}

func TestInvalidPostIDs(t *testing.T) {
	handler := NewPostsHandler(PostsHandlerDependencies{Sessions: scs.New()})
	for _, fn := range []gin.HandlerFunc{handler.Show, handler.Edit} {
		request := httptest.NewRequest("GET", "/posts/invalid", nil)
		ctx := auth.WithUser(request.Context(), users.User{ID: "owner"})
		response := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(response)
		c.Request = request.WithContext(ctx)
		c.Params = gin.Params{{Key: "id", Value: "invalid"}}
		fn(c)
		if response.Code != http.StatusNotFound {
			t.Fatal(response.Code)
		}
	}
}
