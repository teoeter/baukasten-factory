# Mission

Baukasten Factory lets one team define the steps of an agentic software factory as code, and lets every other team add its knowledge to those steps as an installed package, without a change to the factory or the engine.

## For whom

- [Factory operator](docs/requirements/actors/factory-operator.md): the team that runs the factory and owns its steps and the settings of its agents.
- [Package author](docs/requirements/actors/package-author.md): a team that owns knowledge the factory must apply, such as security rules, and ships it as a package.
- [Requester](docs/requirements/actors/requester.md): the person who says what the factory builds, starts a run and watches it.
- [Approver](docs/requirements/actors/approver.md): a person who decides at a gate that asks for a person.
- [Reviewer](docs/requirements/actors/reviewer.md): the person who reviews the change in the merge request, outside the factory.

## What success looks like

- A team adds its security rules by installing a package with checks at the review step, and neither the factory definition nor the engine changes. See UC-0004 and BR-0002. No test shows it yet: no test installs a second package and asks for the plan.
- The factory definition alone names the loops and the steps, and the operator sees what each installed package adds to each step. See UC-0003 and BR-0001.
- A change request goes through the steps: agents do the work, checks decide at each gate, and a failed gate sends its findings back to the work. See UC-0301 and BR-0201.
- No agent can change what judges its work: a change to a protected path ends the run. See BR-0301 and BR-0302.
- Several runs work at the same time, each in a run workspace of its own, and a run that asks for none works in the workspace it is started in, as in a job of a pipeline. See UC-0311 and BR-0224. The web UI does not show it yet.
- Every command but the workbench runs without a terminal and reports with an exit code, so the same factory runs at a terminal and alone in a pipeline job. See BR-0207 and UC-0403. The files of the pipeline are tested for their form, and were not yet run on GitLab.

## What this project does not do

- It is an experiment. The format `fgc/v1alpha1` and the engine can change. The format grows by optional fields only: ADR-0018.
- It does not push a branch and opens no merge request. The pipeline does the handoff: ADR-0015, ADR-0016.
- It does not decide who may approve or merge, or which changes need which reviewers. These are rules of the forge: ADR-0015.
- It does not feed the outcome of a merge request back into its stats: ADR-0015.
- It has no container, sandbox or network rule. Isolation belongs to the environment of the operator: ADR-0023.
- It runs no two writing agents in one workspace at once: ADR-0022. Several runs work at once only with a workspace each, and the factory merges nothing of them: ADR-0063.
- It does not ask a judge more than once for one verdict, or ask a model of another family: ADR-0009.
- It exports no OpenTelemetry: ADR-0013.
- It signs no person in and has no roles. The environment of the operator names the person to the web API: ADR-0036.
- It records no decision from a message. A notification only tells, and a person decides in the web UI or at a terminal: ADR-0044.
