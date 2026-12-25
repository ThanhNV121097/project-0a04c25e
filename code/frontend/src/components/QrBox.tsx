import type { ReactNode } from "react";
import Icon from "./Icon";
import { qrMatrix } from "../lib/qr";

/**
 * A transfer QR drawn from its payload, with a quiet margin and the darkest ink
 * on white so a phone reads it. With no payload — the payer has not given bank
 * details — it is a dashed frame saying so; nothing here is ever a made-up code.
 */
export default function QrBox({ payload, label, missing }: { payload?: string; label: string; missing: ReactNode }) {
  if (!payload) {
    return (
      <div data-testid="qr-missing" className="flex aspect-square w-full max-w-60 flex-col items-center justify-center gap-3 rounded border-2 border-dashed border-field p-5 text-center text-body text-ink-soft">
        <Icon name="qr" size={40} />
        <span>{missing}</span>
      </div>
    );
  }
  const rows = qrMatrix(payload);
  const n = rows.length;
  const cells = rows.flatMap((row, y) => row.map((dark, x) => (dark ? `M${x + 4} ${y + 4}h1v1h-1z` : ""))).join("");
  return (
    <svg data-testid="qr" viewBox={`0 0 ${n + 8} ${n + 8}`} role="img" aria-label={label} className="aspect-square w-full max-w-60 rounded border border-line bg-surface text-status-ink" shapeRendering="crispEdges">
      <path d={cells} fill="currentColor" />
    </svg>
  );
}
