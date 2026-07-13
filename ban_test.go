package moderation

import "testing"

func TestStaffRoles(t *testing.T) {
	staff := Staff{Moderators: []string{"mod1"}, Goons: []string{"goon1"}}
	if !staff.IsModerator("mod1") {
		t.Fatal("mod1 should be moderator")
	}
	if staff.IsModerator("goon1") {
		t.Fatal("goon1 should not be moderator")
	}
	if !staff.IsGoon("goon1") {
		t.Fatal("goon1 should be goon")
	}
	if !staff.IsGoon("mod1") {
		t.Fatal("moderators should count as goons")
	}
	staff.Speakers = []string{"spk1"}
	if !staff.IsSpeaker("spk1") {
		t.Fatal("spk1 should be speaker")
	}
}

func TestIsVisibleStatus(t *testing.T) {
	if !IsVisibleStatus(StatusApproved) || !IsVisibleStatus("") {
		t.Fatal("approved should be visible")
	}
	if IsVisibleStatus(StatusPending) || IsVisibleStatus(StatusHidden) {
		t.Fatal("pending/hidden should not be visible")
	}
}