package auth

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strconv"

	"agentrove/internal/db"
	"agentrove/internal/httpx"
)

// DefaultMaxMessageBytes applies until the administrator changes it.
const DefaultMaxMessageBytes = 100000

// Limits are instance-wide caps the administrator sets in Settings. Zero
// means unlimited.
type Limits struct {
	MaxMessageBytes int64 `json:"max_message_bytes"`
	MaxUploadBytes  int64 `json:"max_upload_bytes"`
}

func (s *Service) Limits(ctx context.Context) Limits {
	return Limits{
		MaxMessageBytes: s.limitSetting(ctx, "max_message_bytes", DefaultMaxMessageBytes),
		MaxUploadBytes:  s.limitSetting(ctx, "max_upload_bytes", s.Cfg.MaxUploadSize),
	}
}

func (s *Service) limitSetting(ctx context.Context, key string, def int64) int64 {
	var v string
	if err := s.DB.QueryRowContext(ctx, `SELECT value FROM app_settings WHERE key = ?`, key).Scan(&v); err != nil {
		return def
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < 0 {
		return def
	}
	return n
}

// CheckMessageSize rejects a prompt over the message limit.
func (s *Service) CheckMessageSize(ctx context.Context, text string) error {
	if max := s.Limits(ctx).MaxMessageBytes; max > 0 && int64(len(text)) > max {
		return httpx.Unprocessable(fmt.Sprintf("Message is %d bytes, over the %d byte limit", len(text), max))
	}
	return nil
}

func (s *Service) getLimits(w http.ResponseWriter, r *http.Request) error {
	return httpx.OK(w, s.Limits(r.Context()))
}

func (s *Service) setLimits(w http.ResponseWriter, r *http.Request) error {
	if !UserFrom(r.Context()).IsSuperuser {
		return httpx.Forbidden("Only the administrator can change limits")
	}
	var body Limits
	if err := httpx.Decode(r, &body); err != nil {
		return err
	}
	if body.MaxMessageBytes < 0 || body.MaxUploadBytes < 0 {
		return httpx.Unprocessable("Limits must be 0 (unlimited) or more")
	}
	err := s.DB.Tx(r.Context(), func(tx *sql.Tx) error {
		for key, v := range map[string]int64{"max_message_bytes": body.MaxMessageBytes, "max_upload_bytes": body.MaxUploadBytes} {
			if _, err := tx.ExecContext(r.Context(), `INSERT INTO app_settings (key, value, updated_at) VALUES (?, ?, ?)
				ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, key, strconv.FormatInt(v, 10), db.Now()); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return httpx.OK(w, s.Limits(r.Context()))
}
