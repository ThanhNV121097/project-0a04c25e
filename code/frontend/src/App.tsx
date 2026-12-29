import { lazy, Suspense } from "react";
import { Route, Routes } from "react-router-dom";
import Home from "./pages/Home";
import MeetupNew from "./pages/MeetupNew";
import MeetupDetail from "./pages/MeetupDetail";
import Survey from "./pages/Survey";
import Drinks from "./pages/Drinks";
import Account from "./pages/Account";
import Join from "./pages/Join";
import SignIn from "./pages/SignIn";
import SignUp from "./pages/SignUp";
import Policy from "./pages/Policy";
import NotFound from "./pages/NotFound";
import ShellLayout from "./components/ShellLayout";
import ContactDock from "./components/ContactDock";
import { Motion } from "./motion";

// Pages that carry the table kit (src/components/admin, src/components/ui) are loaded on demand,
// so the script every visitor downloads first does not hold the management area.
const Meetups = lazy(() => import("./pages/Meetups"));
const Bill = lazy(() => import("./pages/Bill"));
const Habits = lazy(() => import("./pages/Habits"));
const Admin = lazy(() => import("./pages/Admin"));
const AdminTable = lazy(() => import("./pages/AdminTable"));

/**
 * The router. The signed-in screens share ONE layout route (ShellLayout: the
 * gradient sidebar and white top bar stay mounted while the page inside
 * changes); the invite page and the policies draw PublicShell, sign-in and
 * sign-up the gradient, and the data tables the management layout.
 */
export default function App() {
  return (
    <>
      {/* The motion the owner chose, on every page: keep this one line. */}
      <Motion />
      <Suspense fallback={null}>
        <Routes>
          <Route element={<ShellLayout />}>
            <Route path="/" element={<Home />} />
            <Route path="/meetups" element={<Meetups />} />
            <Route path="/meetups/new" element={<MeetupNew />} />
            <Route path="/meetups/:id" element={<MeetupDetail />} />
            <Route path="/survey" element={<Survey />} />
            <Route path="/drinks" element={<Drinks />} />
            <Route path="/bill" element={<Bill />} />
            <Route path="/habits" element={<Habits />} />
            <Route path="/account" element={<Account />} />
            <Route path="/admin" element={<Admin />} />
          </Route>
          <Route path="/join/:code" element={<Join />} />
          <Route path="/sign-in" element={<SignIn />} />
          <Route path="/sign-up" element={<SignUp />} />
          <Route path="/policies/returns" element={<Policy name="returns" />} />
          <Route path="/policies/delivery" element={<Policy name="delivery" />} />
          <Route path="/policies/privacy" element={<Policy name="privacy" />} />
          <Route path="/policies/terms" element={<Policy name="terms" />} />
          <Route path="/admin/data/:table" element={<AdminTable />} />
          {/* An address the site does not have: keep this the last route. */}
          <Route path="*" element={<NotFound />} />
        </Routes>
      </Suspense>
      <ContactDock />
    </>
  );
}
