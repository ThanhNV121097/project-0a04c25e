import type { ReactNode } from "react";
import Icon from "./Icon";

/**
 * A transfer QR: the picture the server drew, with its quiet margin, on white so
 * a phone reads it. With no picture — the payer has not given bank details, or
 * it is still being drawn — it is a dashed frame saying so; nothing here is ever
 * a made-up code.
 */
export default function QrBox({ src, label, missing }: { src?: string; label: string; missing: ReactNode }) {
  if (!src) {
    return (
      <div data-testid="qr-missing" className="flex aspect-square w-full max-w-60 flex-col items-center justify-center gap-3 rounded border-2 border-dashed border-field p-5 text-center text-body text-ink-soft">
        <Icon name="qr" size={40} />
        <span>{missing}</span>
      </div>
    );
  }
  return <img data-testid="qr" src={src} alt={label} aria-label={label} className="aspect-square w-full max-w-60 rounded border border-line bg-surface" />;
}
