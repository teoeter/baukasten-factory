---
id: package-manager
title: Package manager
kind: system
---
# Package manager

## Description
The system that installs the packages of the factory and locks their versions. Today: APM.

## Goals
- Make two installations of the same project give the same factory.

## Responsibilities
- Add the installed packages to the list of the packages of the project.
- Copy each package, with its contract, to the directory where the engine reads the factory definition and the contracts.
- Write the lockfile with the installed version of each package.
