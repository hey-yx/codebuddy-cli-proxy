package store

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestCheckDeviceTokenCollision(t *testing.T) {
	pool, _, _ := newFeederPool(t)
	now := time.Unix(1798704110, 0)
	cache := pool.ensureDeviceTokenCache()
	cache.now = func() time.Time { return now }

	shared := "v3:shared-sealos-1-token-abcdef"

	// First account claims the token cleanly.
	if err := pool.CheckDeviceTokenCollision("6145bab6-uid-a", shared, "feeder:sealos-1"); err != nil {
		t.Fatalf("unexpected collision on first use: %v", err)
	}
	// Same account reusing its own token is allowed.
	if err := pool.CheckDeviceTokenCollision("6145bab6-uid-a", shared, "feeder:sealos-1"); err != nil {
		t.Fatalf("unexpected collision for same uid: %v", err)
	}
	// Different account getting the exact same token from a different feeder must be blocked.
	err := pool.CheckDeviceTokenCollision("653ec78f-uid-b", shared, "feeder:sealos-1-653ec78f-f")
	if !errors.Is(err, ErrDeviceTokenCollision) {
		t.Fatalf("expected ErrDeviceTokenCollision, got %v", err)
	}
	if !strings.Contains(err.Error(), "sha8=") || !strings.Contains(err.Error(), "6145bab6-uid-a") {
		t.Fatalf("expected diagnostic details in error, got %v", err)
	}
	// Different account with a distinct token is allowed.
	if err := pool.CheckDeviceTokenCollision("653ec78f-uid-b", "v3:isolated-factory-token-xyz", "feeder:tdf-mac-factory"); err != nil {
		t.Fatalf("unexpected collision for distinct token: %v", err)
	}
	// Global fallback modes are exempt from collision blocking.
	if err := pool.CheckDeviceTokenCollision("uid-global-1", "v3:global-tok", "pushed_global"); err != nil {
		t.Fatalf("unexpected error for global push 1: %v", err)
	}
	if err := pool.CheckDeviceTokenCollision("uid-global-2", "v3:global-tok", "pushed_global"); err != nil {
		t.Fatalf("unexpected error for global push 2: %v", err)
	}
	// After collision window expires, reassignment is allowed.
	now = now.Add(DeviceTokenCollisionWindow + time.Second)
	if err := pool.CheckDeviceTokenCollision("653ec78f-uid-b", shared, "feeder:sealos-1-653ec78f-f"); err != nil {
		t.Fatalf("expected collision to expire after window, got %v", err)
	}
}
