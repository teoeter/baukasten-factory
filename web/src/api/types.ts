// The shapes of the web API, as api/openapi.yaml names them. The web API
// writes no types for the web UI: these are kept by hand, and the tests load
// the examples under api/testdata/ to keep the two in step (ADR-0035).

export interface Person {
  name: string;
  source: "header" | "version-control" | "none";
}

export interface Component {
  id: string;
  type: string;
}

export interface StepPackage {
  name: string;
  components: Component[];
}

export interface PlannedCheck {
  package: string;
  check: string;
  type: string;
  on_fail: string;
}

/** What the runner settings give one agent session of a step. */
export interface SessionLimits {
  model: string;
  budget_usd: number;
  timeout_ms: number;
  tools: string[];
  protect: string[];
}

export interface FactoryStep {
  loop: string;
  step: string;
  description: string;
  runs_loop: string;
  per_task: boolean;
  agent: boolean;
  max_attempts: number;
  session: SessionLimits;
  packages: StepPackage[];
  checks: PlannedCheck[];
  steps: FactoryStep[];
}

export interface Factory {
  name: string;
  entry: string;
  valid: boolean;
  errors: string[];
  warnings: string[];
  steps: FactoryStep[];
}

export type RunStatus = "running" | "completed" | "stopped" | "awaiting-approval" | "failed";

export interface RunSummary {
  id: string;
  title: string;
  status: RunStatus;
  reason: string;
  started_at: string;
  updated_at: string;
  cost_usd: number;
  limit_usd: number;
  steps_passed: number;
  steps_total: number;
  /** The run works in a run workspace: a worktree that the factory made for it. */
  run_workspace: boolean;
  /** A program holds the run now. */
  at_work: boolean;
  /** The record says running and no program holds the run: its program ended. */
  interrupted: boolean;
}

export type StepState = "todo" | "works" | "loop" | "passed" | "failed" | "awaiting-approval" | "skipped";

export interface CheckState {
  package: string;
  check: string;
  type: string;
  status: string;
}

export interface RunStep {
  loop: string;
  step: string;
  state: StepState;
  attempts: number;
  max_attempts: number;
  passes: number;
  cost_usd: number;
  duration_ms: number;
  turns: number;
  sessions: number;
  /** The number of the newest attempt with an agent session. 0 when the step has none. */
  last_attempt: number;
  report: string;
  refused: string[];
  checks: CheckState[];
}

export interface Task {
  step: string;
  id: string;
  title: string;
  index: number;
  total: number;
}

export type EventKind = "gate" | "refused" | "agent-failed" | "action-failed" | "started" | "stopped" | "continued" | "left";

/** What a person asked a run at work to do. */
export interface StopRequest {
  by: string;
  at: string;
  now: boolean;
}

export interface RunEvent {
  at: string;
  kind: EventKind;
  loop: string;
  step: string;
  attempt: number;
  max_attempts: number;
  status: string;
  detail: string;
}

export interface Run extends RunSummary {
  request: string;
  request_file: string;
  message: string;
  duration_ms: number;
  task: Task | null;
  stop: StopRequest | null;
  steps: RunStep[];
  events: RunEvent[];
}

export interface ApiErrorBody {
  kind: string;
  message: string;
  errors?: string[];
}

/** The attempt that has a session at work, and how many lines its console has. seq is 0 when none runs. */
export interface Working {
  seq: number;
  lines: number;
}

export interface Session {
  model: string;
  cost_usd: number;
  turns: number;
  duration_ms: number;
  error: string;
  denied: string[];
}

export interface Finding {
  artifact: string;
  line: number;
  rule: string;
  message: string;
}

export interface GateCheck {
  package: string;
  check: string;
  type: string;
  status: string;
  error: string;
  findings: Finding[];
}

export interface Gate {
  status: string;
  checks: GateCheck[];
}

/** One attempt of a step, with its agent session. */
export interface Attempt {
  run: string;
  seq: number;
  loop: string;
  step: string;
  attempt: number;
  max_attempts: number;
  task: Task | null;
  live: boolean;
  started_at: string | null;
  session: Session | null;
  limits: SessionLimits;
  calls: number;
  refused: number;
  console_kept: boolean;
  brief: string;
  prompt: string;
  report: string;
  gate: Gate | null;
}

/** One tool call of an agent session, with what came back. */
/** One line of a console: a tool call, a prompt of a person, or what the agent said first after a prompt. */
export interface ConsoleLine {
  n: number;
  at: string;
  kind: "call" | "prompt" | "answer";
  /** The name of the person who wrote a prompt. */
  by: string;
  tool: string;
  detail: string;
  output: string;
  cut: boolean;
  failed: boolean;
  refused: boolean;
  duration_ms: number;
}

export interface Console {
  run: string;
  seq: number;
  kept: boolean;
  live: boolean;
  /** The agent of the session works now, so the session takes a prompt. */
  prompts: boolean;
  total: number;
  lines: ConsoleLine[];
}

/** A prompt that a session was asked to take. */
export interface Prompted {
  run: string;
  seq: number;
  by: string;
  text: string;
}

export interface IntentSection {
  name: string;
  question: string;
  guide: string;
  may_be_none: boolean;
}

/** What a person needs to know before a run starts. */
export interface Workspace {
  changed: string[];
  limit_usd: number;
  limit_usd_per_task: number;
  intents: string;
  sections: IntentSection[];
  opening: string;
}

/** An intent as the form shows it. */
export interface Intent {
  title: string;
  author: string;
  sections: { name: string; text: string }[];
}

export interface IntentFinding {
  section: string;
  rule: string;
  message: string;
}

export interface IntentCheck {
  pass: boolean;
  findings: IntentFinding[];
}

export interface IntentReview {
  pass: boolean;
  score: number;
  pass_score: number;
  model: string;
  findings: { criterion: string; message: string }[];
}

export interface IntentDraft {
  intent: Intent;
  cost_usd: number;
}

export interface InterviewTurn {
  question: string;
  answer: string;
}

export interface InterviewReply {
  question: string;
  suggestion: string;
  intent: Intent | null;
  cost_usd: number;
}

/** What starts a run: the path of an intent, the request as text, or an intent that the web API saves first. One of them. */
export interface StartRequest {
  intent?: string;
  request?: string;
  new_intent?: Intent;
  from?: string;
  until?: string;
  /** Give the run a run workspace: a worktree of its own, so that the workspace stays as it is and several runs work at once. */
  run_workspace?: boolean;
}

export type FactoryCommand = "status" | "findings" | "gate" | "stop" | "resume";

/** Why a run waits for a person: for an approval, after a failed gate, or at its cost limit. */
export type WaitKind = "approval" | "gate" | "budget";

/** One run that waits for a person. */
export interface Wait {
  id: string;
  kind: WaitKind;
  title: string;
  loop: string;
  step: string;
  since: string;
  cost_usd: number;
  limit_usd: number;
  steps_passed: number;
  steps_total: number;
  /** The state of each step of the run, in the order of the factory. */
  states: StepState[];
  /** An agent works at the step. */
  agent: boolean;
  attempts: number;
  max_attempts: number;
  sessions: number;
  /** For an approval: how many files it covers, and whether a file changed after a decision. */
  files: number;
  asks_again: boolean;
  /** For a failed gate: the check that fails, its score and threshold, and the findings of the last gate. */
  check: string;
  score: number | null;
  threshold: number | null;
  findings: number;
}

export interface Tally {
  passed: number;
  total: number;
}

/** A check that read a file, with its newest result in the run. */
export interface FileCheck {
  package: string;
  check: string;
  type: string;
  status: string;
  score: number | null;
}

export type FileState = "new" | "changed" | "unchanged" | "";

/** One file that an approval covers. */
export interface ApprovalFile {
  path: string;
  state: FileState;
  added: number;
  removed: number;
  changed_since: boolean;
  changed_at: string | null;
  checks: FileCheck[];
}

/** A decision that a person gave at an approval check. */
export interface Decided {
  decision: "approved" | "rejected";
  by: string;
  at: string;
  digest: string;
  reason: string;
  /** The files still have the content that was decided on. */
  holds: boolean;
}

export interface ApprovalCheck {
  check: string;
  description: string;
  digest: string;
  files: ApprovalFile[];
  decided: Decided | null;
}

/** What a person decides at the gate that a run waits at. */
export interface Approvals {
  run: string;
  loop: string;
  step: string;
  agent: boolean;
  since: string;
  checks: ApprovalCheck[];
  before: Tally;
  scores: number[];
  sessions: number;
  cost_usd: number;
}

export interface DiffLine {
  /** The number of the line in the file as it is now. 0 for a removed line and a mark. */
  n: number;
  sign: "+" | "-" | " " | "@";
  text: string;
}

/** One file of an approval with its changes. */
export interface FileView {
  path: string;
  state: FileState;
  added: number;
  removed: number;
  diff: DiffLine[];
  content: string;
  cut: boolean;
  binary: boolean;
  checks: FileCheck[];
}

/** What was recorded for a decision, and whether the run went on. */
export interface DecideReply {
  id: string;
  recorded: { check: string; files: number; digest: string }[];
  continued: boolean;
  message: string;
}

export interface AttemptCheck {
  package: string;
  check: string;
  type: string;
  on_fail: string;
  status: string;
  score: number | null;
  threshold: number | null;
  findings: number;
}

export interface FailedAttempt {
  seq: number;
  attempt: number;
  cost_usd: number;
  findings: number;
  checks: AttemptCheck[];
}

/** A finding of the last attempt with the attempts that it came up in. */
export interface SeenFinding {
  package: string;
  check: string;
  message: string;
  artifact: string;
  line: number;
  rule: string;
  criterion: string;
  attempts: number[];
}

/** Why a step still failed its gate after the last attempt. */
export interface Findings {
  run: string;
  loop: string;
  step: string;
  agent: boolean;
  max_attempts: number;
  attempts: FailedAttempt[];
  judge: { package: string; check: string; threshold: number | null } | null;
  others: Tally;
  cost_usd: number;
  sessions: number;
  findings: SeenFinding[];
}

/** One decision of a person at an approval check. */
export interface Decision {
  at: string;
  by: string;
  decision: "approved" | "rejected";
  run: string;
  title: string;
  loop: string;
  step: string;
  check: string;
  files: number;
  digest: string;
  reason: string;
  /** The person decided at this check of this run before, for other content. */
  again: boolean;
  /** The approval no longer counted: a file changed after it. */
  lapsed: boolean;
  run_status: RunStatus | "";
}

export interface DecisionLog {
  decisions: Decision[];
  approved: number;
  rejected: number;
  lapsed: number;
}

/** One run in the list of the costs. */
export interface RunCost {
  id: string;
  title: string;
  status: RunStatus;
  reason: string;
  cost_usd: number;
  /** The cost limit of the run. Zero means no limit. */
  limit_usd: number;
  sessions: number;
  /** The step that the run stands at. Empty for a run that completed. */
  loop: string;
  step: string;
  /** Why the run waits for a person. Empty when it does not. */
  wait: WaitKind | "";
}

/** What the runs of the workspace spent on agent sessions. */
export interface Costs {
  cost_usd: number;
  sessions: number;
  /** How many runs stopped at their cost limit and wait for a person. */
  at_limit: number;
  runs: RunCost[];
}

/** The three cost limits of the runner settings, in US dollars. Zero means no limit. */
export interface Limits {
  run_usd: number;
  task_usd: number;
  session_usd: number;
  /** Where the runner settings in force are read from. */
  from: "workspace" | "package" | "none";
  /** The file that saving the limits writes. */
  file: string;
}

/** The limits after they were saved. commit is empty when no commit was made. */
export interface SavedLimits extends Limits {
  commit: string;
}

/** One step of the factory, by its loop and its id. */
export interface StepRef {
  loop: string;
  step: string;
}

/** One component of an installed package. */
export interface PackageComponent {
  id: string;
  type: string;
  description: string;
  /** The score at which a judge passes. Zero for every other type. */
  threshold: number;
  steps: StepRef[];
}

/** One installed package: what it adds to which step, and what needs it. */
export interface InstalledPackage {
  name: string;
  version: string;
  description: string;
  /** Where the package is installed, relative to the workspace. */
  dir: string;
  /** False for a package that ships no contract: it adds nothing to a step. */
  contract: boolean;
  /** The package ships the factory definition in use. */
  factory: boolean;
  requires: string[];
  /** The installed packages that require this one. Without it the factory is not valid. */
  required_by: string[];
  /** The steps of the factory that require this package. */
  required_at: StepRef[];
  components: PackageComponent[];
  steps: StepRef[];
}

export interface Packages {
  valid: boolean;
  errors: string[];
  packages: InstalledPackage[];
}

/** How one check of a package decided over all runs. */
export interface PackageCheck {
  check: string;
  type: string;
  ran: number;
  failed: number;
  mean_score: number | null;
  threshold: number;
}

export interface PackageFinding {
  check: string;
  key: string;
  count: number;
}

/** One installed package with the numbers of its checks in the runs. */
export interface OnePackage extends InstalledPackage {
  /** The recorded runs of the workspace. Zero means the runs have no numbers yet. */
  runs: number;
  checks: PackageCheck[];
  findings: PackageFinding[];
}

/** How a change of the packages ended. */
export interface PackagesChanged {
  valid: boolean;
  errors: string[];
  /** What the package manager warned of. */
  warnings: string[];
  /** The commit of the change. Empty when none was made. */
  commit: string;
  files: string[];
}

export interface Marketplace {
  name: string;
  /** The address that the marketplace was added with. */
  source: string;
}

/** A package that a marketplace offers. */
export interface Offer {
  name: string;
  description: string;
  version: string;
  /** A package of that name is in the factory. */
  installed: boolean;
}

export interface Offers {
  marketplace: string;
  packages: Offer[];
}

/** A marketplace with what it offers. problem says why its packages could not be listed. */
export interface Market extends Marketplace {
  packages: Offer[];
  problem: string;
}

/** A skill of the workspace that no installed package ships. */
export interface Skill {
  name: string;
  description: string;
  dir: string;
}

export interface Skills {
  folder: string;
  skills: Skill[];
}

/** What packing a skill wrote, or with a preview what it would write. */
export interface Packed extends PackagesChanged {
  package: string;
  folder: string;
  skill: string;
  loop: string;
  step: string;
  /** The entry of the contract, as YAML. */
  entry: string;
  writes: string[];
  /** False for a preview. */
  written: boolean;
}


/** The events that a rule of the notifications is for. channel-failed has no rule. */
export type NotificationEvent =
  | "gate-waits"
  | "run-escalated"
  | "run-at-limit"
  | "protected-file"
  | "cost-warning"
  | "gate-failed"
  | "tool-refused"
  | "run-completed"
  | "factory-not-valid"
  | "channel-failed";

/** One thing that a person is told. What needs the person carries the run that waits. */
export interface Notification {
  id: string;
  event: NotificationEvent;
  /** A person must decide. The run is in the inbox. */
  needs: boolean;
  /** Since when the run waits, or when it happened. A year of 1 means the records do not say. */
  at: string;
  run: string;
  title: string;
  loop: string;
  step: string;
  /** The question of a run that waits, or what happened. */
  text: string;
  detail: string;
  wait: Wait | null;
  /** The person did not read it since they were last told. */
  new: boolean;
  told: number;
  /** Until when the person put it aside. A year of 1 means they did not. */
  aside_until: string;
}

/** The hours in which no message goes to the chat channel, as times of the day. */
export interface QuietHours {
  from: string;
  to: string;
}

export interface Notifications {
  new: number;
  needs: Notification[];
  happened: Notification[];
  quiet: QuietHours | null;
  /** The operator gave the address of a chat channel. */
  chat: boolean;
}

/** Who a rule tells. */
export type Tell = "approvers" | "requester" | "operators";

export interface NotificationRule {
  event: NotificationEvent;
  when: string;
  detail: string;
  needs: boolean;
  tell: Tell;
  chat: boolean;
  /** After how many minutes the same people are told again. 0 means never. */
  again_after_min: number;
  /** After how many minutes the factory operators are told. 0 means never. */
  operators_after_min: number;
}

export interface NotificationRules {
  file: string;
  exists: boolean;
  problems: string[];
  /** The people of each group. A group without names is everyone. */
  groups: { approvers: string[]; operators: string[] };
  quiet: QuietHours | null;
  warn_at_percent: number;
  rules: NotificationRule[];
  chat: boolean;
}

export interface SavedNotificationRules extends NotificationRules {
  /** The commit that holds the rules file. Empty when none was made. */
  commit: string;
}

/** What a person changes in the rules. What is left out stays as it is. */
export interface RulesChange {
  quiet?: QuietHours;
  no_quiet?: boolean;
  warn_at_percent?: number;
  /** The chat channel of a rule, on or off, by its event. */
  chat?: Record<string, boolean>;
}

/** Whether the chat channel took a test message. */
export interface Tested {
  ok: boolean;
  message: string;
}


/** One thing that a person can do now, from the search. */
export interface FoundAction {
  kind: "decide" | "start" | "stop" | "pack";
  /** The run that waits, or the run to stop. Empty for the others. */
  run: string;
  title: string;
  loop: string;
  step: string;
  wait: WaitKind | "";
}

/** One step of the newest run, or of the factory when no run was recorded. */
export interface FoundStep {
  run: string;
  loop: string;
  step: string;
  state: StepState;
  checks: number;
}

/** What the search found: what can be done now, and what matches the text. */
export interface Found {
  q: string;
  actions: FoundAction[];
  runs: RunCost[];
  steps: FoundStep[];
  packages: { name: string; description: string }[];
}


/** The name of a step in a run and in the factory: its loop and its id. */
export function keyOf(step: { loop: string; step: string }): string {
  return `${step.loop}/${step.step}`;
}

/**
 * Every step of a factory in the order the factory reaches its gates: the
 * steps of a loop come before the step that runs it.
 */
export function walk(steps: FactoryStep[]): FactoryStep[] {
  return steps.flatMap((s) => [...walk(s.steps), s]);
}

/** One workspace that the web API serves. */
export interface Place {
  /** The name of the folder and a short hash of its path. An address names the workspace by it. */
  id: string;
  name: string;
  /** The folder of the workspace. */
  path: string;
  /** The operator named the workspace when starting the web API. Such a workspace is not closed. */
  named: boolean;
  /** The workspace that the request meant: the one of this page. */
  current: boolean;
  at_work: number;
  waiting: number;
  max_runs: number;
}

/** One folder of the file view. */
export interface Folder {
  name: string;
  path: string;
  /** The folder is the root of a repository. */
  repository: boolean;
  /** The folder holds apm.yml, the file of the package manager. */
  packages: boolean;
  /** The id of the workspace that is served from this folder. Empty when none is. */
  workspace: string;
}

/** A folder and the folders in it. */
export interface Folders extends Folder {
  /** The folder above. Empty at the root of the file view. */
  parent: string;
  root: string;
  folders: Folder[];
}

/** A served workspace whose packages another workspace can take. */
export interface SetupSource {
  /** The id of the workspace, which a set up names. */
  workspace: string;
  name: string;
  path: string;
  /** The short names of the packages that would be taken. */
  packages: string[];
}

/** What a workspace has of what a factory needs. */
export interface Setup {
  /** empty: no package is named. not_installed: packages are named and not installed. not_valid: installed, and the factory is not valid. ready: the factory is valid. */
  state: "empty" | "not_installed" | "not_valid" | "ready";
  /** The workspace is under version control. */
  repository: boolean;
  /** The workspace holds apm.yml. */
  manifest: boolean;
  /** The packages that apm.yml names, as it writes them. */
  packages: string[];
  /** The errors of the factory. Empty when it is valid. */
  errors: string[];
  /** The other served workspaces whose packages this one can take. */
  like: SetupSource[];
}
