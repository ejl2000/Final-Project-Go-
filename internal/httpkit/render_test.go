package httpkit

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"
)

func TestRenderFailureUsesCustomServerError(t *testing.T) {
	originalMode := gin.Mode()
	gin.SetMode(gin.DebugMode)
	t.Cleanup(func() { gin.SetMode(originalMode) })
	router := gin.New()
	router.GET("/broken-template", func(c *gin.Context) {
		component := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			io.WriteString(w, "partial template must not be sent")
			return errors.New("template failure <script>")
		})
		Render(c, component)
	})
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest("GET", "/broken-template", nil))
	body := response.Body.String()
	if response.Code != http.StatusInternalServerError || !strings.Contains(body, "Internal Server Error") || !strings.Contains(body, "template failure &lt;script&gt;") {
		t.Fatal(response.Code, body)
	}
	if strings.Contains(body, "partial template must not be sent") || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("partial or cached error response")
	}
}
