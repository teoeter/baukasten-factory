---
id: factory-operator
title: Factory operator
kind: person
---
# Factory operator

## Description
The team that runs the factory. It owns the shape of the factory: the loops, the steps, and the settings of the agents that do the work of the steps.

## Goals
- Control the shape of the factory, while other teams control its content.
- Connect a package to the factory without knowing the internal structure of the package.
- Get the same factory from two installations of the same project.
- Keep each run under an upper limit of cost.
- Decide how many runs may work at once.

## Responsibilities
- Write the factory definition: the loops, the steps, one gate after each step, and the packages that each step requires.
- Write the runner settings: the model, the tools, the attempts, the time limits and the cost limits of the agents.
- Choose the packages that the factory installs, and install them.
- Check the factory and its contracts before the first run.
- Commit the factory, so that a run starts from a commit.
- Choose where the person is at the end of a run, by the packages that the factory installs.
- Decide which workspaces the web API serves, and below which folder a person may open more.
