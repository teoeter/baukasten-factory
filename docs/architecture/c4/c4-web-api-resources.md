# Resources of the web API

This view lists what the web API serves: its resources, its events and its errors. It is level 4 of the C4 model, the detail of one component: the routes of `api/internal/server` in the [components of the web API](c3-web-api-components.md). It is for a person who builds a route or a screen that calls it. The routes of phase 1 to phase 6 are built, and the search of phase 7. The file `api/openapi.yaml` is the interface and names exactly the routes that are built, each with an example under `api/testdata/`. This view explains it and lists the routes that later phases add: ADR-0035.

Every path is below `/api/v1`. A request and an answer are JSON. `Phase` is the phase of the roadmap that builds the route.

## The person and the factory

| Route | What it gives or does | Use case | Phase |
|---|---|---|---|
| `GET /me` | The name of the person of this request, and where it came from: the header or version control. | UC-0701 | 1 |
| `GET /factory` | The factory of the workspace: its loops and steps as a tree, whether it is valid, every error and warning, and for each step the packages that extend it, their components by type and the checks of its gate. | UC-0702, UC-0605 | 1 |
| `GET /workspaces` | The workspaces of the list: first the ones that the operator named, then the ones that a person opened. Each with its id, its name, its folder, whether the operator named it, the runs at work, what waits for a person and the limit of the runs at once. Every route of this view is also served below `/workspaces/{id}`. A path without it means the first workspace, and an id of no served workspace is not found (ADR-0066). With an empty list only this route, `GET /me`, `GET /folders` and `POST /workspaces` answer (ADR-0069). | UC-0707, UC-0709 | after 7 |
| `GET /folders?path=` | The file view: the folders of one folder below the root, by name, each with whether it holds a repository, whether it holds `apm.yml`, and the id of its workspace when it is served. No file is listed. Without `path` it starts at the folder the program started in. A folder that is not below the root is refused, and without a root the file view is off (BR-0710). | UC-0709 | after 7 |
| `POST /folders` | Makes one folder in a folder below the root, for a named person, and gives it as the file view lists it. The name is one name of a folder: no path, and no name that starts with a dot. A name that is taken is refused. It removes, moves and renames nothing (BR-0710). | UC-0709 | after 7 |
| `POST /workspaces` | Opens a folder below the root as a workspace, for a named person, and keeps it in the list of the data folder. A folder that is served already gives its workspace. | UC-0709 | after 7 |
| `DELETE /workspaces/{workspace}` | Closes a workspace that a person opened: the web API stops serving it and removes no file. Refused while a run is at work there, and for a workspace that the operator named (BR-0711). | UC-0709 | after 7 |

## Runs

| Route | What it gives or does | Use case | Phase |
|---|---|---|---|
| `GET /runs` | Every run of the workspace, the newest first: its request, its state, its steps passed, its cost and its limit. | UC-0702, UC-0708 | 1 |
| `GET /runs/{id}` | One run: the state of each step, its attempts, the passes of its loop, the checks of its gate with their last result, the task of the inner loop, cost and time, and the newest events. `latest` names the newest run. | UC-0702 | 1 |
| `GET /runs/{id}/events` | The events of the run as server-sent events. See [Events](#events). | UC-0702, UC-0306 | 1 |
| `POST /runs` | Starts a run from an intent or a sentence, with the step to start at and the step to stop after. With `new_intent` it saves the intent first, and saves nothing when the run cannot start (ADR-0049). With `run_workspace` the run gets a run workspace, and several such runs work at once, up to `max_runs` of the runner settings. Without it the run works in the workspace, which holds one run at work (ADR-0063). | UC-0702, UC-0301 | 2 |
| `GET /runs/{id}/attempts/{seq}` | One attempt: its session with cost, turns, model and refused tool calls, its brief, its task, its report and the verdict of its gate. | UC-0306 | 2 |
| `GET /runs/{id}/attempts/{seq}/console` | The console of the session: one line for each tool call that ended, with its output, and one for each prompt of a person and for what the agent said first after it. `prompts` says whether the session takes a prompt now. `after` gives only the lines after a line. | UC-0306, UC-0309 | 2, the prompts in 7 |
| `POST /runs/{id}/commands` | Runs a factory command on the run and gives what it prints at a terminal: `status`, `findings`, `gate`, `stop`, `resume`. | UC-0306 | 2 |
| `POST /runs/{id}/stop` | Asks the run to stop: after its current step, or now. | UC-0310 | 2 |
| `POST /runs/{id}/continue` | Continues a run that is not completed: with its gate, or with its work. A run whose record says that it is at work is refused. | UC-0304, UC-0307 | 2, with the work in 3 |
| `POST /runs/{id}/leave` | Leaves a run that failed or stopped at its limit, so that it no longer waits. | UC-0307, UC-0308 | 3 |
| `DELETE /runs/{id}/workspace` | Removes the run workspace of a run that is not at work. The record and the decisions of the run move to the workspace first, and the branch of the run stays. With `discard` it removes a run workspace that holds changes that are not committed (ADR-0067). | UC-0313, UC-0707 | after 7 |
| `POST /runs/{id}/attempts/{seq}/prompts` | Gives a prompt of the person to the session of the attempt, which must be at work. The answer says which attempt was asked. The prompt and the answer of the agent show as lines of the console (ADR-0045). | UC-0309 | 7 |

## Intents

An intent goes over the interface taken apart: its title, its author and the text of each section. `GET /workspace` gives the sections.

| Route | What it gives or does | Use case | Phase |
|---|---|---|---|
| `POST /intents/check` | Says for each part of an intent whether it meets the rules. | UC-0202 | 2 |
| `POST /intents/review` | Has the analyst model review an intent that meets the rules. One call of a model. | UC-0202 | 2 |
| `POST /intents/draft` | Drafts an intent from the text of a ticket. | UC-0203 | 2 |
| `POST /intents/interview` | Gives the next question of an interview, or the intent when it is clear. | UC-0204 | 2 |
| `POST /intents` | Saves an intent that meets the rules in the folder of the intents. | UC-0201 | 2 |
| `GET /workspace` | What a person needs to know before a run starts: the files with changes that are not committed, the cost limits, the folder of the intents, the sections of an intent and the first question of an interview. | UC-0702, UC-0201 | 2 |

## Decisions

| Route | What it gives or does | Use case | Phase |
|---|---|---|---|
| `GET /waiting` | Every run that waits for a person, first the approvals, then the failed gates, then the cost limits, and in each kind the longest wait first: its kind, since when, its step, its cost and its limit, the state of each step, whether an agent works at the step, and for an approval the number of files and whether the gate asks again, for a failed gate the check that fails with its score and the number of findings. The web UI writes the question and what a person can do. | UC-0406 | 3 |
| `GET /runs/{id}/approvals` | The approval checks of the gate that the run waits at: the files each covers, their digest, the checks that passed before, and an earlier decision with the files that changed since. | UC-0406 | 3 |
| `GET /runs/{id}/files?path=` | One file that an approval of the run covers: its changes against the commit the run started from, line by line, the whole file, and the checks of the gate that read it. A file that no approval of the run covers is not given. | UC-0406 | 3 |
| `POST /runs/{id}/approvals` | Records an approval or a rejection with a reason, under the name of the person, and continues the run. The request carries the digest that the person saw, by check: when the files have another digest now, nothing is recorded. The answer says what was recorded and whether the run went on. | UC-0406, UC-0401 | 3 |
| `GET /runs/{id}/findings` | For a step that failed: for each attempt the checks that failed, the score and the threshold of a judge, the findings and the cost, and for each finding of the last attempt the attempts it came up in. | UC-0307 | 3 |
| `GET /decisions` | The log of decisions, the newest first: each with its person, its time, its run and the title of the run, its check, the number of files, the digest and the reason, whether it was asked again, whether it no longer counted after a file changed, and how the run stands now. | UC-0407 | 3 |

## Costs

| Route | What it gives or does | Use case | Phase |
|---|---|---|---|
| `GET /costs` | What all runs spent, in how many sessions, how many runs stopped at their limit, and each run, the newest first, with its cost, its limit, its sessions, the step it stands at and why it waits for a person, when it does. | UC-0504 | 4 |
| `GET /limits` | The three cost limits of the runner settings in force: for a run, more for each task, for one agent session. Zero means no limit. It also says where the settings are read from: the workspace, the package of the factory, or nowhere. | UC-0504, UC-0006 | 4 |
| `PUT /limits` | Writes the three limits to the runner settings of the workspace and commits that file alone, with the person as author (ADR-0048). Every other setting stays. The answer names the commit. Raising the limit of a stopped run uses this route and then continues the run. | UC-0504, UC-0308, UC-0006 | 4 |

The cost of each step of one run needs no route of its own: `GET /runs/{id}` gives the cost, the sessions and the passes of each step, and the limit of the run.

## Packages

The routes that change the packages start the package manager `apm` (ADR-0042). Each checks first that no run is at work and that the files of the package manager have no changes that are not committed. After the change it validates the factory, and the engine commits what was written, also when the factory is not valid (ADR-0050). The answer says whether the factory is valid, lists every error and what the package manager warned of, and names the commit.

| Route | What it gives or does | Use case | Phase |
|---|---|---|---|
| `GET /packages` | The installed packages in the order of the lock file: their components, each with its type, the threshold of a judge and the steps it sits on, which packages require which, and the steps that require a package. A factory that is not valid gives its packages all the same, without the steps, with every error. | UC-0607, UC-0003 | 5 |
| `GET /packages/{name}` | One package, with the numbers of its checks in the runs: how often each failed, the mean score of a judge against its threshold, and the findings that came back most often. | UC-0607 | 5 |
| `DELETE /packages/{name}` | Has the package manager remove the package. A factory that is not valid without it is reported, not refused. | UC-0607, UC-0004 | 5 |
| `GET /marketplaces` | The marketplaces that the package manager knows, each with its name and the address it was added with. | UC-0606 | 5 |
| `POST /marketplaces` | Has the package manager register a marketplace by its address. An address of a marketplace that is connected already is a conflict. | UC-0606 | 5 |
| `GET /marketplaces/{name}/packages` | The packages of a marketplace: the name, the description and the version of each, and whether a package of that name is in the factory. A marketplace gives nothing of the contract of a package, so the steps of a package come only with `GET /packages`. | UC-0606 | 5 |
| `POST /packages` | Has the package manager install the packages that the request names, each by its name in its marketplace. | UC-0606, UC-0004 | 5 |
| `GET /setup` | What the workspace has of what a factory needs: a repository, `apm.yml`, the packages that it names, and one state, `empty`, `not_installed`, `not_valid` or `ready`. With it the errors of the factory, and each other served workspace whose `apm.yml` names packages, with those packages. | UC-0710 | after 7 |
| `POST /setup` | Sets the workspace up, for a named person: a repository when it is in none, `apm.yml` when it is not there, and the packages installed. `like` names the served workspace whose packages it takes (BR-0712). Without it the package manager installs what `apm.yml` names. The factory is validated and the change committed, as for every change of the packages (BR-0707). Refused while a run is at work, and for a workspace whose factory is valid. | UC-0710 | after 7 |
| `GET /skills` | The skills of the workspace that no installed package ships: each folder with a `SKILL.md` below `.claude/skills`. | UC-0605 | 5 |
| `POST /components` | Packs a skill onto a step as guidance: the engine writes it into the package of the workspace, and the package manager installs that package (ADR-0043). With `preview` it writes nothing and gives the entry of the contract that it would write. It packs no judge. | UC-0605 | 5 |

## Notifications

A notification is worked out from the records of the runs each time it is asked for (ADR-0052). The web UI asks every five seconds, as it does for the inbox: no stream of events is built for the notifications. A notification only tells (BR-0704): a person decides at the routes of a run.

| Route | What it gives or does | Use case | Phase |
|---|---|---|---|
| `GET /notifications` | The notifications of the person of the request: first what needs the person, in the order of the inbox, each with the run that waits, then what happened in the last day. Each says whether it is new, how often the person was told, and until when it is put aside. With them come the quiet hours and whether a chat channel has an address. | UC-0703 | 6 |
| `POST /notifications/read` | Marks one notification, or all, as read for the person. | UC-0703 | 6 |
| `POST /notifications/{id}/aside` | Puts a notification that needs the person aside for one hour. `DELETE` takes that back. The run keeps waiting (BR-0705). | UC-0703 | 6 |
| `GET /notification-rules` | One rule for each event, the people of the two groups, the quiet hours, the share of the cost limit to warn at, and whether a chat channel has an address. A workspace without the rules file has the rules that the factory starts with. | UC-0704 | 6 |
| `PUT /notification-rules` | Changes the chat channel of a rule, the quiet hours and the share to warn at. The engine writes the rules file `notifications.json` and commits it alone, with the person as author (ADR-0053). | UC-0704 | 6 |
| `POST /notification-rules/test` | Posts a test message to the chat channel and says whether the channel took it. | UC-0704 | 6 |

## Search

| Route | What it gives or does | Use case | Phase |
|---|---|---|---|
| `GET /search?q=` | What a person can do now: decide a run that waits, start a run, stop the newest run while it is at work, pack a skill. And the runs, the steps of the newest run and the packages that hold every word of the text. Without a text: what can be done, the newest runs and the steps of the newest run. The web UI writes the sentences and knows the addresses. | UC-0705 | 7 |

## Events

`GET /runs/{id}/events` sends what a browser follows, read from the record of the run. It does so for every run, whatever program runs it: the [components of the web API](c3-web-api-components.md) say why no sink of the runner is built.

| Message | When | What it carries |
|---|---|---|
| `run` | At once, and each time the record of the run or its request to stop changed | The state of the run as `GET /runs/{id}` gives it. A browser that joins late needs no second request. |
| `console` | At once, and each time the console of the session at work grew | The number of the attempt whose session runs, as `seq`, and how many lines its console has, as `lines`. `seq` is 0 when no session runs. The browser asks for the new lines with `GET /runs/{id}/attempts/{seq}/console?after=`. |

The messages `loop`, `task`, `agent`, `action`, `gate` and `check`, one for each event of the runner (ADR-0025), are not built. A screen that needs a tool call while it runs, or the checks of a gate one by one, brings them.

## Errors

An answer that is not a success is JSON with a kind and a message that a person can read. The message says what to do, as the errors of the commands do.

| Status | Kind | When |
|---|---|---|
| 400 | `bad-request` | The request does not have the form that the interface names. |
| 401 | `no-person` | The request changes something, or costs a call of a model, and no person is named for it (BR-0702). |
| 403 | `forbidden` | A page of another site sent the request, or on the local machine the request names another host (BR-0708). |
| 404 | `not-found` | No run, attempt, package, marketplace or notification has that name. |
| 409 | `conflict` | The state does not allow the action: the run is not at work, the run is completed, the run does not wait for a person, the files of an approval changed since the person read them, the workspace has changes that are not committed (BR-0208), or the runner settings cannot be written now: they have changes that are not committed, or a run is at work (BR-0217). The same holds for a change of the packages and the files of the package manager (BR-0218). A marketplace that is connected already is a conflict too. |
| 422 | `not-valid` | The factory, a contract, an intent, a limit or a rule is not valid, a skill cannot be packed, or an address or a name for the package manager has no valid form. The answer lists every error. A change of the packages that leaves the factory not valid is no error: its answer is 200 and says so. |
| 502 | `tool-failed` | A tool that the factory starts failed: the model did not answer, version control did not take a commit, the package manager or a channel failed. The answer holds its message. |

## Decisions

- [ADR-0034](../adr/ADR-0034-the-web-api-is-a-third-face-of-the-one-layer-of-operations.md): why each route on a run is one operation that a command runs too.
- [ADR-0035](../adr/ADR-0035-the-interface-is-http-with-json-and-events-in-one-openapi-file.md): why JSON, server-sent events and one OpenAPI file.
- [ADR-0036](../adr/ADR-0036-the-environment-of-the-operator-signs-the-person-in.md): why a request without a person is refused.
- [ADR-0038](../adr/ADR-0038-the-record-of-an-attempt-keeps-the-console-of-its-session.md): where the console comes from.
- [ADR-0040](../adr/ADR-0040-a-failed-run-continues-with-its-gate-or-with-its-work-or-is-left.md): why a run can be continued in two ways and left.
- [ADR-0041](../adr/ADR-0041-every-decision-of-a-person-is-added-to-a-log.md): where the log of decisions is, and why a decision carries the digest that the person saw.
- [ADR-0042](../adr/ADR-0042-the-web-api-starts-the-package-manager-and-the-engine-does-not.md): why the routes of the packages start `apm`.
- [ADR-0043](../adr/ADR-0043-packing-a-skill-writes-a-package-of-the-workspace.md): what packing a skill writes, and why it writes no judge.
- [ADR-0047](../adr/ADR-0047-the-web-api-answers-only-its-own-page.md): why a request of another site is refused.
- [ADR-0048](../adr/ADR-0048-the-factory-commits-a-settings-file-that-a-person-saved-through-it.md): why the route of the limits ends with a commit.
- [ADR-0049](../adr/ADR-0049-the-web-api-saves-an-intent-and-starts-its-run-in-one-request.md): why the start of a run can take the intent itself.
- [ADR-0050](../adr/ADR-0050-the-factory-commits-what-a-change-of-the-packages-wrote.md): why a change of the packages ends with a commit, also when the factory is not valid.
- [ADR-0051](../adr/ADR-0051-the-rules-file-names-the-people-of-each-group.md): who is told a notification.
- [ADR-0052](../adr/ADR-0052-a-notification-is-worked-out-from-the-records.md): why a notification has no route that makes it, and why its id is the same each time.
- [ADR-0053](../adr/ADR-0053-the-engine-writes-a-settings-file-that-a-face-hands-it.md): why saving the rules ends with a commit of the engine.
