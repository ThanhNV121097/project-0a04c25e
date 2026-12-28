/**
 * THE WAY INTO THE MANAGEMENT AREA.
 *
 * Every CMS needs one and no two of them differ: an address, a password, one
 * button. It is also the screen a design turn is most likely to get subtly
 * wrong at the end of a long build — a form that is not a <form> (so Enter
 * does nothing), a password field that is a text field, an area whose pages
 * are gated while the door into them is not.
 *
 *   <SignInForm to="/admin" />          the form alone, wherever you put it
 *   <SignInPage title=… to="/admin" />  the whole screen, for when you do not
 *
 * It signs in with the server's session (POST /v1/sessions): the password is
 * checked, and the role comes from the account, never from a choice here.
 */
import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { Button, Field, Input } from "./index";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "../ui/card";
import { enterAs, useSession } from "../../lib/session";
import { signInRequest } from "../../lib/auth";

const REFUSED: Record<string, string> = {
  invalid: "The email or password is not right.",
  wait: "Too many attempts. Please wait a minute and try again.",
  generic: "Something went wrong. Please try again.",
};

/** The form alone: no card, no screen. Carries the management palette with
 *  it, so it is right wherever a design places it. */
export function SignInForm({ to = "/", note }: {
  to?: string;
  note?: React.ReactNode;
}) {
  const navigate = useNavigate();
  const session = useSession();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    if (!email.trim()) {
      setError("An email address is needed");
      return;
    }
    setBusy(true);
    setError("");
    const result = await signInRequest({ email, password });
    setBusy(false);
    if (!result.ok) {
      setError(REFUSED[result.error]);
      return;
    }
    enterAs(result.account);
  }

  return (
    <div data-dashboard="true" className="bg-transparent">
      {/* A <form>, so Enter in either field signs in — the one thing
          everybody tries and the commonest omission of a hand-written one. */}
      <form onSubmit={submit} className="grid gap-5">
        <Field label="Email" error={error}>
          <Input type="email" autoComplete="username" placeholder="you@example.com" value={email}
            onChange={(e) => { setEmail(e.target.value); setError(""); }} />
        </Field>
        <Field label="Password">
          <Input type="password" autoComplete="current-password" value={password}
            onChange={(e) => setPassword(e.target.value)} />
        </Field>
        <Button kind="primary" type="submit" className="h-9 w-full" disabled={busy}>Sign in</Button>
      </form>
      {note && <p className="mt-4 text-center text-sm text-ink-soft">{note}</p>}
      {session && (
        <p className="mt-4 text-center text-sm text-ink-soft">
          Signed in as {session.email}.{" "}
          <button type="button" onClick={() => navigate(to)} className="font-medium text-ink underline underline-offset-4">
            Continue
          </button>
        </p>
      )}
    </div>
  );
}

export default function SignInPage({ title, description, to = "/", note, brand }: {
  title: string;
  /** One line under the title: what this area is. */
  description?: string;
  /** Where "Continue" goes when someone is already signed in. */
  to?: string;
  /** A line under the button: who this area is for, who to ask for access. */
  note?: React.ReactNode;
  brand?: React.ReactNode;
}) {
  return (
    <div data-dashboard="true" className="flex min-h-svh flex-col items-center justify-center gap-6 bg-ground p-6 font-body md:p-10">
      <div className="flex w-full max-w-sm flex-col gap-6">
        {brand && <div className="flex items-center justify-center gap-2 font-medium text-ink">{brand}</div>}
        <Card className="shadow-xs">
          <CardHeader className="text-center">
            <CardTitle className="font-body text-xl">{title}</CardTitle>
            {description && <CardDescription>{description}</CardDescription>}
          </CardHeader>
          <CardContent>
            <SignInForm to={to} note={note} />
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
