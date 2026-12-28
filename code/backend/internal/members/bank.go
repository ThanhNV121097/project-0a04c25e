package members

import (
	"context"
	"strings"
)

// Bank is where a member takes transfers: what a VietQR needs, and the words under it.
// It is read by the billing package for the QR builder only and is never put in an answer as text.
type Bank struct {
	MemberName string
	BIN        string
	AccountNo  string
	Holder     string
	BankName   string
}

// Complete reports whether a transfer code can be drawn: a bank, an account number and a holder.
func (b Bank) Complete() bool {
	return b.BIN != "" && b.AccountNo != "" && strings.TrimSpace(b.Holder) != ""
}

// BankOf reads one member's bank details. An unknown member is pgx.ErrNoRows.
func (s *Service) BankOf(ctx context.Context, memberID string) (Bank, error) {
	var b Bank
	var no, holder, bank, bin *string
	err := s.pool.QueryRow(ctx, `
SELECT m.name, m.account_no, m.account_name, b.name, b.bin
FROM members m LEFT JOIN banks b ON b.id = m.bank_bin WHERE m.id = $1`, memberID).Scan(&b.MemberName, &no, &holder, &bank, &bin)
	if err != nil {
		return Bank{}, err
	}
	for dst, src := range map[*string]*string{&b.AccountNo: no, &b.Holder: holder, &b.BankName: bank, &b.BIN: bin} {
		if src != nil {
			*dst = *src
		}
	}
	return b, nil
}
