import { useCallback, useEffect, useState } from "react";

export type Theme = "light" | "dark";

// The one thing that the web UI keeps in the browser.
const storageKey = "factory.theme";

/** The theme that the person chose before. Light when they chose none. */
export function storedTheme(): Theme {
  try {
    return window.localStorage.getItem(storageKey) === "dark" ? "dark" : "light";
  } catch {
    // A browser that gives no storage: the theme lasts for this visit.
    return "light";
  }
}

/** Puts a theme on the page: the class dk on the root is the dark theme. */
export function applyTheme(theme: Theme): void {
  document.documentElement.classList.toggle("dk", theme === "dark");
}

/** The theme and the switch between the light and the dark one. The choice is kept in the browser. */
export function useTheme(): [Theme, () => void] {
  const [theme, setTheme] = useState<Theme>(storedTheme);
  useEffect(() => {
    applyTheme(theme);
  }, [theme]);
  const toggle = useCallback(() => {
    setTheme((now) => {
      const next = now === "dark" ? "light" : "dark";
      try {
        window.localStorage.setItem(storageKey, next);
      } catch {
        // Nothing to keep it in.
      }
      return next;
    });
  }, []);
  return [theme, toggle];
}
