---
id: BR-0701
title: The web API offers no action that a command does not have
---
# BR-0701 The web API offers no action that a command does not have

## Statement
Every action that the web API offers on the factory or on a run is an operation that a command of the factory runs as well.

The actions that the web API passes to the package manager are the one exception: their command is `apm` itself (ADR-0042).

## Rationale
The factory is the same at a terminal, in a pipeline and in a browser: ADR-0017, ADR-0034. An action that only the web UI has could not run in a pipeline, and a test without a browser could not reach it.

## Enforced by
- Nothing yet. ADR-0033 and ADR-0034 say how: the web API is a module of its own that reaches the engine only through the layer of operations.

## Applies to
- UC-0306
- UC-0307
- UC-0308
- UC-0310
- UC-0504
- UC-0605
- UC-0607
- UC-0701
- UC-0702
- UC-0705
- UC-0707
- UC-0708
