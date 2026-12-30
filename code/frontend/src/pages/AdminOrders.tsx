import type { TableSpec } from "./AdminTable";

/** The management table of orders: its address, its collection and the menu word that titles it. AdminTable draws every table. */
export const spec: TableSpec = { slug: "orders", collection: "orders", word: "orders" };
