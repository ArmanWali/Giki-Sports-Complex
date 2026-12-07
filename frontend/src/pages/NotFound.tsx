import { Link } from "react-router-dom";
import { Navbar } from "../components/Navbar";
import { usePageTitle } from "../components/ScrollManager";

export function NotFound() {
  usePageTitle("Page not found");
  return (
    <div className="flex min-h-screen flex-col bg-[var(--color-bg)]">
      <Navbar />
      <main id="main" className="flex flex-1 flex-col items-center justify-center gap-3 px-6 py-16 text-center">
        <h1 className="font-display text-3xl font-semibold text-[var(--color-ink)]">
          Page not found
        </h1>
        <p className="max-w-sm text-base text-[var(--color-ink-soft)]">
          That facility doesn't exist, or the link is out of date.
        </p>
        <div className="mt-3 flex flex-wrap justify-center gap-3">
          <Link
            to="/"
            className="inline-flex min-h-11 items-center rounded-lg bg-[var(--color-gold)] px-5 text-sm font-semibold text-[#17284d]"
          >
            Back to home
          </Link>
          <Link
            to="/#facilities"
            className="inline-flex min-h-11 items-center rounded-lg border border-[var(--color-border)] px-5 text-sm font-semibold text-[var(--color-ink)]"
          >
            See all facilities
          </Link>
        </div>
      </main>
    </div>
  );
}
