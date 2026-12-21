package view_test

import (
	"testing"

	"github.com/teoeter/baukasten-factory/api/internal/fixture"
	"github.com/teoeter/baukasten-factory/api/internal/view"
	"github.com/teoeter/baukasten-factory/core/factorytest"
)

func TestCostsListsEachRunWithItsLimitTheStepItStandsAtAndItsWait(t *testing.T) {
	costs, err := view.Workspace{Dir: fixture.Inbox(t)}.Costs()
	if err != nil {
		t.Fatal(err)
	}
	if costs.CostUSD != 12.79 || costs.Sessions != 22 || costs.AtLimit != 1 {
		t.Errorf("all runs: %v in %d sessions, %d at their limit", costs.CostUSD, costs.Sessions, costs.AtLimit)
	}
	want := []view.RunCost{
		{ID: fixture.ApprovalRunID, Title: "Cancel an order", Status: "awaiting-approval", CostUSD: 0.58, LimitUSD: 10, Sessions: 4, Loop: "outer", Step: "review", Wait: "approval"},
		{ID: fixture.LeftRunID, Title: "Export the orders as CSV", Status: "failed", Reason: "gate", CostUSD: 0.59, LimitUSD: 10, Sessions: 4, Loop: "outer", Step: "review"},
		{ID: fixture.DoneRunID, Title: "Rename a customer", Status: "completed", CostUSD: 0.56, LimitUSD: 10, Sessions: 4},
		{ID: fixture.LimitRunID, Title: "List all orders of a customer", Status: "failed", Reason: "budget", CostUSD: 10, LimitUSD: 10, Sessions: 4, Loop: "inner", Step: "verify", Wait: "budget"},
		{ID: fixture.FailedRunID, Title: "Refund a cancelled order", Status: "failed", Reason: "gate", CostUSD: 1.06, LimitUSD: 10, Sessions: 6, Loop: "outer", Step: "review", Wait: "gate"},
	}
	if len(costs.Runs) != len(want) {
		t.Fatalf("%d runs, want %d", len(costs.Runs), len(want))
	}
	for i, run := range costs.Runs {
		if run != want[i] {
			t.Errorf("run %d is\n%+v\nwant\n%+v", i, run, want[i])
		}
	}
}

func TestLimitsGivesTheLimitsOfTheRunnerSettingsAndSaysWhereTheyAreFrom(t *testing.T) {
	limits, err := view.Workspace{Dir: fixture.Inbox(t)}.Limits()
	if err != nil {
		t.Fatal(err)
	}
	if limits != (view.Limits{RunUSD: 10, TaskUSD: 8, From: "workspace", File: "runner.yaml"}) {
		t.Errorf("the limits are %+v", limits)
	}

	// A workspace without runner settings has no limit.
	none, err := view.Workspace{Dir: fixture.Empty(t)}.Limits()
	if err != nil || none != (view.Limits{From: "none", File: "runner.yaml"}) {
		t.Errorf("the limits are %+v, %v", none, err)
	}

	// Runner settings that do not load are an error, not a limit of zero.
	broken := fixture.Empty(t)
	factorytest.Write(t, broken, "runner.yaml", "budget_usd: [\n")
	if _, err := (view.Workspace{Dir: broken}).Limits(); err == nil {
		t.Error("runner settings that are not YAML gave limits")
	}
}
