package timeutil

import (
	"testing"
	"time"
)

func TestUnixSeconds(t *testing.T) {
	when := time.Unix(1710000000, 999)
	if got := UnixSeconds(when); got != 1710000000 {
		t.Fatalf("UnixSeconds()=%d want 1710000000", got)
	}
}

func TestExpireAfterDays(t *testing.T) {
	now := time.Unix(1710000000, 0)
	got := ExpireAfterDays(now, 7)
	if got.Sub(now) != 7*24*time.Hour {
		t.Fatalf("unexpected expiry duration: %s", got.Sub(now))
	}
}
