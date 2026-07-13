package moderation

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/0TrustCloud/ultimate_db"
)

// Mute strike durations: 1h, 2h, 4h, 8h, 16h, 24h — strike 7+ triggers a ban.
var muteStrikeDurations = []time.Duration{
	time.Hour,
	2 * time.Hour,
	4 * time.Hour,
	8 * time.Hour,
	16 * time.Hour,
	24 * time.Hour,
}

// MuteRecord is a timed suspension after karma drops below the viewer threshold.
type MuteRecord struct {
	User      string    `json:"user"`
	Until     time.Time `json:"until"`
	Strike    int       `json:"strike"`
	Reason    string    `json:"reason,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// MuteStore tracks escalating timed mutes for low-karma users.
type MuteStore struct {
	db     *ultimate_db.DB
	pageID ultimate_db.PageID
}

func NewMuteStore(db *ultimate_db.DB, pageID ultimate_db.PageID) *MuteStore {
	return &MuteStore{db: db, pageID: pageID}
}

func muteKey(user string) []byte {
	return []byte("mute:" + strings.ToLower(strings.TrimSpace(user)))
}

func MuteDurationForStrike(strike int) (time.Duration, bool) {
	if strike <= 0 {
		strike = 1
	}
	if strike > len(muteStrikeDurations) {
		return 0, true
	}
	return muteStrikeDurations[strike-1], false
}

func (m *MuteStore) GetMute(user string) (MuteRecord, bool) {
	user = strings.ToLower(strings.TrimSpace(user))
	if user == "" || m == nil || m.db == nil {
		return MuteRecord{}, false
	}
	txn := m.db.BeginTxn()
	raw, err := m.db.Read(m.pageID, txn, muteKey(user))
	m.db.CommitTxn(txn)
	if err != nil || len(raw) == 0 {
		return MuteRecord{}, false
	}
	var rec MuteRecord
	if json.Unmarshal(raw, &rec) != nil {
		return MuteRecord{User: user}, true
	}
	return rec, true
}

func (m *MuteStore) IsMuted(user string) (bool, time.Time) {
	rec, ok := m.GetMute(user)
	if !ok || rec.Until.IsZero() {
		return false, time.Time{}
	}
	if time.Now().UTC().Before(rec.Until) {
		return true, rec.Until
	}
	return false, rec.Until
}

// ApplyStrike increments the strike counter and sets mute until the escalated duration.
// Returns duration applied and whether the caller should ban the user (strike > 6).
func (m *MuteStore) ApplyStrike(user, reason string) (time.Duration, bool, error) {
	user = strings.ToLower(strings.TrimSpace(user))
	if user == "" {
		return 0, false, fmt.Errorf("invalid user")
	}
	rec, _ := m.GetMute(user)
	rec.User = user
	rec.Strike++
	rec.Reason = strings.TrimSpace(reason)
	rec.CreatedAt = time.Now().UTC()

	dur, shouldBan := MuteDurationForStrike(rec.Strike)
	if shouldBan {
		return 0, true, nil
	}
	rec.Until = rec.CreatedAt.Add(dur)

	raw, err := json.Marshal(rec)
	if err != nil {
		return 0, false, err
	}
	txn := m.db.BeginTxn()
	if err := m.db.Write(m.pageID, txn, muteKey(user), raw, 0); err != nil {
		m.db.CommitTxn(txn)
		return 0, false, err
	}
	m.db.CommitTxn(txn)
	return dur, false, nil
}

func (m *MuteStore) ClearMute(user string) error {
	user = strings.ToLower(strings.TrimSpace(user))
	if user == "" {
		return fmt.Errorf("invalid user")
	}
	txn := m.db.BeginTxn()
	if err := m.db.Write(m.pageID, txn, muteKey(user), nil, time.Nanosecond); err != nil {
		m.db.CommitTxn(txn)
		return err
	}
	m.db.CommitTxn(txn)
	return nil
}

func (m *MuteStore) ListActiveMutes() []MuteRecord {
	now := time.Now().UTC()
	var out []MuteRecord
	txn := m.db.BeginTxn()
	m.db.Scan(m.pageID, txn, []byte("mute:"), func(k, v []byte) bool {
		var rec MuteRecord
		if json.Unmarshal(v, &rec) != nil || rec.User == "" {
			return true
		}
		if !rec.Until.IsZero() && now.Before(rec.Until) {
			out = append(out, rec)
		}
		return true
	})
	m.db.CommitTxn(txn)
	return out
}