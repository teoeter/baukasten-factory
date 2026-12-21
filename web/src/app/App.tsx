import { useEffect, useState } from "react";
import { useNotifications, usePerson, useWaiting } from "../api/useLive";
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
import { phone, useMedia } from "../ui/useMedia";
import { Header } from "./Header";
import { useRoute } from "./routes";
import { useTheme } from "./theme";

/** The shell of the web UI: the header, and below it the view that the address names. */
export function App() {
  const route = useRoute();
  const person = usePerson();
  const [theme, toggleTheme] = useTheme();
  const name = person.state === "ready" ? person.value.name : "";
  // How many runs wait for a person: the header says so on every view.
  const waiting = useWaiting();
  const waits = waiting.state === "ready" ? waiting.value.length : 0;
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
        view={route.view === "unknown" ? undefined : route.view}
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
        {route.view === "live" && !(narrow && over) && <Live key={route.runId} runId={route.runId} sheet={route.sheet} person={name} />}
        {route.view === "inbox" && <Inbox runId={route.runId} sheet={route.sheet} file={route.file} person={name} />}
        {route.view === "design" && <Design pkg={route.pkg} sheet={route.sheet} />}
        {route.view === "costs" && <Costs runId={route.runId} />}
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
