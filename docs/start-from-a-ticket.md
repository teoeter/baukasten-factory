# Start from a ticket

This guide shows how to start a run of the factory from a ticket in Jira, with the browser extension of the factory, and how to watch the run on the ticket. The extension is the package `extension/`: a Chrome extension that you load into your own browser.

> **Not run against a real Jira or a real GitLab yet.** The extension passed its tests and a check in Chromium against stand-ins of both, which are as strict as the real ones are said to be. See [Before the first run](#before-the-first-run).

## What you need

| Need | Why |
|---|---|
| Chrome 121 or later, or a browser built on it | The extension is written for Manifest V3 of Chrome |
| Jira Data Center, and a session in this browser | The extension reads the ticket and writes its comment as you |
| GitLab, Self-Managed or GitLab.com, and a session in this browser | The extension starts the pipeline and reads its state as you. It keeps no token |
| A project on GitLab that includes the jobs of the factory | The pipeline that the extension starts is the one of [Run the factory in a pipeline](run-in-a-pipeline.md). Set that up first |
| The right to start a pipeline with a variable in that project | The request goes to the job as the variable `FACTORY_INTENT`, or as the input `intent` |

Instead of GitLab you can send a ticket to the web API of the factory, the program `factory-api`. Then you need a `factory-api` that this browser can reach: see [Run the factory](run-the-factory.md).

## 1. Build and load the extension

```sh
cd extension
npm ci
npm run build          # writes extension/dist/
```

In Chrome, open `chrome://extensions`, turn on the developer mode, choose "Load unpacked" and pick the folder `extension/dist`. The settings page opens.

To give the extension to a team, pack `dist/` and install it by the rules of your organisation. The extension is not in the Chrome Web Store.

## 2. Set up the extension

The icon of the extension opens the settings page.

| Setting | What to give |
|---|---|
| Address of Jira | The address you open Jira at, with its path if it has one, such as `https://jira.example.com` or `https://intranet.example.com/jira` |
| Write the state of a run to a comment | On by default. Off writes nothing to Jira |
| Where a ticket goes | `GitLab pipeline`, or `Factory web API` |
| Address of GitLab | The address of your GitLab, such as `https://gitlab.example.com` |
| Default project and branch | The path of the GitLab project that implements a ticket, such as `shop/orders`. Leave the branch empty: the job that runs the factory starts only on the default branch |
| Projects for other Jira projects | A GitLab project for the tickets of one Jira project, by its key, such as `OPS` to `ops/infra`. A ticket of a Jira project that is not listed goes to the default project |
| The request goes to the pipeline as | The variable `FACTORY_INTENT`, which every version takes. Or the input `intent`, which needs GitLab 18.1 and keeps a dollar sign of the ticket as it is |
| Address of the factory web API | Where `factory-api` listens, such as `http://127.0.0.1:8321`. Only for the target `Factory web API` |

`Test` beside an address says whether you are signed in there. `Save` makes Chrome ask you to allow the extension each address. The extension can reach no other site. Then load the Jira page again.

The settings stay in this browser. They hold addresses and choices, and no secret.

## 3. Start the implementation

Open a ticket. A panel is docked at the bottom right: the key and the title of the ticket, the project and the branch that the run starts on, and the button `Start implementation`.

Press the button. The extension reads the ticket and starts a pipeline on GitLab with the ticket as the request:

```
# SHOP-12: Customers can cancel an order

Ticket: https://jira.example.com/browse/SHOP-12
Type: Story. Priority: High. Labels: orders, checkout.

As a customer I want to cancel an order that is not dispatched yet.
```

The first line becomes the subject of the commit of the run and the title of the merge request, so both name the ticket. The description is sent as Jira keeps it, in wiki markup. A `[skip ci]` in the ticket is left out, because it would skip the pipeline of the branch.

Opening a ticket starts nothing. A ticket whose run is at work shows the run and no button: one ticket has one run at a time.

## 4. What the ticket shows

The panel shows the run as a graph:

- Three phases: `Produce`, the job `factory-produce`, which runs the factory. `Gates`, the job `factory-gates`, which runs the validators again on a clean machine. `Merge request`, the job `factory-merge-request`. Each links to its job on GitLab.
- Below `Produce`, the steps of the factory as the log of the job names them: `specify`, `plan`, and so on. A step that runs a loop is a group with the steps of the loop, the task at work and the pass. A step shows its attempt when it is not the first.
- Every state has an icon and a word: waiting, at work, passed, failed, skipped.

The graph follows the run every few seconds while the ticket is open. The two arrows at the top of the panel open the graph as an overlay over the ticket, and the escape key closes it. The arrow beside it folds the panel to a small mark that keeps the state.

At the end the panel links to the merge request, or says what failed with the words of the factory. `Start again` starts a new run.

The ticket also gets one comment for the run, under your name. It says where the run stands, with a table of the phases, the steps, and links to the pipeline and to the merge request. The extension writes the comment again, in place, when the state changes, so a run never fills the ticket with comments. Everyone who reads the ticket sees it, without the extension.

The comment needs your browser: the extension reads the run once a minute while Chrome runs, also when no ticket is open. When Chrome was closed, the comment is brought up to date at its next start. A run that started more than a day ago is not read any more.

With the target `Factory web API`, the graph has one phase, the run, with the same steps, and a link to the run in the web UI.

## 5. When something does not work

| The panel says | What to do |
|---|---|
| Sign in to GitLab in this browser | Sign in on GitLab in another tab, then press the button again. The panel keeps the last state it read |
| GitLab did not start the pipeline, with the answer of GitLab | Read the answer. `Insufficient permissions to set pipeline variables`: the project setting `pipeline_variables_minimum_override_role` stops you. `401` although you are signed in: see [Before the first run](#before-the-first-run) |
| The pipeline started no run: it has no job `factory-produce` | The project does not include the jobs of the factory, or the branch of the settings is not the default branch |
| The change is produced. The pipeline of the branch has not started | The job pushed the branch with the token of a job, which starts no pipeline. See [Set up the repository on GitLab](run-in-a-pipeline.md#3-set-up-the-repository-on-gitlab) |
| The comment on the ticket was not written | You may not comment on the ticket, or you are signed out of Jira. The run goes on |
| No panel on a ticket | The address of Jira in the settings is not the one in the address bar, or Chrome was not allowed the address. Save the settings again and load the page again |
| The factory web API refuses, with its message | The message says why: nobody is named, a run is at work, or the workspace has changes that are not committed |

## What the extension does not do

- It keeps no token and no password, and signs nobody in.
- It does not stop, continue or approve a run. The links lead to GitLab, or to the web UI.
- It changes nothing on a ticket but its one comment: no status, no field, no link.
- It holds no rule of the factory. It shows what GitLab, the log of the job and the web API say.
- It supports no Jira Cloud, no other ticket system, no other forge and no browser that is not built on Chrome.

## Before the first run

The extension uses the session of your browser, which is no documented interface of GitLab for its API. These points come from documentation and from a check against stand-ins, not from a run against real systems. Check them on the first run:

1. The start of a pipeline with the session: `POST /api/v4/projects/<id>/pipeline` with the cookie of the session and the header `X-CSRF-Token`, whose value the extension reads from the tag `<meta name="csrf-token">` of the page `/<project>/-/pipelines/new`.
2. The header `Origin`: the extension sets it to the address of GitLab on its own `POST` and `PUT` requests there. If GitLab still answers 401, its check differs from what the extension expects.
3. The cookies: Chrome sends the session cookie with a request of an extension to a site you allowed it. If the panel says to sign in although you are signed in, look at the cookie settings of Chrome and at the policies of your organisation for cookies of other sites.
4. A sign-in through a single sign-on: the extension reads being sent to another address as signed out.
5. The log of the job: `GET /api/v4/projects/<id>/jobs/<id>/trace` with the session, and the time stamps and section marks that your version of GitLab puts into a log.
6. The input `intent` in the pipelines API, if you choose it. It needs GitLab 18.1.
7. Jira: `GET /rest/api/2/issue/<key>` from the page, and `POST` and `PUT /rest/api/2/issue/<key>/comment` from the extension, with the header `X-Atlassian-Token: no-check` and the `Origin` of Jira.
8. The lines of the log. The extension reads the lines of `factory produce --progress plain` of the version of the factory in this repository. A pipeline that pins an older `factory-version` may print other lines. The graph then shows the three phases and fewer steps.

If the session does not work on your GitLab, the fallback is a personal access token in the settings. It is not built: ADR-0056 says why, and what it would take.
