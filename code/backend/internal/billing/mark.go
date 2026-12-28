package billing

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/bizclock"
)

type paymentOut struct {
	ID        string  `json:"id"`
	Meetup    string  `json:"meetup"`
	Member    *string `json:"member"`
	Name      string  `json:"name"`
	Amount    int64   `json:"amount"`
	Status    string  `json:"status"`
	PaidAt    *string `json:"paid_at"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

// noRows turns a missing row into the 404 the contract gives.
func noRows(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return apikit.NotFound()
	}
	return err
}

func (s *Service) mark(w http.ResponseWriter, r *http.Request) {
	c, ok := s.writer(w, r)
	if !ok {
		return
	}
	var body struct {
		Status *string `json:"status"`
	}
	if e := apikit.Decode(w, r, &body); e != nil {
		apikit.Write(w, r, e)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	out, err := s.markOf(ctx, r.PathValue("id"), c, body.Status)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	reply(w, http.StatusOK, out)
}

func (s *Service) markOf(ctx context.Context, id string, c Caller, status *string) (paymentOut, error) {
	var meetupID string
	if err := s.pool.QueryRow(ctx, `SELECT meetup FROM payments WHERE id = $1`, id).Scan(&meetupID); err != nil {
		return paymentOut{}, noRows(err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return paymentOut{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Lock order is always the meetup, then its payments, so two writers never deadlock.
	m, err := loadMeetup(ctx, tx, meetupID, true)
	if err != nil {
		return paymentOut{}, err
	}
	acc, err := accessOf(ctx, tx, m, c)
	if err != nil {
		return paymentOut{}, err
	}
	if e := authorize(acc, true); e != nil {
		return paymentOut{}, e
	}
	switch {
	case status == nil:
		return paymentOut{}, apikit.Invalid(apikit.Detail{Field: "status", Code: "REQUIRED"})
	case *status != "paid" && *status != "unpaid":
		return paymentOut{}, apikit.Invalid(apikit.Detail{Field: "status", Code: "NOT_ALLOWED_VALUE"})
	}
	var p paymentOut
	var paidAt *time.Time
	var created, updated time.Time
	err = tx.QueryRow(ctx, `
SELECT id, meetup, member, name, amount, status, paid_at, created_at, updated_at
FROM payments WHERE id = $1 FOR UPDATE`, id).Scan(&p.ID, &p.Meetup, &p.Member, &p.Name, &p.Amount, &p.Status, &paidAt, &created, &updated)
	if err != nil {
		return paymentOut{}, noRows(err)
	}
	if p.Member != nil && *p.Member == m.payerOf() && m.PaidBy != nil {
		return paymentOut{}, apikit.E(http.StatusConflict, apikit.CodeConflict, "The person who paid the venue is always paid.", apikit.Detail{Code: "IS_PAYER"})
	}
	err = tx.QueryRow(ctx, `
UPDATE payments SET status = $2::text, paid_at = CASE WHEN $2::text = 'paid' THEN COALESCE(paid_at, $3::timestamptz) END, updated_at = $3::timestamptz
WHERE id = $1 RETURNING status, paid_at, updated_at`, id, *status, bizclock.Now()).Scan(&p.Status, &paidAt, &updated)
	if err != nil {
		return paymentOut{}, err
	}
	if err := restage(ctx, tx, m.ID, "split", "settled"); err != nil {
		return paymentOut{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return paymentOut{}, err
	}
	p.PaidAt = instant(paidAt)
	p.CreatedAt, p.UpdatedAt = *instant(&created), *instant(&updated)
	return p, nil
}

type qrOut struct {
	Payment   string  `json:"payment"`
	Amount    int64   `json:"amount"`
	Memo      string  `json:"memo"`
	PayerName string  `json:"payer_name"`
	Caption   *string `json:"caption"`
	HasBank   bool    `json:"has_bank"`
	Image     *string `json:"image"`
}

// guest is who a personal token names, when one is sent.
type guest struct{ response, meetup string }

func (s *Service) guestOf(ctx context.Context, token string) (guest, error) {
	sum := sha256.Sum256([]byte(token))
	var g guest
	err := s.pool.QueryRow(ctx, `SELECT id, meetup FROM responses WHERE token_hash = $1`, hex.EncodeToString(sum[:])).Scan(&g.response, &g.meetup)
	if errors.Is(err, pgx.ErrNoRows) {
		return g, apikit.Unauthenticated()
	}
	return g, err
}

func (s *Service) qr(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	var c Caller
	var g *guest
	if token := strings.TrimSpace(r.Header.Get(guestHeader)); token != "" {
		one, err := s.guestOf(ctx, token)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		g = &one
	} else {
		var ok bool
		if c, ok = s.member(w, r); !ok {
			return
		}
	}
	out, err := s.qrOf(ctx, r.PathValue("id"), c, g)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	reply(w, http.StatusOK, out)
}

func (s *Service) qrOf(ctx context.Context, id string, c Caller, g *guest) (qrOut, error) {
	var meetupID, name string
	var member, response *string
	var amount int64
	err := s.pool.QueryRow(ctx, `SELECT meetup, member, response, name, amount FROM payments WHERE id = $1`, id).Scan(&meetupID, &member, &response, &name, &amount)
	if err != nil {
		return qrOut{}, noRows(err)
	}
	m, err := loadMeetup(ctx, s.pool, meetupID, false)
	if err != nil {
		return qrOut{}, err
	}
	denied := apikit.E(http.StatusForbidden, apikit.CodeDenied, "That share is not yours.")
	if g != nil {
		if g.meetup != meetupID || response == nil || *response != g.response {
			return qrOut{}, denied
		}
	} else {
		acc, err := accessOf(ctx, s.pool, m, c)
		if err != nil {
			return qrOut{}, err
		}
		if acc == noAccess {
			return qrOut{}, apikit.NotFound()
		}
		if acc != manager {
			mine := member != nil && *member == c.MemberID
			if !mine && response != nil {
				if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM responses WHERE id = $1 AND member = $2)`, *response, c.MemberID).Scan(&mine); err != nil {
					return qrOut{}, err
				}
			}
			if !mine {
				return qrOut{}, denied
			}
		}
	}
	if member != nil && *member == m.payerOf() {
		return qrOut{}, apikit.E(http.StatusConflict, apikit.CodeConflict, "The person who paid the venue owes nothing.", apikit.Detail{Code: "IS_PAYER"})
	}
	bank, err := s.bankOf(ctx, m.payerOf())
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return qrOut{}, err
	}
	memo := memoFor(m.Name, name)
	out := qrOut{Payment: id, Amount: amount, Memo: memo, PayerName: bank.MemberName}
	if !bank.Complete() {
		return out, nil
	}
	image, err := pngDataURL(payload(bank.BIN, bank.AccountNo, amount, memo))
	if err != nil {
		return qrOut{}, err
	}
	caption := bank.Holder + ", " + bank.BankName
	out.HasBank, out.Caption, out.Image = true, &caption, &image
	return out, nil
}

// MyPayment is the invite page's "What you owe": the guest's share and who it goes to.
type MyPayment struct {
	ID        string `json:"id"`
	Amount    int64  `json:"amount"`
	Status    string `json:"status"`
	PayerName string `json:"payer_name"`
	HasBank   bool   `json:"has_bank"`
}

// MePayment is the share of one person of a meetup — a guest by their response,
// a member by their account or their own answer — or nil when they hold none.
// The invite route puts it in `me.payment`; no bank detail leaves here.
func (s *Service) MePayment(ctx context.Context, meetupID, responseID, memberID string) (*MyPayment, error) {
	var out MyPayment
	var payer string
	err := s.pool.QueryRow(ctx, `
SELECT p.id, p.amount, p.status, COALESCE(mt.paid_by, mt.organizer)
FROM payments p JOIN meetups mt ON mt.id = p.meetup
WHERE p.meetup = $1 AND (
      (NULLIF($2::text, '') IS NOT NULL AND p.response = $2::text)
   OR (NULLIF($3::text, '') IS NOT NULL AND (p.member = $3::text
       OR p.response IN (SELECT id FROM responses WHERE meetup = $1 AND member = $3::text))))
ORDER BY p.position, p.id LIMIT 1`, meetupID, responseID, memberID).Scan(&out.ID, &out.Amount, &out.Status, &payer)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil //nolint:nilnil // no payment is an answer, not a failure
	}
	if err != nil {
		return nil, err
	}
	bank, err := s.bankOf(ctx, payer)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	out.PayerName, out.HasBank = bank.MemberName, bank.Complete()
	return &out, nil
}
