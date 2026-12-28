package billing

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	qrcode "github.com/skip2/go-qrcode"
	"golang.org/x/text/unicode/norm"
)

// maxMemo is how long a bank's transfer note may be.
const maxMemo = 50

// crc16 is CRC-16/CCITT-FALSE, the checksum an EMV QR code ends with.
func crc16(text string) uint16 {
	crc := uint16(0xffff)
	for i := 0; i < len(text); i++ {
		crc ^= uint16(text[i]) << 8
		for b := 0; b < 8; b++ {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}

func tlv(tag, value string) string { return tag + fmt.Sprintf("%02d", len(value)) + value }

// fold drops accents and everything but letters, digits and spaces, as a bank's note field needs.
func fold(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(s) {
		switch {
		case r == 'đ':
			b.WriteRune('d')
		case r == 'Đ':
			b.WriteRune('D')
		case unicode.Is(unicode.Mn, r):
		case r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' '):
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// memoFor is "<meetup> <person>" within maxMemo: the person's name stays whole and the meetup name is cut first.
func memoFor(meetup, person string) string {
	p := fold(person)
	if len(p) >= maxMemo {
		return strings.TrimSpace(p[:maxMemo])
	}
	room := maxMemo - len(p) - 1
	m := fold(meetup)
	if len(m) > room {
		m = strings.TrimSpace(m[:room])
	}
	return strings.TrimSpace(m + " " + p)
}

// payload is the VietQR (NAPAS 247) text a banking app reads. It holds the
// account number, so it is only ever drawn, never sent as text.
func payload(bin, account string, amount int64, memo string) string {
	dynamic := amount > 0
	bank := tlv("00", bin) + tlv("01", account)
	merchant := tlv("00", "A000000727") + tlv("01", bank) + tlv("02", "QRIBFTTA")
	method := "11"
	if dynamic {
		method = "12"
	}
	body := tlv("00", "01") + tlv("01", method) + tlv("38", merchant) + tlv("53", "704")
	if dynamic {
		body += tlv("54", strconv.FormatInt(amount, 10))
	}
	body += tlv("58", "VN")
	if memo != "" {
		body += tlv("62", tlv("08", memo))
	}
	open := body + "6304"
	return open + fmt.Sprintf("%04X", crc16(open))
}

// pngDataURL draws text as a QR (error correction M, with its quiet zone) at least 400 px square.
func pngDataURL(text string) (string, error) {
	png, err := qrcode.Encode(text, qrcode.Medium, 512)
	if err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(png), nil
}
