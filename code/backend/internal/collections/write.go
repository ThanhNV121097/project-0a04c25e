package collections

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base32"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/ratelimit"
)

type op int

const (
	opCreate op = iota
	opUpdate
)

// discarded are keys a client may send back whole (saveRecord sends the record it
// loaded) and that never reach a column.
var discarded = map[string]bool{
	"id": true, "created_at": true, "updated_at": true, "_source": true,
	"organizer_name": true, "venue_name": true, "venue_area": true, "counts": true,
}

// constraintFields names the field of a constraint whose name does not say it.
func constraintFields(name string) (string, bool) {
	switch name {
	case "ck_responses_not_going_no_slots":
		return "free_slots", true
	case "ck_payments_paid_at_matches_status":
		return "status", true
	case "ck_meetups_bill_nonneg":
		return "bill_total", true
	case "ck_meetups_counts_nonneg":
		return "invited", true
	case "uq_responses_meetup_member", "uq_payments_meetup_member", "uq_payments_meetup_response":
		return "member", true
	}
	return "", false
}

func itoa(n int) string { return strconv.Itoa(n) }

// failed answers err and logs what the answer leaves out.
func failed(w http.ResponseWriter, r *http.Request, err error) {
	if e := apikit.Classify(err); e.Status >= http.StatusInternalServerError {
		slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "request_id", w.Header().Get(apikit.RequestIDHeader), "err", err)
	}
	apikit.Fail(w, r, err)
}

func invalid(details []apikit.Detail) *apikit.Error {
	if len(details) == 1 && details[0].Field != "" {
		return apikit.E(http.StatusUnprocessableEntity, apikit.CodeValidation,
			details[0].Field+": "+details[0].Message, details...)
	}
	return apikit.Invalid(details...)
}

func refused(field, code, msg string) *apikit.Error {
	return invalid([]apikit.Detail{{Field: field, Code: code, Message: msg}})
}

func requireAdmin(c Caller) *apikit.Error {
	switch {
	case !c.signedIn():
		return apikit.Unauthenticated()
	case !c.admin():
		return forbidden()
	}
	return nil
}

func readBody(w http.ResponseWriter, r *http.Request) (map[string]json.RawMessage, *apikit.Error) {
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "application/json" {
		return nil, apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "Content-Type must be application/json.")
	}
	var body map[string]json.RawMessage
	if e := apikit.Decode(w, r, &body); e != nil {
		return nil, e
	}
	return body, nil
}

// draft is the columns a write sets, validated.
type draft struct {
	cols []string
	vals []any
	set  map[string]any
}

func (d *draft) put(col string, v any) {
	if _, ok := d.set[col]; ok {
		for i, c := range d.cols {
			if c == col {
				d.vals[i] = v
			}
		}
		d.set[col] = v
		return
	}
	d.cols = append(d.cols, col)
	d.vals = append(d.vals, v)
	d.set[col] = v
}

// mandatory is a column a new record cannot do without: no default, no NULL, and
// nothing the server fills.
func (f *Field) mandatory() bool { return !f.Def && !f.Null && !f.Auto && !f.Blank }

func bad(f *Field, code, msg string) *apikit.Detail {
	return &apikit.Detail{Field: f.Key, Code: code, Message: msg}
}

// noValue is what null and "" mean: a blank text, NULL, the column's default (on a
// new record) or the stored value (on a change), or a refusal.
func (f *Field) noValue(o op) (any, bool, *apikit.Detail) {
	switch {
	case f.Blank:
		return "", false, nil
	case f.Null:
		return nil, false, nil
	case f.Def, f.Auto && o == opCreate:
		return nil, true, nil
	}
	return nil, false, bad(f, "REQUIRED", "Required.")
}

// coerce reads one body value for f. skip means "leave the column to its default
// (new record) or as it is (change)".
func (f *Field) coerce(raw json.RawMessage, o op) (v any, skip bool, d *apikit.Detail) {
	lit := string(bytes.TrimSpace(raw))
	var s string
	isStr := strings.HasPrefix(lit, `"`)
	if isStr {
		if json.Unmarshal(raw, &s) != nil {
			return nil, false, bad(f, "INVALID_TYPE", "Must be text.")
		}
		s = strings.TrimSpace(s)
	}
	if lit == "null" || (isStr && s == "") {
		return f.noValue(o)
	}
	switch f.Kind {
	case Text, Long:
		if !isStr {
			return nil, false, bad(f, "INVALID_TYPE", "Must be text.")
		}
		limit := f.Max
		if limit == 0 {
			limit = maxText
			if f.Kind == Long {
				limit = maxLong
			}
		}
		if utf8.RuneCountInString(s) > limit {
			return nil, false, bad(f, "TOO_LONG", fmt.Sprintf("At most %d characters.", limit))
		}
		if len(f.Options) > 0 && !contains(f.Options, s) {
			return nil, false, bad(f, "NOT_ALLOWED_VALUE", "Choose one of: "+strings.Join(f.Options, ", ")+".")
		}
		if f.Pattern != nil && !f.Pattern.MatchString(s) {
			return nil, false, bad(f, "INVALID_FORMAT", "This is not in the expected format.")
		}
		return s, false, nil
	case Int, Money:
		if isStr {
			lit = s
		}
		n, err := strconv.ParseInt(lit, 10, 64)
		if err != nil {
			return nil, false, bad(f, "INVALID_TYPE", "Must be a whole number.")
		}
		if n < f.Lo || n > f.Hi {
			return nil, false, bad(f, "OUT_OF_RANGE", fmt.Sprintf("Must be from %d to %d.", f.Lo, f.Hi))
		}
		return n, false, nil
	case Bool:
		if isStr || (lit != "true" && lit != "false") {
			return nil, false, bad(f, "INVALID_TYPE", "Must be true or false.")
		}
		return lit == "true", false, nil
	case List:
		var items []string
		if json.Unmarshal(raw, &items) != nil {
			return nil, false, bad(f, "INVALID_TYPE", "Must be a list of text.")
		}
		if len(items) > maxSlots {
			return nil, false, bad(f, "TOO_MANY", fmt.Sprintf("At most %d entries.", maxSlots))
		}
		out := make([]string, 0, len(items))
		for _, it := range items {
			it = strings.TrimSpace(it)
			if it == "" || utf8.RuneCountInString(it) > maxItem || (f.Pattern != nil && !f.Pattern.MatchString(it)) {
				return nil, false, bad(f, "INVALID_FORMAT", "An entry is not in the expected format.")
			}
			out = append(out, it)
		}
		return out, false, nil
	case Ref:
		if !isStr {
			return nil, false, bad(f, "INVALID_TYPE", "Must be an id.")
		}
		return s, false, nil
	case Image:
		if !isStr {
			return nil, false, bad(f, "INVALID_TYPE", "Must be an address.")
		}
		web := strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
		local := strings.HasPrefix(s, "/") && !strings.HasPrefix(s, "//")
		if utf8.RuneCountInString(s) > maxImage || !(web || local) {
			return nil, false, bad(f, "INVALID_FORMAT", "Must be an http(s) address or a path starting with /.")
		}
		return s, false, nil
	}
	return nil, true, nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// buildDraft validates a body against the registry. An unknown key and a value
// that breaks a rule are refused with 422 naming the field.
func buildDraft(c *Collection, body map[string]json.RawMessage, o op, caller Caller) (*draft, *apikit.Error) {
	d := &draft{set: map[string]any{}}
	var details []apikit.Detail

	keys := make([]string, 0, len(body))
	for k := range body {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if c.Field(k) == nil && !discarded[k] {
			details = append(details, apikit.Detail{Field: k, Code: "UNKNOWN_FIELD", Message: "This is not a field of the collection."})
		}
	}

	for i := range c.Fields {
		f := &c.Fields[i]
		if f.ReadOnly || (f.Key == "member" && o == opCreate && !caller.admin()) {
			continue
		}
		raw, present := body[f.Key]
		if !present {
			if o == opCreate && f.mandatory() {
				details = append(details, apikit.Detail{Field: f.Key, Code: "REQUIRED", Message: "Required."})
			}
			continue
		}
		v, skip, det := f.coerce(raw, o)
		switch {
		case det != nil:
			details = append(details, *det)
		case !skip:
			d.put(f.Key, v)
		}
	}

	if raw, ok := body["_source"]; ok && caller.admin() {
		var s string
		_ = json.Unmarshal(raw, &s)
		switch s = strings.TrimSpace(s); {
		case s == "":
			d.put("source", nil)
		case s == "owner", s == "assumed", strings.HasPrefix(s, "web:") && utf8.RuneCountInString(s) <= maxSource:
			d.put("source", s)
		default:
			details = append(details, apikit.Detail{Field: "_source", Code: "INVALID_FORMAT", Message: "Must be owner, assumed or web:<text>."})
		}
	}
	if len(details) > 0 {
		return nil, invalid(details)
	}
	return d, nil
}

// fill sets what a new record's server owns: the member who made it and a
// meetup's invite code and day.
func (d *draft) fill(c *Collection, caller Caller) *apikit.Error {
	if !caller.admin() && c.Field("member") != nil {
		var m any
		if caller.MemberID != "" {
			m = caller.MemberID
		}
		d.put("member", m)
	}
	if c.Name != "meetups" {
		return nil
	}
	if _, ok := d.set["invite_code"]; !ok {
		var b [8]byte
		if _, err := rand.Read(b[:]); err != nil {
			return apikit.E(http.StatusInternalServerError, apikit.CodeInternal, "Something went wrong.")
		}
		d.put("invite_code", strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b[:]))[:12])
	}
	if _, ok := d.set["date"]; !ok {
		slots, _ := d.set["slots"].([]string)
		if len(slots) == 0 {
			return refused("date", "REQUIRED", "Required.")
		}
		d.put("date", slots[0][:10])
	}
	return nil
}

// checkRefs refuses a reference to a record that does not exist; the foreign key is
// the last line for a race.
func checkRefs(ctx context.Context, q querier, c *Collection, d *draft) error {
	var details []apikit.Detail
	for i := range c.Fields {
		f := &c.Fields[i]
		id, ok := d.set[f.Key].(string)
		if f.Kind != Ref || !ok || id == "" {
			continue
		}
		var one int
		err := q.QueryRow(ctx, sqlOf(`SELECT 1 FROM `, quote(f.Ref), ` WHERE "id" = $1`), id).Scan(&one)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			details = append(details, apikit.Detail{Field: f.Key, Code: "REF_NOT_FOUND", Message: "No such record."})
		case err != nil:
			return err
		}
	}
	if len(details) > 0 {
		return invalid(details)
	}
	return nil
}

func asInt(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int32:
		return int64(x)
	case int:
		return int64(x)
	}
	return 0
}

// applyRules holds what the server decides for a collection: an order's price, the
// order lock, a payment's paid_at.
func applyRules(ctx context.Context, q querier, c *Collection, d *draft, existing map[string]any, caller Caller, o op) error {
	switch c.Name {
	case "orders":
		if o == opCreate && !caller.admin() {
			var locked bool
			if err := q.QueryRow(ctx, `SELECT orders_locked FROM meetups WHERE id = $1 FOR SHARE`, d.set["meetup"]).Scan(&locked); err != nil {
				return err
			}
			if locked {
				return apikit.E(http.StatusConflict, apikit.CodeConflict, "Orders are locked for this meetup.",
					apikit.Detail{Code: "ORDERS_LOCKED", Message: "Orders are locked for this meetup."})
			}
		}
		if o == opCreate || orderRepriced(d, existing) {
			return priceOrder(ctx, q, d, existing)
		}
	case "payments":
		paymentRules(d, existing, o)
	}
	return nil
}

func orderRepriced(d *draft, existing map[string]any) bool {
	for _, k := range []string{"item", "size", "qty"} {
		if v, ok := d.set[k]; ok && fmt.Sprint(asIntOr(v)) != fmt.Sprint(asIntOr(existing[k])) {
			return true
		}
	}
	return false
}

func asIntOr(v any) any {
	switch v.(type) {
	case int64, int32, int:
		return asInt(v)
	}
	return v
}

// priceOrder sets amount from the menu: the price of the chosen size times qty.
func priceOrder(ctx context.Context, q querier, d *draft, existing map[string]any) error {
	pick := func(k string, dflt any) any {
		if v, ok := d.set[k]; ok {
			return v
		}
		if v, ok := existing[k]; ok {
			return v
		}
		return dflt
	}
	item, _ := pick("item", "").(string)
	size, _ := pick("size", "M").(string)
	qty := asInt(pick("qty", int64(1)))
	var priceM int64
	var priceL *int64
	if err := q.QueryRow(ctx, `SELECT price_m, price_l FROM menu_items WHERE id = $1`, item).Scan(&priceM, &priceL); err != nil {
		return err
	}
	price := priceM
	if size == "L" {
		if priceL == nil {
			return refused("size", "NOT_ALLOWED_VALUE", "This drink is not offered in size L.")
		}
		price = *priceL
	}
	d.put("amount", price*qty)
	return nil
}

// paymentRules keeps paid_at in step with status, so the table's CHECK never
// refuses the Admin's own edit; a new row's amount is 0 until billing saves a split.
func paymentRules(d *draft, existing map[string]any, o op) {
	status, _ := d.set["status"].(string)
	if status == "" && existing != nil {
		status, _ = existing["status"].(string)
	}
	if o == opCreate {
		d.put("amount", int64(0))
	}
	switch {
	case status == "paid" && (existing == nil || existing["paid_at"] == nil):
		d.put("paid_at", bizclock.Now())
	case status != "paid" && existing != nil && existing["paid_at"] != nil:
		d.put("paid_at", nil)
	}
}

func loadExisting(ctx context.Context, q querier, c *Collection, id string) (map[string]any, error) {
	fields := selectFields(c, Caller{Role: "admin"})
	rows, err := q.Query(ctx, sqlOf(selectSQL(c, fields), ` WHERE "id" = $1 FOR UPDATE`), id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, pgx.ErrNoRows
	}
	vals, err := rows.Values()
	if err != nil {
		return nil, err
	}
	existing := make(map[string]any, len(fields))
	for i, f := range fields {
		existing[f.Key] = vals[i+4]
	}
	return existing, rows.Err()
}

// collectionOf resolves the route's collection and a bounded context, or answers 404.
func collectionOf(w http.ResponseWriter, r *http.Request) (*Collection, context.Context, context.CancelFunc) {
	c := Lookup(r.PathValue("collection"))
	if c == nil {
		apikit.Write(w, r, apikit.NotFound())
		return nil, nil, nil
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	return c, ctx, cancel
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	c, ctx, cancel := collectionOf(w, r)
	if c == nil {
		return
	}
	defer cancel()
	caller, err := h.Sessions.Caller(r)
	if err != nil {
		failed(w, r, err)
		return
	}
	// The session first, then the limit: an Admin adding records is never counted.
	if !caller.admin() {
		switch {
		case !c.Public && !caller.signedIn():
			apikit.Write(w, r, apikit.Unauthenticated())
			return
		case !c.Public:
			apikit.Write(w, r, forbidden())
			return
		case !caller.signedIn():
			if ok, wait := h.limiters[c.Name].Allow(ratelimit.ClientIP(r)); !ok {
				ratelimit.Refuse(w, wait)
				return
			}
		}
	}
	body, e := readBody(w, r)
	if e != nil {
		apikit.Write(w, r, e)
		return
	}
	if c.Name == "responses" {
		if e := h.resolveInvite(ctx, body); e != nil {
			failed(w, r, e)
			return
		}
	}
	var id string
	err = pgx.BeginFunc(ctx, h.Pool, func(tx pgx.Tx) error {
		d, e := buildDraft(c, body, opCreate, caller)
		if e != nil {
			return e
		}
		if e := d.fill(c, caller); e != nil {
			return e
		}
		if err := checkRefs(ctx, tx, c, d); err != nil {
			return err
		}
		if err := applyRules(ctx, tx, c, d, nil, caller, opCreate); err != nil {
			return err
		}
		now := bizclock.Now()
		cols := []string{`"position"`, `"created_at"`, `"updated_at"`}
		marks := []string{sqlOf(`(SELECT COALESCE(max("position"), -1) + 1 FROM `, quote(c.Name), `)`), "$1", "$1"}
		args := []any{now}
		for i, col := range d.cols {
			args = append(args, d.vals[i])
			cols = append(cols, quote(col))
			marks = append(marks, "$"+itoa(len(args)))
		}
		stmt := sqlOf(`INSERT INTO `, quote(c.Name), ` (`, strings.Join(cols, ", "), `) VALUES (`,
			strings.Join(marks, ", "), `) RETURNING "id"`)
		return tx.QueryRow(ctx, stmt, args...).Scan(&id)
	})
	if err != nil {
		failed(w, r, mapDB(c, false, err))
		return
	}
	// A visitor who just added a record sees every field they sent, private ones too.
	rec, err := fetch(ctx, h.Pool, c, id, caller, !caller.admin())
	if err != nil {
		failed(w, r, err)
		return
	}
	w.Header().Set("Location", "/v1/"+c.Name+"/"+id)
	apikit.JSON(w, http.StatusCreated, rec)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	c, ctx, cancel := collectionOf(w, r)
	if c == nil {
		return
	}
	defer cancel()
	caller, err := h.Sessions.Caller(r)
	if err != nil {
		failed(w, r, err)
		return
	}
	if c.Name == "responses" && caller.signedIn() && !caller.admin() {
		h.updateOwnRSVP(ctx, w, r, caller)
		return
	}
	if e := requireAdmin(caller); e != nil {
		apikit.Write(w, r, e)
		return
	}
	id := r.PathValue("id")
	body, e := readBody(w, r)
	if e != nil {
		apikit.Write(w, r, e)
		return
	}
	if raw, ok := body["id"]; ok {
		var s string
		if json.Unmarshal(raw, &s) != nil || s != id {
			apikit.Write(w, r, refused("id", "NOT_ALLOWED_VALUE", "Must be the id in the address."))
			return
		}
	}
	err = pgx.BeginFunc(ctx, h.Pool, func(tx pgx.Tx) error {
		existing, err := loadExisting(ctx, tx, c, id)
		if err != nil {
			return err
		}
		d, e := buildDraft(c, body, opUpdate, caller)
		if e != nil {
			return e
		}
		if err := checkRefs(ctx, tx, c, d); err != nil {
			return err
		}
		if err := applyRules(ctx, tx, c, d, existing, caller, opUpdate); err != nil {
			return err
		}
		sets := []string{`"updated_at" = $1`}
		args := []any{bizclock.Now()}
		for i, col := range d.cols {
			args = append(args, d.vals[i])
			sets = append(sets, quote(col)+" = $"+itoa(len(args)))
		}
		args = append(args, id)
		stmt := sqlOf(`UPDATE `, quote(c.Name), ` SET `, strings.Join(sets, ", "), ` WHERE "id" = $`, itoa(len(args)))
		_, err = tx.Exec(ctx, stmt, args...)
		return err
	})
	if err != nil {
		failed(w, r, mapDB(c, false, err))
		return
	}
	rec, err := fetch(ctx, h.Pool, c, id, caller, false)
	if err != nil {
		failed(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, rec)
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) {
	c, ctx, cancel := collectionOf(w, r)
	if c == nil {
		return
	}
	defer cancel()
	caller, err := h.Sessions.Caller(r)
	if err != nil {
		failed(w, r, err)
		return
	}
	if e := requireAdmin(caller); e != nil {
		apikit.Write(w, r, e)
		return
	}
	tag, err := h.Pool.Exec(ctx, sqlOf(`DELETE FROM `, quote(c.Name), ` WHERE "id" = $1`), r.PathValue("id"))
	if err != nil {
		failed(w, r, mapDB(c, true, err))
		return
	}
	if tag.RowsAffected() == 0 {
		apikit.Write(w, r, apikit.NotFound())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// mapDB turns a constraint the validator did not foresee into the answer that
// names the field; anything else is left for apikit to classify.
func mapDB(c *Collection, deleting bool, err error) error {
	var api *apikit.Error
	var pg *pgconn.PgError
	if errors.As(err, &api) || !errors.As(err, &pg) {
		return err
	}
	field := constraintField(c, pg.ConstraintName)
	switch pg.Code {
	case "23505":
		code := "DUPLICATE"
		if pg.ConstraintName == "uq_members_email" {
			code = "EMAIL_TAKEN"
		}
		return apikit.E(http.StatusConflict, apikit.CodeConflict, "That already exists.",
			apikit.Detail{Field: field, Code: code, Message: "That value is already taken."})
	case "23514":
		if field == "" {
			return apikit.Invalid(apikit.Detail{Code: "NOT_ALLOWED_VALUE", Message: "A value is not allowed."})
		}
		return refused(field, "NOT_ALLOWED_VALUE", "This value is not allowed.")
	case "23503":
		if deleting {
			return apikit.E(http.StatusConflict, apikit.CodeConflict, "Other records still use this one.",
				apikit.Detail{Code: "IN_USE", Message: "Other records still use this one."})
		}
		if field == "" {
			return apikit.Invalid(apikit.Detail{Code: "REF_NOT_FOUND", Message: "No such record."})
		}
		return refused(field, "REF_NOT_FOUND", "No such record.")
	}
	return err
}

// constraintField is the field a constraint named ck_/uq_/fk_<table>_<field>… guards.
func constraintField(c *Collection, name string) string {
	if f, ok := constraintFields(name); ok {
		return f
	}
	rest := name
	for _, p := range []string{"ck_", "uq_", "fk_"} {
		if r, ok := strings.CutPrefix(name, p); ok {
			rest = r
			break
		}
	}
	rest = strings.TrimPrefix(rest, c.Name+"_")
	best := ""
	for i := range c.Fields {
		k := c.Fields[i].Key
		if (rest == k || strings.HasPrefix(rest, k+"_")) && len(k) > len(best) {
			best = k
		}
	}
	return best
}
