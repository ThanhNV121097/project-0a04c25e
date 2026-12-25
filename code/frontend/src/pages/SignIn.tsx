import { useState, type FormEvent } from "react";
import { Link, useNavigate } from "react-router-dom";
import { T, useContent } from "../editable";
import { signIn } from "../lib/session";
import { usePageMeta } from "../seo";
import { MAX_LENGTH, focusFirstInvalid } from "../lib/forms";
import AuthFrame from "../components/AuthFrame";
import Icon from "../components/Icon";
import Select from "../components/Select";
import { BTN, FIELD, LABEL } from "../lib/tone";

/** Sign in. The session is the design's mock: any address works, and the role chooses which screens open. */
export default function SignIn() {
  usePageMeta("pages.signIn.title", "pages.signIn.description");
  const navigate = useNavigate();
  const [email, setEmail] = useState("");
  const [role, setRole] = useState("organizer");
  const roleLabel = useContent<string>("pages.signIn.role");
  const options = [
    { value: "organizer", label: useContent<string>("app.role.organizer") },
    { value: "admin", label: useContent<string>("app.role.admin") },
  ];

  const submit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (!e.currentTarget.checkValidity()) {
      focusFirstInvalid(e.currentTarget);
      return;
    }
    signIn(email, undefined, role);
    navigate(role === "admin" ? "/admin" : "/");
  };

  return (
    <AuthFrame page="signIn">
      <T k="pages.signIn.title" as="h2" className="text-h2 font-bold text-ink" />
      <form onSubmit={submit} noValidate={false} className="mt-6 space-y-4">
        <div>
          <label htmlFor="email" className={LABEL}><T k="pages.signIn.email" /></label>
          <input id="email" type="email" required autoComplete="email" value={email} onChange={(e) => setEmail(e.target.value)} maxLength={MAX_LENGTH.email} className={FIELD} />
        </div>
        <div>
          <label htmlFor="password" className={LABEL}><T k="pages.signIn.password" /></label>
          <input id="password" type="password" autoComplete="current-password" maxLength={MAX_LENGTH.text} className={FIELD} />
        </div>
        <div>
          <span id="role-label" className={LABEL}>{roleLabel}</span>
          <Select value={role} onChange={setRole} options={options} aria-label={roleLabel} />
        </div>
        <button type="submit" data-testid="sign-in" className={`${BTN} w-full`}><Icon name="login" size={16} /><T k="pages.signIn.submit" /></button>
      </form>
      <T k="pages.signIn.demo" as="p" className="mt-4 text-caption text-ink-soft" />
      <hr className="my-6 border-line" />
      <p className="text-body"><T k="pages.signIn.noAccount" /> <Link to="/sign-up" className="font-semibold text-accent-text hover:underline"><T k="pages.signIn.create" /></Link></p>
      <T k="pages.signIn.invited" as="p" className="mt-2 text-body text-ink-soft" />
    </AuthFrame>
  );
}
