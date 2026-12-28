package billing

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/bizclock"
)

type personOut struct {
	PersonKey     string  `json:"person_key"`
	Name          string  `json:"name"`
	Member        *string `json:"member"`
	OrderedAmount int64   `json:"ordered_amount"`
	Share         int64   `json:"share"`
	Payment       *string `json:"payment"`
	Status        *string `json:"status"`
	PaidAt        *string `json:"paid_at"`
	IsPayer       bool    `json:"is_payer"`
}

type payerOut struct {
	Member  string `json:"member"`
	Name    string `json:"name"`
	HasBank bool   `json:"has_bank"`
}

type billOut struct {
	MeetupID       string      `json:"meetup_id"`
	Stage          string      `json:"stage"`
	HasOrders      bool        `json:"has_orders"`
	IsSaved        bool        `json:"is_saved"`
	BillTotal      int64       `json:"bill_total"`
	BillShipping   int64       `json:"bill_shipping"`
	BillDiscount   int64       `json:"bill_discount"`
	BillTip        int64       `json:"bill_tip"`
	SplitMode      string      `json:"split_mode"`
	PaidBy         *string     `json:"paid_by"`
	Payer          payerOut    `json:"payer"`
	GrandTotal     int64       `json:"grand_total"`
	PaidSoFar      int64       `json:"paid_so_far"`
	StillToCollect int64       `json:"still_to_collect"`
	PeoplePaid     int         `json:"people_paid"`
	PeopleTotal    int         `json:"people_total"`
	People         []personOut `json:"people"`
}

type previewOut struct {
	GrandTotal int64       `json:"grand_total"`
	Assigned   int64       `json:"assigned"`
	Unassigned int64       `json:"unassigned"`
	Payer      payerOut    `json:"payer"`
	People     []personOut `json:"people"`
}

func personRow(p *person, share int64, payerKey string) personOut {
	o := personOut{PersonKey: p.Key, Name: p.Name, Member: p.Member, OrderedAmount: p.Weight, Share: share, IsPayer: p.Key == payerKey}
	if p.Pay != nil {
		id, status := p.Pay.ID, p.Pay.Status
		o.Payment, o.Status, o.PaidAt = &id, &status, instant(p.Pay.PaidAt)
	}
	return o
}

func (s *Service) payerFor(ctx context.Context, memberID, name string) (payerOut, error) {
	has, err := s.hasBank(ctx, memberID)
	return payerOut{Member: memberID, Name: name, HasBank: has}, err
}

// render is the page's data for the stored state of a meetup. The organizer
// and an Admin get every row; anybody else gets their own row and every figure.
func (s *Service) render(ctx context.Context, q querier, m meetupRow, acc access, viewer string) (billOut, error) {
	payerID := m.payerOf()
	name, err := memberName(ctx, q, payerID)
	if err != nil {
		return billOut{}, err
	}
	people, hasOrders, err := collect(ctx, q, m.ID, payerID, name, false)
	if err != nil {
		return billOut{}, err
	}
	payer, err := s.payerFor(ctx, payerID, name)
	if err != nil {
		return billOut{}, err
	}
	payerKey := "member:" + payerID
	saved := m.PaidBy != nil
	live := map[string]int64{}
	if m.Mode != ModeCustom {
		if shares, err := Split(m.Bill, m.Mode, payerKey, weights(people), nil); err == nil {
			live = shares
		}
	}
	out := billOut{
		MeetupID: m.ID, Stage: m.Status, HasOrders: hasOrders, IsSaved: saved,
		BillTotal: m.Bill.Total, BillShipping: m.Bill.Shipping, BillDiscount: m.Bill.Discount, BillTip: m.Bill.Tip,
		SplitMode: m.Mode, PaidBy: m.PaidBy, Payer: payer, GrandTotal: m.Bill.Grand(),
		PeopleTotal: len(people), People: []personOut{},
	}
	for _, p := range people {
		share := live[p.Key]
		if saved && p.Pay != nil {
			share = p.Pay.Amount
		}
		if saved && p.Pay != nil && p.Pay.Status == "paid" {
			out.PeoplePaid++
			out.PaidSoFar += share
		}
		if acc == manager || (p.Member != nil && *p.Member == viewer) {
			out.People = append(out.People, personRow(p, share, payerKey))
		}
	}
	out.StillToCollect = max(0, out.GrandTotal-out.PaidSoFar)
	return out, nil
}

func (s *Service) getBill(w http.ResponseWriter, r *http.Request) {
	c, ok := s.member(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	m, err := loadMeetup(ctx, s.pool, r.PathValue("id"), false)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	acc, err := accessOf(ctx, s.pool, m, c)
	if err == nil && acc == noAccess {
		err = apikit.NotFound()
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out, err := s.render(ctx, s.pool, m, acc, c.MemberID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	reply(w, http.StatusOK, out)
}

type shareIn struct {
	PersonKey *string `json:"person_key"`
	Amount    *int64  `json:"amount"`
}

// billBody is what the split previews take; the save adds one more field.
type billBody struct {
	BillTotal    *int64    `json:"bill_total"`
	BillShipping *int64    `json:"bill_shipping"`
	BillDiscount *int64    `json:"bill_discount"`
	BillTip      *int64    `json:"bill_tip"`
	SplitMode    *string   `json:"split_mode"`
	PaidBy       *string   `json:"paid_by"`
	Shares       []shareIn `json:"shares"`
}

// saveBody repeats billBody's fields instead of embedding it: encoding/json
// names a wrong-typed field of an embedded struct "billBody.bill_total".
type saveBody struct {
	BillTotal          *int64    `json:"bill_total"`
	BillShipping       *int64    `json:"bill_shipping"`
	BillDiscount       *int64    `json:"bill_discount"`
	BillTip            *int64    `json:"bill_tip"`
	SplitMode          *string   `json:"split_mode"`
	PaidBy             *string   `json:"paid_by"`
	Shares             []shareIn `json:"shares"`
	ConfirmPaidChanges bool      `json:"confirm_paid_changes"`
}

func (b saveBody) bill() billBody {
	return billBody{BillTotal: b.BillTotal, BillShipping: b.BillShipping, BillDiscount: b.BillDiscount, BillTip: b.BillTip, SplitMode: b.SplitMode, PaidBy: b.PaidBy, Shares: b.Shares}
}

type draft struct {
	Bill   Bill
	Mode   string
	Payer  string
	Shares []shareIn
}

// check is the shape of the body: every field present and in range.
func (b billBody) check() (draft, []apikit.Detail) {
	var ds []apikit.Detail
	money := func(field string, v *int64) int64 {
		switch {
		case v == nil:
			ds = append(ds, apikit.Detail{Field: field, Code: "REQUIRED"})
		case *v < 0 || *v > maxMoney:
			ds = append(ds, apikit.Detail{Field: field, Code: "OUT_OF_RANGE"})
		default:
			return *v
		}
		return 0
	}
	d := draft{Shares: b.Shares}
	d.Bill.Total = money("bill_total", b.BillTotal)
	d.Bill.Shipping = money("bill_shipping", b.BillShipping)
	d.Bill.Discount = money("bill_discount", b.BillDiscount)
	d.Bill.Tip = money("bill_tip", b.BillTip)
	switch {
	case b.SplitMode == nil:
		ds = append(ds, apikit.Detail{Field: "split_mode", Code: "REQUIRED"})
	case *b.SplitMode != ModeByOrder && *b.SplitMode != ModeEqual && *b.SplitMode != ModeCustom:
		ds = append(ds, apikit.Detail{Field: "split_mode", Code: "NOT_ALLOWED_VALUE"})
	default:
		d.Mode = *b.SplitMode
	}
	if b.PaidBy == nil || *b.PaidBy == "" {
		ds = append(ds, apikit.Detail{Field: "paid_by", Code: "REQUIRED"})
	} else {
		d.Payer = *b.PaidBy
	}
	if len(b.Shares) > maxShares {
		ds = append(ds, apikit.Detail{Field: "shares", Code: "TOO_MANY"})
	}
	return d, ds
}

func stageRefused(hasOrders bool) *apikit.Error {
	msg := "Orders are not open for this meetup yet."
	if !hasOrders {
		msg = "Nobody has ordered yet, so there is nothing to split."
	}
	return apikit.E(http.StatusConflict, apikit.CodeConflict, msg, apikit.Detail{Code: "STAGE_NOT_ALLOWED", Message: msg})
}

// typedShares reads the organizer's custom amounts against the people of the
// split. A person left out counts as 0 unless strict, where they are missing.
func typedShares(people []*person, in []shareIn, strict bool) (map[string]int64, []apikit.Detail) {
	known := make(map[string]bool, len(people))
	for _, p := range people {
		known[p.Key] = true
	}
	out := make(map[string]int64, len(in))
	seen := map[string]bool{}
	var ds []apikit.Detail
	add := func(code string) {
		for _, d := range ds {
			if d.Code == code {
				return
			}
		}
		ds = append(ds, apikit.Detail{Field: "shares", Code: code})
	}
	for _, e := range in {
		switch {
		case e.PersonKey == nil || e.Amount == nil:
			add("REQUIRED")
		case seen[*e.PersonKey]:
			add("DUPLICATE")
		case !known[*e.PersonKey]:
			add("SHARES_MISMATCH")
		case *e.Amount < 0 || *e.Amount > maxMoney:
			add("OUT_OF_RANGE")
		default:
			seen[*e.PersonKey] = true
			out[*e.PersonKey] = *e.Amount
		}
	}
	if strict && len(seen) != len(known) {
		add("SHARES_MISMATCH")
	}
	return out, ds
}

// plan is a draft worked out against the stored orders and payment rows.
type plan struct {
	draft
	Payer     string
	PayerName string
	People    []*person
	Shares    map[string]int64
}

func (s *Service) plan(ctx context.Context, q querier, m meetupRow, d draft, lock, strict bool) (*plan, error) {
	name, err := memberName(ctx, q, d.Payer)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apikit.Invalid(apikit.Detail{Field: "paid_by", Code: "REF_NOT_FOUND"})
	}
	if err != nil {
		return nil, err
	}
	if m.Status != "ordering" && m.Status != "split" && m.Status != "settled" {
		return nil, stageRefused(true)
	}
	people, hasOrders, err := collect(ctx, q, m.ID, d.Payer, name, lock)
	if err != nil {
		return nil, err
	}
	held := false
	for _, p := range people {
		held = held || p.Pay != nil
	}
	if !hasOrders && !held {
		return nil, stageRefused(false)
	}
	var typed map[string]int64
	if d.Mode == ModeCustom {
		var ds []apikit.Detail
		if typed, ds = typedShares(people, d.Shares, strict); len(ds) > 0 {
			return nil, apikit.Invalid(ds...)
		}
	}
	payerKey := "member:" + d.Payer
	shares, err := Split(d.Bill, d.Mode, payerKey, weights(people), typed)
	if errors.Is(err, ErrNoWeight) {
		return nil, apikit.Invalid(apikit.Detail{Field: "split_mode", Code: "NOT_ALLOWED_VALUE"})
	}
	if err != nil {
		return nil, err
	}
	if strict && d.Mode == ModeCustom {
		var sum int64
		for _, v := range shares {
			sum += v
		}
		if sum != d.Bill.Grand() {
			return nil, apikit.Invalid(apikit.Detail{Field: "shares", Code: "SHARES_MISMATCH"})
		}
	}
	return &plan{draft: d, Payer: d.Payer, PayerName: name, People: people, Shares: shares}, nil
}

func (s *Service) preview(w http.ResponseWriter, r *http.Request) {
	c, ok := s.writer(w, r)
	if !ok {
		return
	}
	var body billBody
	if e := apikit.Decode(w, r, &body); e != nil {
		apikit.Write(w, r, e)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	out, err := s.previewOf(ctx, r.PathValue("id"), c, body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	reply(w, http.StatusOK, out)
}

func (s *Service) previewOf(ctx context.Context, id string, c Caller, body billBody) (previewOut, error) {
	m, err := loadMeetup(ctx, s.pool, id, false)
	if err != nil {
		return previewOut{}, err
	}
	acc, err := accessOf(ctx, s.pool, m, c)
	if err != nil {
		return previewOut{}, err
	}
	if e := authorize(acc, true); e != nil {
		return previewOut{}, e
	}
	d, ds := body.check()
	if len(ds) > 0 {
		return previewOut{}, apikit.Invalid(ds...)
	}
	pl, err := s.plan(ctx, s.pool, m, d, false, false)
	if err != nil {
		return previewOut{}, err
	}
	payer, err := s.payerFor(ctx, pl.Payer, pl.PayerName)
	if err != nil {
		return previewOut{}, err
	}
	out := previewOut{GrandTotal: d.Bill.Grand(), Payer: payer, People: []personOut{}}
	payerKey := "member:" + pl.Payer
	for _, p := range pl.People {
		out.Assigned += pl.Shares[p.Key]
		out.People = append(out.People, personRow(p, pl.Shares[p.Key], payerKey))
	}
	out.Unassigned = out.GrandTotal - out.Assigned
	return out, nil
}

// paidChanges names the people whose paid share a save would change: a paid
// row (not the new payer's) whose amount differs, or the previous payer, whose
// row stops being paid when somebody else paid the venue.
func paidChanges(pl *plan, m meetupRow) []apikit.Detail {
	oldKey, newKey := "", "member:"+pl.Payer
	if m.PaidBy != nil {
		oldKey = "member:" + *m.PaidBy
	}
	var ds []apikit.Detail
	for _, p := range pl.People {
		if p.Pay == nil || p.Key == newKey || p.Pay.Status != "paid" {
			continue
		}
		if pl.Shares[p.Key] != p.Pay.Amount || p.Key == oldKey {
			ds = append(ds, apikit.Detail{Field: p.Key, Code: "PAID_SHARES_WOULD_CHANGE"})
		}
	}
	return ds
}

// apply stores the shares: the payer's row is paid at once, the previous
// payer's row is unpaid, every other existing row keeps its mark and its time.
func apply(ctx context.Context, q querier, m meetupRow, pl *plan) error {
	now := bizclock.Now()
	oldKey, newKey := "", "member:"+pl.Payer
	if m.PaidBy != nil {
		oldKey = "member:" + *m.PaidBy
	}
	for _, p := range pl.People {
		share := pl.Shares[p.Key]
		isPayer := p.Key == newKey
		if p.Pay != nil {
			status := p.Pay.Status
			switch {
			case isPayer:
				status = "paid"
			case p.Key == oldKey:
				status = "unpaid"
			}
			if _, err := q.Exec(ctx, `
UPDATE payments SET amount = $2, status = $3::text,
    paid_at = CASE WHEN $3::text = 'paid' THEN COALESCE(paid_at, $4::timestamptz) END, updated_at = $4::timestamptz
WHERE id = $1`, p.Pay.ID, share, status, now); err != nil {
				return err
			}
			continue
		}
		status := "unpaid"
		if isPayer {
			status = "paid"
		}
		var response *string
		if p.Member == nil {
			response = p.Response
		}
		if _, err := q.Exec(ctx, `
INSERT INTO payments (position, meetup, member, response, name, amount, status, paid_at)
SELECT COALESCE(MAX(position) + 1, 0), $1::text, $2::text, $3::text, $4::text, $5::bigint, $6::text, CASE WHEN $6::text = 'paid' THEN $7::timestamptz END FROM payments`,
			m.ID, p.Member, response, p.Name, share, status, now); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) save(w http.ResponseWriter, r *http.Request) {
	c, ok := s.writer(w, r)
	if !ok {
		return
	}
	var body saveBody
	if e := apikit.Decode(w, r, &body); e != nil {
		apikit.Write(w, r, e)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	out, err := s.saveOf(ctx, r.PathValue("id"), c, body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	reply(w, http.StatusOK, out)
}

func (s *Service) saveOf(ctx context.Context, id string, c Caller, body saveBody) (billOut, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return billOut{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	m, err := loadMeetup(ctx, tx, id, true)
	if err != nil {
		return billOut{}, err
	}
	acc, err := accessOf(ctx, tx, m, c)
	if err != nil {
		return billOut{}, err
	}
	if e := authorize(acc, true); e != nil {
		return billOut{}, e
	}
	d, ds := body.bill().check()
	if len(ds) == 0 && d.Bill.Grand() == 0 {
		ds = append(ds, apikit.Detail{Field: "bill_total", Code: "OUT_OF_RANGE"})
	}
	if len(ds) > 0 {
		return billOut{}, apikit.Invalid(ds...)
	}
	pl, err := s.plan(ctx, tx, m, d, true, true)
	if err != nil {
		return billOut{}, err
	}
	if changes := paidChanges(pl, m); len(changes) > 0 && !body.ConfirmPaidChanges {
		return billOut{}, apikit.E(http.StatusConflict, apikit.CodeConflict, "Some people have already paid and their share would change.", changes...)
	}
	var sum int64
	for _, v := range pl.Shares {
		sum += v
	}
	if sum != d.Bill.Grand() {
		return billOut{}, errors.New("billing: the shares do not add up to the grand total")
	}
	if _, err := tx.Exec(ctx, `
UPDATE meetups SET bill_total = $2, bill_shipping = $3, bill_discount = $4, bill_tip = $5, split_mode = $6, paid_by = $7, updated_at = $8::timestamptz
WHERE id = $1`, m.ID, d.Bill.Total, d.Bill.Shipping, d.Bill.Discount, d.Bill.Tip, d.Mode, d.Payer, bizclock.Now()); err != nil {
		return billOut{}, err
	}
	if err := apply(ctx, tx, m, pl); err != nil {
		return billOut{}, err
	}
	if err := restage(ctx, tx, m.ID, "ordering", "split", "settled"); err != nil {
		return billOut{}, err
	}
	fresh, err := loadMeetup(ctx, tx, id, false)
	if err != nil {
		return billOut{}, err
	}
	out, err := s.render(ctx, tx, fresh, manager, c.MemberID)
	if err != nil {
		return billOut{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return billOut{}, err
	}
	return out, nil
}
