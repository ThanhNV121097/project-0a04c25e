package billing

import (
	"math/big"
	"math/rand/v2"
	"strings"
	"testing"
)

func people(weights ...int64) []Weight {
	out := make([]Weight, len(weights))
	for i, w := range weights {
		out[i] = Weight{Key: string(rune('a' + i)), Amount: w}
	}
	return out
}

func total(shares map[string]int64) int64 {
	var sum int64
	for _, v := range shares {
		sum += v
	}
	return sum
}

func TestSplitTable(t *testing.T) {
	cases := []struct {
		name  string
		bill  Bill
		mode  string
		payer string
		who   []Weight
		want  map[string]int64
	}{
		{"equal three people", Bill{Total: 300000}, ModeEqual, "a", people(0, 0, 0), map[string]int64{"a": 100000, "b": 100000, "c": 100000}},
		{"equal, the payer takes the rounding", Bill{Total: 100000}, ModeEqual, "a", people(0, 0, 0), map[string]int64{"a": 34000, "b": 33000, "c": 33000}},
		{"by order, payer ordered nothing", Bill{Total: 150000}, ModeByOrder, "c", people(100000, 50000, 0), map[string]int64{"a": 100000, "b": 50000, "c": 0}},
		{"shipping is equal", Bill{Total: 100000, Shipping: 20000}, ModeByOrder, "a", people(60000, 40000), map[string]int64{"a": 70000, "b": 50000}},
		{"discount and tip follow the order", Bill{Total: 40000, Shipping: 10000, Tip: 4000}, ModeByOrder, "b", people(30000, 10000), map[string]int64{"a": 38000, "b": 16000}},
		{"equal, the payer ordered nothing", Bill{Total: 100000}, ModeEqual, "p", append(people(10, 20), Weight{Key: "p"}), map[string]int64{"a": 33000, "b": 33000, "p": 34000}},
		{"a discount larger than everything", Bill{Total: 10000, Discount: 50000}, ModeEqual, "a", people(0, 0), map[string]int64{"a": 0, "b": 0}},
		{"rounded halves overshoot", Bill{Total: 2000}, ModeEqual, "d", people(0, 0, 0, 0), nil},
	}
	for _, c := range cases {
		got, err := Split(c.bill, c.mode, c.payer, c.who, nil)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if total(got) != c.bill.Grand() {
			t.Fatalf("%s: shares %v add up to %d, not %d", c.name, got, total(got), c.bill.Grand())
		}
		for k, v := range c.want {
			if got[k] != v {
				t.Fatalf("%s: %s pays %d, want %d (%v)", c.name, k, got[k], v, got)
			}
		}
	}
}

func TestSplitWithNobodyOrderedIsRefused(t *testing.T) {
	if _, err := Split(Bill{Total: 60000}, ModeByOrder, "a", people(0, 0), nil); err != ErrNoWeight {
		t.Fatalf("by order with nothing ordered: %v", err)
	}
	if _, err := Split(Bill{Total: 60000}, ModeEqual, "x", people(0, 0), nil); err == nil {
		t.Fatal("a payer who is not one of the people was accepted")
	}
}

func TestCustomSharesAreAsTyped(t *testing.T) {
	got, err := Split(Bill{Total: 100000}, ModeCustom, "a", people(0, 0), map[string]int64{"a": 60123, "b": 30000})
	if err != nil || got["a"] != 60123 || got["b"] != 30000 {
		t.Fatalf("%v %v", got, err)
	}
}

func TestRoundingTies(t *testing.T) {
	for raw, want := range map[int64]int64{499: 0, 500: 1000, 1499: 1000, 1500: 2000, 2500: 3000} {
		if got := roundHalfUp(big.NewInt(raw), big.NewInt(1)); got != want {
			t.Fatalf("%d rounds to %d, want %d", raw, got, want)
		}
	}
}

func TestSplitAlwaysAddsUpToTheGrandTotal(t *testing.T) {
	rnd := rand.New(rand.NewPCG(7, 11))
	for i := 0; i < 3000; i++ {
		n := 1 + rnd.IntN(30)
		who := make([]Weight, n)
		for j := range who {
			who[j] = Weight{Key: string(rune('A' + j)), Amount: int64(rnd.IntN(400)) * 1000}
		}
		who[0].Amount += 1000
		bill := Bill{Total: int64(rnd.IntN(3_000_000)), Shipping: int64(rnd.IntN(60000)), Discount: int64(rnd.IntN(200000)), Tip: int64(rnd.IntN(50000))}
		payer := who[rnd.IntN(n)].Key
		for _, mode := range []string{ModeByOrder, ModeEqual} {
			got, err := Split(bill, mode, payer, who, nil)
			if err != nil {
				t.Fatalf("%s %+v: %v", mode, bill, err)
			}
			if total(got) != bill.Grand() || len(got) != n {
				t.Fatalf("%s %+v n=%d: %v adds up to %d, want %d", mode, bill, n, got, total(got), bill.Grand())
			}
			for k, v := range got {
				if v < 0 {
					t.Fatalf("%s: %s pays %d", mode, k, v)
				}
			}
		}
	}
}

func TestSplitHoldsBeyondInt64Products(t *testing.T) {
	bill := Bill{Total: maxMoney, Shipping: maxMoney, Tip: maxMoney}
	got, err := Split(bill, ModeByOrder, "a", people(maxMoney, maxMoney, maxMoney), nil)
	if err != nil || total(got) != bill.Grand() {
		t.Fatalf("%v %v", got, err)
	}
}

func TestVietQR(t *testing.T) {
	if crc16("123456789") != 0x29b1 {
		t.Fatalf("crc16 %04x", crc16("123456789"))
	}
	p := payload("970436", "0123456789", 55000, "Chi Vo tra sua")
	for _, want := range []string{"000201010212", "A000000727", "0006970436", "01100123456789", "540555000", "5802VN", "Chi Vo tra sua"} {
		if !strings.Contains(p, want) {
			t.Fatalf("payload %q lacks %q", p, want)
		}
	}
	if body := p[:len(p)-4]; !strings.HasSuffix(p, strings.ToUpper(strings.TrimLeft(crcHex(body), " "))) {
		t.Fatalf("the payload does not end with its own checksum: %q", p)
	}
	if !strings.HasPrefix(payload("970436", "1", 0, ""), "000201010211") {
		t.Fatal("a share of 0 must give a static code with no amount")
	}
}

func crcHex(s string) string {
	const hexDigits = "0123456789ABCDEF"
	c := crc16(s)
	return string([]byte{hexDigits[c>>12&15], hexDigits[c>>8&15], hexDigits[c>>4&15], hexDigits[c&15]})
}

func TestMemoKeepsThePersonWhole(t *testing.T) {
	if got := fold("Chốt đồ uống #13!"); got != "Chot do uong 13" {
		t.Fatalf("fold: %q", got)
	}
	long := memoFor("Buổi cà phê rất dài của cả nhóm văn phòng tầng mười hai", "Nguyễn Thị Linh")
	if len(long) > maxMemo || !strings.HasSuffix(long, " Nguyen Thi Linh") {
		t.Fatalf("memo %q (%d)", long, len(long))
	}
	if got := memoFor("Friday coffee", "Tuan"); got != "Friday coffee Tuan" {
		t.Fatalf("memo %q", got)
	}
	if got := memoFor("x", strings.Repeat("a", 80)); len(got) != maxMemo {
		t.Fatalf("a long name is cut to %d: %d", maxMemo, len(got))
	}
}

func TestQRPicture(t *testing.T) {
	img, err := pngDataURL(payload("970436", "0123456789", 125000, "Friday coffee Tuan"))
	if err != nil || !strings.HasPrefix(img, "data:image/png;base64,") {
		t.Fatalf("%v %.30s", err, img)
	}
}
