import { useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { T } from "../editable";
import { enterAs } from "../lib/session";
import { signUpRequest, AUTH_LIMITS, type SignUpFailure } from "../lib/auth";
import { usePageMeta } from "../seo";
import { focusFirstInvalid } from "../lib/forms";
import AuthFrame from "../components/AuthFrame";
import Icon from "../components/Icon";
import { BTN, FIELD, LABEL } from "../lib/tone";

type SignUpError = SignUpFailure;

const MIN_PASSWORD = 8;

/** Create an organizer account. The role is never asked for: the server makes every sign-up an Organizer. */
export default function SignUp() {
  usePageMeta("pages.signUp.title", "pages.signUp.description");
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<SignUpError | "">("");
  const [busy, setBusy] = useState(false);
  const [short, setShort] = useState(false);

  // Typing is not capped at the limit, so a longer value reaches here and is named, not silently cut.
  const tooLong = (): "name" | "email" | "" => {
    if (name.trim().length > AUTH_LIMITS.name) return "name";
    return email.trim().length > AUTH_LIMITS.email ? "email" : "";
  };

  const submit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const form = e.currentTarget;
    if (!form.checkValidity()) {
      focusFirstInvalid(form);
      return;
    }
    // minLength only judges what a person typed, so a value set another way is checked here too.
    if (password.length < MIN_PASSWORD) {
      setShort(true);
      form.querySelector<HTMLElement>("#password")?.focus();
      return;
    }
    const long = tooLong();
    if (long) {
      setError(long);
      form.querySelector<HTMLElement>(`#${long}`)?.focus();
      return;
    }
    setBusy(true);
    setError("");
    try {
      const result = await signUpRequest({ name, email, password });
      if (!result.ok) {
        setError(result.error);
        form.querySelector<HTMLElement>(result.error === "taken" ? "#email" : "#name")?.focus();
        return;
      }
      enterAs(result.account);
    } catch {
      setError("generic");
    } finally {
      setBusy(false);
    }
  };

  const described = error ? "auth-error" : undefined;
  return (
    <AuthFrame page="signUp">
      <T k="pages.signUp.title" as="h2" className="text-h2 font-bold text-ink" />
      <form onSubmit={submit} className="mt-6 space-y-4">
        <div>
          <label htmlFor="name" className={LABEL}><T k="pages.signUp.name" /></label>
          <input id="name" required autoComplete="name" value={name} onChange={(e) => setName(e.target.value)} aria-invalid={error === "name" || undefined} aria-describedby={error === "name" ? described : undefined} className={FIELD} />
        </div>
        <div>
          <label htmlFor="email" className={LABEL}><T k="pages.signUp.email" /></label>
          <input id="email" type="email" required autoComplete="email" value={email} onChange={(e) => setEmail(e.target.value)} aria-invalid={error === "email" || error === "taken" || undefined} aria-describedby={error === "email" || error === "taken" ? described : undefined} className={FIELD} />
        </div>
        <div>
          <label htmlFor="password" className={LABEL}><T k="pages.signUp.password" /></label>
          <input id="password" type="password" required minLength={8} autoComplete="new-password" value={password} onChange={(e) => { setPassword(e.target.value); setShort(false); }} maxLength={AUTH_LIMITS.password} aria-invalid={short || undefined} className={FIELD} />
          <T k="pages.signUp.hint" as="p" className="mt-1 text-caption text-ink-soft" />
        </div>
        {error && <p id="auth-error" role="alert" className="text-body font-semibold text-danger-text"><T k={`pages.signUp.errors.${error}`} /></p>}
        <button type="submit" disabled={busy} data-testid="sign-up" className={`${BTN} w-full`}><Icon name="login" size={16} /><T k="pages.signUp.submit" /></button>
      </form>
      <hr className="my-6 border-line" />
      <p className="text-body"><T k="pages.signUp.have" /> <Link to="/sign-in" className="inline-flex items-center gap-1 font-semibold text-accent-text hover:underline"><Icon name="login" size={14} /><T k="pages.signUp.signIn" /></Link></p>
    </AuthFrame>
  );
}
