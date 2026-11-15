package web

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestPanicRecovery(t *testing.T) {
	originalMode := gin.Mode()
	t.Cleanup(func() { gin.SetMode(originalMode) })
	for _, mode := range []string{gin.DebugMode, gin.ReleaseMode} {
		t.Run(mode, func(t *testing.T) {
			gin.SetMode(mode)
			router := gin.New()
			router.Use(panicRecovery())
			router.GET("/broken", func(c *gin.Context) { panic("teaching error <script>") })
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest("GET", "/broken", nil))
			body := response.Body.String()
			if response.Code != 500 || !strings.Contains(body, "Internal Server Error") || !strings.Contains(body, "/broken") {
				t.Fatal(response.Code, body)
			}
			if strings.Contains(body, "teaching error") != (mode == gin.DebugMode) {
				t.Fatal("incorrect development error visibility", body)
			}
			if strings.Contains(body, "<script>") {
				t.Fatal("error was not escaped")
			}
		})
	}
}

func TestBodyLimit(t *testing.T) {
	handler := limitRequestBody(3)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := io.ReadAll(r.Body)
		var tooLarge *http.MaxBytesError
		if !errors.As(err, &tooLarge) {
			t.Fatalf("expected size limit: %v", err)
		}
	}))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/", strings.NewReader("1234")))
}
