// Package collections is the generic API of the design's eight collections: a
// paged, filterable list, one record, and the writes behind the owner's session.
// The registry below is the single description of the tables the handler needs;
// a Go test fails when it drifts from code/frontend/src/data/schema.json.
package collections

import "regexp"

// Kind is how a field is read, validated and written.
type Kind int

const (
	Text    Kind = iota // short text, at most Max characters
	Long                // long text
	Int                 // integer within [Lo, Hi]
	Money               // whole VND within [Lo, Hi]
	Bool                // true / false
	List                // list of short strings
	Ref                 // id of a record of another collection
	Image               // a picture's address
	Instant             // a moment; written by the server only
)

// Field is one column the API shows. The column and the wire name are the same.
type Field struct {
	Key      string
	Kind     Kind
	Max      int // longest text, in characters; 0 takes the kind's own cap
	Required bool
	Options  []string
	Private  bool
	ReadOnly bool // accepted on a write and discarded
	Ref      string
	Pattern  *regexp.Regexp // text, and each element of a list
	Lo, Hi   int64          // Int and Money range
	Null     bool           // the column accepts NULL
	Def      bool           // the column has a default
	Blank    bool           // "" is a value in its own right, not "no value"
	Auto     bool           // the server fills it when a new record has none
}

// Collection is one table.
type Collection struct {
	Name   string
	Fields []Field
	// Search lists the fields q looks in when the request does not say; nil is every text field.
	Search []string
	// Public is a collection a visitor with no session may add to (and only add to).
	Public bool

	byKey map[string]*Field
}

// Field finds a field by its wire name.
func (c *Collection) Field(key string) *Field { return c.byKey[key] }

const (
	maxMoney  = 1_000_000_000_000
	maxText   = 80
	maxLong   = 2000
	maxSlots  = 20
	maxItem   = 64
	maxImage  = 2048
	maxSource = 120
)

var (
	slotRe   = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$`)
	dayRe    = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	binRe    = regexp.MustCompile(`^[0-9]{1,8}$`)
	accountR = regexp.MustCompile(`^[0-9]{1,24}$`)
)

func text(key string, max int) Field { return Field{Key: key, Kind: Text, Max: max} }
func long(key string, max int) Field { return Field{Key: key, Kind: Long, Max: max} }
func ref(key, to string) Field       { return Field{Key: key, Kind: Ref, Ref: to} }
func money(key string) Field         { return Field{Key: key, Kind: Money, Hi: maxMoney} }
func num(key string, lo, hi int64) Field {
	return Field{Key: key, Kind: Int, Lo: lo, Hi: hi}
}
func flag(key string) Field                     { return Field{Key: key, Kind: Bool} }
func list(key string, p *regexp.Regexp) Field   { return Field{Key: key, Kind: List, Pattern: p} }
func image(key string) Field                    { return Field{Key: key, Kind: Image, Null: true} }
func instant(key string) Field                  { return Field{Key: key, Kind: Instant, ReadOnly: true} }
func (f Field) req() Field                      { f.Required = true; return f }
func (f Field) null() Field                     { f.Null = true; return f }
func (f Field) def() Field                      { f.Def = true; return f }
func (f Field) blank() Field                    { f.Blank, f.Def = true, true; return f }
func (f Field) auto() Field                     { f.Auto = true; return f }
func (f Field) priv() Field                     { f.Private = true; return f }
func (f Field) pat(p *regexp.Regexp) Field      { f.Pattern = p; return f }
func (f Field) oneOf(options ...string) Field   { f.Options = options; return f }
func (f Field) readOnly() Field                 { f.ReadOnly = true; return f }

// All is the registry, in the order the seed loads it: a collection comes after
// every collection it refers to.
var All = []*Collection{
	{Name: "banks", Fields: []Field{
		text("name", 60).req(),
		text("bin", 8).req().pat(binRe),
		instant("updated_at"),
	}},
	{Name: "members", Fields: []Field{
		text("name", 80).req(),
		text("email", 120).priv(),
		image("avatar"),
		text("reminder_channel", 8).oneOf("email", "zalo").def(),
		ref("bank_bin", "banks").priv().null(),
		text("account_no", 24).priv().null().pat(accountR),
		text("account_name", 80).priv().null(),
		text("joined", 10).def().pat(dayRe),
		instant("updated_at"),
	}},
	{Name: "venues", Fields: []Field{
		text("name", 80).req(),
		text("area", 60).blank(),
		text("kind", 8).oneOf("coffee", "tea").def(),
		long("notes", 300).blank(),
		instant("updated_at"),
	}},
	{Name: "menu_items", Fields: []Field{
		ref("venue", "venues").req(),
		text("name", 80).req(),
		text("kind", 10).oneOf("coffee", "tea", "milk_tea", "other").def(),
		money("price_m"),
		money("price_l").null(),
		instant("updated_at"),
	}},
	{Name: "meetups", Search: []string{"name", "description"}, Fields: []Field{
		text("name", 80).req(),
		long("description", 600).blank(),
		text("status", 12).oneOf("surveying", "locked", "ordering", "split", "settled").def(),
		ref("organizer", "members"),
		ref("venue", "venues").null(),
		list("venue_options", nil).def(),
		list("slots", slotRe).def(),
		text("chosen_slot", 20).null().pat(slotRe),
		text("date", 10).pat(dayRe).auto(),
		text("invite_code", 24).auto(),
		num("invited", 0, 100000).def(),
		num("guests", 0, 100000).def(),
		flag("orders_locked").def(),
		money("bill_total").def(),
		money("bill_shipping").def(),
		money("bill_discount").def(),
		money("bill_tip").def(),
		text("split_mode", 12).oneOf("by_order", "equal", "custom").def(),
		ref("paid_by", "members").null(),
		instant("updated_at"),
	}},
	{Name: "responses", Public: true, Fields: []Field{
		ref("meetup", "meetups").req(),
		ref("member", "members").null(),
		text("name", 80).req(),
		text("rsvp", 10).oneOf("going", "not_going", "pending").def(),
		list("free_slots", slotRe).def(),
		text("area", 60).blank(),
		money("budget").null(),
		text("favourites", 120).blank(),
		text("allergies", 120).blank(),
		text("reminder_channel", 8).oneOf("email", "zalo").null(),
		text("reminder_contact", 120).priv().null(),
		instant("updated_at"),
	}},
	{Name: "orders", Public: true, Fields: []Field{
		ref("meetup", "meetups").req(),
		ref("member", "members").null(),
		text("name", 80).req(),
		ref("item", "menu_items").req(),
		text("size", 2).oneOf("M", "L").def(),
		text("sugar", 3).oneOf("0", "30", "50", "70", "100").def(),
		text("ice", 8).oneOf("none", "less", "regular").def(),
		text("note", 120).blank(),
		num("qty", 1, 9).def(),
		money("amount").readOnly(),
		instant("updated_at"),
	}},
	{Name: "payments", Fields: []Field{
		ref("meetup", "meetups").req(),
		ref("member", "members").null(),
		text("name", 80).req(),
		money("amount").readOnly(),
		text("status", 8).oneOf("unpaid", "paid").def(),
		instant("paid_at").null(),
		instant("updated_at"),
	}},
}

var byName = func() map[string]*Collection {
	m := make(map[string]*Collection, len(All))
	for _, c := range All {
		c.byKey = make(map[string]*Field, len(c.Fields))
		for i := range c.Fields {
			c.byKey[c.Fields[i].Key] = &c.Fields[i]
		}
		m[c.Name] = c
	}
	return m
}()

// Lookup finds a collection by the name its routes use ("menu_items").
func Lookup(name string) *Collection { return byName[name] }

// Instants are written with the business's offset; see bizclock.
