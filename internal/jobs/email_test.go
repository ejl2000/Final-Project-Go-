package jobs

import (
	"encoding/json"
	"io"
	"log/slog"
	"testing"
)

func TestRejectInvalidEmails(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	tests := []struct {
		name string
		job  Job
	}{
		{"unknown type", Job{Type: "unknown"}},
		{"malformed payload", Job{Type: "send_email", Payload: json.RawMessage(`{"to":[]}`)}},
		{"missing body", Job{Type: "send_email", Payload: json.RawMessage(`{"to":"student@example.com","subject":"Hi"}`)}},
		{"header injection", Job{Type: "send_email", Payload: json.RawMessage(`{"to":"student@example.com","subject":"Hi\r\nBcc: other@example.com","body":"Hi"}`)}},
		{"bad recipient", Job{Type: "send_email", Payload: json.RawMessage(`{"to":"bad address","subject":"Hi","body":"Hi"}`)}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := Process(test.job, logger); err == nil {
				t.Fatal("invalid email accepted")
			}
		})
	}
	t.Setenv("SMTP_ADDR", "invalid")
	payload, _ := json.Marshal(EmailPayload{To: "student@example.com", Subject: "Hi", Body: "Hi"})
	if err := Process(Job{Type: "send_email", Payload: payload}, logger); err == nil {
		t.Fatal("invalid SMTP address accepted")
	}
}
