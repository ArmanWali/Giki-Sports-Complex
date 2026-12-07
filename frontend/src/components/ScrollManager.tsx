import { useEffect } from "react";
import { useLocation } from "react-router-dom";

/**
 * Client-side navigation does not reset scroll like a full page load does.
 * New page → start at the top. Link with a #section → scroll to that section
 * (retrying briefly, because the section may render after data loads).
 */
export function ScrollManager() {
  const { pathname, hash } = useLocation();

  useEffect(() => {
    if (!hash) {
      window.scrollTo?.({ top: 0, left: 0, behavior: "auto" });
      return;
    }
    const id = decodeURIComponent(hash.slice(1));
    let tries = 0;
    let timer: number | undefined;
    const attempt = () => {
      const el = document.getElementById(id);
      if (el) {
        el.scrollIntoView?.({ block: "start" });
      } else if (tries++ < 20) {
        timer = window.setTimeout(attempt, 100);
      }
    };
    attempt();
    return () => window.clearTimeout(timer);
  }, [pathname, hash]);

  return null;
}

const SITE = "GIKI Sports Complex";

/** Sets the browser tab title so each page is identifiable in tabs, history and to screen readers. */
export function usePageTitle(title?: string | null) {
  useEffect(() => {
    document.title = title ? `${title} | ${SITE}` : SITE;
  }, [title]);
}
