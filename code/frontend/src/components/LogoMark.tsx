/**
 * The mark: a cup with a tick in it — "chốt" is to lock something in. Drawn in
 * currentColor so it takes the sidebar's white or the sign-in card's blue.
 * public/favicon.svg is the same drawing.
 */
export default function LogoMark({ className = "" }: { className?: string }) {
  return (
    <svg viewBox="0 0 32 32" className={className} aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round">
      <path d="M5 9h17v9a7 7 0 0 1-7 7h-3a7 7 0 0 1-7-7z" />
      <path d="M22 11.5h1.5a3.5 3.5 0 0 1 0 7H22" />
      <path d="M10.5 16.5l3 3 5-6" />
    </svg>
  );
}
