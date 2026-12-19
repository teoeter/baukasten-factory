package cli

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/internal/factory"
	"github.com/teoeter/baukasten-factory/internal/journal"
)

func TestStatusListsTheTasksOfARun(t *testing.T) {
	ws := workspace(t, passing)
	rec, err := journal.Create(ws, "Customers can cancel an order.", []factory.Address{{Loop: "outer", Step: "build"}}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	rec.Status = journal.Failed
	rec.Ledger = &journal.Ledger{Step: "outer/build", File: "plans/PLAN-002-cancel.tasks.yaml", Tasks: []journal.LedgerTask{
		{ID: "T1", Title: "Cancel an order", Status: journal.TaskPassed},
		{ID: "T2", Title: "Refund the order", Status: journal.TaskFailed},
	}}
	if err := rec.Save(); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := run(ws, nil, "status")

	if code != 0 {
		t.Fatalf("code = %d\n%s", code, stderr)
	}
	for _, want := range []string{"tasks of outer/build, from plans/PLAN-002-cancel.tasks.yaml:", fmt.Sprintf("%-17s %s  %s", "failed", "T2", "Refund the order")} {
		if !strings.Contains(stdout, want) {
			t.Errorf("status lacks %q:\n%s", want, stdout)
		}
	}
}
