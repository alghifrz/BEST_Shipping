package pms

import (
	"testing"
)

func TestNormalizeInterval(t *testing.T) {
	t.Parallel()
	_, _, err := normalizeInterval("DAILY", nil)
	if err != nil {
		t.Fatalf("daily: %v", err)
	}
	v := int32(2)
	_, _, err = normalizeInterval("WEEKS", &v)
	if err != nil {
		t.Fatalf("weeks: %v", err)
	}
	_, _, err = normalizeInterval("WEEKS", nil)
	if err == nil {
		t.Fatal("expected error for weeks without value")
	}
}
