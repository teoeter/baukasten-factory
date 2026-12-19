package stats

import (
	"testing"

	"github.com/teoeter/baukasten-factory/internal/journal"
)

func TestARunThatFailedOnItsTasksCountsAsEscalated(t *testing.T) {
	s := Summarise([]*journal.Run{{ID: "r1", Status: journal.Failed, Reason: journal.ReasonTasks}})

	if s.Escalated != 1 {
		t.Errorf("escalated = %d, want 1: a person must repair the task file", s.Escalated)
	}
}
