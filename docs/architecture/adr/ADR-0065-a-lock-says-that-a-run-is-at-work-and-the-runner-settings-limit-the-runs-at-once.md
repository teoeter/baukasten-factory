---
id: ADR-0065
title: A lock in the workspace says that a run is at work, and the runner settings limit the runs at once
status: accepted
date: 2026-12-21
source: design
---
# ADR-0065 A lock in the workspace says that a run is at work, and the runner settings limit the runs at once

## Context
ADR-0063 says that a workspace holds one run at work, and that the number of runs at once is a parameter. Today nothing holds either. The record of a run says `running` from its start to its end, and a program that dies leaves that word behind, so a reader cannot tell a run at work from a dead one. The workbench guesses, and the web API knows only the runs of its own process. The program `factory` and the web API share nothing while they run but files (ADR-0039).

## Decision
The runner takes a lock in the run store of its workspace before it starts or continues a run, and holds it until the run ends, stops or waits. The lock is a file that the operating system frees when the program ends, also when it dies. A runner that finds the lock taken starts nothing and names the run that holds it.

The runner settings get one optional value, `max_runs`: how many runs may be at work at once in a home workspace and its run workspaces. It is 1 without the value. Before a run starts or continues, the engine counts the locks that are held in the home workspace and in its run workspaces, and starts nothing when the limit is reached. A second lock in the home workspace is held only while the engine counts and takes the lock of the run, so that two programs that start at the same moment do not both pass the limit.

A run that waits for a person, that failed or that stopped holds no lock and does not count.

The limit is the one of the home workspace as it is on disk, also for a run in a run workspace.

## Consequences
- Article 10 is held for two programs too, and its line `Not yet held` goes when the lock is built.
- A reader tells a run at work from a dead one: the record says `running` and nobody holds the lock. The workbench and the web API no longer have to guess.
- A pipeline that sets nothing runs one run, as before. A job that starts one run in its checkout passes any limit, because no other run holds a lock there.
- A run over the limit is refused, and nothing waits in a queue. A face may start it again later.
- The lock needs a file system that has such locks. On a system without them the engine says so and holds the rule only inside one program.
- `max_runs` is a new optional value of the runner settings. The format `fgc/v1alpha1` does not change (ADR-0012).

## Alternatives
- Trust the word `running` in the record. Not taken: a program that died leaves it there, and then the workspace would refuse every run.
- A file with the number of the process. Not taken: the number of a dead process is given to a new one, and a container has its own numbers.
- A program that runs all the time and starts every run. Not taken: `factory` and the web API are two programs that share only files (ADR-0039), and a pipeline has no such program.
- A queue for the runs over the limit. Not taken now: no use case asks for it, and a queue needs a program that outlives the request.
- The limit as a flag of each program. Not taken: the limit protects the money of the team, as the cost limit does, and belongs in the file that the operator owns (Article 3).

## Evidence
- The user left this decision to the design on 2026-12-21, with the words "you decide continue".
- BR-0222 and BR-0223.
- `cli/internal/tui/run.go`: still shows a run that says `running` and that it did not start as interrupted, without asking the lock.
- `core/journal/lock.go`, `core/ops/admit.go`
- `core/journal/lock_test.go::TestTheLockOfAProgramThatEndedIsFree`
- `core/ops/admit_test.go::TestTwoStartsAtTheSameMomentDoNotBothPassTheLimit`
- `core/ops/runs_test.go::TestARunWhoseProgramEndedIsNotAtWork`
