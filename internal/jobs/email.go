package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/wneessen/go-mail"
)

type EmailPayload struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type executor interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

func EnqueueEmail(ctx context.Context, db executor, email EmailPayload) error {
	payload, err := json.Marshal(email)

	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, `INSERT INTO jobs (type, payload) VALUES ('send_email', $1)`, payload)

	return err
}

func Process(job Job, logger *slog.Logger) error {
	if job.Type != "send_email" {
		return fmt.Errorf("unknown job type: %s", job.Type)
	}

	var email EmailPayload

	if err := json.Unmarshal(job.Payload, &email); err != nil {
		return fmt.Errorf("invalid email payload: %w", err)
	}

	if strings.TrimSpace(email.Body) == "" || strings.TrimSpace(email.Subject) == "" {
		return fmt.Errorf("email requires subject and body")
	}

	if strings.ContainsAny(email.To+email.Subject, "\r\n") {
		return fmt.Errorf("email headers must not contain line breaks")
	}

	if err := sendEmail(email); err != nil {
		return err
	}

	logger.Info("Email sent", "job_id", job.ID)

	return nil
}

func sendEmail(email EmailPayload) error {
	message := mail.NewMsg()
	if err := message.From("COMP 4015 News <news@example.com>"); err != nil {
		return err
	}

	if err := message.To(email.To); err != nil {
		return fmt.Errorf("invalid recipient: %w", err)
	}

	message.Subject(email.Subject)
	message.SetBodyString(mail.TypeTextPlain, email.Body)

	address := os.Getenv("SMTP_ADDR")
	if address == "" {
		address = "mailpit:1025"
	}

	host, portText, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}

	port, err := strconv.Atoi(portText)
	if err != nil {
		return err
	}

	client, err := mail.NewClient(host,
		mail.WithPort(port),
		mail.WithTimeout(10*time.Second),
		mail.WithTLSPolicy(mail.NoTLS),
	)

	if err != nil {
		return err
	}

	return client.DialAndSend(message)
}
