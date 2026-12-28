// Package billing owns the bill split, the paid marks and the transfer QR: the
// money half of a meetup. Nothing here moves money; the app only works out who
// owes what and draws the transfer code.
package billing

import (
	"errors"
	"math/big"
)

// Split modes, as stored on the meetup.
const (
	ModeByOrder = "by_order"
	ModeEqual   = "equal"
	ModeCustom  = "custom"
)

// step is the rounding of every share a friend owes.
const step = 1000

// Bill is the receipt, in whole VND.
type Bill struct {
	Total, Shipping, Discount, Tip int64
}

// Grand is what is split: total + shipping - discount + tip, never below 0.
func (b Bill) Grand() int64 { return max(0, b.Total+b.Shipping-b.Discount+b.Tip) }

// Weight is one person of a split and what they ordered.
type Weight struct {
	Key    string
	Amount int64
}

// ErrNoWeight is by_order asked of people who ordered nothing between them.
var ErrNoWeight = errors.New("billing: nobody has an ordered amount")

// Split is the one place a share is worked out. All arithmetic is integer; the
// products pass 2^63, so they are big. In by_order and equal every share but the
// payer's is rounded to the nearest 1.000 (a tie up) and the payer takes what is
// left, so the shares add up to the grand total exactly. custom is the typed
// amounts, as typed.
func Split(b Bill, mode, payer string, people []Weight, typed map[string]int64) (map[string]int64, error) {
	out := make(map[string]int64, len(people))
	if mode == ModeCustom {
		for _, p := range people {
			out[p.Key] = typed[p.Key]
		}
		return out, nil
	}
	n := int64(len(people))
	grand := b.Grand()
	hasPayer := false
	var sum int64
	for _, p := range people {
		hasPayer = hasPayer || p.Key == payer
		sum += p.Amount
	}
	if !hasPayer {
		return nil, errors.New("billing: the payer is not one of the people")
	}
	if mode == ModeByOrder && sum <= 0 {
		return nil, ErrNoWeight
	}

	// The raw share of a person is num(weight) / den, exactly.
	den := big.NewInt(n)
	num := func(int64) *big.Int { return big.NewInt(grand) }
	if mode == ModeByOrder {
		pool := max(0, b.Total-b.Discount+b.Tip)
		den = new(big.Int).Mul(big.NewInt(sum), big.NewInt(n))
		num = func(w int64) *big.Int {
			a := new(big.Int).Mul(big.NewInt(pool), big.NewInt(w))
			a.Mul(a, big.NewInt(n))
			return a.Add(a, new(big.Int).Mul(big.NewInt(b.Shipping), big.NewInt(sum)))
		}
	}

	type other struct {
		key string
		num *big.Int
	}
	var others []other
	var taken int64
	for _, p := range people {
		if p.Key == payer {
			continue
		}
		nm := num(p.Amount)
		out[p.Key] = roundHalfUp(nm, den)
		taken += out[p.Key]
		others = append(others, other{p.Key, nm})
	}
	// Rounding many halves up can overshoot; walk back the share that was
	// rounded up the most until the others fit inside the grand total.
	for taken > grand {
		best := -1
		var bestGap *big.Int
		for i, o := range others {
			if out[o.key] < step {
				continue
			}
			gap := new(big.Int).Sub(new(big.Int).Mul(big.NewInt(out[o.key]), den), o.num)
			if best < 0 || gap.Cmp(bestGap) > 0 || (gap.Cmp(bestGap) == 0 && o.key < others[best].key) {
				best, bestGap = i, gap
			}
		}
		if best < 0 {
			return nil, errors.New("billing: the shares cannot be made to fit the grand total")
		}
		out[others[best].key] -= step
		taken -= step
	}
	out[payer] = grand - taken
	return out, nil
}

// roundHalfUp is num/den rounded to the nearest step, a tie going up.
func roundHalfUp(num, den *big.Int) int64 {
	top := new(big.Int).Mul(num, big.NewInt(2))
	top.Add(top, new(big.Int).Mul(den, big.NewInt(step)))
	q := new(big.Int).Quo(top, new(big.Int).Mul(den, big.NewInt(2*step)))
	return q.Int64() * step
}
