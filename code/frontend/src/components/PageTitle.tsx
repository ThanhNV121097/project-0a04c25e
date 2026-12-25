import type { ReactNode } from "react";
import { SplitHeading } from "../motion";

/**
 * The screen's title at the left of the pale ground and its small accent
 * button(s) at the right. `k` is a content key whose words rise; `title` is a
 * record's own name.
 */
export default function PageTitle({ k, title, testid, children }: { k?: string; title?: ReactNode; testid?: string; children?: ReactNode }) {
  return (
    <div className="mb-6 flex flex-wrap items-center justify-between gap-x-4 gap-y-3">
      <div data-testid={testid} className="min-w-0">
        {k ? <SplitHeading k={k} as="h1" className="text-h1 font-bold text-ink" /> : <h1 className="text-h1 font-bold text-ink">{title}</h1>}
      </div>
      {children && <div className="flex flex-wrap items-center gap-2">{children}</div>}
    </div>
  );
}
