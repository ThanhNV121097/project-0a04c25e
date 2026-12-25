import { T, useContent, useList } from "../editable";
import { usePageMeta } from "../seo";

/**
 * A policy page — cancellations and refunds, delivery, privacy, terms — read from
 * content.json's `policies.<name>`: a title, a date and sections. Words only, no
 * picture. The look is the template's: a chart card whose pale header strip
 * holds the title, the text at a 70-character measure.
 */
export default function PolicyPage({ name, className = "" }: { name: string; className?: string }) {
  const base = `policies.${name}`;
  usePageMeta(`${base}.title`, `${base}.description`);
  const sections = useList<{ heading?: string; body?: string }>(`${base}.sections`);
  const updated = useContent<string | undefined>(`${base}.updated`);
  return (
    <article className={`rounded bg-surface shadow-md ${className}`} data-policy={name}>
      <div className="rounded-t border-b border-line bg-ground px-6 py-4">
        <T k={`${base}.title`} as="h1" className="text-h1 font-bold text-ink" />
        {updated && <T k={`${base}.updated`} as="p" className="mt-1 text-caption text-ink-soft" />}
      </div>
      <div className="space-y-6 px-6 py-6">
        {sections.map((s, i) => (
          <section key={i}>
            {s.heading && <T k={`${base}.sections.${i}.heading`} as="h2" className="text-h3 font-bold text-accent-text" />}
            {s.body && <T k={`${base}.sections.${i}.body`} as="p" className="mt-2 max-w-[70ch] whitespace-pre-line text-body" />}
          </section>
        ))}
      </div>
    </article>
  );
}

/**
 * The registered name and registration number, for the footer. Nothing shows
 * while both are empty.
 */
export function LegalLine({ className = "" }: { className?: string }) {
  const name = useContent<string | undefined>("legal.name");
  const number = useContent<string | undefined>("legal.registration");
  const label = useContent<string | undefined>("legal.registration_label");
  if (!name && !number) return null;
  return (
    <p className={`text-caption leading-relaxed ${className}`} data-legal>
      {name && <T k="legal.name" />}
      {name && number && " · "}
      {number && (
        <>
          {label ? <T k="legal.registration_label" /> : "Business registration no."} <T k="legal.registration" />
        </>
      )}
    </p>
  );
}
