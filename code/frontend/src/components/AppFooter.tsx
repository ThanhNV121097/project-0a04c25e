import { Link } from "react-router-dom";
import { T, useContent, useList } from "../editable";
import PhotoCredits from "./PhotoCredits";
import { LegalLine } from "./PolicyPage";

/** The template's thin footer: one line, the four policies, the photo credit. `onGradient` for the blue sign-in ground. */
export default function AppFooter({ onGradient = false }: { onGradient?: boolean }) {
  const links = useList<{ label: string; to: string }>("app.footer.links");
  const label = useContent<string>("app.footer.label");
  const tone = onGradient ? "border-accent-ink/30 text-accent-ink" : "border-line text-ink-soft";
  return (
    <footer className={`mt-10 border-t pt-6 text-center text-fine ${tone}`}>
      <p><T k="app.footer.line" /></p>
      <LegalLine className="mt-1" />
      <nav aria-label={label} className="mt-2 flex flex-wrap justify-center gap-x-4 gap-y-1">
        {links.map((l, i) => (
          <Link key={l.to} to={l.to} className="underline-offset-2 hover:underline"><T k={`app.footer.links.${i}.label`} /></Link>
        ))}
      </nav>
      <PhotoCredits className={`mt-2 ${onGradient ? "[&_*]:text-accent-ink" : ""}`} />
    </footer>
  );
}
