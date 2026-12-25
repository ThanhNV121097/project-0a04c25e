import { useState } from "react";
import Icon from "./Icon";
import { useContent } from "../editable";
import { BTN_OUTLINE } from "../lib/tone";

/** Copies a link to the clipboard and says so. */
export default function CopyButton({ value, className = BTN_OUTLINE, testid }: { value: string; className?: string; testid?: string }) {
  const label = useContent<string>("app.copy.label");
  const done = useContent<string>("app.copy.done");
  const [copied, setCopied] = useState(false);
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(value);
    } catch {
      // The browser refused the clipboard; the link stays on screen to select.
    }
    setCopied(true);
    window.setTimeout(() => setCopied(false), 1800);
  };
  return (
    <button type="button" onClick={copy} className={className} data-testid={testid} aria-live="polite">
      <Icon name={copied ? "check" : "copy"} size={16} />
      {copied ? done : label}
    </button>
  );
}
