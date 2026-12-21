import { useEffect } from "react";
import type { RunSummary } from "../api/types";
import { Link, navigate } from "../ui/Link";
import { tabsOf } from "./words";

interface RunSwitchProps {
  /** The runs at work of the workspace. */
  runs: RunSummary[];
  /** The id of the run on the map. Empty when the map shows none. */
  current: string;
}

// How many tabs have a key: the keys 1 to 9.
const withKey = 9;

// Whether a key was typed into a field.
function inField(target: EventTarget | null): boolean {
  return target instanceof HTMLElement && (target.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(target.tagName));
}

/**
 * The row of the runs at work above the map: one tab for each run, by its
 * name. A click on a tab shows its run, and so does the key with its number.
 * The row is there only when it leads to another run (UC-0708).
 */
export function RunSwitch({ runs, current }: RunSwitchProps) {
  const tabs = tabsOf(runs);
  const shown = tabs.length > 1 || (tabs.length === 1 && tabs[0].id !== current);
  // The addresses of the tabs as one text, so that the keys are set up again only when a tab came, went or moved.
  const order = tabs.map((tab) => tab.to).join(" ");
  useEffect(() => {
    if (!shown) {
      return;
    }
    const onKey = (event: KeyboardEvent) => {
      // The place of the key, not its sign: the digits are in one place on every keyboard layout.
      const digit = /^Digit([1-9])$/.exec(event.code);
      if (!digit || event.metaKey || event.ctrlKey || event.altKey || event.shiftKey) {
        return;
      }
      // A field takes what is typed, and a sheet or the search lies over the row.
      if (inField(event.target) || document.querySelector('[role="dialog"]')) {
        return;
      }
      const to = order.split(" ")[Number(digit[1]) - 1];
      if (to) {
        event.preventDefault();
        navigate(to);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [shown, order]);

  if (!shown) {
    return null;
  }
  return (
    <nav className="col run-switch" aria-label="Runs at work" title="The keys 1 to 9 show the run of the tab with that number">
      <span className="eyebrow">Runs at work</span>
      <span className="views">
        {tabs.map((tab, i) => (
          <Link key={tab.id} to={tab.to} className={`vw${tab.id === current ? " vo" : ""}`} current={tab.id === current} label={tab.label}>
            {i < withKey && <span className="key">{i + 1}</span>}
            <span className="run-name">{tab.name}</span>
            {tab.started && <span className="mu">· {tab.started}</span>}
            <span className="mu">{tab.passed}</span>
          </Link>
        ))}
      </span>
    </nav>
  );
}
