---
id: approver
title: Approver
kind: person
---
# Approver

## Description
A person who decides at a gate that asks for a person. The gate asks when a package adds an approval check to it, for example a sign-off before release.

## Goals
- Confirm that a change may pass the gate, for the files that the approval check names.
- Send a change back to the work with a reason, when it may not pass.

## Responsibilities
- Approve or reject the approval checks of the gate that a run waits at.
- Give a reason with a rejection. The reason goes back to the work as a finding.
- Give the approval as a person. An agent cannot record one.
- Decide again when the files change after a decision. A decision holds only for the content it was given for.
