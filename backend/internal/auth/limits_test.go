package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"agentrove/internal/httpx"
	"agentrove/internal/models"
)

func putLimits(s *Service, u *models.User, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPut, "/auth/limits", strings.NewReader(body))
	r = r.WithContext(WithUser(r.Context(), u))
	w := httptest.NewRecorder()
	httpx.Wrap(s.setLimits)(w, r)
	return w
}

func TestLimitsDefaultUntilAdminSetsThem(t *testing.T) {
	s := newService(t)
	s.Cfg.MaxUploadSize = 5 << 20
	ctx := context.Background()
	if got := s.Limits(ctx); got.MaxMessageBytes != DefaultMaxMessageBytes || got.MaxUploadBytes != 5<<20 {
		t.Fatalf("defaults: %+v", got)
	}
	if err := s.CheckMessageSize(ctx, strings.Repeat("x", DefaultMaxMessageBytes+1)); err == nil {
		t.Fatal("oversized message accepted under the default limit")
	}

	w := putLimits(s, &models.User{ID: testUser, IsSuperuser: true}, `{"max_message_bytes":0,"max_upload_bytes":0}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	if got := s.Limits(ctx); got != (Limits{}) {
		t.Fatalf("after unlimited: %+v", got)
	}
	if err := s.CheckMessageSize(ctx, strings.Repeat("x", 10<<20)); err != nil {
		t.Fatalf("unlimited rejected a message: %v", err)
	}
}

func TestOnlyAdminSetsLimits(t *testing.T) {
	s := newService(t)
	if w := putLimits(s, &models.User{ID: testUser}, `{"max_message_bytes":0,"max_upload_bytes":0}`); w.Code != http.StatusForbidden {
		t.Fatalf("non-admin got %d", w.Code)
	}
	if w := putLimits(s, &models.User{ID: testUser, IsSuperuser: true}, `{"max_message_bytes":-1,"max_upload_bytes":0}`); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("negative limit got %d", w.Code)
	}
}
