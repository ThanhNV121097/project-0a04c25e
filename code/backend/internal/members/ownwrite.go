package members

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/bizclock"
)

const (
	maxAccountNo = 19
	maxImage     = 500
)

// Guard wraps the whole mux. It does two things for /v1/members:
//   - every answer there is no-store and Vary: Cookie, because the same URL
//     returns different fields to different callers;
//   - PUT /v1/members/{id} by a signed-in non-Admin is handled here, because
//     the generic collection write is Admin-only. A caller with no session and
//     an Admin go on to the generic handler, which answers 401 and writes.
func (s *Service) Guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rest, ok := strings.CutPrefix(r.URL.Path, "/v1/members")
		if !ok || (rest != "" && rest[0] != '/') {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Add("Vary", "Cookie")
		id := strings.TrimPrefix(rest, "/")
		if r.Method != http.MethodPut || id == "" || strings.Contains(id, "/") {
			next.ServeHTTP(w, r)
			return
		}
		// The session is asked before the body is read.
		who, err := s.Identify(r)
		if err != nil {
			failed(w, r, err)
			return
		}
		if who.MemberID == "" || who.Admin() {
			next.ServeHTTP(w, r)
			return
		}
		s.ownWrite(w, r, id, who)
	})
}

// The keys a member may set on their own record; the rest of a loaded record
// sent back whole is checked or dropped by ownWrite.
var (
	discarded = map[string]bool{"created_at": true, "updated_at": true, "_source": true}
	echoed    = map[string]bool{"email": true, "joined": true}
	writable  = map[string]bool{"name": true, "avatar": true, "reminder_channel": true, "bank_bin": true, "account_no": true, "account_name": true}
)

type memberRow struct {
	ID, Name, Email, ReminderChannel, Joined string
	Avatar, BankBin, AccountNo, AccountName  *string
	Source                                   *string
	Created, Updated                         time.Time
}

func (s *Service) ownWrite(w http.ResponseWriter, r *http.Request, id string, who Identity) {
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	if who.MemberID != id {
		// 404 hides a record that does not exist; 403 is for one that does.
		var exists bool
		if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM members WHERE id = $1)`, id).Scan(&exists); err != nil {
			failed(w, r, err)
			return
		}
		if !exists {
			apikit.Write(w, r, apikit.NotFound())
			return
		}
		apikit.Write(w, r, apikit.E(http.StatusForbidden, apikit.CodeDenied, "You can only change your own profile."))
		return
	}
	var body map[string]json.RawMessage
	if e := readJSON(w, r, &body); e != nil {
		apikit.Write(w, r, e)
		return
	}
	var rec map[string]any
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var m memberRow
		err := tx.QueryRow(ctx, `
SELECT id, name, email, reminder_channel, joined, avatar, bank_bin, account_no, account_name, source, created_at
FROM members WHERE id = $1 FOR UPDATE`, id).
			Scan(&m.ID, &m.Name, &m.Email, &m.ReminderChannel, &m.Joined, &m.Avatar, &m.BankBin, &m.AccountNo, &m.AccountName, &m.Source, &m.Created)
		if err != nil {
			return err
		}
		if e := apply(ctx, tx, &m, id, body); e != nil {
			return e
		}
		if err := tx.QueryRow(ctx, `
UPDATE members SET name = $2, avatar = $3, reminder_channel = $4, bank_bin = $5, account_no = $6, account_name = $7, updated_at = now()
WHERE id = $1 RETURNING updated_at`,
			id, m.Name, m.Avatar, m.ReminderChannel, m.BankBin, m.AccountNo, m.AccountName).Scan(&m.Updated); err != nil {
			return err
		}
		rec = m.record()
		return nil
	})
	if err != nil {
		failed(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, rec)
}

// record is the member as the generic routes write it, private fields included:
// the caller is its owner.
func (m *memberRow) record() map[string]any {
	wire := func(t time.Time) string { return t.In(bizclock.Zone()).Format(time.RFC3339) }
	rec := map[string]any{
		"id": m.ID, "created_at": wire(m.Created), "updated_at": wire(m.Updated),
		"name": m.Name, "email": m.Email, "avatar": m.Avatar, "reminder_channel": m.ReminderChannel, "joined": m.Joined,
		"bank_bin": m.BankBin, "account_no": m.AccountNo, "account_name": m.AccountName,
	}
	if m.Source != nil {
		rec["_source"] = *m.Source
	}
	return rec
}

// text reads a JSON string (trimmed) or null; ok is false for any other type.
func text(raw json.RawMessage) (s string, ok bool) {
	if string(bytes.TrimSpace(raw)) == "null" {
		return "", true
	}
	if json.Unmarshal(raw, &s) != nil {
		return "", false
	}
	return strings.TrimSpace(s), true
}

func orNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// apply checks body against the member's own-write rules and merges it into m:
// an omitted key is unchanged, null or "" clears what may be cleared.
// Problems come back in the order the contract gives them: a key the contract
// does not define (422), then a changed email or joined (403), then values.
func apply(ctx context.Context, q querier, m *memberRow, id string, body map[string]json.RawMessage) *apikit.Error {
	keys := make([]string, 0, len(body))
	for k := range body {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var details []apikit.Detail
	for _, k := range keys {
		switch {
		case k == "id":
			if v, ok := text(body[k]); !ok || v != id {
				details = append(details, detail("id", "NOT_ALLOWED_VALUE", "Must be the id in the address."))
			}
		case writable[k], echoed[k], discarded[k]:
		default:
			details = append(details, detail(k, "UNKNOWN_FIELD", "This is not a field you can set."))
		}
	}
	if len(details) > 0 {
		return invalid(details)
	}

	for _, k := range keys {
		if !echoed[k] {
			continue
		}
		stored := m.Email
		if k == "joined" {
			stored = m.Joined
		}
		if v, ok := text(body[k]); !ok || v != stored {
			return apikit.E(http.StatusForbidden, apikit.CodeDenied, "You cannot change your "+k+" here.",
				detail(k, "NOT_ALLOWED_VALUE", "You cannot change this here."))
		}
	}

	for _, k := range keys {
		if !writable[k] {
			continue
		}
		v, ok := text(body[k])
		if !ok {
			details = append(details, detail(k, "INVALID_TYPE", "Must be text."))
			continue
		}
		d, err := set(ctx, q, m, k, v)
		if err != nil {
			return apikit.Classify(err)
		}
		if d != nil {
			details = append(details, *d)
		}
	}
	if len(details) > 0 {
		return invalid(details)
	}
	return nil
}

// set puts one validated value on m. A rule broken is a Detail; only a failed
// query is an error.
func set(ctx context.Context, q querier, m *memberRow, key, v string) (*apikit.Detail, error) {
	bad := func(code, msg string) (*apikit.Detail, error) {
		d := detail(key, code, msg)
		return &d, nil
	}
	switch key {
	case "name":
		switch {
		case v == "":
			return bad("REQUIRED", "Enter your name.")
		case utf8.RuneCountInString(v) > maxName:
			d := tooLong(key, maxName)
			return &d, nil
		}
		m.Name = v
	case "reminder_channel":
		if v != "email" && v != "zalo" {
			return bad("NOT_ALLOWED_VALUE", "Choose email or zalo.")
		}
		m.ReminderChannel = v
	case "avatar":
		web := strings.HasPrefix(v, "http://") || strings.HasPrefix(v, "https://")
		local := strings.HasPrefix(v, "/") && !strings.HasPrefix(v, "//")
		if v != "" && (utf8.RuneCountInString(v) > maxImage || !(web || local)) {
			return bad("INVALID_FORMAT", "Must be an http(s) address or a path starting with /.")
		}
		m.Avatar = orNil(v)
	case "bank_bin":
		if v != "" {
			var exists bool
			if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM banks WHERE id = $1)`, v).Scan(&exists); err != nil {
				return nil, err
			}
			if !exists {
				return bad("REF_NOT_FOUND", "No such bank.")
			}
		}
		m.BankBin = orNil(v)
	case "account_no":
		for i := 0; i < len(v); i++ {
			if v[i] < '0' || v[i] > '9' {
				return bad("INVALID_FORMAT", "Digits only.")
			}
		}
		if len(v) > maxAccountNo {
			d := tooLong(key, maxAccountNo)
			return &d, nil
		}
		m.AccountNo = orNil(v)
	case "account_name":
		if utf8.RuneCountInString(v) > maxName {
			d := tooLong(key, maxName)
			return &d, nil
		}
		m.AccountName = orNil(v)
	}
	return nil, nil
}
