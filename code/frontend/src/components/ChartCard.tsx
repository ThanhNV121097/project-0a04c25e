import { useEffect, useRef, useState, type ReactNode } from "react";
import { Link } from "react-router-dom";
import Icon from "./Icon";
import { useContent } from "../editable";
import { FOCUS } from "../lib/tone";

export interface MenuItem {
  label: string;
  to?: string;
  onClick?: () => void;
}

/**
 * CHART CARD: a white card whose pale header strip carries a bold accent title
 * at the left and a three-dot menu at the right. Every panel of the app is one.
 */
export default function ChartCard({ title, menu = [], children, className = "", bodyClassName = "p-5" }: {
  title: ReactNode;
  menu?: readonly MenuItem[];
  children: ReactNode;
  className?: string;
  bodyClassName?: string;
}) {
  return (
    <div className={`min-w-0 rounded bg-surface shadow-md ${className}`}>
      <div className="flex items-center justify-between gap-3 rounded-t border-b border-line bg-ground px-5 py-3">
        <h2 className="min-w-0 text-h3 font-bold text-accent-text">{title}</h2>
        {menu.length > 0 && <More items={menu} />}
      </div>
      <div className={bodyClassName}>{children}</div>
    </div>
  );
}

function More({ items }: { items: readonly MenuItem[] }) {
  const label = useContent("app.cardMenu");
  const [open, setOpen] = useState(false);
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!open) return undefined;
    const away = (e: Event) => { if (!box.current?.contains(e.target as Node)) setOpen(false); };
    const esc = (e: KeyboardEvent) => { if (e.key === "Escape") setOpen(false); };
    document.addEventListener("pointerdown", away);
    document.addEventListener("keydown", esc);
    return () => {
      document.removeEventListener("pointerdown", away);
      document.removeEventListener("keydown", esc);
    };
  }, [open]);
  const row = "flex w-full items-center px-4 py-2 text-left text-body text-ink hover:bg-ground";
  return (
    <div ref={box} className="relative">
      <button type="button" aria-label={label} aria-haspopup="menu" aria-expanded={open} onClick={() => setOpen((o) => !o)}
        className={`inline-flex h-10 w-10 items-center justify-center rounded-sm text-ink-soft hover:bg-surface hover:text-ink ${FOCUS}`}>
        <Icon name="more-vertical" size={16} />
      </button>
      {open && (
        <ul role="menu" className="absolute right-0 top-full z-20 mt-1 min-w-44 rounded border border-line bg-surface py-1 shadow-md">
          {items.map((i) => (
            <li key={i.label} role="none">
              {i.to ? (
                <Link role="menuitem" to={i.to} className={row} onClick={() => setOpen(false)}>{i.label}</Link>
              ) : (
                <button type="button" role="menuitem" className={row} onClick={() => { i.onClick?.(); setOpen(false); }}>{i.label}</button>
              )}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
