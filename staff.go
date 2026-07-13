package moderation

import (
	"os"
	"strings"
)

const (
	StatusPending  = "pending"
	StatusApproved = "approved"
	StatusRejected = "rejected"
	StatusHidden   = "hidden"
)

// Staff is the moderator, goon, and speaker allow-list for a product app.
type Staff struct {
	Moderators []string
	Goons      []string
	Speakers   []string
}

// ParseUsers reads a comma-separated list from the first non-empty env key (legacy helper).
func ParseUsers(envKeys ...string) Staff {
	for _, key := range envKeys {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return Staff{Moderators: splitUsers(v)}
		}
	}
	return Staff{Moderators: []string{"admin"}}
}

// ParseStaff reads separate moderator, goon, and speaker env keys.
func ParseStaff(moderatorKey, goonKey, speakerKey string) Staff {
	mods := splitUsers(strings.TrimSpace(os.Getenv(moderatorKey)))
	goons := splitUsers(strings.TrimSpace(os.Getenv(goonKey)))
	speakers := splitUsers(strings.TrimSpace(os.Getenv(speakerKey)))
	if len(mods) == 0 && len(goons) == 0 && len(speakers) == 0 {
		return Staff{Moderators: []string{"admin"}}
	}
	return Staff{Moderators: mods, Goons: goons, Speakers: speakers}
}

func splitUsers(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if u := strings.ToLower(strings.TrimSpace(part)); u != "" {
			out = append(out, u)
		}
	}
	return out
}

func (s Staff) IsModerator(user string) bool {
	return containsUser(s.Moderators, user)
}

func (s Staff) IsGoon(user string) bool {
	return containsUser(s.Goons, user) || s.IsModerator(user)
}

func (s Staff) IsSpeaker(user string) bool {
	return containsUser(s.Speakers, user)
}

func (s Staff) IsStaff(user string) bool {
	return s.IsModerator(user) || containsUser(s.Goons, user) || s.IsSpeaker(user)
}

func containsUser(list []string, user string) bool {
	user = strings.ToLower(strings.TrimSpace(user))
	if user == "" {
		return false
	}
	for _, m := range list {
		if strings.EqualFold(m, user) {
			return true
		}
	}
	return false
}

func IsVisibleStatus(status string) bool {
	return status == "" || status == StatusApproved
}