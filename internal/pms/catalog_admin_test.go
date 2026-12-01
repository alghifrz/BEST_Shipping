package pms

import (
	"errors"
	"testing"

	"github.com/diuk-solution/best-fleet/internal/auth"
)

func TestTemplateCatalogAdminRequiresAdmin(t *testing.T) {
	s := NewService(nil)
	_, err := s.TemplateCatalogAdmin(t.Context(), auth.Principal{Role: auth.RoleKKM}, DeptEngine)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

func TestTemplateCatalogAdminRejectsDepartment(t *testing.T) {
	s := NewService(nil)
	_, err := s.TemplateCatalogAdmin(t.Context(), auth.Principal{Role: auth.RoleAdmin}, "monthly")
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected validation, got %v", err)
	}
}
