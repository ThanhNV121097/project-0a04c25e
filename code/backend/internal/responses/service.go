// Package responses is the guest's side of the survey: the public answer, the
// personal token that lets one person change only their own, and the reminder
// choice. Reads of answers belong to the collections handler; an Admin's form
// post and edit are handed to it.
package responses

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"regexp"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/collections"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/limits"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/ratelimit"
)

const requestTimeout = 5 * time.Second

// codeRe is the shape of an invite code; anything else is not a link we made.
var codeRe = regexp.MustCompile(`^[A-Za-z0-9-]{1,40}$`)

// ValidCode reports whether code can be an invite code at all.
func ValidCode(code string) bool { return codeRe.MatchString(code) }

// Service is the typed answer API over one pool.
type Service struct {
	pool     *pgxpool.Pool
	sessions collections.Sessions
	generic  *collections.Handler
	adds     *ratelimit.Limiter
}

// New builds the service. generic takes what is not a guest's answer: an
// Admin's post without an invite code and an Admin's edit.
func New(pool *pgxpool.Pool, sessions collections.Sessions, generic *collections.Handler) *Service {
	return &Service{pool: pool, sessions: sessions, generic: generic, adds: limits.PublicWrite()}
}

// Register mounts the routes: /v1/..., the edge strips /api. The literal paths
// win over the generic /v1/{collection} ones.
func (s *Service) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/responses", s.create)
	mux.HandleFunc("PUT /v1/responses/{id}", s.update)
}

func failed(w http.ResponseWriter, r *http.Request, err error) {
	if e := apikit.Classify(err); e.Status >= http.StatusInternalServerError {
		slog.Error("request failed", "method", r.Method, "path", r.URL.Path,
			"request_id", w.Header().Get(apikit.RequestIDHeader), "err", err)
	}
	apikit.Fail(w, r, err)
}

func denied() *apikit.Error {
	return apikit.E(http.StatusForbidden, apikit.CodeDenied, "You can change only your own answers.")
}

func signedIn(c collections.Caller) bool { return c.MemberID != "" || c.Role != "" }

// readObject demands application/json and reads the whole body once. The body is
// put back so the typed decoder or the generic handler can read it again.
func readObject(w http.ResponseWriter, r *http.Request) (map[string]json.RawMessage, *apikit.Error) {
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "application/json" {
		return nil, apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "Content-Type must be application/json.")
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, apikit.MaxBody))
	if err != nil {
		return nil, apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "The request body is too large.")
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))
	var obj map[string]json.RawMessage
	if json.Unmarshal(raw, &obj) != nil || obj == nil {
		return nil, apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "The request body is not a JSON object.")
	}
	return obj, nil
}

type createBody struct {
	InviteCode *string         `json:"invite_code"`
	Name       *string         `json:"name"`
	RSVP       *string         `json:"rsvp"`
	FreeSlots  *[]string       `json:"free_slots"`
	Area       *string         `json:"area"`
	Budget     json.RawMessage `json:"budget"`
	Favourites *string         `json:"favourites"`
	Allergies  *string         `json:"allergies"`
}

type updateBody struct {
	Name            *string         `json:"name"`
	RSVP            *string         `json:"rsvp"`
	FreeSlots       *[]string       `json:"free_slots"`
	Area            *string         `json:"area"`
	Budget          json.RawMessage `json:"budget"`
	Favourites      *string         `json:"favourites"`
	Allergies       *string         `json:"allergies"`
	ReminderChannel json.RawMessage `json:"reminder_channel"`
	ReminderContact json.RawMessage `json:"reminder_contact"`
}

func (b *createBody) input() (input, *apikit.Error) {
	budget, d := parseNullInt("budget", b.Budget)
	if d != nil {
		return input{}, invalid([]apikit.Detail{*d})
	}
	return input{name: b.Name, rsvp: b.RSVP, free: b.FreeSlots, area: b.Area, budget: budget,
		favourites: b.Favourites, allergies: b.Allergies}, nil
}

func (b *updateBody) input() (input, *apikit.Error) {
	var ds []apikit.Detail
	budget, d := parseNullInt("budget", b.Budget)
	if d != nil {
		ds = append(ds, *d)
	}
	channel, d := parseNullStr("reminder_channel", b.ReminderChannel)
	if d != nil {
		ds = append(ds, *d)
	}
	contact, d := parseNullStr("reminder_contact", b.ReminderContact)
	if d != nil {
		ds = append(ds, *d)
	}
	if len(ds) > 0 {
		return input{}, invalid(ds)
	}
	return input{name: b.Name, rsvp: b.RSVP, free: b.FreeSlots, area: b.Area, budget: budget,
		favourites: b.Favourites, allergies: b.Allergies, channel: channel, contact: contact}, nil
}

const insertAnswer = `
INSERT INTO responses (position, created_at, updated_at, meetup, member, name, rsvp, free_slots, area, budget, favourites, allergies, token_hash)
VALUES ((SELECT COALESCE(max(position), -1) + 1 FROM responses), $1, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
ON CONFLICT (meetup, member) WHERE member IS NOT NULL DO NOTHING
RETURNING ` + columns

func (s *Service) create(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	caller, err := s.sessions.Caller(r)
	if err != nil {
		failed(w, r, err)
		return
	}
	// Only a session exempts: a request with no session is counted whether or not it is valid.
	if !signedIn(caller) {
		if ok, wait := s.adds.Allow(ratelimit.ClientIP(r)); !ok {
			ratelimit.Refuse(w, wait)
			return
		}
	}
	obj, e := readObject(w, r)
	if e != nil {
		apikit.Write(w, r, e)
		return
	}
	if _, typed := obj["invite_code"]; !typed {
		r.SetPathValue("collection", "responses")
		s.generic.Create(w, r)
		return
	}
	var body createBody
	if e := apikit.Decode(w, r, &body); e != nil {
		apikit.Write(w, r, e)
		return
	}
	in, e := body.input()
	if e != nil {
		apikit.Write(w, r, e)
		return
	}
	var row Row
	token := ""
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		m, err := meetupByCode(ctx, tx, body.InviteCode)
		if err != nil {
			return err
		}
		out, e := merge(in, nil, m)
		if e != nil {
			return e
		}
		var hash *string
		if caller.MemberID == "" {
			t, h, err := NewToken()
			if err != nil {
				return err
			}
			token, hash = t, &h
		}
		var member *string
		if caller.MemberID != "" {
			member = &caller.MemberID
		}
		now := bizclock.Now()
		err = row.scan(tx.QueryRow(ctx, insertAnswer, now, m.id, member, out.name, out.rsvp, out.free, out.area,
			out.budget, out.favourites, out.allergies, hash))
		if errors.Is(err, pgx.ErrNoRows) {
			return alreadyAnswered()
		}
		return err
	})
	if err != nil {
		failed(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Location", "/v1/responses/"+row.ID)
	out := row.Wire(true)
	if token != "" {
		out["personal_token"] = token
	}
	apikit.JSON(w, http.StatusCreated, out)
}

// meetupByCode finds the meetup an invite code opens and holds it against a lock
// while the answer is written. An empty code is a missing field, a malformed or
// unknown one is "not found".
func meetupByCode(ctx context.Context, tx pgx.Tx, code *string) (meetup, error) {
	if code == nil || *code == "" {
		return meetup{}, invalid([]apikit.Detail{detail("invite_code", "REQUIRED", "The invite link is missing.")})
	}
	if !ValidCode(*code) {
		return meetup{}, apikit.NotFound()
	}
	var m meetup
	var chosen *string
	err := tx.QueryRow(ctx, `SELECT id, slots, chosen_slot FROM meetups WHERE invite_code = $1 FOR SHARE`, *code).
		Scan(&m.id, &m.slots, &chosen)
	if err != nil {
		return meetup{}, err
	}
	if chosen != nil {
		m.chosen = *chosen
	}
	return m, nil
}

const updateAnswer = `
UPDATE responses SET name = $2, rsvp = $3, free_slots = $4, area = $5, budget = $6, favourites = $7,
  allergies = $8, reminder_channel = $9, reminder_contact = $10, updated_at = $11
WHERE id = $1
RETURNING ` + columns

func (s *Service) update(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	token := TokenOf(r)
	caller, err := s.sessions.Caller(r)
	if err != nil {
		failed(w, r, err)
		return
	}
	// No identity at all is refused before the body is read and before the id is
	// looked up, so the answer says nothing about which ids exist.
	if token == "" && !signedIn(caller) {
		apikit.Write(w, r, denied())
		return
	}
	// An Admin with no token edits through the management form; a token is judged as a guest's.
	if token == "" && caller.Role == "admin" {
		r.SetPathValue("collection", "responses")
		s.generic.Update(w, r)
		return
	}
	if _, e := readObject(w, r); e != nil {
		apikit.Write(w, r, e)
		return
	}
	var body updateBody
	if e := apikit.Decode(w, r, &body); e != nil {
		apikit.Write(w, r, e)
		return
	}
	in, e := body.input()
	if e != nil {
		apikit.Write(w, r, e)
		return
	}
	var row Row
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var cur Row
		if err := cur.scan(tx.QueryRow(ctx, selectForUpdate, r.PathValue("id"))); err != nil {
			return err
		}
		if !owns(&cur, token, caller) {
			return denied()
		}
		m := meetup{id: cur.Meetup}
		var chosen *string
		if err := tx.QueryRow(ctx, `SELECT slots, chosen_slot FROM meetups WHERE id = $1 FOR SHARE`, cur.Meetup).
			Scan(&m.slots, &chosen); err != nil {
			return err
		}
		if chosen != nil {
			m.chosen = *chosen
		}
		out, e := merge(in, &cur, m)
		if e != nil {
			return e
		}
		free := out.free
		if free == nil {
			free = []string{}
		}
		return row.scan(tx.QueryRow(ctx, updateAnswer, cur.ID, out.name, out.rsvp, slices.Clone(free), out.area,
			out.budget, out.favourites, out.allergies, out.channel, out.contact, bizclock.Now()))
	})
	if err != nil {
		failed(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	apikit.JSON(w, http.StatusOK, row.Wire(true))
}

const selectForUpdate = "SELECT " + columns + " FROM responses WHERE id = $1 FOR UPDATE"

// owns says whether the caller is the answer's person: the holder of its token,
// or the signed-in member it belongs to. A token decides alone when one is sent.
func owns(row *Row, token string, c collections.Caller) bool {
	if token != "" {
		return row.TokenHash != nil && sameHash(*row.TokenHash, HashToken(token))
	}
	return c.MemberID != "" && row.Member != nil && *row.Member == c.MemberID
}
