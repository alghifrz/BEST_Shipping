package dailyreport

import (
	"errors"
	"testing"
)

func TestNormalizeAdminRHFields_requiresAllKeys(t *testing.T) {
	t.Parallel()
	_, err := normalizeAdminRHFields([]RHFieldItemDTO{
		{FieldKey: "rh_me_p", Label: "ME/P", Order: 1, IsActive: true},
	})
	if err == nil {
		t.Fatal("expected error for missing keys")
	}
}

func TestNormalizeAdminRHFields_ok(t *testing.T) {
	t.Parallel()
	items := make([]RHFieldItemDTO, 0, len(RHFieldDefs))
	for _, d := range RHFieldDefs {
		items = append(items, RHFieldItemDTO{
			FieldKey: d.Key, Label: d.Label, Order: int32(d.Order), IsActive: true,
		})
	}
	out, err := normalizeAdminRHFields(items)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != len(RHFieldDefs) {
		t.Fatalf("got %d items", len(out))
	}
}

func TestNormalizeAdminRHFields_requiresOneActive(t *testing.T) {
	t.Parallel()
	items := make([]RHFieldItemDTO, 0, len(RHFieldDefs))
	for _, d := range RHFieldDefs {
		items = append(items, RHFieldItemDTO{
			FieldKey: d.Key, Label: d.Label, Order: int32(d.Order), IsActive: false,
		})
	}
	_, err := normalizeAdminRHFields(items)
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected validation error, got %v", err)
	}
}
