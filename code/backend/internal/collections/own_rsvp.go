package collections

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sort"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/bizclock"
)

// updateOwnRSVP is PUT /v1/responses/{id} by the member who made the response:
// they change their going / not going and nothing else, and never anyone
// else's. An Admin's edit stays the registry's.
func (h *Handler) updateOwnRSVP(ctx context.Context, w http.ResponseWriter, r *http.Request, caller Caller) {
	id := r.PathValue("id")
	var owner *string
	if err := h.Pool.QueryRow(ctx, `SELECT member FROM responses WHERE id = $1`, id).Scan(&owner); err != nil {
		failed(w, r, err)
		return
	}
	if owner == nil || *owner != caller.MemberID {
		apikit.Write(w, r, apikit.E(http.StatusForbidden, apikit.CodeDenied, "Only this person can change their answer."))
		return
	}
	body, e := readBody(w, r)
	if e != nil {
		apikit.Write(w, r, e)
		return
	}
	keys := make([]string, 0, len(body))
	for k := range body {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if k != "rsvp" {
			apikit.Write(w, r, apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "The request carries a field this API does not take.",
				apikit.Detail{Field: k, Code: "UNKNOWN_FIELD"}))
			return
		}
	}
	var rsvp string
	raw, ok := body["rsvp"]
	if !ok {
		apikit.Write(w, r, refused("rsvp", "REQUIRED", "Required."))
		return
	}
	if json.Unmarshal(raw, &rsvp) != nil || !contains([]string{"going", "not_going", "pending"}, rsvp) {
		apikit.Write(w, r, refused("rsvp", "NOT_ALLOWED_VALUE", "Choose one of: going, not_going, pending."))
		return
	}
	// A person who is not going has voted for no time.
	_, err := h.Pool.Exec(ctx, `UPDATE responses SET rsvp = $1::text,
		free_slots = CASE WHEN $1::text = 'not_going' THEN '{}'::text[] ELSE free_slots END, updated_at = $2 WHERE id = $3`,
		rsvp, bizclock.Now(), id)
	if err != nil {
		failed(w, r, err)
		return
	}
	rec, err := fetch(ctx, h.Pool, Lookup("responses"), id, caller, true)
	if err != nil {
		failed(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, rec)
}

// resolveInvite turns an invite_code in a response's body into the meetup it
// opens, so a member answers from the address they were sent.
func (h *Handler) resolveInvite(ctx context.Context, body map[string]json.RawMessage) *apikit.Error {
	raw, ok := body["invite_code"]
	if !ok {
		return nil
	}
	delete(body, "invite_code")
	var code string
	var meetup string
	if json.Unmarshal(raw, &code) != nil {
		return refused("invite_code", "INVALID_TYPE", "Must be text.")
	}
	err := h.Pool.QueryRow(ctx, `SELECT id FROM meetups WHERE invite_code = $1`, code).Scan(&meetup)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return refused("invite_code", "REF_NOT_FOUND", "No meetup has this invite code.")
	case err != nil:
		return apikit.Classify(err)
	}
	id, _ := json.Marshal(meetup)
	body["meetup"] = id
	return nil
}
