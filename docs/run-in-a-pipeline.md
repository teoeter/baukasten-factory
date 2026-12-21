# Run the factory in a pipeline

This guide shows how to run the factory alone in a GitLab job, and how a branch that a run made becomes a merge request. The person who reviews the change is not part of the factory. They review the merge request.

> **Not run on GitLab yet.** The files of the package `gitlab-pipeline` passed a test of their YAML. Nobody has run them on a real GitLab. See [Before the first run](#before-the-first-run).

## What you need

| Need | Why |
|---|---|
| GitLab 17.0 or later, Free or higher, GitLab.com or Self-Managed | The files take `inputs` with `include`, generally available since 17.0. The input `intent` in the form of a new pipeline needs 17.11, and in the pipelines API 18.1. An older instance starts a run with the variable `FACTORY_INTENT` |
| A mirror of the factory on your instance | The jobs are included from it, and clone it to build the engine and to install the packages. It may be the public repository on GitLab.com |
| A runner with Docker | The jobs use the image of the input `image`, `golang:1.26-trixie` by default. The engine needs Go 1.26, and the image sets `GOTOOLCHAIN=local`, so Go downloads no other version. The program `apm` of APM 0.27 needs glibc 2.38 or later: Debian 13 (trixie) has it, and Debian 12 (bookworm) has not |
| A Claude account for the job | `factory produce` starts `claude`. The sandbox in which you run the factory injects the key and the tokens |
| A repository with a factory | `apm.yml`, `apm.lock.yaml` and the packages, as in [Start a new factory](start-a-new-factory.md) |

## 1. Two places, one factory

On your machine you use the workbench. In a pipeline, a job calls the CLI:

```sh
factory produce --intent <path or text>
```

Both places use the same packages, the same gates and the same `runner.yaml`. Both end with the branch `factory/<run id>` and one commit. The person is in neither place. They review the merge request.

The factory does not push and does not open a merge request. The pipeline does both.

## 2. What the commit carries

The package `git-release` has the action `commit-change` at `outer/release`. It commits the change on the branch `factory/<run id>`. This is a commit of a run:

```
Cancel an order

Author: ana. Status: draft.
...

## Checks

| Step | Check | Kind | Result |
|---|---|---|---|
| outer/build | go-tdd/go-test | validator | pass |
| outer/review | code-review/code-quality | judge | pass, 0.86 of 0.75 |

## How the run went
...

Factory-Run: 20261219-101500-a1b2
Factory-Request-File: intents/cancel-order/intent.md
Factory-Engine: v0.1.0
Factory-Lock: 3f5c...
Factory-Models: claude-sonnet-5-5
```

The subject is the title of the request: its first line, without a leading `#` and without `Intent: `. A first line longer than 72 characters is cut in the subject and kept whole in the body. The body has the rest of the request, then the summary of the run from `## Checks` on, then the trailers. The summary is the page of `factory summary` as it was when the step `outer/release` started. It holds no result of the release gate or of a later step.

The summary is in the commit because the commit is all that the pipeline reads. The merge request takes its title and its description from the commit, so the reviewer sees the scores of the judges there.

A run with `--allow-dirty` commits the changes that were in the workspace before the run too. The commit does not mark them.

## 3. Set up the repository on GitLab

1. Mirror the repository of the factory on your instance, for example as `tools/baukasten-factory`. Allow the projects that run the factory to use its job token: in the mirror, Settings, CI/CD, Job token permissions. A job then clones the mirror with its own token.

2. Install the package `git-release` in your repository, and do not install `sign-off`: nobody can answer in a job. Install the packages from a clone of the mirror beside the repository:

   ```sh
   git clone https://gitlab.example.com/tools/baukasten-factory.git ../baukasten-factory
   apm install ../baukasten-factory/packages/git-release
   ```

   `apm.yml` then records the path `../baukasten-factory/packages/git-release`. A job clones the mirror to that path before `apm install`.

3. Include the jobs from the mirror in the `.gitlab-ci.yml` of the repository. The input `intent` of the pipeline is passed on to the jobs:

   ```yaml
   spec:
     inputs:
       intent:
         default: ""
         description: The path of an intent file, or the request as text.
   ---
   include:
     - project: tools/baukasten-factory
       ref: v0.1.0
       file: packages/gitlab-pipeline/ci/factory.gitlab-ci.yml
       inputs:
         intent: $[[ inputs.intent ]]
         factory-repository: https://gitlab.example.com/tools/baukasten-factory.git
         factory-version: v0.1.0
   ```

   Give `ref` and `factory-version` the same value, so that the jobs and the engine have one version. On GitLab before 17.11, leave out the `spec` block and the input `intent`, and start a run with the variable `FACTORY_INTENT`.

4. Set the CI/CD variables in the settings of the project (Settings, CI/CD, Variables):

   | Variable | Value | Notes |
   |---|---|---|
   | `FACTORY_PUSH_TOKEN` | A project access token with the scopes `write_repository` and `api` | Optional. See below |
   | The key for `claude` | As your sandbox or your team provides it | The job runs `claude` |

   The factory is run in your own sandbox, which injects the tokens. Then you set no `FACTORY_PUSH_TOKEN`: the push and the calls of the merge request API use the credentials that the environment gives. If the environment injects the token, it must not be the job token. A push with the job token starts no pipeline, so there are no gates and no merge request. If you set `FACTORY_PUSH_TOKEN` as a CI/CD variable, leave it unprotected, or protect the branches `factory/*`. Otherwise the branch pipeline cannot read it.

5. Add `.factory/` to `.gitignore`. It holds the records of the runs.

### The inputs

Every source that a job fetches from is an input of `factory.gitlab-ci.yml` (ADR-0030). The defaults point at public sources, so the files run on GitLab.com as they are.

| Input | Default | What it is |
|---|---|---|
| `intent` | empty | The request. Empty starts no run |
| `workspace` | `.`, the root | The folder of the factory in the project, where its `apm.yml` is. The jobs install the packages and run the factory there (ADR-0073) |
| `claude-token-variable` | empty | The name of a CI/CD variable that holds the key of the Claude Code CLI. See [The key of the Claude Code CLI](#the-key-of-the-claude-code-cli) |
| `models` | empty | The model of a step in this run, as `inner/implement=haiku`. Separate several with commas. Empty keeps the models of the runner settings. See [The model of a step](#the-model-of-a-step) |
| `factory-repository` | the public repository on GitHub | The repository of the factory. A job clones it to build the engine and to install the packages |
| `factory-version` | `main` | A tag, a commit or a branch of that repository |
| `packages-path` | `../baukasten-factory` | Where the clone goes, relative to the project. It must be the path that `apm.yml` uses |
| `apm-version` | `0.27.0` | The version of APM |
| `apm-installer` | `https://aka.ms/apm-unix` | The install script of APM |
| `npm-registry` | empty, the setting of the image | The registry of the Claude Code CLI |
| `goproxy` | empty, the setting of the image | `GOPROXY` for the build of the engine and the Go tests of the gates |
| `image` | `golang:1.26-trixie` | The image of the jobs |
| `runner-tags` | none | The tags that choose the runners |

Each input becomes a variable of the jobs, such as `FACTORY_VERSION` for `factory-version`. A CI/CD variable of the project with that name wins over the input.

### An instance without internet access

Point every source at your instance:

- `factory-repository` at the mirror, `image` at your registry, `goproxy` at your Go proxy, and `npm-registry` at your npm registry.
- `apm-installer` at a copy of the install script, or give an image that has `apm`.
- The image needs package sources that it can reach, for `apt-get install nodejs npm`, or it has `claude` already.

A job installs no tool that is on the `PATH`: `apm`, `factory` and `claude`. An image with all three, and with the Go modules of your repository in its proxy, makes the jobs fetch nothing but the mirror and the model. The factory builds no image. The model is reached as your sandbox sets it up.

## 4. Run the factory in the pipeline

Start a pipeline on the default branch with the input `intent`, or with the variable `FACTORY_INTENT`, which wins when both are set. Its value is the path of an intent file of the repository, or the request as text. The rule is the one of `--intent`: see [Start a run](run-the-factory.md#start-a-run).

In the web page: Build, Pipelines, New pipeline. Choose the default branch, add the variable `FACTORY_INTENT`, and run the pipeline.

With the trigger API, using a token of the project that may start pipelines:

```sh
# A path
curl --request POST --header "PRIVATE-TOKEN: $TOKEN" \
  --data "ref=main" \
  --data "variables[0][key]=FACTORY_INTENT" \
  --data "variables[0][value]=intents/cancel-order/intent.md" \
  "https://gitlab.example.com/api/v4/projects/$PROJECT_ID/pipeline"

# A sentence
curl --request POST --header "PRIVATE-TOKEN: $TOKEN" \
  --data "ref=main" \
  --data "variables[0][key]=FACTORY_INTENT" \
  --data-urlencode "variables[0][value]=Add a page that lists all tasks" \
  "https://gitlab.example.com/api/v4/projects/$PROJECT_ID/pipeline"
```

Things to know about the request:

- The input `intent` keeps a dollar sign as it is (`expand: false`). The variable `FACTORY_INTENT` may be expanded by GitLab: do not write a dollar sign in it.
- The documents of GitLab do not say how an input treats quotes and line breaks. Give a longer text as an intent file of the repository, or in `FACTORY_INTENT`.
- A `[skip ci]` in the intent ends up in the commit message and skips the branch pipeline. Do not write it.
- The project setting `pipeline_variables_minimum_override_role` can stop people from setting variables when they start a pipeline. If the variable is refused, check this setting.

The job `factory-produce` runs only on the default branch, one at a time (`resource_group`), with a time limit of 2 hours. It sets the git user of the commit to `factory for <your login>`, runs `factory produce --progress plain --intent "$FACTORY_INTENT"`, with `--model "$FACTORY_MODELS"` when [the input `models`](#the-model-of-a-step) is set, and pushes the branch `factory/<run id>`.

### The key of the Claude Code CLI

The CLI reads an API key from `ANTHROPIC_API_KEY`, and the token of a subscription from `CLAUDE_CODE_OAUTH_TOKEN`. When your project keeps the key in a variable with another name, such as `TOKEN`, give that name to the input `claude-token-variable`. The job `factory-produce` passes the value on as `CLAUDE_CODE_OAUTH_TOKEN` when it starts with `sk-ant-oat`, else as `ANTHROPIC_API_KEY`. It prints it nowhere.

A protected variable is set only on a protected branch. The job runs on the default branch, which GitLab protects by default. If the variable is empty in the job, the job fails before the run with exit code 2.

The job keeps the branch of the run as `factory-run.bundle` in its artifacts, before it pushes. If the push fails, fetch the branch from the bundle: `git fetch factory-run.bundle factory/<run id>:factory/<run id>`.

### The model of a step

The runner settings give each step its model: `sonnet` for every step of `go-factory`. To give one step another model in the pipeline, set the input `models` in the include. This one lets Haiku implement the tasks, and every other step keeps its model:

```yaml
include:
  - project: tools/baukasten-factory
    ref: v0.1.0
    file: packages/gitlab-pipeline/ci/factory.gitlab-ci.yml
    inputs:
      intent: $[[ inputs.intent ]]
      models: inner/implement=haiku
```

Name several steps with commas, as `inner/implement=haiku,inner/refine=haiku`. The model is a name that the Claude Code CLI takes: `haiku`, `sonnet`, `opus` or a full model id. A step that the factory does not have stops the job before the run, with exit code 2. A model name that the CLI does not know fails the step when its agent starts.

For one pipeline only, set the variable `FACTORY_MODELS` when you start it. It wins over the input. The job passes the value to `factory produce --model`, and the runner settings stay as they are (ADR-0072).

The judges keep the model of their contract. The input changes only the agents that do the work of a step.

The job log shows one line for each event of the run, as `--progress plain` prints them. At the end, `factory summary latest` prints the page about the run, also when the run failed.

The records of the run are the artifacts of the job: the directory `.factory/runs/`, kept for 30 days. Only members with the role Developer or higher can download them (`access: developer`), because the records hold the request and what the agents read.

Read the job log. When the run itself failed, the log ends at `factory produce`: exit 1 failed, 2 configuration error, 3 waiting for approval. A failed push is reported by git after it. To see why a run failed, download the artifacts into a workspace and run:

```sh
factory status latest --findings
```

## 5. Run the factory on your machine and hand over

You can run the factory in the workbench or with `factory produce`, with `git-release` installed and without `sign-off`. The run ends on the branch `factory/<run id>` with one commit. Push it:

```sh
git push -u origin factory/<run id>
```

The run leaves your workspace on the branch `factory/<run id>`. After the push, switch back to the branch you were on, for example `git switch main`. Otherwise your next commit goes onto the branch of the run.

The branch pipeline runs the gates (job `factory-gates`) and opens the merge request (job `factory-merge-request`). The two jobs run for every branch `factory/*`, whether a job or a developer made it.

## 6. What the handoff checks

The job `factory-gates` runs `factory run --checks validators --base <base> --request-file <request>` on a clean machine:

- It runs the validators of every gate. It runs no judge and no approval, so it needs no model and no key.
- `<base>` is the commit where the branch left the default branch.
- The request comes from the commit of the run: the newest commit between the base and the head that has a `Factory-Run` trailer, else the head. A developer may push a fix on top of the branch. Its message is not the request, so the job looks past it. Of that commit, the job takes the file that the trailer `Factory-Request-File` names, when the file is in the workspace. Else it takes the whole message of the commit, with the summary and the trailers.
- The request is there for a validator that asks for it with `context: [request]`. Without a request the gate skips such a check. No validator of the shipped packages asks for it today. A package of your own may.

The judges ran in the run. Their scores are in the description of the merge request, as in `pass, 0.86 of 0.75`: the result, the score and the lowest score that passes.

The job `factory-merge-request` runs after `factory-gates` passed. It opens a merge request from the branch to the default branch, with the subject of the commit of the run as title and its body as description. If a merge request for the branch is open, it does nothing.

The two jobs find the commit of the run in the same way. The hidden job `.factory-change` in `factory-tools.gitlab-ci.yml` holds the lookup, and both jobs start their script with `!reference [.factory-change, script]`.

### The pipeline of the factory itself

The repository of the factory on GitLab.com runs its own factory `examples/todo` in its pipeline. Its `.gitlab-ci.yml` includes the jobs with `workspace: examples/todo`, `packages-path: "."`, `models: inner/implement=haiku` and `claude-token-variable: TOKEN`. A pipeline on `main` with the variable `FACTORY_INTENT` runs only `factory-produce`. Every other pipeline runs the checks of the repository.

## 7. What the pipeline does not do

It does not approve and does not merge. Who may do that is a rule of the project: approval rules, code owners, protected branches.

If your repository runs merge request pipelines (`workflow:rules`), it gets no branch pipeline for `factory/*`. The rule of `factory-gates` is `$CI_COMMIT_BRANCH =~ /^factory\//`, and it does not match in a merge request pipeline. Then change the rules of the two jobs.

## 8. Use some parts, or another forge

| File | What it is for |
|---|---|
| `factory.gitlab-ci.yml` | Declares every input and includes the four files below with them. Include this one to use everything |
| `factory-tools.gitlab-ci.yml` | The inputs of the sources and the variables they become, the image and the tags of every job (`.factory-runner`), the setup that `factory-produce` and `factory-gates` need, and the lookup `.factory-change`. The setup clones the factory, installs APM and builds the engine unless the image has them, installs the packages, and runs `factory validate`. `factory-merge-request` uses only the runner and the lookup, and installs nothing. The file starts no job |
| `factory-produce.gitlab-ci.yml` | The job that runs the factory alone from the input `intent` or `FACTORY_INTENT` and pushes the branch. Leave it out if developers run the factory on their machines |
| `factory-gates.gitlab-ci.yml` | The job that runs the validators again on a clean machine |
| `factory-merge-request.gitlab-ci.yml` | The job that opens the merge request |

To use some parts, include `factory-tools.gitlab-ci.yml` with its inputs and the files of the jobs that you want, each with `include:project` from the mirror. `factory-produce.gitlab-ci.yml` takes the input `intent`. The jobs use the stages `build`, `test` and `deploy`. If your repository has other stages, set `stage` on a job after the include.

For another forge, write a package like `gitlab-pipeline`. It needs three commands:

- `factory produce --intent`, to run the factory alone
- `factory run --checks validators --base <base> --request-file <file>`, to run the gates again
- `factory summary`, for the text of the review request

Nothing in the engine or in the other packages changes.

## Before the first run

These points of the GitLab files come from documentation and not from a run. Check them on the first run:

1. The install command of APM: `curl -sSL <apm-installer> | sh -s -- --prefix "$HOME/.local" @v<version>`. The prefix is there because a job runs as root, and the installer of APM installs for root only into a place that is named.
2. Node.js from the package sources of the image for the Claude Code CLI (`apt-get install nodejs npm`, then `npm install --global @anthropic-ai/claude-code`).
3. The calls of the merge request API in `factory-merge-request`: the list of open merge requests and the creation.
4. The inputs: `include:project` with `inputs`, the local includes inside it, which resolve in the mirror, and an empty list for `runner-tags`.
5. The clone of the mirror with the job token, which needs the permission of step 1 of [Set up the repository on GitLab](#3-set-up-the-repository-on-gitlab).
6. The build of the engine from the clone, which fetches the Go modules of the engine through `goproxy`.
