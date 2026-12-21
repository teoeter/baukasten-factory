import { useEffect, useState } from "react";
import { ApiError, followRun, getApprovals, getAttempt, getConsole, getFactory, getFile, getFindings, getLimits, getMe, getNotificationRules, getPackage, getRun, getSetup, getWorkspace, listCosts, listDecisions, listMarkets, listNotifications, listPackages, listRuns, listSkills, listFolders, listWaiting, listWorkspaces, search } from "./client";
import type { Approvals, Attempt, ConsoleLine, Costs, DecisionLog, Factory, FileView, Findings, Found, Limits, Market, NotificationRules, Notifications, OnePackage, Packages, Person, Run, RunSummary, Skills, Wait, Working, Folders, Place, Setup, Workspace } from "./types";

/** What a view knows about something it asked the web API for. */
export type Loaded<T> =
  | { state: "loading" }
  | { state: "ready"; value: T }
  | { state: "missing"; message: string }
  | { state: "failed"; message: string };

function failure(error: unknown): { state: "missing" | "failed"; message: string } {
  if (error instanceof ApiError && error.status === 404) {
    return { state: "missing", message: error.message };
  }
  // The web API answered and said why not: its message is for a person.
  if (error instanceof ApiError && error.status < 500) {
    return { state: "failed", message: error.message };
  }
  const message = error instanceof Error ? error.message : String(error);
  return { state: "failed", message: `The web API did not answer: ${message}` };
}

/** The person of this browser, as the web API names them. */
export function usePerson(): Loaded<Person> {
  const [person, setPerson] = useState<Loaded<Person>>({ state: "loading" });
  useEffect(() => {
    let alive = true;
    getMe().then(
      (value) => alive && setPerson({ state: "ready", value }),
      (error: unknown) => alive && setPerson(failure(error)),
    );
    return () => {
      alive = false;
    };
  }, []);
  return person;
}

/** The factory of the workspace. again says when to ask again: a change of the packages changes it. */
export function useFactory(again = 0): Loaded<Factory> {
  const [factory, setFactory] = useState<Loaded<Factory>>({ state: "loading" });
  useEffect(() => {
    let alive = true;
    getFactory().then(
      (value) => alive && setFactory({ state: "ready", value }),
      (error: unknown) => alive && setFactory(failure(error)),
    );
    return () => {
      alive = false;
    };
  }, [again]);
  return factory;
}

// How long to wait before asking again for a run that is not there yet.
const askAgainAfter = 5000;

/** One run, kept in step with the web API. */
export function useRun(id: string): Loaded<Run> {
  return useLiveRun(id).run;
}

const nothingAtWork: Working = { seq: 0, lines: 0 };

/**
 * One run, kept in step with the web API, and the attempt whose session is
 * at work. A run that is not there is asked for again: the newest run
 * appears as soon as one starts.
 */
export function useLiveRun(id: string): { run: Loaded<Run>; working: Working } {
  const [run, setRun] = useState<Loaded<Run>>({ state: "loading" });
  const [working, setWorking] = useState<Working>(nothingAtWork);
  useEffect(() => {
    let alive = true;
    let end = () => {};
    let timer: ReturnType<typeof setTimeout> | undefined;
    setRun({ state: "loading" });
    setWorking(nothingAtWork);

    const ask = () => {
      getRun(id).then(
        (value) => {
          if (!alive) {
            return;
          }
          setRun({ state: "ready", value });
          end = followRun(
            id,
            (next) => alive && setRun({ state: "ready", value: next }),
            (next) => alive && setWorking(next),
          );
        },
        (error: unknown) => {
          if (!alive) {
            return;
          }
          setRun(failure(error));
          timer = setTimeout(ask, askAgainAfter);
        },
      );
    };
    ask();

    return () => {
      alive = false;
      end();
      clearTimeout(timer);
    };
  }, [id]);
  return { run, working };
}

/** Something that is asked for once, and again when again changes. */
function useLoaded<T>(load: () => Promise<T>, again: string): Loaded<T> {
  const [value, setValue] = useState<Loaded<T>>({ state: "loading" });
  useEffect(() => {
    let alive = true;
    load().then(
      (got) => alive && setValue({ state: "ready", value: got }),
      (error: unknown) => alive && setValue(failure(error)),
    );
    return () => {
      alive = false;
    };
    // load is a new function on each render: again says when to ask.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [again]);
  return value;
}

/** What a person needs to know before a run starts. */
export function useWorkspace(): Loaded<Workspace> {
  return useLoaded(getWorkspace, "");
}

// How often the web UI asks what waits for a person.
const askWaitingEvery = 5000;

/**
 * The runs that wait for a person, asked for again every few seconds and
 * when again changes: a decision of this browser changes what waits.
 */
export function useWaiting(again = 0): Loaded<Wait[]> {
  const [tick, setTick] = useState(0);
  useEffect(() => {
    const timer = setInterval(() => setTick((n) => n + 1), askWaitingEvery);
    return () => clearInterval(timer);
  }, []);
  return useLoaded(listWaiting, `${again} ${tick}`);
}

// How often the web UI asks which runs are at work.
const askRunsEvery = 5000;

/**
 * The runs that a program holds now, asked for again every few seconds.
 * Empty until the web API answered, and when it did not.
 */
export function useRunsAtWork(): RunSummary[] {
  const [tick, setTick] = useState(0);
  useEffect(() => {
    const timer = setInterval(() => setTick((n) => n + 1), askRunsEvery);
    return () => clearInterval(timer);
  }, []);
  const runs = useLoaded(listRuns, String(tick));
  return runs.state === "ready" ? runs.value.filter((run) => run.at_work) : [];
}

/** What a person decides at the gate that a run waits at. again says when to ask again. */
export function useApprovals(run: string, again: string): Loaded<Approvals> {
  return useLoaded(() => (run ? getApprovals(run) : new Promise<Approvals>(() => {})), `${run} ${again}`);
}

/** One file of an approval with its changes. An empty path asks for nothing. */
export function useFile(run: string, path: string, again: string): Loaded<FileView> {
  return useLoaded(() => (path ? getFile(run, path) : new Promise<FileView>(() => {})), `${run} ${path} ${again}`);
}

/** Why a step still failed its gate after the last attempt. */
export function useFindings(run: string, again: string): Loaded<Findings> {
  return useLoaded(() => getFindings(run), `${run} ${again}`);
}

/** The record of decisions. again says when to ask again. */
export function useDecisions(again = 0): Loaded<DecisionLog> {
  return useLoaded(listDecisions, String(again));
}

/** What the runs of the workspace spent. again says when to ask again. */
export function useCosts(again = 0): Loaded<Costs> {
  return useLoaded(listCosts, String(again));
}

/** The three cost limits of the runner settings. again says when to ask again. */
export function useLimits(again = 0): Loaded<Limits> {
  return useLoaded(getLimits, String(again));
}

/** The installed packages. again says when to ask again. */
export function usePackages(again = 0): Loaded<Packages> {
  return useLoaded(listPackages, String(again));
}

/** One installed package with the numbers of its checks in the runs. */
export function usePackage(name: string, again = 0): Loaded<OnePackage> {
  return useLoaded(() => getPackage(name), `${name} ${again}`);
}

/** Every marketplace of the package manager with what it offers. */
export function useMarkets(again = 0): Loaded<Market[]> {
  return useLoaded(listMarkets, String(again));
}

/** The skills of the workspace that no installed package ships. */
export function useSkills(again = 0): Loaded<Skills> {
  return useLoaded(listSkills, String(again));
}

/**
 * The notifications of the person, asked for again every few seconds and
 * when again changes: what the person reads or puts aside changes them.
 */
export function useNotifications(again = 0): Loaded<Notifications> {
  const [tick, setTick] = useState(0);
  useEffect(() => {
    const timer = setInterval(() => setTick((n) => n + 1), askWaitingEvery);
    return () => clearInterval(timer);
  }, []);
  return useLoaded(listNotifications, `${again} ${tick}`);
}

/** Who is told about which event, and how. again says when to ask again. */
export function useNotificationRules(again = 0): Loaded<NotificationRules> {
  return useLoaded(getNotificationRules, String(again));
}

/** What the search finds for a text. The answer for the text before stays until the new one is there. */
export function useSearch(q: string): Loaded<Found> {
  return useLoaded(() => search(q), q);
}

/** One attempt of a run. stamp says when to ask again: the time the record of the run was written. */
export function useAttempt(run: string, seq: number, stamp: string): Loaded<Attempt> {
  return useLoaded(() => getAttempt(run, seq), `${run} ${seq} ${stamp}`);
}

/** The console of a session, as far as the web UI has it. */
export interface ConsoleState {
  state: "loading" | "ready" | "failed";
  /** False when the record of the session has no console. */
  kept: boolean;
  live: boolean;
  /** The session takes a prompt of a person now. */
  prompts: boolean;
  lines: ConsoleLine[];
  message: string;
}

/**
 * The console of one attempt. It is read whole when stamp changes, the time
 * the record of the run was written. grown is how many lines the web API
 * says the console has now: when that is more than the web UI has, only the
 * new lines are asked for.
 */
export function useConsole(run: string, seq: number, stamp: string, grown: number): ConsoleState {
  const [console, setConsole] = useState<ConsoleState>({ state: "loading", kept: true, live: false, prompts: false, lines: [], message: "" });

  useEffect(() => {
    let alive = true;
    if (seq <= 0) {
      setConsole({ state: "ready", kept: false, live: false, prompts: false, lines: [], message: "" });
      return;
    }
    getConsole(run, seq).then(
      (got) => alive && setConsole({ state: "ready", kept: got.kept, live: got.live, prompts: got.prompts, lines: got.lines, message: "" }),
      (error: unknown) => alive && setConsole({ state: "failed", kept: true, live: false, prompts: false, lines: [], message: failure(error).message }),
    );
    return () => {
      alive = false;
    };
  }, [run, seq, stamp]);

  const have = console.lines.length;
  const ready = console.state === "ready";
  useEffect(() => {
    if (!ready || seq <= 0 || grown <= have) {
      return;
    }
    let alive = true;
    getConsole(run, seq, have).then(
      (got) => {
        if (alive && got.lines.length > 0) {
          setConsole((old) => ({ ...old, live: got.live, prompts: got.prompts, lines: [...old.lines, ...got.lines.filter((l) => l.n > old.lines.length)] }));
        }
      },
      () => {
        // The next line asks again.
      },
    );
    return () => {
      alive = false;
    };
  }, [run, seq, grown, have, ready]);

  return console;
}

/** The workspaces that the web API serves, asked for again when again changes: opening or closing one changes the list. */
export function useWorkspaces(again = 0): Loaded<Place[]> {
  return useLoaded(listWorkspaces, String(again));
}

/** The file view at one folder. An empty path means the folder where the web API started. */
export function useFolders(path: string, again = 0): Loaded<Folders> {
  return useLoaded(() => listFolders(path), `${path} ${again}`);
}

/** What the workspace has of what a factory needs, asked for again when again changes: a set up changes it. */
export function useSetup(again = 0): Loaded<Setup> {
  return useLoaded(getSetup, String(again));
}
