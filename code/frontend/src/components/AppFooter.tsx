import { Link } from "react-router-dom";
import { T, useContent, useList } from "../editable";
import PhotoCredits from "./PhotoCredits";
import { LegalLine } from "./PolicyPage";

/** The template's thin footer: one line, the four policies, the photo credit. */
export default function AppFooter() {
  const links = useList<{ label: string; to: string }>("app.footer.links");
  const label = useContent<string>("app.footer.label");
  return (
    <footer className="mt-10 border-t border-line pt-6 text-center text-fine text-ink-soft">
      <p><T k="app.footer.line" /></p>
      <LegalLine className="mt-1" />
      <nav aria-label={label} className="mt-2 flex flex-wrap justify-center gap-x-4 gap-y-1">
        {links.map((l, i) => (
          <Link key={l.to} to={l.to} className="hover:text-ink hover:underline"><T k={`app.footer.links.${i}.label`} /></Link>
        ))}
      </nav>
      <PhotoCredits className="mt-2" />
    </footer>
  );
}
