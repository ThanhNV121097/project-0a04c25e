import qrcode from "qrcode-generator";

/** The dark and light squares of a QR code for `text`, drawn by the page as SVG. */
export function qrMatrix(text: string): boolean[][] {
  const qr = qrcode(0, "M");
  qr.addData(text);
  qr.make();
  const n = qr.getModuleCount();
  return Array.from({ length: n }, (_row, r) => Array.from({ length: n }, (_cell, c) => qr.isDark(r, c)));
}
