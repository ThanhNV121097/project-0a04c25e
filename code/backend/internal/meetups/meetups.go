// Package meetups owns an Organizer's writes to meetups and to the venues they
// add from the new-meetup form: create, change, and the invite code. Reads are
// the collections handler's (scope, counts); an Admin's writes stay the
// registry's, reached through collections.Handler.For.
package meetups

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/collections"
)

const (
	requestTimeout  = 5 * time.Second
	maxName         = 80
	maxDescription  = 600
	maxArea         = 60
	maxSlots        = 20
	maxVenueOptions = 20
	slotLayout      = "2006-01-02T15:04"
	// 32 symbols without 0/O/1/I/L: 12 of them are 60 bits, read off a link without a doubt.
	alphabet   = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	codeLength = 12
	codeTries  = 4
)

// Service is the Organizer's meetup writes over one pool.
type Service struct {
	pool     *pgxpool.Pool
	sessions collections.Sessions
	api      *collections.Handler
}

// New builds the service; api answers reads and carries the Admin's writes.
func New(pool *pgxpool.Pool, sessions collections.Sessions, api *collections.Handler) *Service {
	return &Service{pool: pool, sessions: sessions, api: api}
}

// Register mounts the routes. They are /v1/..., the edge strips /api; each is
// more specific than the generic /v1/{collection} routes and wins over them.
func (s *Service) Register(mux *http.ServeMux) {
	meetups, venues := s.api.For("meetups"), s.api.For("venues")
	mux.HandleFunc("POST /v1/meetups", s.create(meetups.Create))
	mux.HandleFunc("PUT /v1/meetups/{id}", s.update(meetups.Update))
	mux.HandleFunc("POST /v1/venues", s.createVenue(venues.Create))
	mux.HandleFunc("PUT /v1/venues/{id}", s.venueChange(venues.Update))
	mux.HandleFunc("DELETE /v1/venues/{id}", s.venueChange(venues.Remove))
}

func failed(w http.ResponseWriter, r *http.Request, err error) {
	if e := apikit.Classify(err); e.Status >= http.StatusInternalServerError {
		slog.Error("request failed", "method", r.Method, "path", r.URL.Path,
			"request_id", w.Header().Get(apikit.RequestIDHeader), "err", err)
	}
	apikit.Fail(w, r, err)
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) *apikit.Error {
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "application/json" {
		return apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "Content-Type must be application/json.")
	}
	return apikit.Decode(w, r, v)
}

func invalid(details []apikit.Detail) *apikit.Error {
	return apikit.E(http.StatusUnprocessableEntity, apikit.CodeValidation, details[0].Field+": "+details[0].Message, details...)
}

func problem(field, code, msg string) apikit.Detail {
	return apikit.Detail{Field: field, Code: code, Message: msg}
}

func denied(msg string) *apikit.Error {
	return apikit.E(http.StatusForbidden, apikit.CodeDenied, msg)
}

func notAllowed(msg string) *apikit.Error {
	return apikit.E(http.StatusConflict, apikit.CodeConflict, msg, apikit.Detail{Code: "STAGE_NOT_ALLOWED", Message: msg})
}

// caller is who asks; the second result is false once the answer is written.
func (s *Service) caller(w http.ResponseWriter, r *http.Request) (collections.Caller, bool) {
	c, err := s.sessions.Caller(r)
	if err != nil {
		failed(w, r, err)
		return c, false
	}
	if c.MemberID == "" {
		apikit.Write(w, r, apikit.Unauthenticated())
		return c, false
	}
	return c, true
}

// fields are the four values an Organizer sets on a meetup. A nil pointer is a
// field the request did not send.
type fields struct {
	Name         *string   `json:"name"`
	Description  *string   `json:"description"`
	Slots        *[]string `json:"slots"`
	VenueOptions *[]string `json:"venue_options"`
}

// createBody adds the one field a create accepts and discards: the organizer is
// always the session's member.
type createBody struct {
	fields
	Organizer *string `json:"organizer"`
}

func validSlot(s string) bool {
	t, err := time.Parse(slotLayout, s)
	return err == nil && t.Format(slotLayout) == s
}

// check trims and validates what was sent; create also demands a name and a time.
func (f *fields) check(create bool) []apikit.Detail {
	var d []apikit.Detail
	switch {
	case f.Name == nil && create:
		d = append(d, problem("name", "REQUIRED", "Required."))
	case f.Name != nil:
		n := strings.TrimSpace(*f.Name)
		f.Name = &n
		switch c := utf8.RuneCountInString(n); {
		case c == 0:
			d = append(d, problem("name", "REQUIRED", "Required."))
		case c > maxName:
			d = append(d, problem("name", "TOO_LONG", "At most 80 characters."))
		}
	}
	if f.Description != nil {
		n := strings.TrimSpace(*f.Description)
		f.Description = &n
		if utf8.RuneCountInString(n) > maxDescription {
			d = append(d, problem("description", "TOO_LONG", "At most 600 characters."))
		}
	}
	switch {
	case f.Slots == nil && create:
		d = append(d, problem("slots", "REQUIRED", "Add at least one time."))
	case f.Slots != nil:
		d = append(d, checkSlots(f.Slots)...)
	}
	if f.VenueOptions != nil {
		d = append(d, checkOptions(f.VenueOptions)...)
	}
	return d
}

func checkSlots(slots *[]string) []apikit.Detail {
	s := *slots
	switch {
	case len(s) == 0:
		return []apikit.Detail{problem("slots", "REQUIRED", "Add at least one time.")}
	case len(s) > maxSlots:
		return []apikit.Detail{problem("slots", "TOO_MANY", "At most 20 times.")}
	}
	for _, x := range s {
		if !validSlot(x) {
			return []apikit.Detail{problem("slots", "INVALID_FORMAT", "A time must look like 2026-12-30T15:00.")}
		}
	}
	sort.Strings(s)
	if len(slices.Compact(slices.Clone(s))) != len(s) {
		return []apikit.Detail{problem("slots", "DUPLICATE", "A time is listed twice.")}
	}
	return nil
}

func checkOptions(options *[]string) []apikit.Detail {
	o := *options
	if len(o) > maxVenueOptions {
		return []apikit.Detail{problem("venue_options", "TOO_MANY", "At most 20 cafés.")}
	}
	sorted := slices.Clone(o)
	sort.Strings(sorted)
	if len(slices.Compact(sorted)) != len(sorted) {
		return []apikit.Detail{problem("venue_options", "DUPLICATE", "A café is listed twice.")}
	}
	return nil
}

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// venuesExist is REF_NOT_FOUND for a café id the platform does not list.
func venuesExist(ctx context.Context, q querier, ids []string) ([]apikit.Detail, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var n int
	if err := q.QueryRow(ctx, `SELECT count(*) FROM venues WHERE id = ANY($1)`, ids).Scan(&n); err != nil {
		return nil, err
	}
	if n != len(ids) {
		return []apikit.Detail{problem("venue_options", "REF_NOT_FOUND", "A café is not on the list.")}, nil
	}
	return nil, nil
}

// newCode draws codeLength symbols; masking a byte with 31 takes each of the 32
// symbols with the same chance. It is never derived from the name or the id.
func newCode() (string, error) {
	var b [codeLength]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	out := make([]byte, codeLength)
	for i, x := range b {
		out[i] = alphabet[x&31]
	}
	return string(out), nil
}

// namesAnOrganizer says whether a create body carries a non-empty organizer.
func namesAnOrganizer(raw []byte) bool {
	var b struct {
		Organizer *string `json:"organizer"`
	}
	return json.Unmarshal(raw, &b) == nil && b.Organizer != nil && strings.TrimSpace(*b.Organizer) != ""
}

func (s *Service) create(admin http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		caller, ok := s.caller(w, r)
		if !ok {
			return
		}
		if caller.Role == "admin" {
			// An Admin who names an organizer (the management area's form) is
			// handed to the generic create, which takes it as given. One who does
			// not (the New meetup form) organizes it: the form has no such field,
			// and a refusal of "organizer: Required" asked for what it cannot send.
			raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, apikit.MaxBody))
			if err != nil {
				apikit.Write(w, r, apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "The request body could not be read."))
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(raw))
			if namesAnOrganizer(raw) {
				admin(w, r)
				return
			}
		}
		var in createBody
		if e := readJSON(w, r, &in); e != nil {
			apikit.Write(w, r, e)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		details := in.check(true)
		if len(details) == 0 && in.VenueOptions != nil {
			var err error
			if details, err = venuesExist(ctx, s.pool, *in.VenueOptions); err != nil {
				failed(w, r, err)
				return
			}
		}
		if len(details) > 0 {
			apikit.Write(w, r, invalid(details))
			return
		}
		options := []string{}
		if in.VenueOptions != nil {
			options = *in.VenueOptions
		}
		description := ""
		if in.Description != nil {
			description = *in.Description
		}
		slots := *in.Slots
		id, err := s.insert(ctx, caller.MemberID, *in.Name, description, options, slots)
		if err != nil {
			failed(w, r, err)
			return
		}
		rec, err := s.api.Read(ctx, "meetups", id, caller)
		if err != nil {
			failed(w, r, err)
			return
		}
		w.Header().Set("Location", "/v1/meetups/"+id)
		apikit.JSON(w, http.StatusCreated, rec)
	}
}

// insert is one statement, so either the whole meetup exists or nothing does. A
// code that is already taken is drawn again.
func (s *Service) insert(ctx context.Context, organizer, name, description string, options, slots []string) (string, error) {
	for range codeTries {
		code, err := newCode()
		if err != nil {
			return "", err
		}
		var id string
		err = s.pool.QueryRow(ctx, `
INSERT INTO meetups ("position", name, description, organizer, venue_options, slots, "date", invite_code)
VALUES ((SELECT COALESCE(max("position"), -1) + 1 FROM meetups), $1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (invite_code) DO NOTHING RETURNING id`,
			name, description, organizer, options, slots, slots[0][:10], code).Scan(&id)
		switch {
		case err == nil:
			return id, nil
		case !errors.Is(err, pgx.ErrNoRows):
			return "", err
		}
	}
	return "", errors.New("no free invite code after several draws")
}

func (s *Service) update(admin http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		caller, ok := s.caller(w, r)
		if !ok {
			return
		}
		if caller.Role == "admin" {
			admin(w, r)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		id := r.PathValue("id")
		var organizer string
		if err := s.pool.QueryRow(ctx, `SELECT organizer FROM meetups WHERE id = $1`, id).Scan(&organizer); err != nil {
			failed(w, r, err)
			return
		}
		if organizer != caller.MemberID {
			apikit.Write(w, r, denied("Only the organizer can change this meetup."))
			return
		}
		var in fields
		if e := readJSON(w, r, &in); e != nil {
			apikit.Write(w, r, e)
			return
		}
		if details := in.check(false); len(details) > 0 {
			apikit.Write(w, r, invalid(details))
			return
		}
		if err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return change(ctx, tx, id, in) }); err != nil {
			failed(w, r, err)
			return
		}
		rec, err := s.api.Read(ctx, "meetups", id, caller)
		if err != nil {
			failed(w, r, err)
			return
		}
		apikit.JSON(w, http.StatusOK, rec)
	}
}

// change applies the checked fields to a locked row; the times may only move
// while people are still answering, and never drop one somebody voted for.
func change(ctx context.Context, tx pgx.Tx, id string, in fields) error {
	var status string
	var old []string
	if err := tx.QueryRow(ctx, `SELECT status, slots FROM meetups WHERE id = $1 FOR UPDATE`, id).Scan(&status, &old); err != nil {
		return err
	}
	args := []any{bizclock.Now()}
	sets := []string{"updated_at = $1"}
	set := func(col string, v any) {
		args = append(args, v)
		sets = append(sets, col+" = $"+strconv.Itoa(len(args)))
	}
	if in.Name != nil {
		set("name", *in.Name)
	}
	if in.Description != nil {
		set("description", *in.Description)
	}
	if in.VenueOptions != nil {
		details, err := venuesExist(ctx, tx, *in.VenueOptions)
		if err != nil {
			return err
		}
		if len(details) > 0 {
			return invalid(details)
		}
		set("venue_options", *in.VenueOptions)
	}
	if in.Slots != nil && !slices.Equal(slices.Sorted(slices.Values(old)), *in.Slots) {
		if err := checkTimesMove(ctx, tx, id, status, old, *in.Slots); err != nil {
			return err
		}
		set("slots", *in.Slots)
		set(`"date"`, (*in.Slots)[0][:10])
	}
	args = append(args, id)
	stmt := strings.Join([]string{"UPDATE meetups SET ", strings.Join(sets, ", "), " WHERE id = $", strconv.Itoa(len(args))}, "")
	_, err := tx.Exec(ctx, stmt, args...)
	return err
}

func checkTimesMove(ctx context.Context, tx pgx.Tx, id, status string, old, next []string) error {
	if status != "surveying" {
		return notAllowed("The times cannot change once one is locked in.")
	}
	var removed []string
	for _, s := range old {
		if !slices.Contains(next, s) {
			removed = append(removed, s)
		}
	}
	if len(removed) == 0 {
		return nil
	}
	var voted bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM responses WHERE meetup = $1 AND free_slots && $2::text[])`, id, removed).Scan(&voted); err != nil {
		return err
	}
	if voted {
		return notAllowed("A time that someone voted for cannot be removed.")
	}
	return nil
}

type venueBody struct {
	Name *string `json:"name"`
	Area *string `json:"area"`
}

func (s *Service) createVenue(admin http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		caller, ok := s.caller(w, r)
		if !ok {
			return
		}
		if caller.Role == "admin" {
			admin(w, r)
			return
		}
		var in venueBody
		if e := readJSON(w, r, &in); e != nil {
			apikit.Write(w, r, e)
			return
		}
		var details []apikit.Detail
		name, area := "", ""
		if in.Name != nil {
			name = strings.TrimSpace(*in.Name)
		}
		if in.Area != nil {
			area = strings.TrimSpace(*in.Area)
		}
		switch c := utf8.RuneCountInString(name); {
		case c == 0:
			details = append(details, problem("name", "REQUIRED", "Required."))
		case c > maxName:
			details = append(details, problem("name", "TOO_LONG", "At most 80 characters."))
		}
		if utf8.RuneCountInString(area) > maxArea {
			details = append(details, problem("area", "TOO_LONG", "At most 60 characters."))
		}
		if len(details) > 0 {
			apikit.Write(w, r, invalid(details))
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		var id string
		err := s.pool.QueryRow(ctx, `
INSERT INTO venues ("position", name, area, kind, notes, created_by)
VALUES ((SELECT COALESCE(max("position"), -1) + 1 FROM venues), $1, $2, 'coffee', '', $3) RETURNING id`,
			name, area, caller.MemberID).Scan(&id)
		if err != nil {
			failed(w, r, err)
			return
		}
		rec, err := s.api.Read(ctx, "venues", id, caller)
		if err != nil {
			failed(w, r, err)
			return
		}
		w.Header().Set("Location", "/v1/venues/"+id)
		apikit.JSON(w, http.StatusCreated, rec)
	}
}

// venueChange refuses an Organizer's change or delete of a venue, the one that
// added it included; the Admin's goes to the registry.
func (s *Service) venueChange(admin http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		caller, ok := s.caller(w, r)
		if !ok {
			return
		}
		if caller.Role == "admin" {
			admin(w, r)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		var exists bool
		if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM venues WHERE id = $1)`, r.PathValue("id")).Scan(&exists); err != nil {
			failed(w, r, err)
			return
		}
		if !exists {
			apikit.Write(w, r, apikit.NotFound())
			return
		}
		apikit.Write(w, r, denied("Only an Admin can change or delete a venue."))
	}
}
