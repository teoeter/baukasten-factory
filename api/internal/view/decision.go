package view

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/ops"
	"github.com/teoeter/baukasten-factory/fgc/contract"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// ErrNotWaiting says the run does not wait for a person in the way that the
// answer is about: for an approval, or after a failed gate.
var ErrNotWaiting = errors.New("the run does not wait for this")

// ErrNoFile says the approval that the run waits for does not cover the
// file.
var ErrNoFile = errors.New("the approval does not cover this file")

// Approvals is what a person decides at the gate that a run waits at.
type Approvals struct {
	Run  string `json:"run"`
	Loop string `json:"loop"`
	Step string `json:"step"`
	// Agent says an agent works at the step: a rejection then goes back to
	// it. Without one a rejection fails the run (BR-0203).
	Agent bool      `json:"agent"`
	Since time.Time `json:"since"`
	// Checks are the approval checks of the gate.
	Checks []ApprovalCheck `json:"checks"`
	// Before counts the other checks of the gate at its last run.
	Before Tally `json:"before"`
	// Scores are the scores of the judges at the newest gate of each step.
	Scores   []float64 `json:"scores"`
	Sessions int       `json:"sessions"`
	CostUSD  float64   `json:"cost_usd"`
}

// Tally counts how many of a number of checks passed.
type Tally struct {
	Passed int `json:"passed"`
	Total  int `json:"total"`
}

// ApprovalCheck is one approval check with the files that a decision would
// cover, as they are now.
type ApprovalCheck struct {
	// Check is the check as package/check.
	Check       string `json:"check"`
	Description string `json:"description"`
	// Digest names the content of the files as they are now. A decision is
	// given for this digest (BR-0401).
	Digest string `json:"digest"`
	Files  []File `json:"files"`
	// Decided is the newest decision at the check. Nil when there is none.
	Decided *Decided `json:"decided"`
}

// File is one file that an approval covers.
type File struct {
	Path string `json:"path"`
	// State is new, changed or unchanged against the commit that the run
	// started from. It is empty when the run started from no commit.
	State   string `json:"state"`
	Added   int    `json:"added"`
	Removed int    `json:"removed"`
	// ChangedSince says the file has other content than at the newest
	// decision, and ChangedAt when it was last written. Nil when it did not
	// change since.
	ChangedSince bool       `json:"changed_since"`
	ChangedAt    *time.Time `json:"changed_at"`
	// Checks are the checks of the gates of the run that read the file, each
	// with its newest result.
	Checks []FileCheck `json:"checks"`
}

// FileCheck is a check that read a file, with its newest result in the run.
type FileCheck struct {
	Package string   `json:"package"`
	Check   string   `json:"check"`
	Type    string   `json:"type"`
	Status  string   `json:"status"`
	Score   *float64 `json:"score"`
}

// Decided is a decision that a person gave at an approval check.
type Decided struct {
	Decision string    `json:"decision"`
	By       string    `json:"by"`
	At       time.Time `json:"at"`
	Digest   string    `json:"digest"`
	Reason   string    `json:"reason"`
	// Holds says the files still have the content that was decided on.
	Holds bool `json:"holds"`
}

// FileView is one file of an approval with its changes.
type FileView struct {
	Path    string `json:"path"`
	State   string `json:"state"`
	Added   int    `json:"added"`
	Removed int    `json:"removed"`
	// Diff is the changes against the commit that the run started from, line
	// by line. It is empty for a file that did not change, and when the run
	// started from no commit.
	Diff []DiffLine `json:"diff"`
	// Content is the whole file as it is now. Cut says that it was longer.
	Content string `json:"content"`
	Cut     bool   `json:"cut"`
	// Binary says the file is not text: it has no diff and no content.
	Binary bool        `json:"binary"`
	Checks []FileCheck `json:"checks"`
}

// DiffLine is one line of the changes of a file.
type DiffLine struct {
	// N is the number of the line in the file as it is now. Zero for a line
	// that was removed, and for a mark between two parts of the file.
	N int `json:"n"`
	// Sign is "+" for a line that was added, "-" for a line that was
	// removed, " " for a line that did not change and "@" for the mark
	// between two parts.
	Sign string `json:"sign"`
	Text string `json:"text"`
}

// approval opens what the three answers about an approval need: the record,
// the workspace, and the gate that the run waits at.
func (w Workspace) approval(id string) (*journal.Run, *ops.Session, factory.Address, error) {
	rec, err := w.record(id)
	if err != nil {
		return nil, nil, factory.Address{}, err
	}
	wait, ok := ops.WaitOf(rec)
	if !ok || wait.Kind != WaitApproval {
		return nil, nil, factory.Address{}, ErrNotWaiting
	}
	// The files of the run are in the workspace that it works in.
	sess, err := ops.Open(ops.WorkspaceOf(rec), "")
	if err != nil {
		return nil, nil, factory.Address{}, err
	}
	return rec, sess, wait.Addr, nil
}

// Approvals gives the approval checks of the gate that the run waits at,
// with the files each covers. A run that does not wait for an approval gives
// ErrNotWaiting.
func (w Workspace) Approvals(id string) (*Approvals, error) {
	rec, sess, addr, err := w.approval(id)
	if err != nil {
		return nil, err
	}
	pending, err := sess.Pending(addr)
	if err != nil {
		return nil, err
	}
	out := &Approvals{Run: rec.ID, Loop: addr.Loop, Step: addr.Step, Since: rec.UpdatedAt, Checks: []ApprovalCheck{}, Scores: []float64{}, Sessions: sessions(rec), CostUSD: rec.CostUSD}
	if plan, err := sess.Plan(); err == nil {
		for _, p := range plan {
			if p.Addr == addr && p.Brief != nil {
				out.Agent = len(p.Brief.Instructions)+len(p.Brief.Skills) > 0
			}
		}
	}
	read := readers(sess, rec)
	for _, p := range pending {
		c := ApprovalCheck{Check: p.Check, Description: p.Description, Digest: p.Digest, Files: []File{}}
		decided, err := ops.Decided(sess.Workspace, addr, p.Check)
		if err != nil {
			return nil, err
		}
		was := map[string]string{}
		if decided != nil {
			c.Decided = &Decided{Decision: decided.Decision, By: decided.By, At: decided.At, Digest: decided.Digest, Reason: decided.Reason, Holds: decided.Digest == p.Digest}
			for _, f := range decided.Files {
				was[f.Path] = f.SHA256
			}
		}
		now, err := check.FileDigests(sess.Workspace, p.Files)
		if err != nil {
			return nil, err
		}
		for i, path := range p.Files {
			change, err := sess.FileChange(rec, path)
			if err != nil {
				return nil, err
			}
			f := File{Path: path, State: change.State, Added: change.Added, Removed: change.Removed, Checks: read[path]}
			if f.Checks == nil {
				f.Checks = []FileCheck{}
			}
			// The files of a decision are known only since the factory keeps
			// them. Without them no single file is named.
			if c.Decided != nil && !c.Decided.Holds && len(was) > 0 && was[path] != now[i].SHA256 {
				f.ChangedSince = true
				if info, err := os.Stat(filepath.Join(sess.Workspace, filepath.FromSlash(path))); err == nil {
					at := info.ModTime().UTC()
					f.ChangedAt = &at
				}
			}
			c.Files = append(c.Files, f)
		}
		out.Checks = append(out.Checks, c)
	}

	newest := newestGates(rec)
	if last, ok := newest[addr.String()]; ok {
		for _, c := range last.Checks {
			if c.Type == contract.TypeApproval || c.Status == check.StatusSkipped {
				continue
			}
			out.Before.Total++
			if c.Status == check.StatusPass {
				out.Before.Passed++
			}
		}
	}
	for _, st := range rec.Steps {
		for _, c := range newest[st.Loop+"/"+st.Step].Checks {
			if c.Score != nil {
				out.Scores = append(out.Scores, *c.Score)
			}
		}
	}
	return out, nil
}

// File gives one file that the approval of the run covers: its changes
// against the commit that the run started from, and the whole file. A file
// that the approval does not cover gives ErrNoFile.
func (w Workspace) File(id, path string) (*FileView, error) {
	rec, sess, addr, err := w.approval(id)
	if err != nil {
		return nil, err
	}
	pending, err := sess.Pending(addr)
	if err != nil {
		return nil, err
	}
	covered := slices.ContainsFunc(pending, func(p ops.PendingApproval) bool { return slices.Contains(p.Files, path) })
	if !covered {
		return nil, ErrNoFile
	}
	change, err := sess.FileChange(rec, path)
	if err != nil {
		return nil, err
	}
	out := &FileView{Path: change.Path, State: change.State, Added: change.Added, Removed: change.Removed, Diff: diffLines(change.Diff), Content: change.Content, Cut: change.Cut, Binary: change.Binary, Checks: readers(sess, rec)[path]}
	if out.Checks == nil {
		out.Checks = []FileCheck{}
	}
	return out, nil
}

// newestGates gives the newest result of the gate of each step of a run, by
// loop/step.
func newestGates(rec *journal.Run) map[string]gate.Result {
	out := map[string]gate.Result{}
	for _, a := range rec.Attempts {
		if a.Gate != nil {
			out[a.Loop+"/"+a.Step] = *a.Gate
		}
	}
	return out
}

// readers lists for each file of the workspace the checks of the gates that
// read it, each with its newest result in the run. A check that did not run
// in the run, an approval and a check that was skipped are left out.
func readers(sess *ops.Session, rec *journal.Run) map[string][]FileCheck {
	out := map[string][]FileCheck{}
	plan, err := sess.Plan()
	if err != nil {
		return out
	}
	newest := newestGates(rec)
	for _, p := range plan {
		result, ran := newest[p.Addr.String()]
		if !ran {
			continue
		}
		for _, pc := range p.Gate.Checks {
			if pc.Check.Type == contract.TypeApproval {
				continue
			}
			at := slices.IndexFunc(result.Checks, func(c gate.CheckResult) bool { return c.Package == pc.Package && c.Check == pc.ID })
			if at < 0 || result.Checks[at].Status == check.StatusSkipped {
				continue
			}
			files, err := gate.Artifacts(sess.Workspace, pc.Check.Artifacts)
			if err != nil {
				continue
			}
			r := result.Checks[at]
			for _, f := range files {
				out[f] = append(out[f], FileCheck{Package: r.Package, Check: r.Check, Type: r.Type, Status: string(r.Status), Score: r.Score})
			}
		}
	}
	return out
}

// diffLines reads the changes of one file, as git writes them, into lines
// with the number each has in the file as it is now.
func diffLines(diff string) []DiffLine {
	out := []DiffLine{}
	n, parts, body := 0, 0, false
	for _, line := range strings.Split(strings.TrimSuffix(diff, "\n"), "\n") {
		switch {
		case strings.HasPrefix(line, "@@"):
			// "@@ -3,4 +3,6 @@": the part starts at line 3 of the file now.
			body = true
			if _, after, ok := strings.Cut(line, " +"); ok {
				start, _, _ := strings.Cut(after, " ")
				start, _, _ = strings.Cut(start, ",")
				if at, err := strconv.Atoi(start); err == nil {
					n = at - 1
				}
			}
			if parts++; parts > 1 {
				out = append(out, DiffLine{Sign: "@"})
			}
		case strings.HasPrefix(line, "+++ "), strings.HasPrefix(line, "--- "):
			// The two lines that name the file. A new file has no part mark:
			// its lines follow at once.
			body = strings.HasPrefix(line, "+++ ")
		case !body, strings.HasPrefix(line, "\\"):
		case strings.HasPrefix(line, "+"):
			n++
			out = append(out, DiffLine{N: n, Sign: "+", Text: line[1:]})
		case strings.HasPrefix(line, "-"):
			out = append(out, DiffLine{Sign: "-", Text: line[1:]})
		default:
			n++
			out = append(out, DiffLine{N: n, Sign: " ", Text: strings.TrimPrefix(line, " ")})
		}
	}
	return out
}

// Findings is why a step still failed its gate after the last attempt.
type Findings struct {
	Run  string `json:"run"`
	Loop string `json:"loop"`
	Step string `json:"step"`
	// Agent says an agent works at the step, so new attempts can be given.
	Agent       bool `json:"agent"`
	MaxAttempts int  `json:"max_attempts"`
	// Attempts are the attempts of the step since it last started over, the
	// oldest first.
	Attempts []FailedAttempt `json:"attempts"`
	// Judge is the judge that fails in the last attempt. Nil when no judge
	// does.
	Judge *FailingJudge `json:"judge"`
	// Others counts the checks of the last gate beside that judge.
	Others Tally `json:"others"`
	// CostUSD and Sessions sum the sessions of these attempts.
	CostUSD  float64 `json:"cost_usd"`
	Sessions int     `json:"sessions"`
	// Findings are the findings of the last attempt.
	Findings []SeenFinding `json:"findings"`
}

// FailedAttempt is one attempt of a step whose gate failed.
type FailedAttempt struct {
	// Seq is the number of the attempt in the run, and Attempt its number
	// at the step.
	Seq     int     `json:"seq"`
	Attempt int     `json:"attempt"`
	CostUSD float64 `json:"cost_usd"`
	// Findings counts the findings of the gate.
	Findings int            `json:"findings"`
	Checks   []AttemptCheck `json:"checks"`
}

// AttemptCheck is the result of one check in one attempt.
type AttemptCheck struct {
	Package   string   `json:"package"`
	Check     string   `json:"check"`
	Type      string   `json:"type"`
	OnFail    string   `json:"on_fail"`
	Status    string   `json:"status"`
	Score     *float64 `json:"score"`
	Threshold *float64 `json:"threshold"`
	Findings  int      `json:"findings"`
}

// FailingJudge names the judge that keeps a gate from passing.
type FailingJudge struct {
	Package   string   `json:"package"`
	Check     string   `json:"check"`
	Threshold *float64 `json:"threshold"`
}

// SeenFinding is a finding of the last attempt with the attempts that it
// came up in.
type SeenFinding struct {
	Package   string `json:"package"`
	Check     string `json:"check"`
	Message   string `json:"message"`
	Artifact  string `json:"artifact"`
	Line      int    `json:"line"`
	Rule      string `json:"rule"`
	Criterion string `json:"criterion"`
	// Attempts are the numbers of the attempts at the step that had the
	// finding. The same finding is one with the same check, file, rule,
	// criterion and text: a judge that words a finding anew gives a new one.
	Attempts []int `json:"attempts"`
}

// Findings gives the attempts and the findings of the step that the run
// failed at. A run that did not fail at a gate gives ErrNotWaiting.
func (w Workspace) Findings(id string) (*Findings, error) {
	rec, err := w.record(id)
	if err != nil {
		return nil, err
	}
	addr, last, ok := ops.FailedGate(rec)
	if !ok {
		return nil, ErrNotWaiting
	}
	out := &Findings{Run: rec.ID, Loop: addr.Loop, Step: addr.Step, Attempts: []FailedAttempt{}, Findings: []SeenFinding{}}
	f, _ := w.open()
	if step, ok := find(f.Steps, addr.Loop, addr.Step); ok {
		out.Agent, out.MaxAttempts = step.Agent, step.MaxAttempts
	}

	// The attempts since the step last started over: their numbers fall as
	// the record is read from its end.
	var tail []journal.Attempt
	for _, a := range slices.Backward(rec.Attempts) {
		if a.Loop != addr.Loop || a.Step != addr.Step || a.Gate == nil {
			continue
		}
		if len(tail) > 0 && a.Attempt >= tail[len(tail)-1].Attempt {
			break
		}
		tail = append(tail, a)
	}
	slices.Reverse(tail)

	seen := map[string][]int{}
	for _, a := range tail {
		fa := FailedAttempt{Seq: a.Seq, Attempt: a.Attempt, Findings: findingsOf(*a.Gate), Checks: []AttemptCheck{}}
		if a.Agent != nil {
			fa.CostUSD = a.Agent.CostUSD
			out.CostUSD += a.Agent.CostUSD
			out.Sessions++
		}
		for _, c := range a.Gate.Checks {
			fa.Checks = append(fa.Checks, AttemptCheck{Package: c.Package, Check: c.Check, Type: c.Type, OnFail: c.OnFail, Status: string(c.Status), Score: c.Score, Threshold: c.Threshold, Findings: len(c.Findings)})
			for _, finding := range c.Findings {
				key := keyOf(c, finding)
				if !slices.Contains(seen[key], a.Attempt) {
					seen[key] = append(seen[key], a.Attempt)
				}
			}
		}
		out.Attempts = append(out.Attempts, fa)
	}

	failing := failingCheck(*last)
	if failing != nil && failing.Type == "judge" {
		out.Judge = &FailingJudge{Package: failing.Package, Check: failing.Check, Threshold: failing.Threshold}
	}
	for i, c := range last.Checks {
		if c.Status == check.StatusPending {
			continue
		}
		for _, finding := range c.Findings {
			out.Findings = append(out.Findings, SeenFinding{Package: c.Package, Check: c.Check, Message: finding.Message, Artifact: finding.Artifact, Line: finding.Line, Rule: finding.Rule, Criterion: finding.Criterion, Attempts: seen[keyOf(c, finding)]})
		}
		if (out.Judge != nil && &last.Checks[i] == failing) || c.Type == contract.TypeApproval || c.Status == check.StatusSkipped {
			continue
		}
		out.Others.Total++
		if c.Status == check.StatusPass {
			out.Others.Passed++
		}
	}
	return out, nil
}

// keyOf names a finding so that the same finding of two attempts has the
// same name.
func keyOf(c gate.CheckResult, f check.Finding) string {
	text := strings.ToLower(strings.Join(strings.Fields(f.Message), " "))
	return strings.Join([]string{c.Package, c.Check, f.Artifact, f.Rule, f.Criterion, text}, "\x00")
}

// DecisionLog is the record of decisions of the workspace.
type DecisionLog struct {
	// Decisions are every decision, the newest first.
	Decisions []Decision `json:"decisions"`
	Approved  int        `json:"approved"`
	Rejected  int        `json:"rejected"`
	// Lapsed counts the approvals that no longer counted after a file
	// changed.
	Lapsed int `json:"lapsed"`
}

// Decision is one decision of a person at an approval check.
type Decision struct {
	At       time.Time `json:"at"`
	By       string    `json:"by"`
	Decision string    `json:"decision"`
	// Run is the run that waited at the gate, and Title the first line of
	// its request. Both are empty when no run waited there.
	Run   string `json:"run"`
	Title string `json:"title"`
	Loop  string `json:"loop"`
	Step  string `json:"step"`
	// Check is the check as package/check.
	Check  string `json:"check"`
	Files  int    `json:"files"`
	Digest string `json:"digest"`
	Reason string `json:"reason"`
	// Again says the person decided at this check of this run before, for
	// other content.
	Again bool `json:"again"`
	// Lapsed says the approval no longer counted: a file changed after it,
	// and the gate asked again.
	Lapsed bool `json:"lapsed"`
	// RunStatus is the status of the run now. Empty when the run is not in
	// the workspace.
	RunStatus string `json:"run_status"`
}

// Decisions gives the log of decisions, the newest first (BR-0407).
func (w Workspace) Decisions() (*DecisionLog, error) {
	log, err := ops.Decisions(w.Dir)
	if err != nil {
		return nil, err
	}
	records, err := ops.AllRuns(w.Dir)
	if err != nil {
		return nil, err
	}
	runs := map[string]*journal.Run{}
	for _, rec := range records {
		runs[rec.ID] = rec
	}
	same := func(a, b check.Decided) bool {
		return a.Run == b.Run && a.Loop == b.Loop && a.Step == b.Step && a.Check == b.Check
	}
	out := &DecisionLog{Decisions: []Decision{}}
	for i, d := range log {
		v := Decision{At: d.At, By: d.By, Decision: d.Decision, Run: d.Run, Loop: d.Loop, Step: d.Step, Check: d.Check, Files: d.Files, Digest: d.Digest, Reason: d.Reason}
		if rec := runs[d.Run]; rec != nil {
			v.Title, v.RunStatus = title(rec.Request), rec.Status
		}
		for _, before := range log[:i] {
			if same(before, d) && before.Digest != d.Digest {
				v.Again = true
			}
		}
		if d.Decision == check.Approved {
			out.Approved++
			later := slices.IndexFunc(log[i+1:], func(next check.Decided) bool { return same(next, d) })
			switch {
			case later >= 0:
				v.Lapsed = log[i+1+later].Digest != d.Digest
			case runs[d.Run] != nil:
				v.Lapsed = w.asksAgain(runs[d.Run], d)
			}
			if v.Lapsed {
				out.Lapsed++
			}
		} else {
			out.Rejected++
		}
		out.Decisions = append(out.Decisions, v)
	}
	slices.Reverse(out.Decisions)
	return out, nil
}

// asksAgain says the run waits for an approval at the gate of the decision
// and the files of its check have other content now.
func (w Workspace) asksAgain(rec *journal.Run, d check.Decided) bool {
	wait, ok := ops.WaitOf(rec)
	if !ok || wait.Kind != WaitApproval || wait.Addr.Loop != d.Loop || wait.Addr.Step != d.Step {
		return false
	}
	sess, err := ops.Open(ops.WorkspaceOf(rec), "")
	if err != nil {
		return false
	}
	pending, err := sess.Pending(wait.Addr)
	if err != nil {
		return false
	}
	for _, p := range pending {
		if p.Check == d.Check {
			return p.Digest != d.Digest
		}
	}
	return false
}
