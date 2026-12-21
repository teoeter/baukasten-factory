import type { Loaded } from "../api/useLive";
import type { Person } from "../api/types";
import { Bell } from "../notifications/Bell";
import { Link } from "../ui/Link";
import { workspacesAt } from "../ui/place";
import type { View } from "./routes";
import type { Theme } from "./theme";

interface HeaderProps {
  view: View | undefined;
  person: Loaded<Person>;
  /** How many runs wait for a person. */
  waits?: number;
  /** How many notifications the person did not read, and whether their list is open. */
  news?: number;
  notesOpen?: boolean;
  /** Opens the search. */
  onFind?: () => void;
  /** A narrow screen: the header has the logo and one way on, and no more. */
  short?: boolean;
  /** The name of the workspace that the page shows. It leads to the view of the workspaces. */
  workspace?: string;
  /** No workspace is served: the header has the logo, the theme and the person, and no way into a workspace. */
  bare?: boolean;
  /** The view of the workspaces shows. */
  onWorkspaces?: boolean;
  theme: Theme;
  onToggleTheme: () => void;
}

const views: { view: View; to: string; name: string }[] = [
  { view: "live", to: "/", name: "Live" },
  { view: "inbox", to: "/inbox", name: "Inbox" },
  { view: "design", to: "/design", name: "Design" },
  { view: "costs", to: "/costs", name: "Costs" },
];

/** The header of every screen: the workspace, the four views, the search, a new run, the bell, the theme and the person. */
export function Header({ view, person, waits = 0, news = 0, notesOpen = false, onFind, short = false, workspace, bare = false, onWorkspaces = false, theme, onToggleTheme }: HeaderProps) {
  const name = person.state === "ready" ? person.value.name : "";
  const logo = (
    <Link to="/" className="logo g">
      <svg width="26" height="26" viewBox="0 0 26 26" aria-hidden="true">
        <rect x="1" y="14" width="11" height="11" rx="3" fill="var(--pri)" />
        <rect x="14" y="14" width="11" height="11" rx="3" fill="var(--pri)" />
        <rect x="7.5" y="1" width="11" height="11" rx="3" fill="#ffcc00" />
      </svg>
      Baukasten Factory
    </Link>
  );
  const themeSwitch = (
    <button
      type="button"
      className="b b2"
      style={{ padding: "0 14px" }}
      onClick={onToggleTheme}
      aria-pressed={theme === "dark"}
      aria-label="Switch between the light and the dark theme"
    >
      <svg width="16" height="16" viewBox="0 0 16 16" aria-hidden="true">
        <circle cx="8" cy="8" r="6.5" fill="none" stroke="currentColor" strokeWidth="1.8" />
        <path d="M8 1.5a6.5 6.5 0 010 13z" fill="currentColor" />
      </svg>
      {theme === "dark" ? "Light" : "Dark"}
    </button>
  );
  const who = (
    <span className="avatar" role="img" aria-label={name ? `Signed in as ${name}` : "Nobody is named for this browser"} title={name || undefined}>
      {name ? name[0].toUpperCase() : "?"}
    </span>
  );
  if (bare) {
    return (
      <header className="header header-bare">
        {logo}
        {themeSwitch}
        {who}
      </header>
    );
  }
  if (short) {
    // The live view leads to what waits, and every other view leads back to it.
    const onLive = view === "live" && !notesOpen;
    return (
      <header className="header header-short">
        {logo}
        <nav className="views" aria-label="Views of the factory">
          {onLive ? (
            <>
              <Bell news={news} open={false} />
              <Link to="/inbox" className="vw" label={waits > 0 ? `Inbox, ${waits} ${waits === 1 ? "run waits" : "runs wait"} for a person` : undefined}>
                Inbox
                {waits > 0 && <span className="count">{waits}</span>}
              </Link>
            </>
          ) : (
            <Link to="/" className="vw">
              Live
            </Link>
          )}
        </nav>
      </header>
    );
  }
  return (
    <header className="header">
      {logo}
      {workspace !== undefined && (
        <Link to={workspacesAt} className="vw place-tab" current={view === undefined && onWorkspaces} label={`Workspace ${workspace}. Choose another`}>
          {workspace}
        </Link>
      )}
      <nav className="views" aria-label="Views of the factory">
        {views.map((v) => (
          <Link key={v.view} to={v.to} className={`vw${view === v.view ? " vo" : ""}`} current={view === v.view} label={v.view === "inbox" && waits > 0 ? `Inbox, ${waits} ${waits === 1 ? "run waits" : "runs wait"} for a person` : undefined}>
            {v.name}
            {v.view === "inbox" && waits > 0 && <span className="count">{waits}</span>}
          </Link>
        ))}
      </nav>
      <button type="button" className="find" onClick={onFind} aria-label="Find a run, a step, a module, or do something" aria-keyshortcuts="Meta+K Control+K">
        <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" aria-hidden="true">
          <circle cx="7" cy="7" r="4.5" />
          <path d="M10.5 10.5L14 14" />
        </svg>
        <span>Find a run, a step, a module, or do something</span>
        <span className="key">⌘K</span>
      </button>
      <Link to="/new" className="b b1">
        New run
      </Link>
      <Bell news={news} open={notesOpen} />
      {themeSwitch}
      {who}
    </header>
  );
}
