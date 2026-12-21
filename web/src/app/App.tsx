import { useEffect, useState } from "react";
import type { Loaded } from "../api/useLive";
import type { Person, Place } from "../api/types";
import { useNotifications, usePerson, useRunsAtWork, useWaiting, useWorkspaces } from "../api/useLive";
import { Costs } from "../costs/Costs";
import { Design } from "../design/Design";
import { Inbox } from "../inbox/Inbox";
import { FullConsole } from "../live/FullConsole";
import { Live } from "../live/Live";
import { Notes } from "../notifications/Notes";
import { Reminder } from "../notifications/Reminder";
import { RulesSheet } from "../notifications/RulesSheet";
import { Search } from "../search/Search";
import { Link, navigate } from "../ui/Link";
import { workspaceOf, workspacesAt } from "../ui/place";
import { phone, useMedia } from "../ui/useMedia";
import { Workspaces } from "../workspaces/Workspaces";
import { Header } from "./Header";
import type { Route } from "./routes";
import { useRoute } from "./routes";
import type { Theme } from "./theme";
import { useTheme } from "./theme";

/**
 * The web UI. The address names the workspace that it shows, and another
 * workspace is another shell: everything is asked for again (ADR-0069).
 */
export function App() {
  const route = useRoute();
  const workspace = workspaceOf(window.location.pathname);
  // The theme is of the browser, not of a workspace: it is put on the page before the web API answers.
  const [theme, toggleTheme] = useTheme();
  const look: Look = { theme, toggleTheme };
  return <Shell key={workspace} route={route} look={look} />;
}

/** The theme and its switch, as the header shows them. */
interface Look {
  theme: Theme;
  toggleTheme: () => void;
}

/**
 * Asks which workspaces the web API serves, and shows the workspace of the
 * address. Without a workspace it shows the view of the workspaces alone.
 */
function Shell({ route, look }: { route: Route; look: Look }) {
  const [listed, setListed] = useState(0);
  const places = useWorkspaces(listed);
  const again = () => setListed((n) => n + 1);
  if (places.state === "loading") {
    return <div className="shell" aria-busy="true" />;
  }
  if (places.state === "missing") {
    // The address names a workspace that the web API does not serve.
    return (
      <Lobby person={{ state: "missing", message: places.message }} look={look}>
        <main className="stage stg">
          <div className="pn notice" role="alert">
            <h1 className="title">Nothing is here</h1>
            <p style={{ marginTop: 12 }}>
              {places.message} <Link to={workspacesAt}>Go to the workspaces.</Link>
            </p>
          </div>
        </main>
      </Lobby>
    );
  }
  if (places.state === "ready" && !places.value.some((p) => p.current)) {
    return <NoWorkspace places={places.value} onPlaces={again} look={look} />;
  }
  // A web API that does not answer shows in every view, as before.
  return <Desk route={route} places={places.state === "ready" ? places.value : []} onPlaces={again} look={look} />;
}

/** The header without a workspace, and below it what the web UI shows then. */
function Lobby({ person, look, children }: { person: Loaded<Person>; look: Look; children: React.ReactNode }) {
  return (
    <div className="shell">
      <Header view={undefined} person={person} bare theme={look.theme} onToggleTheme={look.toggleTheme} />
      <div className="body">{children}</div>
    </div>
  );
}

/** The web API serves no workspace: the view of the workspaces, whatever the address names. */
function NoWorkspace({ places, onPlaces, look }: { places: Place[]; onPlaces: () => void; look: Look }) {
  const person = usePerson();
  return (
    <Lobby person={person} look={look}>
      <Workspaces places={places} person={person.state === "ready" ? person.value.name : ""} onChanged={onPlaces} />
    </Lobby>
  );
}

interface DeskProps {
  route: Route;
  /** The workspaces that the web API serves. The one of the address is marked. */
  places: Place[];
  /** Called when a workspace was opened or closed. */
  onPlaces: () => void;
  look: Look;
}

/** The shell of one workspace: the header, and below it the view that the address names. */
function Desk({ route, places, onPlaces, look }: DeskProps) {
  const person = usePerson();
  const { theme, toggleTheme } = look;
  const name = person.state === "ready" ? person.value.name : "";
  // How many runs wait for a person: the header says so on every view.
  const waiting = useWaiting();
  const waits = waiting.state === "ready" ? waiting.value.length : 0;
  // The runs at work: the live view moves between them. Asked here, so that the row keeps its tabs when the map changes its run.
  const atWork = useRunsAtWork();
  // What the person is told: the bell, the bar and the list show it. It is
  // asked for again when the person read something or put it aside.
  const [told, setTold] = useState(0);
  const notes = useNotifications(told);
  const again = () => setTold((n) => n + 1);
  const over = route.view === "live" ? route.over : undefined;
  // A phone held upright: a short header, and a list or a sheet fills the page.
  const narrow = useMedia(phone);
  // The search lies over any view. The key ⌘K, or Ctrl K, opens and closes it.
  const [finding, setFinding] = useState(false);
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k") {
        event.preventDefault();
        setFinding((on) => !on);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  // The console in full screen has a header of its own.
  if (route.view === "console") {
    return <FullConsole key={route.runId} runId={route.runId} step={route.step} person={name} dark={theme === "dark"} onToggleTheme={toggleTheme} />;
  }

  return (
    <div className="shell">
      <Header
        view={route.view === "unknown" || route.view === "workspaces" ? undefined : route.view}
        workspace={places.find((p) => p.current)?.name}
        onWorkspaces={route.view === "workspaces"}
        person={person}
        waits={waits}
        news={notes.state === "ready" ? notes.value.new : 0}
        notesOpen={over === "notifications"}
        onFind={() => setFinding(true)}
        short={narrow}
        theme={theme}
        onToggleTheme={toggleTheme}
      />
      {/* The list and the rules say what waits themselves. On a phone the inbox does too: the bar would hide the decision. */}
      {notes.state === "ready" && !over && !(narrow && route.view === "inbox") && <Reminder notes={notes.value} open={route.view === "inbox" ? route.runId : undefined} now={new Date()} onChanged={again} />}
      <div className="body">
        {finding && <Search onClose={() => setFinding(false)} />}
        {over === "notifications" && notes.state === "ready" && <Notes notes={notes.value} now={new Date()} onChanged={again} onClose={() => navigate("/")} />}
        {over === "rules" && <RulesSheet onSaved={again} onClose={() => navigate("/")} />}
        {route.view === "live" && !(narrow && over) && <Live key={route.runId} runId={route.runId} sheet={route.sheet} person={name} atWork={atWork} />}
        {route.view === "inbox" && <Inbox runId={route.runId} sheet={route.sheet} file={route.file} person={name} />}
        {route.view === "design" && <Design pkg={route.pkg} sheet={route.sheet} />}
        {route.view === "costs" && <Costs runId={route.runId} />}
        {route.view === "workspaces" && <Workspaces places={places} person={name} onChanged={onPlaces} />}
        {route.view === "unknown" && (
          <main className="stage stg">
            <div className="pn notice" role="alert">
              <h1 className="title">Nothing is here</h1>
              <p style={{ marginTop: 12 }}>
                The web UI has no view at {route.path}. <Link to="/">Go to the live view.</Link>
              </p>
            </div>
          </main>
        )}
      </div>
    </div>
  );
}
