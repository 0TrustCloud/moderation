package moderation

import (
	"testing"
	"time"
)

func TestMuteDurationForStrike(t *testing.T) {
	d, ban := MuteDurationForStrike(1)
	if ban || d != time.Hour {
		t.Fatalf("strike 1: %v ban=%v", d, ban)
	}
	d, ban = MuteDurationForStrike(6)
	if ban || d != 24*time.Hour {
		t.Fatalf("strike 6: %v ban=%v", d, ban)
	}
	_, ban = MuteDurationForStrike(7)
	if !ban {
		t.Fatal("strike 7 should ban")
	}
}