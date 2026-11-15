package httpkit

import (
	"bytes"
	"log/slog"
	"net/http"
	"time"

	"c4015/internal/ui"
	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"
)

func Render(c *gin.Context, component templ.Component) {
	if err := render(c.Writer, c.Request, component, http.StatusOK); err != nil {
		ServerError(c, err)
	}
}

// Buffer the component so a render failure cannot leave a partial success page.
func render(w http.ResponseWriter, r *http.Request, component templ.Component, status int) error {
	var body bytes.Buffer
	if err := component.Render(r.Context(), &body); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, err := w.Write(body.Bytes())
	return err
}

func NotFound(c *gin.Context) {
	c.Abort()
	c.Header("Cache-Control", "no-store")
	slog.Info("404 Not Found", "path", c.Request.URL.Path, "method", c.Request.Method)
	page := ui.NotFound(errorPageData(c.Request, nil))
	if err := render(c.Writer, c.Request, page, http.StatusNotFound); err != nil {
		ServerError(c, err)
	}
}

func ServerError(c *gin.Context, cause error) {
	c.Abort()
	ServerErrorHTTP(c.Writer, c.Request, cause)
}

// SCS and nosurf use standard HTTP handlers; they share the same error page.
func ServerErrorHTTP(w http.ResponseWriter, r *http.Request, cause error) {
	w.Header().Set("Cache-Control", "no-store")
	slog.Error("Handle request", "error", cause, "path", r.URL.Path, "method", r.Method)
	page := ui.ServerError(errorPageData(r, cause))
	if err := render(w, r, page, http.StatusInternalServerError); err != nil {
		slog.Error("Render 500 page", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func errorPageData(r *http.Request, cause error) ui.ErrorData {
	data := ui.ErrorData{Path: r.URL.Path, Method: r.Method, Timestamp: time.Now().Format(time.DateTime)}
	if cause != nil && gin.IsDebugging() {
		data.ErrorMessage = cause.Error()
	}
	return data
}
