import { describe, expect, it } from "vitest";
import { crc16, foldMemo, vietQrPayload } from "../lib/vietqr";

describe("crc16", () => {
  it("matches the CCITT-FALSE check value", () => {
    expect(crc16("123456789")).toBe(0x29b1);
  });
});

describe("foldMemo", () => {
  it("drops accents and symbols and keeps 25 characters", () => {
    expect(foldMemo("Chốt đồ uống #13!")).toBe("Chot do uong 13");
    expect(foldMemo("a".repeat(40))).toHaveLength(25);
  });
});

describe("vietQrPayload", () => {
  const payload = vietQrPayload({ bin: "970436", account: "0123456789", amount: 55000, memo: "Chi Vo tra sua" });

  it("carries the bank, the account, the amount and the note", () => {
    expect(payload.startsWith("000201010212")).toBe(true);
    expect(payload).toContain("A000000727");
    expect(payload).toContain("0006970436");
    expect(payload).toContain("01100123456789");
    expect(payload).toContain("540555000");
    expect(payload).toContain("5802VN");
    expect(payload).toContain("Chi Vo tra sua");
  });

  it("ends with its own checksum", () => {
    const body = payload.slice(0, -4);
    expect(payload.slice(-4)).toBe(crc16(body).toString(16).toUpperCase().padStart(4, "0"));
  });

  it("is a static code when no amount is given", () => {
    expect(vietQrPayload({ bin: "970436", account: "1" }).startsWith("000201010211")).toBe(true);
  });
});
