import { useState, type FormEvent } from "react";
import { Link, useNavigate } from "react-router-dom";
import { T } from "../editable";
import { signIn } from "../lib/session";
import { usePageMeta } from "../seo";
import { MAX_LENGTH, focusFirstInvalid } from "../lib/forms";
import AuthFrame from "../components/AuthFrame";
import Icon from "../components/Icon";
import { BTN, FIELD, LABEL } from "../lib/tone";

/** Create an organizer account. Mock: it signs the visitor in and opens the overview. */
export default function SignUp() {
  usePageMeta("pages.signUp.title", "pages.signUp.description");
  const navigate = useNavigate();
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");

  const submit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (!e.currentTarget.checkValidity()) {
      focusFirstInvalid(e.currentTarget);
      return;
    }
    signIn(email, name, "organizer");
    navigate("/");
  };

  return (
    <AuthFrame page="signUp">
      <T k="pages.signUp.title" as="h2" className="text-h2 font-bold text-ink" />
      <form onSubmit={submit} className="mt-6 space-y-4">
        <div>
          <label htmlFor="name" className={LABEL}><T k="pages.signUp.name" /></label>
          <input id="name" required autoComplete="name" value={name} onChange={(e) => setName(e.target.value)} maxLength={MAX_LENGTH.name} className={FIELD} />
        </div>
        <div>
          <label htmlFor="email" className={LABEL}><T k="pages.signUp.email" /></label>
          <input id="email" type="email" required autoComplete="email" value={email} onChange={(e) => setEmail(e.target.value)} maxLength={MAX_LENGTH.email} className={FIELD} />
        </div>
        <div>
          <label htmlFor="password" className={LABEL}><T k="pages.signUp.password" /></label>
          <input id="password" type="password" required minLength={8} autoComplete="new-password" maxLength={MAX_LENGTH.text} className={FIELD} />
          <T k="pages.signUp.hint" as="p" className="mt-1 text-caption text-ink-soft" />
        </div>
        <button type="submit" data-testid="sign-up" className={`${BTN} w-full`}><Icon name="login" size={16} /><T k="pages.signUp.submit" /></button>
      </form>
      <hr className="my-6 border-line" />
      <p className="text-body"><T k="pages.signUp.have" /> <Link to="/sign-in" className="inline-flex items-center gap-1 font-semibold text-accent-text hover:underline"><Icon name="login" size={14} /><T k="pages.signUp.signIn" /></Link></p>
    </AuthFrame>
  );
}
