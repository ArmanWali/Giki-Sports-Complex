import { Link } from "react-router-dom";
import { MapPin } from "lucide-react";

const linkClass = "inline-flex min-h-8 items-center hover:text-[var(--color-accent)] hover:underline";

export function Footer() {
  return (
    <footer className="mt-10 border-t border-[var(--color-border)] pt-6 pb-6 text-sm text-[var(--color-ink-soft)]">
      <div className="grid gap-6 sm:grid-cols-3">
        <div>
          <p className="font-display text-base font-semibold text-[var(--color-ink)]">Visit</p>
          <p className="mt-2 flex items-start gap-1.5">
            <MapPin size={16} className="mt-0.5 shrink-0" aria-hidden="true" />
            <span>GIKI Sports Complex, Topi, Khyber Pakhtunkhwa</span>
          </p>
        </div>

        <nav aria-label="Footer: things to do">
          <p className="font-display text-base font-semibold text-[var(--color-ink)]">Things to do</p>
          <ul className="mt-1.5">
            <li><Link to="/#facilities" className={linkClass}>Facilities and timetables</Link></li>
            <li><Link to="/padel" className={linkClass}>Book a padel court</Link></li>
            <li><Link to="/membership" className={linkClass}>Get a gym pass</Link></li>
            <li><Link to="/events" className={linkClass}>Events</Link></li>
          </ul>
        </nav>

        <nav aria-label="Footer: more">
          <p className="font-display text-base font-semibold text-[var(--color-ink)]">More</p>
          <ul className="mt-1.5">
            <li><Link to="/#announcements" className={linkClass}>Announcements</Link></li>
            <li><Link to="/#achievements" className={linkClass}>Achievements</Link></li>
            <li>
              <a href="https://giki.edu.pk/" target="_blank" rel="noreferrer" className={linkClass}>
                giki.edu.pk<span className="sr-only"> (opens in a new tab)</span>
              </a>
            </li>
          </ul>
        </nav>
      </div>
    </footer>
  );
}
