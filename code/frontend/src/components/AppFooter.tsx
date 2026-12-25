import { Link } from "react-router-dom";
import { T, useContent, useList } from "../editable";
import Icon, { type IconName } from "./Icon";
import PhotoCredits from "./PhotoCredits";
import { LegalLine } from "./PolicyPage";

/** The template's thin footer: one line, the four policies, the photo credit. `onGradient` for the blue sign-in ground. */
export default function AppFooter({ onGradient = false }: { onGradient?: boolean }) {
  const links = useList<{ label: string; to: string; icon: IconName }>("app.footer.links");
  const label = useContent<string>("app.footer.label");
  const tone = onGradient ? "border-accent-ink/30 text-accent-ink" : "border-line text-ink-soft";
  return (
    <footer className={`mt-10 border-t pt-6 text-center text-caption ${tone}`}>
      <p><T k="app.footer.line" /></p>
      <LegalLine className="mt-1" />
      <nav aria-label={label} className="mt-2 flex flex-wrap justify-center gap-x-4 gap-y-1">
        {links.map((l, i) => (
          <Link key={l.to} to={l.to} className="inline-flex items-center gap-1 underline-offset-2 hover:underline"><Icon name={l.icon} size={12} /><T k={`app.footer.links.${i}.label`} /></Link>
        ))}
      </nav>
      <PhotoCredits className="mt-2" />
    </footer>
  );
}
