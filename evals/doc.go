// Package evals holds the checks of the factory itself. They run the real
// agents and judges, so they cost money and take minutes, and a build tag
// keeps them out of `go test ./...`:
//
//	go test -tags eval ./evals -run TestJudges -v
//	go test -tags eval ./evals -run TestRequests -v -timeout 60m
//
// TestJudges gives code that is known to be good, and code that is known to
// be bad, to the review gate and checks that the judge tells them apart.
// TestRequests sends each change request under testdata/requests through the
// factory and writes what the runs add up to, as `factory stats` shows it, to
// results/. Run them before and after a change to an instruction, a rubric, a
// check or a model, and compare.
package evals
