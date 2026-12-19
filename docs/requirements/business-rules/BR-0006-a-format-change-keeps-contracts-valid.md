---
id: BR-0006
title: A format change keeps every contract valid
---
# BR-0006 A format change keeps every contract valid

## Statement
A change to the format adds only optional fields, under the same version fgc/v1alpha1.

## Rationale
The format is an alpha draft. Optional additions without a new version leave every existing contract valid.

## Enforced by
- `fgc/schemas/contract.schema.yaml`, `fgc/schemas/factory.schema.yaml`, `fgc/schemas/tasks.schema.yaml`: `apiVersion` is the constant `fgc/v1alpha1`, and the fields added after the first version (`only`, `context`, `requires`, `tasks`, the type `action`) are optional.
- By convention: no test checks that a contract written for an earlier state of the format still validates.

## Applies to
None.
