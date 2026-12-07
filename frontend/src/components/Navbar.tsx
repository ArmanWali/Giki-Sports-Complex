import { useEffect, useState } from "react";
import { Link, useLocation } from "react-router-dom";
import { Menu, X } from "lucide-react";
import { useAuth } from "../context/AuthContext";
import { ThemeToggle } from "./ThemeToggle";

interface NavItem {
  label: string;
  to: string;
  /** Route path this item represents; used to mark the current page. */
  path?: string;
}

const PUBLIC_LINKS: NavItem[] = [
  { label: "Facilities", to: "/#facilities" },
  { label: "Book Padel", to: "/padel", path: "/padel" },
  { label: "Gym Pass", to: "/membership", path: "/membership" },
  { label: "Events", to: "/events", path: "/events" },
  { label: "News", to: "/#announcements" },
];

export function Navbar() {
  const [open, setOpen] = useState(false);
  const [isLoggingOut, setIsLoggingOut] = useState(false);
  const location = useLocation();
  const {
    user,
    checkError,
    logoutError,
    logout,
    retryCheckSession,
    clearLogoutError,
  } = useAuth();

  const canManageContent = Boolean(
    user &&
      (user.roles.includes("sports_director") ||
        user.roles.includes("super_admin"))
  );

  const links: NavItem[] = [
    ...PUBLIC_LINKS,
    ...(user ? [{ label: "My wallet", to: "/wallet", path: "/wallet" }] : []),
    ...(canManageContent
      ? [{ label: "Manage content", to: "/admin/content", path: "/admin/content" }]
      : []),
  ];

  const isCurrent = (item: NavItem) =>
    Boolean(item.path && (location.pathname === item.path || location.pathname.startsWith(item.path + "/")));

  // Close the mobile menu after navigating, and on Escape.
  useEffect(() => {
    setOpen(false);
  }, [location.pathname, location.hash]);

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(false);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [open]);

  const handleLogout = async () => {
    setIsLoggingOut(true);
    clearLogoutError();
    try {
      await logout();
    } catch {
      // logoutError is recorded in AuthContext and displayed
    } finally {
      setIsLoggingOut(false);
    }
  };

  return (
    <header className="sticky top-0 z-30 border-b border-[var(--color-border)] bg-[var(--color-card)]/95 backdrop-blur">
      <a href="#main" className="skip-link">
        Skip to main content
      </a>

      {logoutError && (
        <div
          role="alert"
          className="bg-red-50 border-b border-red-200 px-6 py-2 text-sm text-red-800 flex items-center justify-between"
        >
          <span>Sign out failed: {logoutError}</span>
          <div className="flex items-center gap-3">
            <button
              onClick={handleLogout}
              disabled={isLoggingOut}
              className="font-semibold text-red-900 underline cursor-pointer hover:text-red-950"
            >
              {isLoggingOut ? "Retrying..." : "Retry Sign Out"}
            </button>
            <button
              onClick={clearLogoutError}
              className="px-2 text-lg leading-none text-red-700 hover:text-red-900 font-bold cursor-pointer"
              aria-label="Dismiss sign out error"
            >
              &times;
            </button>
          </div>
        </div>
      )}

      <div className="mx-auto flex max-w-6xl items-center justify-between gap-4 px-4 py-2.5 sm:px-6">
        <Link to="/" className="flex shrink-0 items-center gap-2.5 rounded-md" aria-label="GIKI Sports Complex home">
          <img src="/giki-logo.png" alt="" className="h-9 w-9 object-contain" />
          <span className="font-display text-base font-semibold tracking-wide text-[var(--color-ink)]">
            GIKI Sports Complex
          </span>
        </Link>

        {/* Desktop navigation */}
        <nav aria-label="Main" className="hidden items-center gap-1 lg:flex">
          {links.map((l) => {
            const current = isCurrent(l);
            return (
              <Link
                key={l.label}
                to={l.to}
                aria-current={current ? "page" : undefined}
                className={`rounded-md px-3 py-2 text-sm font-medium transition-colors hover:bg-[var(--color-surface)] hover:text-[var(--color-accent)] ${
                  current
                    ? "text-[var(--color-accent)] underline decoration-2 underline-offset-8 decoration-[var(--color-gold)]"
                    : "text-[var(--color-ink-soft)]"
                }`}
              >
                {l.label}
              </Link>
            );
          })}
        </nav>

        <div className="flex items-center gap-2">
          {/* Session check retry badge when server or network is unreachable */}
          {checkError && (
            <div className="hidden items-center gap-1.5 rounded bg-amber-50 px-2.5 py-1 text-xs text-amber-800 border border-amber-200 lg:flex">
              <span>Session check failed</span>
              <button
                onClick={() => retryCheckSession()}
                className="font-medium underline cursor-pointer"
              >
                Retry
              </button>
            </div>
          )}

          <ThemeToggle />

          {/* Desktop account actions */}
          <div className="hidden items-center gap-2 lg:flex">
            {user ? (
              <>
                <span className="max-w-40 truncate pl-1 text-sm font-semibold text-[var(--color-ink)]" title={user.email}>
                  {user.displayName}
                </span>
                <button
                  onClick={handleLogout}
                  disabled={isLoggingOut}
                  className="h-10 rounded-lg border border-[var(--color-border)] bg-[var(--color-card)] px-3.5 text-sm font-semibold text-[var(--color-ink)] transition hover:bg-[var(--color-surface)] hover:text-[var(--color-accent)] disabled:opacity-50 cursor-pointer"
                >
                  {isLoggingOut ? "Signing out..." : "Sign Out"}
                </button>
              </>
            ) : (
              <>
                <Link
                  to="/login"
                  className="inline-flex h-10 items-center rounded-lg border border-[var(--color-border)] bg-[var(--color-card)] px-3.5 text-sm font-semibold text-[var(--color-ink)] transition hover:bg-[var(--color-surface)] hover:text-[var(--color-accent)]"
                >
                  Sign In
                </Link>
                <Link
                  to="/signup"
                  className="inline-flex h-10 items-center rounded-lg bg-[var(--color-maroon)] px-3.5 text-sm font-semibold text-white shadow-sm transition hover:bg-[var(--color-maroon-dark)]"
                >
                  Sign Up
                </Link>
              </>
            )}
          </div>

          {/* Mobile menu trigger */}
          <button
            className="inline-flex h-10 w-10 items-center justify-center rounded-lg border border-[var(--color-border)] text-[var(--color-ink)] lg:hidden cursor-pointer"
            onClick={() => setOpen((o) => !o)}
            aria-label={open ? "Close menu" : "Open menu"}
            aria-expanded={open}
            aria-controls="mobile-menu"
          >
            {open ? <X size={22} aria-hidden="true" /> : <Menu size={22} aria-hidden="true" />}
          </button>
        </div>
      </div>

      {/* Mobile navigation */}
      {open && (
        <nav
          id="mobile-menu"
          aria-label="Main (mobile)"
          className="flex flex-col border-t border-[var(--color-border)] px-4 py-2 lg:hidden"
        >
          {links.map((l) => {
            const current = isCurrent(l);
            return (
              <Link
                key={l.label}
                to={l.to}
                onClick={() => setOpen(false)}
                aria-current={current ? "page" : undefined}
                className={`rounded-md px-2 py-3 text-base font-medium ${
                  current
                    ? "bg-[var(--color-surface)] text-[var(--color-accent)]"
                    : "text-[var(--color-ink)]"
                }`}
              >
                {l.label}
              </Link>
            );
          })}

          <div className="mt-2 flex flex-col gap-2 border-t border-[var(--color-border)] py-3">
            {checkError && (
              <div className="flex items-center justify-between rounded bg-amber-50 px-3 py-2 text-sm text-amber-800 border border-amber-200">
                <span>Session check failed</span>
                <button onClick={() => retryCheckSession()} className="font-medium underline cursor-pointer">
                  Retry
                </button>
              </div>
            )}

            {user ? (
              <div className="flex items-center justify-between gap-3">
                <span className="truncate text-sm font-semibold text-[var(--color-ink)]">
                  {user.displayName}
                </span>
                <button
                  onClick={async () => {
                    setOpen(false);
                    await handleLogout();
                  }}
                  disabled={isLoggingOut}
                  className="h-11 rounded-lg border border-[var(--color-border)] px-4 text-sm font-semibold text-[var(--color-accent)] cursor-pointer"
                >
                  {isLoggingOut ? "Signing out..." : "Sign Out"}
                </button>
              </div>
            ) : (
              <div className="grid grid-cols-2 gap-2">
                <Link
                  to="/login"
                  onClick={() => setOpen(false)}
                  className="inline-flex h-11 items-center justify-center rounded-lg border border-[var(--color-border)] text-sm font-semibold text-[var(--color-ink)]"
                >
                  Sign In
                </Link>
                <Link
                  to="/signup"
                  onClick={() => setOpen(false)}
                  className="inline-flex h-11 items-center justify-center rounded-lg bg-[var(--color-maroon)] text-sm font-semibold text-white"
                >
                  Sign Up
                </Link>
              </div>
            )}
          </div>
        </nav>
      )}
    </header>
  );
}
