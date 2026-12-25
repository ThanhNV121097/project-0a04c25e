import { useContent } from "../editable";
import LogoMark from "./LogoMark";

/**
 * The business's logo: LogoMark beside the name in the display face. The colour
 * is inherited, so the sidebar sets it white and a card sets it blue.
 */
export default function Logo({ className = "" }: { className?: string }) {
  const src = useContent<string>("site.logo");
  const name = useContent<string>("site.name");
  if (src) {
    return <img src={src} alt={name} className={`h-8 w-auto ${className}`} />;
  }
  return (
    <span className={`inline-flex items-center gap-2 font-display text-h2 ${className}`}>
      <LogoMark className="h-7 w-7" />
      <span>{name}</span>
    </span>
  );
}
