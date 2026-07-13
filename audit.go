package moderation

import (
	"encoding/json"
	"sort"
	"time"

	"github.com/0TrustCloud/ultimate_db"
)

// AuditEntry records a moderator action.
type AuditEntry struct {
	ID        string    `json:"id"`
	Actor     string    `json:"actor"`
	Action    string    `json:"action"`
	Target    string    `json:"target,omitempty"`
	Detail    string    `json:"detail,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// AuditLog stores recent moderation actions.
type AuditLog struct {
	db     *ultimate_db.DB
	pageID ultimate_db.PageID
}

func NewAuditLog(db *ultimate_db.DB, pageID ultimate_db.PageID) *AuditLog {
	return &AuditLog{db: db, pageID: pageID}
}

func (a *AuditLog) Record(actor, action, target, detail string) error {
	if a == nil || a.db == nil {
		return nil
	}
	entry := AuditEntry{
		ID:        "aud_" + time.Now().UTC().Format("20060102150405.000000000"),
		Actor:     actor,
		Action:    action,
		Target:    target,
		Detail:    detail,
		CreatedAt: time.Now().UTC(),
	}
	raw, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	txn := a.db.BeginTxn()
	if err := a.db.Write(a.pageID, txn, []byte("audit:"+entry.ID), raw, 0); err != nil {
		a.db.CommitTxn(txn)
		return err
	}
	a.db.CommitTxn(txn)
	return nil
}

func (a *AuditLog) Recent(limit int) []AuditEntry {
	if a == nil || a.db == nil {
		return nil
	}
	if limit <= 0 {
		limit = 50
	}
	var out []AuditEntry
	txn := a.db.BeginTxn()
	a.db.Scan(a.pageID, txn, []byte("audit:"), func(_, v []byte) bool {
		var entry AuditEntry
		if json.Unmarshal(v, &entry) == nil {
			out = append(out, entry)
		}
		return true
	})
	a.db.CommitTxn(txn)
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}