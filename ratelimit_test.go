package moderation

import (
	"testing"
	"time"
)

func TestLimiterBlocksBurst(t *testing.T) {
	lim := NewLimiter(3, time.Minute)
	for i := 0; i < 3; i++ {
		if !lim.Allow("alice") {
			t.Fatalf("request %d should pass", i+1)
		}
	}
	if lim.Allow("alice") {
		t.Fatal("fourth request should be blocked")
	}
	if !lim.Allow("bob") {
		t.Fatal("different user should not be blocked")
	}
}