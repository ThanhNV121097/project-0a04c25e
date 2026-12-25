import type { Tone } from "./meetup";

/**
 * The six status colours as class names, written out in full so Tailwind sees
 * them. Fills, edges and bars use the template's colours exactly; words use the
 * deeper `-text` step; a solid swatch that carries white words takes the step
 * deep enough for 4.5:1.
 */
export const TONES: Record<Tone, { bg: string; swatch: string; edge: string; text: string; ink: string; badge: string }> = {
  accent: { bg: "bg-accent", swatch: "bg-accent", edge: "border-l-accent", text: "text-accent-text", ink: "text-accent-ink", badge: "bg-accent/15 text-accent-text" },
  success: { bg: "bg-success", swatch: "bg-success", edge: "border-l-success", text: "text-success-text", ink: "text-status-ink", badge: "bg-success/15 text-success-text" },
  info: { bg: "bg-info", swatch: "bg-info", edge: "border-l-info", text: "text-info-text", ink: "text-status-ink", badge: "bg-info/15 text-info-text" },
  warning: { bg: "bg-warning", swatch: "bg-warning", edge: "border-l-warning", text: "text-warning-text", ink: "text-status-ink", badge: "bg-warning/20 text-warning-text" },
  danger: { bg: "bg-danger", swatch: "bg-danger-text", edge: "border-l-danger", text: "text-danger-text", ink: "text-danger-ink", badge: "bg-danger/15 text-danger-text" },
  secondary: { bg: "bg-secondary", swatch: "bg-ink-soft", edge: "border-l-secondary", text: "text-ink-soft", ink: "text-accent-ink", badge: "bg-secondary/15 text-ink-soft" },
};

/** Buttons and fields, one look everywhere. */
export const FOCUS = "focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent";
export const BTN = `inline-flex min-h-9 items-center justify-center gap-2 whitespace-nowrap rounded-sm bg-accent px-3.5 py-1.5 text-body font-semibold text-accent-ink shadow-sm transition-opacity hover:opacity-90 disabled:cursor-not-allowed disabled:opacity-50 ${FOCUS}`;
export const BTN_OUTLINE = `inline-flex min-h-9 items-center justify-center gap-2 whitespace-nowrap rounded-sm border border-field bg-surface px-3.5 py-1.5 text-body font-semibold text-ink transition-colors hover:bg-ground disabled:cursor-not-allowed disabled:opacity-50 ${FOCUS}`;
export const BTN_SUCCESS = `inline-flex min-h-9 items-center justify-center gap-2 whitespace-nowrap rounded-sm bg-success px-3.5 py-1.5 text-body font-semibold text-status-ink shadow-sm transition-opacity hover:opacity-90 disabled:cursor-not-allowed disabled:opacity-50 ${FOCUS}`;
export const FIELD = `min-h-10 w-full appearance-none rounded-sm border border-field bg-surface px-3 py-2 text-body text-ink placeholder:text-ink-soft disabled:cursor-not-allowed disabled:bg-ground ${FOCUS}`;
export const LABEL = "mb-1 block text-fine font-bold uppercase tracking-wider text-ink-soft";
