/**
 * The stylesheet's own picture backgrounds, sized for the screen at build time.
 * vite.config.ts runs this over the built CSS only when the smaller copies of
 * the pictures exist (VITE_PICTURE_SIZES=1). This design draws no picture as a
 * CSS background, so there is nothing to rewrite and the stylesheet is returned
 * as it is.
 */
export function sizedBackgrounds(css: string): string {
  return css;
}
