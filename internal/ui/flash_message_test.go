package ui

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"c4015/internal/session"
)

func TestFlashMessage(t *testing.T) {
	for _, test := range []struct {
		name  string
		flash session.Flash
		class string
		role  string
	}{
		{name: "success", flash: session.Flash{Kind: session.Success, Message: "Saved <script>"}, class: "flash-success", role: "status"},
		{name: "error", flash: session.Flash{Message: "Invalid <script>"}, class: "flash-error", role: "alert"},
		{name: "empty"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var body bytes.Buffer
			if err := FlashMessage(test.flash).Render(context.Background(), &body); err != nil {
				t.Fatal(err)
			}
			html := body.String()
			if test.flash.Message == "" {
				if html != "" {
					t.Fatal("empty flash rendered markup")
				}
				return
			}
			if !strings.Contains(html, test.class) || !strings.Contains(html, `role="`+test.role+`"`) || strings.Contains(html, "<script>") {
				t.Fatal(html)
			}
		})
	}
}
