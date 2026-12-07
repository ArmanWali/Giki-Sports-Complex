import { Moon, Sun } from "lucide-react";
import { useTheme } from "../theme";

/** Light/dark switch. Labelled with the action it performs, and shows text on wide screens. */
export function ThemeToggle({ showLabel = false }: { showLabel?: boolean }) {
  const { theme, toggleTheme } = useTheme();
  const isDark = theme === "dark";
  const label = isDark ? "Switch to light mode" : "Switch to dark mode";

  return (
    <button
      type="button"
      onClick={toggleTheme}
      aria-label={label}
      title={label}
      className="inline-flex h-10 min-w-10 items-center justify-center gap-2 rounded-lg border border-[var(--color-border)] bg-[var(--color-card)] px-2.5 text-sm font-medium text-[var(--color-ink)] transition hover:bg-[var(--color-surface)] cursor-pointer"
    >
      {isDark ? <Sun size={18} aria-hidden="true" /> : <Moon size={18} aria-hidden="true" />}
      {showLabel && <span>{isDark ? "Light mode" : "Dark mode"}</span>}
    </button>
  );
}
