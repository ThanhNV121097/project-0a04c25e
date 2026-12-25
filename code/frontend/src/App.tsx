import { Route, Routes } from "react-router-dom";
import Home from "./pages/Home";
import SignIn from "./pages/SignIn";
import SignUp from "./pages/SignUp";
import Policy from "./pages/Policy";
import NotFound from "./pages/NotFound";
import ContactDock from "./components/ContactDock";
import { Motion } from "./motion";

/**
 * The router. Every page of the app draws its own shell: the signed-in screens
 * sit in AppShell (gradient sidebar, white top bar), the invite page and the
 * policies in PublicShell, sign-in and sign-up on the gradient.
 */
export default function App() {
  return (
    <>
      {/* The motion the owner chose, on every page: keep this one line. */}
      <Motion />
      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/sign-in" element={<SignIn />} />
        <Route path="/sign-up" element={<SignUp />} />
        <Route path="/policies/returns" element={<Policy name="returns" />} />
        <Route path="/policies/delivery" element={<Policy name="delivery" />} />
        <Route path="/policies/privacy" element={<Policy name="privacy" />} />
        <Route path="/policies/terms" element={<Policy name="terms" />} />
        {/* An address the site does not have: keep this the last route. */}
        <Route path="*" element={<NotFound />} />
      </Routes>
      <ContactDock />
    </>
  );
}
