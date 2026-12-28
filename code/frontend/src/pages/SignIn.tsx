import { useState, type FormEvent } from "react";
import { Link, useNavigate } from "react-router-dom";
import { T } from "../editable";
import { signIn } from "../lib/session";
import { signInRequest, AUTH_LIMITS, type AuthFailure } from "../lib/auth";
import { usePageMeta } from "../seo";
import { MAX_LENGTH, focusFirstInvalid } from "../lib/forms";
import AuthFrame from "../components/AuthFrame";
import Icon from "../components/Icon";
import { BTN, FIELD, LABEL } from "../lib/tone";

/** Sign in with an email and password. One error for every refusal, so it never says which of the two was wrong. */
export default function SignIn() {
  usePageMeta("pages.signIn.title", "pages.signIn.description");
  const navigate = useNavigate();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<AuthFailure | "">("");
  const [busy, setBusy] = useState(false);

  const submit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (!e.currentTarget.checkValidity()) {
      focusFirstInvalid(e.currentTarget);
      return;
    }
    setBusy(true);
    setError("");
    try {
      const result = await signInRequest({ email, password });
      if (!result.ok) {
        setError(result.error);
        return;
      }
      signIn(result.account.email, result.account.name, result.account.role);
      navigate(result.account.role === "admin" ? "/admin" : "/");
    } catch {
      setError("generic");
    } finally {
      setBusy(false);
    }
  };

  return (
    <AuthFrame page="signIn">
      <T k="pages.signIn.title" as="h2" className="text-h2 font-bold text-ink" />
      <form onSubmit={submit} className="mt-6 space-y-4">
        <div>
          <label htmlFor="email" className={LABEL}><T k="pages.signIn.email" /></label>
          <input id="email" type="email" required autoComplete="email" value={email} onChange={(e) => setEmail(e.target.value)} maxLength={AUTH_LIMITS.email + 1} aria-describedby={error ? "auth-error" : undefined} className={FIELD} />
        </div>
        <div>
          <label htmlFor="password" className={LABEL}><T k="pages.signIn.password" /></label>
          <input id="password" type="password" required autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} maxLength={MAX_LENGTH.text} aria-describedby={error ? "auth-error" : undefined} className={FIELD} />
        </div>
        {error && <p id="auth-error" role="alert" className="text-body font-semibold text-danger-text"><T k={`pages.signIn.errors.${error}`} /></p>}
        <button type="submit" disabled={busy} data-testid="sign-in" className={`${BTN} w-full`}><Icon name="login" size={16} /><T k="pages.signIn.submit" /></button>
      </form>
      <hr className="my-6 border-line" />
      <p className="text-body"><T k="pages.signIn.noAccount" /> <Link to="/sign-up" className="font-semibold text-accent-text hover:underline"><T k="pages.signIn.create" /></Link></p>
      <T k="pages.signIn.invited" as="p" className="mt-2 text-body text-ink-soft" />
    </AuthFrame>
  );
}
