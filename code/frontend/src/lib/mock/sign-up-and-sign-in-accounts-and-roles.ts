import { collections, saveRecord } from "../../data";

/**
 * Mock accounts for the sign-up and sign-in story. Deleted when the backend
 * lands: the real endpoints keep the same answers (an account, or one of four
 * failures). The password check here is a toy digest; the server stores bcrypt.
 */

export type AuthFailure = "taken" | "invalid" | "wait" | "generic";
export interface Account { email: string; name: string; role: "organizer" | "admin" }
export type AuthResult = { ok: true; account: Account } | { ok: false; error: AuthFailure };

/** Every seeded member signs in with this, as the backend's SEED_DEMO_PASSWORD. */
const SEED_PASSWORD = "chotdemo1";
const ADMIN_EMAIL = "admin@example.com";
const KEY = "agentteam:mock-accounts";
const MINUTE = 60_000;

interface Made { id: string; email: string; name: string; hash: string }

function digest(text: string): string {
  let h = 5381;
  for (let i = 0; i < text.length; i += 1) h = ((h * 33) ^ text.charCodeAt(i)) >>> 0;
  return h.toString(36);
}

function readMade(): Made[] {
  try {
    const list = JSON.parse(localStorage.getItem(KEY) ?? "[]") as Made[];
    return Array.isArray(list) ? list : [];
  } catch {
    return [];
  }
}

const made: Made[] = readMade();

function memberRow(a: Made) {
  return { id: a.id, name: a.name, email: a.email, reminder_channel: "email", joined: new Date().toISOString().slice(0, 10) };
}

// The members store is in memory: put back the people who signed up before a reload.
made.forEach((a) => { void saveRecord("members", memberRow(a)); });

function find(email: string): { name: string; hash: string; role: Account["role"] } | null {
  const own = made.find((a) => a.email === email);
  if (own) return { name: own.name, hash: own.hash, role: "organizer" };
  const seeded = (collections().members ?? []).find((m) => String(m.email).toLowerCase() === email);
  if (!seeded) return null;
  return { name: String(seeded.name), hash: digest(SEED_PASSWORD), role: email === ADMIN_EMAIL ? "admin" : "organizer" };
}

/** Creates an organizer account and its members record, as POST sign-up will. */
export async function mockSignUp(input: { name: string; email: string; password: string }): Promise<AuthResult> {
  const email = input.email.trim().toLowerCase();
  if (find(email)) return { ok: false, error: "taken" };
  const account: Made = { id: `members-${Date.now().toString(36)}`, email, name: input.name.trim(), hash: digest(input.password) };
  made.push(account);
  try {
    localStorage.setItem(KEY, JSON.stringify(made));
  } catch {
    // Storage refused: the account lasts this page.
  }
  await saveRecord("members", memberRow(account));
  return { ok: true, account: { email, name: account.name, role: "organizer" } };
}

const misses: number[] = [];

/** Checks the password; the eleventh wrong try inside a minute is told to wait, as the limiter will. */
export async function mockSignIn(input: { email: string; password: string }): Promise<AuthResult> {
  const now = Date.now();
  while (misses.length > 0 && now - misses[0] > MINUTE) misses.shift();
  if (misses.length >= 10) return { ok: false, error: "wait" };
  const email = input.email.trim().toLowerCase();
  const found = find(email);
  if (!found || found.hash !== digest(input.password)) {
    misses.push(now);
    return { ok: false, error: "invalid" };
  }
  return { ok: true, account: { email, name: found.name, role: found.role } };
}
