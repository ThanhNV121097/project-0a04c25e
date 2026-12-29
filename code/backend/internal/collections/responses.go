package collections

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
)

// Create serves a POST of the collection the request's path value `collection` names.
// The survey's typed route hands an Admin's form post here.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) { h.create(w, r) }

// Update serves a PUT of the collection and record the path values name.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) { h.update(w, r) }

// scopedToTheirPeople names the collections whose rows belong to a member and a
// meetup, so that only the member, the meetup's organizer or an Admin may read
// them. A payment is who owes whom and how much: it is never a public list.
func scopedToTheirPeople(name string) bool { return name == "responses" || name == "payments" }

// needsSession names the reference lists that only signed-in pages read: the
// cafés, their menus and the banks. A guest with an invite link is served by
// the invite's own routes and never asks for these, so an address is not all
// somebody needs to list them.
func needsSession(name string) bool {
	return name == "venues" || name == "menu_items" || name == "banks"
}

// ownsResponses is the condition that narrows a list of answers to the ones the
// caller organises or gave themself, with the member id as parameter n.
func ownsResponses(n string) string {
	return `("member" = ` + n + ` OR "meetup" IN (SELECT "id" FROM "meetups" WHERE "organizer" = ` + n + `))`
}

// scopeResponses narrows a list of answers: anonymous is 401, an Admin asking
// scope=all reads every row, anyone else only the answers of meetups they
// organise and their own.
func scopeResponses(p *plan, q url.Values, caller Caller) *apikit.Error {
	if !caller.signedIn() {
		return apikit.Unauthenticated()
	}
	if caller.admin() && q.Get("scope") == "all" {
		return nil
	}
	p.args = append(p.args, caller.MemberID)
	cond := ownsResponses("$" + itoa(len(p.args)))
	if p.where == "" {
		p.where = " WHERE " + cond
	} else {
		p.where += " AND " + cond
	}
	return nil
}

// visibleResponse says whether the caller may read one answer or payment: an Admin any,
// anyone else their own or one of a meetup they organise.
func visibleResponse(ctx context.Context, q querier, table, id string, caller Caller) error {
	if !caller.signedIn() {
		return apikit.Unauthenticated()
	}
	if caller.admin() {
		return nil
	}
	var one int
	err := q.QueryRow(ctx, sqlOf(`SELECT 1 FROM `, quote(table), ` WHERE "id" = $1 AND `, ownsResponses("$2")), id, caller.MemberID).Scan(&one)
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return apikit.NotFound()
	}
	return err
}

// addContacts puts reminder_contact on the answers whose contact the caller may
// see — their own and those of meetups they organise. For every other caller the
// key stays absent (an Admin's rows already carry it).
func addContacts(ctx context.Context, q querier, items []map[string]any, caller Caller) error {
	if caller.admin() || len(items) == 0 || caller.MemberID == "" {
		return nil
	}
	ids := make([]string, 0, len(items))
	byID := make(map[string]map[string]any, len(items))
	for _, it := range items {
		id, _ := it["id"].(string)
		ids = append(ids, id)
		byID[id] = it
	}
	rows, err := q.Query(ctx, sqlOf(`SELECT "id", "reminder_contact" FROM "responses" WHERE "id" = ANY($1::text[]) AND "reminder_contact" IS NOT NULL AND `, ownsResponses("$2")), ids, caller.MemberID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, contact string
		if err := rows.Scan(&id, &contact); err != nil {
			return err
		}
		byID[id]["reminder_contact"] = contact
	}
	return rows.Err()
}
