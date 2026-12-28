package collections

import (
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/bizclock"
)

const (
	defaultLimit = 12
	maxLimit     = 100
	maxPage      = 100000
	maxQueryLen  = 100
	maxWords     = 8
)

// scoped are the collections whose lists take scope=all, an Admin's read of
// every record (services.md §3.7); anyone else asking for it is refused.
var scoped = map[string]bool{"meetups": true, "responses": true, "orders": true, "payments": true}

// plan is a list request turned into SQL: every column name in it comes from
// the registry and every value is a $n parameter.
type plan struct {
	where string // "" or " WHERE ..."
	args  []any
	order string
	page  int
	limit int
}

// quote is a registry identifier as SQL.
func quote(id string) string { return `"` + id + `"` }

func fieldProblem(key, code, msg string) *apikit.Error {
	return apikit.E(422, apikit.CodeValidation, key+": "+msg, apikit.Detail{Field: key, Code: code, Message: msg})
}

func unknownField(key string) *apikit.Error {
	return fieldProblem(key, "UNKNOWN_FIELD", "This is not a field of the collection.")
}

func readable(f *Field, admin bool) bool { return f != nil && (!f.Private || admin) }

func sortable(k Kind) bool { return k != List && k != Image }

func equatable(k Kind) bool { return k == Text || k == Ref || k == Int || k == Money || k == Bool }

func rangeable(k Kind) bool { return k == Text || k == Int || k == Money || k == Instant }

func nonEmpty(vs []string) []string {
	var out []string
	for _, v := range vs {
		if strings.TrimSpace(v) != "" {
			out = append(out, v)
		}
	}
	return out
}

// buildPlan reads the query string of GET /v1/<collection>. A name that is not a
// parameter or a field the caller may read is refused, never ignored.
func buildPlan(c *Collection, q url.Values, admin bool) (*plan, *apikit.Error) {
	p := &plan{page: 1, limit: defaultLimit, order: `"position", "id"`}
	var conds []string
	var args []any
	arg := func(v any) string {
		args = append(args, v)
		return "$" + strconv.Itoa(len(args))
	}
	var words []string
	var searchIn []*Field

	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		vals := nonEmpty(q[k])
		switch k {
		case "page", "limit", "sort", "q", "search", "scope":
			if len(vals) == 0 {
				continue
			}
		}
		switch k {
		case "page":
			n, err := strconv.Atoi(strings.TrimSpace(vals[0]))
			if err != nil || n < 1 || n > maxPage {
				return nil, fieldProblem(k, "INVALID_FORMAT", "Must be a whole number from 1.")
			}
			p.page = n
		case "limit":
			n, err := strconv.Atoi(strings.TrimSpace(vals[0]))
			if err != nil || n < 1 {
				return nil, fieldProblem(k, "INVALID_FORMAT", "Must be a whole number from 1.")
			}
			p.limit = min(n, maxLimit)
		case "scope":
			if vals[0] != "mine" && vals[0] != "all" {
				return nil, fieldProblem(k, "NOT_ALLOWED_VALUE", "Must be mine or all.")
			}
			if vals[0] == "all" && !admin && scoped[c.Name] {
				return nil, apikit.E(403, apikit.CodeDenied, "Only an Admin can read every record.")
			}
		case "sort":
			name, desc := strings.TrimPrefix(vals[0], "-"), strings.HasPrefix(vals[0], "-")
			f := c.Field(name)
			if !readable(f, admin) || !sortable(f.Kind) {
				return nil, unknownField(name)
			}
			dir := " ASC"
			if desc {
				dir = " DESC"
			}
			if name == "updated_at" {
				p.order = `"updated_at"` + dir + `, "id"`
			} else {
				p.order = quote(name) + dir + ` NULLS LAST, "id"`
			}
		case "q":
			if utf8.RuneCountInString(vals[0]) > maxQueryLen {
				return nil, fieldProblem(k, "TOO_LONG", "At most 100 characters.")
			}
			words = strings.Fields(vals[0])
			if len(words) > maxWords {
				return nil, fieldProblem(k, "TOO_MANY", "At most 8 words.")
			}
		case "search":
			for _, name := range strings.Split(vals[0], ",") {
				name = strings.TrimSpace(name)
				f := c.Field(name)
				if !readable(f, admin) || (f.Kind != Text && f.Kind != Long) {
					return nil, unknownField(name)
				}
				searchIn = append(searchIn, f)
			}
		default:
			cond, err := filterCond(c, k, vals, admin, arg)
			if err != nil {
				return nil, err
			}
			if cond != "" {
				conds = append(conds, cond)
			}
		}
	}

	if len(words) > 0 {
		if len(searchIn) == 0 {
			searchIn = defaultSearch(c, admin)
		}
		for _, w := range words {
			n := arg(w)
			var ors []string
			for _, f := range searchIn {
				ors = append(ors, "strpos(lower(unaccent(coalesce("+quote(f.Key)+", ''))), lower(unaccent("+n+"))) > 0")
			}
			if len(ors) > 0 {
				conds = append(conds, "("+strings.Join(ors, " OR ")+")")
			}
		}
	}
	if len(conds) > 0 {
		p.where = " WHERE " + strings.Join(conds, " AND ")
	}
	p.args = args
	return p, nil
}

func defaultSearch(c *Collection, admin bool) []*Field {
	var out []*Field
	if len(c.Search) > 0 {
		for _, k := range c.Search {
			out = append(out, c.Field(k))
		}
		return out
	}
	for i := range c.Fields {
		f := &c.Fields[i]
		if (f.Kind == Text || f.Kind == Long) && readable(f, admin) {
			out = append(out, f)
		}
	}
	return out
}

// filterCond turns <field>=v (repeated: any of them) or <field>_from / <field>_to
// into one SQL condition.
func filterCond(c *Collection, key string, vals []string, admin bool, arg func(any) string) (string, *apikit.Error) {
	if f := c.Field(key); f != nil {
		if !readable(f, admin) || !equatable(f.Kind) {
			return "", unknownField(key)
		}
		if len(vals) == 0 {
			return "", nil
		}
		col := quote(key)
		switch f.Kind {
		case Int, Money:
			nums := make([]int64, 0, len(vals))
			for _, v := range vals {
				n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
				if err != nil {
					return "", fieldProblem(key, "INVALID_FORMAT", "Must be a whole number.")
				}
				nums = append(nums, n)
			}
			return col + " = ANY(" + arg(nums) + "::bigint[])", nil
		case Bool:
			bools := make([]bool, 0, len(vals))
			for _, v := range vals {
				switch strings.TrimSpace(v) {
				case "true":
					bools = append(bools, true)
				case "false":
					bools = append(bools, false)
				default:
					return "", fieldProblem(key, "INVALID_FORMAT", "Must be true or false.")
				}
			}
			return col + " = ANY(" + arg(bools) + "::boolean[])", nil
		default:
			return col + " = ANY(" + arg(vals) + "::text[])", nil
		}
	}
	for suffix, op := range map[string]string{"_from": ">=", "_to": "<="} {
		base, ok := strings.CutSuffix(key, suffix)
		if !ok {
			continue
		}
		f := c.Field(base)
		if !readable(f, admin) || !rangeable(f.Kind) {
			return "", unknownField(key)
		}
		if len(vals) == 0 {
			return "", nil
		}
		return rangeCond(f, key, strings.TrimSpace(vals[0]), op, arg)
	}
	return "", unknownField(key)
}

func rangeCond(f *Field, key, v, op string, arg func(any) string) (string, *apikit.Error) {
	col := quote(f.Key)
	switch f.Kind {
	case Int, Money:
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return "", fieldProblem(key, "INVALID_FORMAT", "Must be a whole number.")
		}
		return col + " " + op + " " + arg(n) + "::bigint", nil
	case Instant:
		t, dateOnly, err := parseInstant(v)
		if err != nil {
			return "", fieldProblem(key, "INVALID_FORMAT", "Must be a date (2026-12-31) or a time (2026-12-31T15:00:00+07:00).")
		}
		if dateOnly && op == "<=" {
			// a date-only upper bound includes that whole day at the business
			return col + " < " + arg(t.AddDate(0, 0, 1)) + "::timestamptz", nil
		}
		return col + " " + op + " " + arg(t) + "::timestamptz", nil
	default:
		return col + " " + op + " " + arg(v) + "::text", nil
	}
}

// parseInstant reads RFC 3339 or a Vietnam calendar day (the day's first moment).
func parseInstant(v string) (t time.Time, dateOnly bool, err error) {
	if t, err = time.Parse(time.RFC3339, v); err == nil {
		return t, false, nil
	}
	t, err = time.ParseInLocation(time.DateOnly, v, bizclock.Zone())
	return t, true, err
}
