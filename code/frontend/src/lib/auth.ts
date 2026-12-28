/**
 * The one place the sign-up and sign-in pages reach the server: POST /v1/accounts
 * and POST /v1/sessions. The server answers `{ member }` or the project's error
 * envelope; the pages only ever see a person or one of a few failure names.
 */

/** The API base: the build bakes VITE_API_URL, deployment leaves it unset and the edge proxy answers /api. */
export const apiBase: string = import.meta.env.VITE_API_URL ?? "/api";

/** The longest a person may type, as the server refuses it. */
export const AUTH_LIMITS = { name: 80, email: 120, password: 72 } as const;

/** The signed-in person as the server describes them. */
export interface Self {
  id: string;
  name: string;
  email: string;
  role: "organizer" | "admin";
  avatar: string | null;
  reminder_channel: "email" | "zalo";
}

export type AuthFailure = "taken" | "invalid" | "wait" | "generic";
/** Sign-up also names the field that is over its limit. */
export type SignUpFailure = AuthFailure | "name" | "email" | "password";
export type AuthResult<F extends string = AuthFailure> = { ok: true; account: Self } | { ok: false; error: F };

interface Problem { error?: { details?: { field?: string; code?: string }[] } }

async function post(path: string, body: unknown): Promise<Response | null> {
  try {
    return await fetch(`${apiBase}/v1/${path}`, {
      method: "POST",
      credentials: "include",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify(body),
    });
  } catch {
    return null;
  }
}

async function personIn(res: Response): Promise<Self | null> {
  try {
    const out = (await res.json()) as { member?: Self };
    return out.member ?? null;
  } catch {
    return null;
  }
}

async function firstDetail(res: Response): Promise<{ field?: string; code?: string } | undefined> {
  try {
    return ((await res.json()) as Problem).error?.details?.[0];
  } catch {
    return undefined;
  }
}

/** Creates an Organizer account and signs the person in. */
export async function signUpRequest(input: { name: string; email: string; password: string }): Promise<AuthResult<SignUpFailure>> {
  const res = await post("accounts", { name: input.name.trim(), email: input.email.trim(), password: input.password });
  if (!res) return { ok: false, error: "generic" };
  if (res.status === 201) {
    const account = await personIn(res);
    return account ? { ok: true, account } : { ok: false, error: "generic" };
  }
  if (res.status === 409) return { ok: false, error: "taken" };
  if (res.status === 429) return { ok: false, error: "wait" };
  if (res.status === 422) {
    const d = await firstDetail(res);
    if (d?.code === "TOO_LONG" && (d.field === "name" || d.field === "email" || d.field === "password")) {
      return { ok: false, error: d.field };
    }
  }
  return { ok: false, error: "generic" };
}

/** Checks the password. One failure for every refusal: the server never says which of the two was wrong. */
export async function signInRequest(input: { email: string; password: string }): Promise<AuthResult> {
  const res = await post("sessions", { email: input.email.trim(), password: input.password });
  if (!res) return { ok: false, error: "generic" };
  if (res.status === 200) {
    const account = await personIn(res);
    return account ? { ok: true, account } : { ok: false, error: "generic" };
  }
  if (res.status === 401 || res.status === 422) return { ok: false, error: "invalid" };
  if (res.status === 429) return { ok: false, error: "wait" };
  return { ok: false, error: "generic" };
}
