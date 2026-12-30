import type { TableSpec } from "./AdminTable";

/** The management table of menu items: its address, its collection and the menu word that titles it. AdminTable draws every table. */
export const spec: TableSpec = { slug: "menu-items", collection: "menu_items", word: "menu" };
