import { lazy, Suspense } from "react";
import { Route, Routes } from "react-router-dom";
import Home from "./pages/Home";
import MeetupNew from "./pages/MeetupNew";
import MeetupDetail from "./pages/MeetupDetail";
import Survey from "./pages/Survey";
import Drinks from "./pages/Drinks";
import Bill from "./pages/Bill";
import Account from "./pages/Account";
import Join from "./pages/Join";
import SignIn from "./pages/SignIn";
import SignUp from "./pages/SignUp";
import Policy from "./pages/Policy";
import NotFound from "./pages/NotFound";
import ContactDock from "./components/ContactDock";
import { Motion } from "./motion";

// Pages that carry the table kit (src/components/admin, src/components/ui) are loaded on demand,
// so the script every visitor downloads first does not hold the management area.
const Meetups = lazy(() => import("./pages/Meetups"));
const Habits = lazy(() => import("./pages/Habits"));
const Admin = lazy(() => import("./pages/Admin"));
const AdminMeetups = lazy(() => import("./pages/AdminMeetups"));
const AdminMembers = lazy(() => import("./pages/AdminMembers"));
const AdminVenues = lazy(() => import("./pages/AdminVenues"));
const AdminMenuItems = lazy(() => import("./pages/AdminMenuItems"));
const AdminResponses = lazy(() => import("./pages/AdminResponses"));
const AdminOrders = lazy(() => import("./pages/AdminOrders"));
const AdminPayments = lazy(() => import("./pages/AdminPayments"));
const AdminBanks = lazy(() => import("./pages/AdminBanks"));

/**
 * The router. Every page draws its own shell: the signed-in screens sit in
 * AppShell (gradient sidebar, white top bar), the invite page and the policies
 * in PublicShell, sign-in and sign-up on the gradient, the data tables in the
 * management layout.
 */
export default function App() {
  return (
    <>
      {/* The motion the owner chose, on every page: keep this one line. */}
      <Motion />
      <Suspense fallback={null}>
        <Routes>
          <Route path="/" element={<Home />} />
          <Route path="/meetups" element={<Meetups />} />
          <Route path="/meetups/new" element={<MeetupNew />} />
          <Route path="/meetups/:id" element={<MeetupDetail />} />
          <Route path="/survey" element={<Survey />} />
          <Route path="/drinks" element={<Drinks />} />
          <Route path="/bill" element={<Bill />} />
          <Route path="/habits" element={<Habits />} />
          <Route path="/account" element={<Account />} />
          <Route path="/join/:code" element={<Join />} />
          <Route path="/sign-in" element={<SignIn />} />
          <Route path="/sign-up" element={<SignUp />} />
          <Route path="/policies/returns" element={<Policy name="returns" />} />
          <Route path="/policies/delivery" element={<Policy name="delivery" />} />
          <Route path="/policies/privacy" element={<Policy name="privacy" />} />
          <Route path="/policies/terms" element={<Policy name="terms" />} />
          <Route path="/admin" element={<Admin />} />
          <Route path="/admin/data/meetups" element={<AdminMeetups />} />
          <Route path="/admin/data/members" element={<AdminMembers />} />
          <Route path="/admin/data/venues" element={<AdminVenues />} />
          <Route path="/admin/data/menu-items" element={<AdminMenuItems />} />
          <Route path="/admin/data/responses" element={<AdminResponses />} />
          <Route path="/admin/data/orders" element={<AdminOrders />} />
          <Route path="/admin/data/payments" element={<AdminPayments />} />
          <Route path="/admin/data/banks" element={<AdminBanks />} />
          {/* An address the site does not have: keep this the last route. */}
          <Route path="*" element={<NotFound />} />
        </Routes>
      </Suspense>
      <ContactDock />
    </>
  );
}
