package moderation

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/0TrustCloud/ultimate_db"
)

// BanRecord is persisted when a moderator suspends an account.
type BanRecord struct {
	User      string    `json:"user"`
	By        string    `json:"by"`
	Reason    string    `json:"reason,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// BanStore tracks suspended users for a product service.
type BanStore struct {
	db     *ultimate_db.DB
	pageID ultimate_db.PageID
}

func NewBanStore(db *ultimate_db.DB, pageID ultimate_db.PageID) *BanStore {
	return &BanStore{db: db, pageID: pageID}
}

func banKey(user string) []byte {
	return []byte("ban:" + strings.ToLower(strings.TrimSpace(user)))
}

func (b *BanStore) IsBanned(user string) bool {
	user = strings.ToLower(strings.TrimSpace(user))
	if user == "" || b == nil || b.db == nil {
		return false
	}
	txn := b.db.BeginTxn()
	raw, err := b.db.Read(b.pageID, txn, banKey(user))
	b.db.CommitTxn(txn)
	return err == nil && len(raw) > 0
}

func (b *BanStore) GetBan(user string) (BanRecord, bool) {
	user = strings.ToLower(strings.TrimSpace(user))
	txn := b.db.BeginTxn()
	raw, err := b.db.Read(b.pageID, txn, banKey(user))
	b.db.CommitTxn(txn)
	if err != nil || len(raw) == 0 {
		return BanRecord{}, false
	}
	var rec BanRecord
	if json.Unmarshal(raw, &rec) != nil {
		return BanRecord{User: user}, true
	}
	return rec, true
}

func (b *BanStore) BanUser(user, actor, reason string) error {
	user = strings.ToLower(strings.TrimSpace(user))
	actor = strings.TrimSpace(actor)
	if user == "" {
		return fmt.Errorf("invalid user")
	}
	if strings.EqualFold(user, actor) {
		return fmt.Errorf("cannot ban yourself")
	}
	rec := BanRecord{
		User:      user,
		By:        actor,
		Reason:    strings.TrimSpace(reason),
		CreatedAt: time.Now().UTC(),
	}
	raw, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	txn := b.db.BeginTxn()
	if err := b.db.Write(b.pageID, txn, banKey(user), raw, 0); err != nil {
		b.db.CommitTxn(txn)
		return err
	}
	b.db.CommitTxn(txn)
	return nil
}

func (b *BanStore) UnbanUser(user string) error {
	user = strings.ToLower(strings.TrimSpace(user))
	if user == "" {
		return fmt.Errorf("invalid user")
	}
	txn := b.db.BeginTxn()
	if err := b.db.Write(b.pageID, txn, banKey(user), nil, time.Nanosecond); err != nil {
		b.db.CommitTxn(txn)
		return err
	}
	b.db.CommitTxn(txn)
	return nil
}

func (b *BanStore) ListBannedUsers() []BanRecord {
	var out []BanRecord
	txn := b.db.BeginTxn()
	b.db.Scan(b.pageID, txn, []byte("ban:"), func(k, v []byte) bool {
		var rec BanRecord
		if json.Unmarshal(v, &rec) == nil && rec.User != "" {
			out = append(out, rec)
			return true
		}
		user := strings.TrimPrefix(string(k), "ban:")
		if user != "" {
			out = append(out, BanRecord{User: user})
		}
		return true
	})
	b.db.CommitTxn(txn)
	sort.Slice(out, func(i, j int) bool { return out[i].User < out[j].User })
	return out
}