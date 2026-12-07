import { lazy, Suspense } from "react";
import { BrowserRouter, Routes, Route } from "react-router-dom";
import { AuthProvider } from "./context/AuthContext";
import { Home } from "./pages/Home";
import { ScrollManager } from "./components/ScrollManager";

// Route-level code splitting (closes static-analysis finding SA-06, deferred at M2):
// the landing page stays in the main bundle, every other page is fetched on first
// navigation, so the initial JS chunk is no longer > 500 kB.
const FacilityDetail = lazy(() => import("./pages/FacilityDetail").then((m) => ({ default: m.FacilityDetail })));
const PadelBooking = lazy(() => import("./pages/PadelBooking").then((m) => ({ default: m.PadelBooking })));
const Membership = lazy(() => import("./pages/Membership").then((m) => ({ default: m.Membership })));
const Login = lazy(() => import("./pages/Login").then((m) => ({ default: m.Login })));
const Signup = lazy(() => import("./pages/Signup").then((m) => ({ default: m.Signup })));
const AdminContent = lazy(() => import("./pages/AdminContent").then((m) => ({ default: m.AdminContent })));
const DraftEditor = lazy(() => import("./pages/DraftEditor").then((m) => ({ default: m.DraftEditor })));
const Wallet = lazy(() => import("./pages/Wallet").then((m) => ({ default: m.Wallet })));
const Events = lazy(() => import("./pages/Events").then((m) => ({ default: m.Events })));
const NotFound = lazy(() => import("./pages/NotFound").then((m) => ({ default: m.NotFound })));

function PageFallback() {
  return (
    <div role="status" aria-live="polite" className="flex min-h-[50vh] items-center justify-center text-sm text-[var(--color-ink-soft)]">
      Loading…
    </div>
  );
}

function App() {
  return (
    <BrowserRouter>
      <AuthProvider>
        <ScrollManager />
        <Suspense fallback={<PageFallback />}>
          <Routes>
            <Route path="/" element={<Home />} />
            {/* One reusable template renders all facilities — see
                src/data/facilities.ts for each facility's content. */}
            <Route path="/facilities/:slug" element={<FacilityDetail />} />
            <Route path="/padel" element={<PadelBooking />} />
            <Route path="/membership" element={<Membership />} />
            <Route path="/login" element={<Login />} />
            <Route path="/signup" element={<Signup />} />
            <Route path="/admin/content" element={<AdminContent />} />
            <Route path="/admin/content/new" element={<DraftEditor />} />
            <Route path="/admin/content/:id" element={<DraftEditor />} />
            <Route path="/wallet" element={<Wallet />} />
            <Route path="/events" element={<Events />} />
            <Route path="*" element={<NotFound />} />
          </Routes>
        </Suspense>
      </AuthProvider>
    </BrowserRouter>
  );
}

export default App;
