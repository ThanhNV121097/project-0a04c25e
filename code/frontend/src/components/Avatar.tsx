import { Picture } from "../picture";

/** A person: their photo when there is one, otherwise their initials. Never a stranger's face. */
export default function Avatar({ name, src, size = 32, className = "" }: { name: string; src?: string; size?: number; className?: string }) {
  const initials = name.split(/\s+/).filter(Boolean).slice(-2).map((w) => w[0]?.toUpperCase()).join("");
  const box = { width: size, height: size };
  if (src) {
    return (
      <span style={box} className={`inline-block shrink-0 overflow-hidden rounded-pill ${className}`}>
        <Picture src={src} alt="" width={size} height={size} sizes={`${size}px`} loading="eager" className="h-full w-full object-cover" />
      </span>
    );
  }
  return (
    <span style={box} aria-hidden="true" className={`inline-flex shrink-0 items-center justify-center rounded-pill bg-accent-soft text-fine font-bold text-accent-text ${className}`}>
      {initials}
    </span>
  );
}
