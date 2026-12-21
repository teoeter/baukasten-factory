// The examples of the web API, for the tests of the web UI. They are the
// files that the tests of the web API check its answers against (ADR-0035).
import approvalsAgain from "../../../api/testdata/approvals-again.json";
import approvals from "../../../api/testdata/approvals.json";
import attemptLive from "../../../api/testdata/attempt-live.json";
import attempt from "../../../api/testdata/attempt.json";
import command from "../../../api/testdata/command.json";
import consoleLive from "../../../api/testdata/console-live.json";
import consoleNone from "../../../api/testdata/console-none.json";
import consolePrompted from "../../../api/testdata/console-prompted.json";
import prompt from "../../../api/testdata/prompt.json";
import consoleEnded from "../../../api/testdata/console.json";
import decide from "../../../api/testdata/decide.json";
import decisions from "../../../api/testdata/decisions.json";
import errorConflict from "../../../api/testdata/error-conflict.json";
import errorNoPerson from "../../../api/testdata/error-no-person.json";
import errorNotFound from "../../../api/testdata/error-not-found.json";
import errorNotValid from "../../../api/testdata/error-not-valid.json";
import fileNew from "../../../api/testdata/file-new.json";
import file from "../../../api/testdata/file.json";
import findings from "../../../api/testdata/findings.json";
import intentCheck from "../../../api/testdata/intent-check.json";
import intentDraft from "../../../api/testdata/intent-draft.json";
import intentInterview from "../../../api/testdata/intent-interview.json";
import intentReview from "../../../api/testdata/intent-review.json";
import leave from "../../../api/testdata/leave.json";
import costs from "../../../api/testdata/costs.json";
import limits from "../../../api/testdata/limits.json";
import limitsSaved from "../../../api/testdata/limits-saved.json";
import runFailed from "../../../api/testdata/run-failed.json";
import runLimit from "../../../api/testdata/run-limit.json";
import runWaiting from "../../../api/testdata/run-waiting.json";
import stop from "../../../api/testdata/stop.json";
import waiting from "../../../api/testdata/waiting.json";
import workspace from "../../../api/testdata/workspace.json";
import workspaces from "../../../api/testdata/workspaces.json";
import folders from "../../../api/testdata/folders.json";
import setup from "../../../api/testdata/setup.json";
import componentPacked from "../../../api/testdata/component-packed.json";
import componentPreview from "../../../api/testdata/component-preview.json";
import errorToolFailed from "../../../api/testdata/error-tool-failed.json";
import marketplaceAdded from "../../../api/testdata/marketplace-added.json";
import marketplacePackages from "../../../api/testdata/marketplace-packages.json";
import marketplaces from "../../../api/testdata/marketplaces.json";
import packageRemoved from "../../../api/testdata/package-removed.json";
import notificationAside from "../../../api/testdata/notification-aside.json";
import notificationRulesSaved from "../../../api/testdata/notification-rules-saved.json";
import notificationRules from "../../../api/testdata/notification-rules.json";
import notificationTest from "../../../api/testdata/notification-test.json";
import notificationsRead from "../../../api/testdata/notifications-read.json";
import notifications from "../../../api/testdata/notifications.json";
import onePackage from "../../../api/testdata/package.json";
import packagesAdded from "../../../api/testdata/packages-added.json";
import packages from "../../../api/testdata/packages.json";
import searchText from "../../../api/testdata/search-text.json";
import searchNow from "../../../api/testdata/search.json";
import skills from "../../../api/testdata/skills.json";
import factory from "../../../api/testdata/factory.json";
import me from "../../../api/testdata/me.json";
import run from "../../../api/testdata/run.json";
import runs from "../../../api/testdata/runs.json";
import type {
  ApiErrorBody,
  Approvals,
  Attempt,
  Console,
  Costs,
  DecideReply,
  DecisionLog,
  Factory,
  FileView,
  Findings,
  Found,
  IntentCheck,
  IntentDraft,
  IntentReview,
  InterviewReply,
  Limits,
  Marketplace,
  NotificationRules,
  Notifications,
  Offers,
  OnePackage,
  Packages,
  PackagesChanged,
  Packed,
  Person,
  Prompted,
  Run,
  RunSummary,
  SavedLimits,
  SavedNotificationRules,
  Skills,
  Tested,
  Wait,
  Folders,
  Place,
  Setup,
  Workspace,
} from "./types";

export const exampleMe = me as Person;
export const exampleFactory = factory as Factory;
export const exampleRuns = runs as { runs: RunSummary[] };
export const exampleRun = run as Run;
export const exampleNotFound = errorNotFound as ApiErrorBody;
export const exampleNoPerson = errorNoPerson as ApiErrorBody;
export const exampleConflict = errorConflict as ApiErrorBody;
export const exampleNotValid = errorNotValid as ApiErrorBody;
/** The attempt of implement that ended: one of its four tool calls was refused. */
export const exampleAttempt = attempt as Attempt;
/** The attempt of verify whose session runs. */
export const exampleAttemptLive = attemptLive as Attempt;
export const exampleConsole = consoleEnded as Console;
export const exampleConsoleLive = consoleLive as Console;
/** The console of the session at work after ana prompted its agent. */
export const exampleConsolePrompted = consolePrompted as Console;
export const examplePrompt = prompt as Prompted;
/** The console of a session that ran before the factory kept it. */
export const exampleConsoleNone = consoleNone as Console;
export const exampleWorkspace = workspace as Workspace;
export const exampleStop = stop as { id: string };
export const exampleCommand = command as { command: string; output: string };
export const exampleIntentCheck = intentCheck as IntentCheck;
export const exampleIntentReview = intentReview as IntentReview;
export const exampleIntentDraft = intentDraft as IntentDraft;
export const exampleIntentInterview = intentInterview as InterviewReply;

// The inbox: three runs wait, in a workspace of its own.
export const exampleWaiting = waiting as { waiting: Wait[] };
/** The run that waits for an approval, the run that failed its gate, and the run at its cost limit. */
export const exampleRunWaiting = runWaiting as Run;
export const exampleRunFailed = runFailed as Run;
export const exampleRunLimit = runLimit as Run;
export const exampleApprovals = approvals as Approvals;
/** The same approval after a decision and a change of two files: the gate asks again. */
export const exampleApprovalsAgain = approvalsAgain as Approvals;
export const exampleFile = file as FileView;
export const exampleFileNew = fileNew as FileView;
export const exampleFindings = findings as Findings;
export const exampleDecisions = decisions as DecisionLog;
export const exampleDecide = decide as DecideReply;
export const exampleLeave = leave as { id: string };

// The costs of the runs of the inbox, and the limits of its runner settings.
export const exampleCosts = costs as Costs;
export const exampleLimits = limits as Limits;
/** The limits after a person saved them in a workspace outside a repository: no commit was made. */
export const exampleLimitsSaved = limitsSaved as SavedLimits;


// The examples of the design: the workspace of the inbox with a second
// package, strict, that requires demo, and one skill that no package ships.
export const examplePackages = packages as Packages;
export const examplePackage = onePackage as OnePackage;
/** A package of a marketplace was added, in a workspace outside a repository: no commit was made. */
export const examplePackagesAdded = packagesAdded as PackagesChanged;
/** demo was removed, and strict requires it: the factory is not valid. */
export const examplePackageRemoved = packageRemoved as PackagesChanged;
export const exampleMarketplaces = marketplaces as { marketplaces: Marketplace[] };
export const exampleMarketplaceAdded = marketplaceAdded as { marketplaces: Marketplace[] };
export const exampleOffers = marketplacePackages as Offers;
export const exampleSkills = skills as Skills;
export const examplePreview = componentPreview as Packed;
export const examplePacked = componentPacked as Packed;
export const exampleToolFailed = errorToolFailed as ApiErrorBody;

// The examples of the notifications: the workspace of the inbox at 12:34,
// for ana, without a rules file, so that everyone is told.
export const exampleNotifications = notifications as Notifications;
/** After ana marked all as read. */
export const exampleNotificationsRead = notificationsRead as Notifications;
/** After ana put the approval aside for one hour. */
export const exampleNotificationAside = notificationAside as Notifications;
export const exampleNotificationRules = notificationRules as NotificationRules;
/** The rules after a person saved them in a workspace outside a repository: no commit was made. */
export const exampleNotificationRulesSaved = notificationRulesSaved as SavedNotificationRules;
export const exampleNotificationTest = notificationTest as Tested;

/** What the search gives without a text, in the workspace of the inbox. */
export const exampleSearch = searchNow as Found;
/** What the search gives for the text "review". */
export const exampleSearchText = searchText as Found;

/** Two workspaces: orders, which the operator named and which is the one of the page, and shop, which a person opened. */
export const exampleWorkspaces = workspaces as { workspaces: Place[] };
/** The file view at the folder work: four folders, two of them served. */
export const exampleFolders = folders as Folders;

/** An empty folder that can take the packages of two served workspaces. */
export const exampleSetup = setup as Setup;

/** A copy of an example that a test may change. */
export function copyOf<T>(example: T): T {
  return structuredClone(example);
}

/** A copy of the example run that a test may change. */
export function copyOfRun(): Run {
  return structuredClone(exampleRun);
}

/** A copy of the example factory that a test may change. */
export function copyOfFactory(): Factory {
  return structuredClone(exampleFactory);
}

/**
 * The example that the web API gives for a path that a test asks with GET.
 * A stand-in for the web API uses it for every path a test does not care
 * about.
 */
export function exampleOf(path: string): unknown {
  const route = path.replace(/^\/api\/v1/, "").replace(/\?.*$/, "");
  if (route === "/me") {
    return exampleMe;
  }
  if (route === "/factory") {
    return exampleFactory;
  }
  if (route === "/workspace") {
    return exampleWorkspace;
  }
  if (route === "/runs") {
    return exampleRuns;
  }
  if (route === "/waiting") {
    return exampleWaiting;
  }
  if (route === "/decisions") {
    return exampleDecisions;
  }
  if (route === "/costs") {
    return exampleCosts;
  }
  if (route === "/limits") {
    return exampleLimits;
  }
  if (route === "/search") {
    return /[?&]q=[^&]/.test(path) ? exampleSearchText : exampleSearch;
  }
  if (route === "/notifications") {
    return exampleNotifications;
  }
  if (route === "/notification-rules") {
    return exampleNotificationRules;
  }
  if (route === "/packages") {
    return examplePackages;
  }
  if (route.startsWith("/packages/")) {
    return examplePackage;
  }
  if (route === "/marketplaces") {
    return exampleMarketplaces;
  }
  if (/^\/marketplaces\/[^/]+\/packages$/.test(route)) {
    return exampleOffers;
  }
  if (route === "/skills") {
    return exampleSkills;
  }
  if (route === "/workspaces") {
    return exampleWorkspaces;
  }
  if (route === "/folders") {
    return exampleFolders;
  }
  if (route === "/setup") {
    return exampleSetup;
  }
  const inbox = /^\/runs\/([^/]+)(\/approvals|\/files|\/findings)?$/.exec(route);
  if (inbox && exampleWaiting.waiting.some((w) => w.id === inbox[1])) {
    if (inbox[2] === "/approvals") {
      return exampleApprovals;
    }
    if (inbox[2] === "/files") {
      return path.includes("specs") ? exampleFileNew : exampleFile;
    }
    if (inbox[2] === "/findings") {
      return exampleFindings;
    }
    return [exampleRunWaiting, exampleRunFailed, exampleRunLimit].find((r) => r.id === inbox[1]);
  }
  const attempt = /^\/runs\/[^/]+\/attempts\/(\d+)(\/console)?$/.exec(route);
  if (attempt) {
    const live = attempt[1] === "6";
    if (attempt[2]) {
      return live ? exampleConsoleLive : attempt[1] === "5" ? exampleConsole : exampleConsoleNone;
    }
    return live ? exampleAttemptLive : exampleAttempt;
  }
  return exampleRun;
}

/** A run at work that a test makes up: the examples hold one run at work only. */
export function runAtWork(id: string, title: string, started: string, passed = 2): RunSummary {
  return {
    id,
    title,
    status: "running",
    reason: "",
    started_at: started,
    updated_at: started,
    cost_usd: 0.2,
    limit_usd: 34,
    steps_passed: passed,
    steps_total: 5,
    run_workspace: true,
    at_work: true,
    interrupted: false,
  };
}
