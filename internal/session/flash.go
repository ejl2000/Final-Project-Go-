package session

import (
	"context"
	"encoding/gob"
	"time"

	"github.com/alexedwards/scs/v2"
)

// Flash survives a redirect and is consumed by the next form page request.
// Values may contain ordinary form fields, but must never contain passwords.
const Success = "success"

type Flash struct {
	Kind        string
	Message     string
	Values      map[string]string
	FieldErrors map[string]string
}

const flashSessionKey string = "flash"

type storedFlash struct {
	Flash     Flash
	ExpiresAt time.Time
}

func init() {
	gob.Register(storedFlash{})
}

// AddFlash preserves safe form values until the next form page request.
// SCS creates a guest session and saves it automatically when necessary.
func AddFlash(ctx context.Context, sessions *scs.SessionManager, flash Flash) {
	sessions.Put(ctx, flashSessionKey, storedFlash{
		Flash:     flash,
		ExpiresAt: time.Now().Add(5 * time.Minute),
	})
}

func PopFlash(ctx context.Context, sessions *scs.SessionManager) Flash {
	data, ok := sessions.Pop(ctx, flashSessionKey).(storedFlash)
	if !ok || !time.Now().Before(data.ExpiresAt) {
		return Flash{}
	}
	return data.Flash
}

func ClearFlash(ctx context.Context, sessions *scs.SessionManager) {
	sessions.Remove(ctx, flashSessionKey)
}
