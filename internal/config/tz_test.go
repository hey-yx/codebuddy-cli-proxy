package config

import (
	"testing"
)

func TestResolveTimezone(t *testing.T) {
	if got := ResolveTimezone(""); got != DefaultTZ {
		t.Fatalf("empty tz = %v, want DefaultTZ", got)
	}
	if got := ResolveTimezone("   "); got != DefaultTZ {
		t.Fatalf("blank tz = %v, want DefaultTZ", got)
	}
	if got := ResolveTimezone("UTC"); got.String() != "UTC" {
		t.Fatalf("UTC tz = %v, want UTC", got)
	}
	if got := ResolveTimezone("Invalid/Zone_Name"); got != DefaultTZ {
		t.Fatalf("invalid tz = %v, want DefaultTZ", got)
	}
}
