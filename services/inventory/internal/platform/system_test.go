package platform

import (
	"regexp"
	"testing"
)

func TestUUIDGenerator(t *testing.T) {
	value := (UUIDGenerator{}).New()
	pattern := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	if !pattern.MatchString(value) {
		t.Fatalf("New() = %q, want UUID v4", value)
	}
}
