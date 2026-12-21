package check

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Decisions a person can record for an approval check.
const (
	Approved = "approved"
	Rejected = "rejected"
)

// approvalsDir holds the recorded decisions, relative to the workspace. The
// runner protects it, so an agent cannot record a decision on its own work.
var approvalsDir = filepath.Join(".factory", "approvals")

// Approval is one person's decision on the artifacts of an approval check.
// It applies only while the artifacts have the content that Digest names.
type Approval struct {
	Decision string    `json:"decision"`
	Digest   string    `json:"digest"`
	By       string    `json:"by"`
	At       time.Time `json:"at"`
	Reason   string    `json:"reason,omitempty"`
	// Files names each file that the decision covers, with a digest of its
	// own. The gate does not read them: a face does, to say which files
	// changed after the decision (ADR-0041). A decision that was recorded
	// before the factory kept them has none.
	Files []ApprovedFile `json:"files,omitempty"`
}

// ApprovedFile is one file that a decision covers, as it was then.
type ApprovedFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// FileDigests gives each file a digest of its own, in the order given.
func FileDigests(workspace string, artifacts []string) ([]ApprovedFile, error) {
	files := make([]ApprovedFile, 0, len(artifacts))
	for _, path := range artifacts {
		content, err := os.ReadFile(filepath.Join(workspace, filepath.FromSlash(path)))
		if err != nil {
			return nil, fmt.Errorf("reading artifact: %w", err)
		}
		sum := sha256.Sum256(content)
		files = append(files, ApprovedFile{Path: path, SHA256: hex.EncodeToString(sum[:])})
	}
	return files, nil
}

// decisionsLog is the log of every decision, relative to the workspace. It
// is below the approvals, so the runner protects it too.
var decisionsLog = filepath.Join(approvalsDir, "decisions.jsonl")

// Decided is one line of the log of decisions: what a person decided at one
// approval check, and for which content (ADR-0041).
type Decided struct {
	At       time.Time `json:"at"`
	By       string    `json:"by"`
	Decision string    `json:"decision"`
	// Run is the run that waited at the gate. Empty when a person decided at
	// a gate that no run waited at.
	Run  string `json:"run,omitempty"`
	Loop string `json:"loop"`
	Step string `json:"step"`
	// Check is the check as package/check.
	Check string `json:"check"`
	// Files is how many files the decision covers, and Digest their digest.
	Files  int    `json:"files"`
	Digest string `json:"digest"`
	Reason string `json:"reason,omitempty"`
}

// LogDecision adds one decision to the log. The log only grows: a later
// decision at the same check is a new line (BR-0407).
func LogDecision(workspace string, d Decided) error {
	path := filepath.Join(workspace, decisionsLog)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.Marshal(d)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := file.Write(append(raw, '\n')); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

// AppendDecisions adds decisions to the log of a workspace, in the order
// given: those of a run workspace when it is removed (ADR-0067).
func AppendDecisions(workspace string, decided []Decided) error {
	for _, d := range decided {
		if err := LogDecision(workspace, d); err != nil {
			return err
		}
	}
	return nil
}

// Decisions reads the log of decisions, the oldest first. A workspace
// without a log has none.
func Decisions(workspace string) ([]Decided, error) {
	raw, err := os.ReadFile(filepath.Join(workspace, decisionsLog))
	if errors.Is(err, fs.ErrNotExist) {
		return []Decided{}, nil
	}
	if err != nil {
		return nil, err
	}
	decisions := []Decided{}
	lines := bufio.NewScanner(bytes.NewReader(raw))
	lines.Buffer(nil, 1<<20)
	for n := 1; lines.Scan(); n++ {
		line := bytes.TrimSpace(lines.Bytes())
		if len(line) == 0 {
			continue
		}
		var d Decided
		if err := json.Unmarshal(line, &d); err != nil {
			return nil, fmt.Errorf("reading the log of decisions, line %d: %w", n, err)
		}
		decisions = append(decisions, d)
	}
	return decisions, lines.Err()
}

// ArtifactDigest identifies the content of a set of files. It changes when a
// file is added, removed, renamed or edited.
func ArtifactDigest(workspace string, artifacts []string) (string, error) {
	h := sha256.New()
	for _, path := range artifacts {
		content, err := os.ReadFile(filepath.Join(workspace, filepath.FromSlash(path)))
		if err != nil {
			return "", fmt.Errorf("reading artifact: %w", err)
		}
		fmt.Fprintf(h, "%s\x00%d\x00", path, len(content))
		h.Write(content)
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}

func approvalPath(workspace, loop, step, pkg, id string) string {
	return filepath.Join(workspace, approvalsDir, loop, step, pkg+"."+id+".json")
}

// SaveApproval records a decision for the approval check id of package pkg at
// the gate of loop/step. It replaces an earlier decision for that check.
func SaveApproval(workspace, loop, step, pkg, id string, a Approval) error {
	path := approvalPath(workspace, loop, step, pkg, id)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}

// LoadApproval returns the recorded decision for a check, or nil when there
// is none.
func LoadApproval(workspace, loop, step, pkg, id string) (*Approval, error) {
	raw, err := os.ReadFile(approvalPath(workspace, loop, step, pkg, id))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var a Approval
	if err := json.Unmarshal(raw, &a); err != nil {
		return nil, fmt.Errorf("reading approval: %w", err)
	}
	return &a, nil
}

// ApprovalRunner decides an approval check from the recorded decision. A
// decision counts only for the artifacts as they are now: after any change
// the check is pending again.
type ApprovalRunner struct{}

func (ApprovalRunner) Run(_ context.Context, req Request) Outcome {
	digest, err := ArtifactDigest(req.Workspace, req.Artifacts)
	if err != nil {
		return Outcome{Err: err}
	}
	recorded, err := LoadApproval(req.Workspace, req.Loop, req.Step, req.Spec.Package, req.Spec.ID)
	if err != nil {
		return Outcome{Err: err}
	}

	switch {
	case recorded == nil:
		return Outcome{Pending: true, Findings: []Finding{{
			Message: fmt.Sprintf("waiting for a person to approve %d file(s)", len(req.Artifacts)),
		}}}
	case recorded.Digest != digest:
		return Outcome{Pending: true, Findings: []Finding{{
			Message: fmt.Sprintf("the files changed after %s %s them; waiting for a new approval of %d file(s)", recorded.By, recorded.Decision, len(req.Artifacts)),
		}}}
	case recorded.Decision == Approved:
		return Outcome{Passed: true}
	case recorded.Decision == Rejected:
		return Outcome{Findings: []Finding{{
			Criterion: "rejected by " + recorded.By,
			Message:   recorded.Reason,
		}}}
	default:
		return Outcome{Err: fmt.Errorf("approval has unknown decision %q", recorded.Decision)}
	}
}
