/**
 * A VietQR transfer code: the EMV payload a banking app reads to fill in the
 * bank, the account, the amount and the note. Built from what the payer typed
 * on their Account page; nothing is looked up and nothing is sent anywhere.
 */

/** CRC-16/CCITT-FALSE, the checksum EMV QR codes end with. */
export function crc16(text: string): number {
  let crc = 0xffff;
  for (let i = 0; i < text.length; i += 1) {
    crc ^= text.charCodeAt(i) << 8;
    for (let b = 0; b < 8; b += 1) {
      crc = crc & 0x8000 ? ((crc << 1) ^ 0x1021) & 0xffff : (crc << 1) & 0xffff;
    }
  }
  return crc;
}

function tlv(tag: string, value: string): string {
  return tag + String(value.length).padStart(2, "0") + value;
}

/** A transfer note a bank accepts: no accents, letters, digits and spaces, 25 characters. */
export function foldMemo(text: string, max = 25): string {
  return text
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .replace(/đ/g, "d")
    .replace(/Đ/g, "D")
    .replace(/[^A-Za-z0-9 ]/g, "")
    .trim()
    .slice(0, max);
}

export interface TransferTo {
  bin: string;
  account: string;
  amount?: number;
  memo?: string;
}

export function vietQrPayload(to: TransferTo): string {
  const dynamic = Boolean(to.amount && to.amount > 0);
  const bank = tlv("00", to.bin) + tlv("01", to.account);
  const merchant = tlv("00", "A000000727") + tlv("01", bank) + tlv("02", "QRIBFTTA");
  let body = tlv("00", "01") + tlv("01", dynamic ? "12" : "11") + tlv("38", merchant) + tlv("53", "704");
  if (dynamic) body += tlv("54", String(Math.round(to.amount ?? 0)));
  body += tlv("58", "VN");
  const memo = foldMemo(to.memo ?? "");
  if (memo) body += tlv("62", tlv("08", memo));
  const open = `${body}6304`;
  return open + crc16(open).toString(16).toUpperCase().padStart(4, "0");
}
