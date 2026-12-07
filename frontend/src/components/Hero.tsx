import { Link } from "react-router-dom";
import { ArrowDown, Calendar, Dumbbell } from "lucide-react";
import { PadelRacket } from "./sportIcons";

const quickLinkClass =
  "inline-flex min-h-11 items-center gap-2 rounded-full border border-[var(--color-gold)]/40 bg-black/25 px-4 py-2 text-sm font-medium text-[#F3E6C4] transition-colors hover:bg-black/45 hover:border-[var(--color-gold)]";

export function Hero() {
  return (
    <section
      aria-labelledby="hero-heading"
      className="relative overflow-hidden rounded-2xl border border-[var(--color-gold)] bg-[#611220] px-6 py-12 text-center shadow-sm sm:py-16"
    >
      <div
        className="pointer-events-none absolute inset-0 bg-radial-[at_top] from-[#8B1E2D] to-[#611220]"
        aria-hidden="true"
      />

      <div className="relative z-10 mx-auto max-w-2xl">
        <img
          src="/giki-logo.png"
          alt="GIKI crest"
          className="mx-auto mb-4 h-16 w-16 object-contain drop-shadow-sm"
        />
        <p className="text-sm font-medium uppercase tracking-widest text-[#e6c98a]">
          Ghulam Ishaq Khan Institute
        </p>
        <h1
          id="hero-heading"
          className="font-display mt-2 text-4xl font-bold tracking-tight text-[#F3E6C4] sm:text-5xl"
        >
          GIKI Sports Complex
        </h1>
        <p className="mx-auto mt-3 max-w-xl text-base text-[#f1dfb5]">
          Timetables, padel booking and gym passes.
        </p>

        <div className="mt-6 flex items-center justify-center">
          <a
            href="#facilities"
            className="inline-flex min-h-12 items-center gap-2 rounded-xl bg-[var(--color-gold)] px-6 py-3 text-base font-semibold text-[#17284d] shadow-sm transition-all hover:brightness-105 active:scale-98"
          >
            Explore Facilities
            <ArrowDown size={18} aria-hidden="true" />
          </a>
        </div>

        <div className="mt-7 border-t border-[var(--color-gold)]/25 pt-5">
          <div className="flex flex-wrap items-center justify-center gap-2.5">
            <Link to="/padel" className={quickLinkClass}>
              <PadelRacket size={16} className="text-[var(--color-gold)]" aria-hidden="true" />
              <span>Padel Booking</span>
            </Link>
            <Link to="/membership" className={quickLinkClass}>
              <Dumbbell size={16} className="text-[var(--color-gold)]" aria-hidden="true" />
              <span>Gym Pass</span>
            </Link>
            <a href="#facilities" className={quickLinkClass}>
              <Calendar size={16} className="text-[var(--color-gold)]" aria-hidden="true" />
              <span>Timetables</span>
            </a>
          </div>
        </div>
      </div>
    </section>
  );
}
