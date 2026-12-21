package runs

import (
	"fmt"
	"strings"

	"github.com/teoeter/baukasten-factory/core/ops"
	"github.com/teoeter/baukasten-factory/core/report"
)

// Commands are the factory commands that a person can run on a run from its
// console.
var Commands = []string{"status", "findings", "gate", "stop", "resume"}

// Command runs one factory command on a run and gives what the command
// prints at a terminal: `factory status`, `factory status --findings`,
// `factory status --gate <loop/step>`, `factory stop` and `factory produce
// --resume`. step names the gate for the command gate.
func (m *Manager) Command(id, by, command, step string) (string, error) {
	switch command {
	case "stop":
		run, err := m.Stop(id, by, false)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("run %s was asked by %s to stop after its current step. Continue it later with: resume", run, by), nil
	case "resume":
		run, err := m.Continue(id, by, false)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("run %s continues", run), nil
	}

	run, err := m.load(id)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	switch command {
	case "status":
		report.Run(&out, run)
	case "findings", "gate":
		if command == "findings" {
			step = ""
		} else if step == "" {
			return "", &NotValidError{Message: "The command gate needs a step, as loop/step."}
		}
		result, err := ops.GateResult(run, step)
		if err != nil {
			return "", &NotValidError{Message: err.Error()}
		}
		if result == nil {
			return fmt.Sprintf("run %s has no findings", run.ID), nil
		}
		report.Text(&out, *result)
	default:
		return "", &NotValidError{Message: "Commands here: " + strings.Join(Commands, ", ")}
	}
	return strings.TrimRight(out.String(), "\n"), nil
}
