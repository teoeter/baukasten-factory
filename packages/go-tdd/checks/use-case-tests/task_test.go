package main

import (
	"testing"

	"go-tdd/internal/fixture"
	"go-tdd/internal/protocol"
)

func TestInsideATaskAPendingUseCaseIsNotReported(t *testing.T) {
	req := fixture.Request(t, map[string]string{
		"specs/use-cases/UC-001-place-order.md":  "# UC-001",
		"specs/use-cases/UC-002-cancel-order.md": "# UC-002",
		"app/order_test.go":                      "// UC-001: the shop confirms the order.\n",
	})
	req.Task = &protocol.Task{ID: "T1", Due: []string{"UC-001"}, Pending: []string{"UC-002"}}

	findings, err := check(req)

	if err != nil || len(findings) != 0 {
		t.Errorf("findings = %+v, err = %v; want none: UC-002 belongs to a later task", findings, err)
	}
}
