import type { MouseEvent, ReactNode } from "react";
import { within } from "./place";

/**
 * Moves the web UI to another address without loading the page again. The
 * shell hears the event and shows the view of the address. The address stays
 * inside the workspace that the page shows.
 */
export function navigate(to: string): void {
  to = within(to);
  if (to !== window.location.pathname + window.location.search) {
    window.history.pushState(null, "", to);
  }
  window.dispatchEvent(new PopStateEvent("popstate"));
}

interface LinkProps {
  to: string;
  className?: string;
  current?: boolean;
  /** What a screen reader calls the link, when its content is a sign. */
  label?: string;
  children: ReactNode;
}

/** A link to an address of the web UI, inside the workspace that the page shows. A click with a key held opens it as the browser does. */
export function Link({ to, className, current, label, children }: LinkProps) {
  const follow = (event: MouseEvent<HTMLAnchorElement>) => {
    if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) {
      return;
    }
    event.preventDefault();
    navigate(to);
  };
  return (
    <a href={within(to)} className={className} aria-current={current ? "page" : undefined} aria-label={label} onClick={follow}>
      {children}
    </a>
  );
}
