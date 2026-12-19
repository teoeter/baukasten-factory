# Run the factory in a pipeline

This guide shows how to run the factory alone in a GitLab job, and how a branch that a run made becomes a merge request. The person who reviews the change is not part of the factory. They review the merge request.

> **Not run on GitLab yet.** The files of the package `gitlab-pipeline` passed a test of their YAML. Nobody has run them on a real GitLab. See [Before the first run](#before-the-first-run).

## What you need

| Need | Why |
|---|---|
| GitLab 16.11 or later | The job keeps its records with `artifacts:access`, which older versions do not know |
| A runner with Docker | The jobs use the image `golang:1.26-bookworm`. The engine needs Go 1.26, and the image sets `GOTOOLCHAIN=local`, so Go downloads no other version |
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

1. Install the two packages, and do not install `sign-off`: nobody can answer in a job.

   ```sh
   apm install \
     ../baukasten-factory/packages/git-release \
     ../baukasten-factory/packages/gitlab-pipeline
   ```

2. Copy the files of the installed package to `ci/factory/` and commit them.

   ```sh
   mkdir -p ci/factory
   cp apm_modules/_local/gitlab-pipeline/ci/*.yml ci/factory/
   git add ci apm.yml apm.lock.yaml
   git commit -m "Run the factory in GitLab CI"
   ```

   The path under `apm_modules/` depends on how you installed the package. Look for the directory `gitlab-pipeline/ci/`.

3. Add the `include` to the `.gitlab-ci.yml` of the repository:

   ```yaml
   include:
     - local: ci/factory/factory.gitlab-ci.yml
   ```

4. Set the CI/CD variables in the settings of the project (Settings, CI/CD, Variables):

   | Variable | Value | Notes |
   |---|---|---|
   | `FACTORY_PUSH_TOKEN` | A project access token with the scopes `write_repository` and `api` | Optional. See below |
   | The key for `claude` | As your sandbox or your team provides it | The job runs `claude` |

   The factory is run in your own sandbox, which injects the tokens. Then you set no `FACTORY_PUSH_TOKEN`: the push and the calls of the merge request API use the credentials that the environment gives. If the environment injects the token, it must not be the job token. A push with the job token starts no pipeline, so there are no gates and no merge request. If you set `FACTORY_PUSH_TOKEN` as a CI/CD variable, leave it unprotected, or protect the branches `factory/*`. Otherwise the branch pipeline cannot read it.

5. Add `.factory/` to `.gitignore`. It holds the records of the runs.

The variables `FACTORY_VERSION` (the engine: a tag, a commit or a branch), `FACTORY_APM_VERSION`, `FACTORY_IMAGE` and `FACTORY_PACKAGES_PATH` are in `factory-tools.gitlab-ci.yml`. Set one in your own `.gitlab-ci.yml` or in the project settings to change it.

If you installed the packages from a clone of the factory beside the repository, as in step 1, `apm.yml` records paths like `../baukasten-factory/packages/git-release`. A job has no such clone. So before `apm install`, each job that installs the packages clones `https://github.com/teoeter/baukasten-factory` at `FACTORY_VERSION` into `FACTORY_PACKAGES_PATH`, when nothing is there. The default is `../baukasten-factory`, relative to the directory of the project. If your clone has another name, set `FACTORY_PACKAGES_PATH` to the path that `apm.yml` uses. The packages then have the version of the engine.

## 4. Run the factory in the pipeline

Start a pipeline on the default branch with the variable `FACTORY_INTENT`. Its value is the path of an intent file of the repository, or the request as text. The rule is the one of `--intent`: see [Start a run](run-the-factory.md#start-a-run).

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

Things to know about the variable:

- GitLab may expand `$NAME` inside the value. Do not write a dollar sign in a request.
- A `[skip ci]` in the intent ends up in the commit message and skips the branch pipeline. Do not write it.
- The project setting `pipeline_variables_minimum_override_role` can stop people from setting variables when they start a pipeline. If the variable is refused, check this setting.

The job `factory-produce` runs only on the default branch, one at a time (`resource_group`), with a time limit of 2 hours. It sets the git user of the commit to `factory for <your login>`, runs `factory produce --progress plain --intent "$FACTORY_INTENT"`, and pushes the branch `factory/<run id>`.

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

## 7. What the pipeline does not do

It does not approve and does not merge. Who may do that is a rule of the project: approval rules, code owners, protected branches.

If your repository runs merge request pipelines (`workflow:rules`), it gets no branch pipeline for `factory/*`. The rule of `factory-gates` is `$CI_COMMIT_BRANCH =~ /^factory\//`, and it does not match in a merge request pipeline. Then change the rules of the two jobs.

## 8. Use some parts, or another forge

| File | What it is for |
|---|---|
| `factory.gitlab-ci.yml` | Includes the four files below. Include this one to use everything |
| `factory-tools.gitlab-ci.yml` | The variables of the jobs, the setup that `factory-produce` and `factory-gates` need, and the lookup `.factory-change`. The setup installs APM, the engine and the packages, and runs `factory validate`. `factory-merge-request` uses only the image and the lookup, and installs nothing. The file starts no job |
| `factory-produce.gitlab-ci.yml` | The job that runs the factory alone from `FACTORY_INTENT` and pushes the branch. Leave it out if developers run the factory on their machines |
| `factory-gates.gitlab-ci.yml` | The job that runs the validators again on a clean machine |
| `factory-merge-request.gitlab-ci.yml` | The job that opens the merge request |

To use some parts, include `factory-tools.gitlab-ci.yml` and the files of the jobs that you want. The jobs use the stages `build`, `test` and `deploy`. If your repository has other stages, set `stage` on a job after the include.

For another forge, write a package like `gitlab-pipeline`. It needs three commands:

- `factory produce --intent`, to run the factory alone
- `factory run --checks validators --base <base> --request-file <file>`, to run the gates again
- `factory summary`, for the text of the review request

Nothing in the engine or in the other packages changes.

## Before the first run

Three points of the GitLab files come from documentation and not from a run. Check them on the first run:

1. The install command of APM: `curl -sSL https://aka.ms/apm-unix | sh -s -- @v<version>`.
2. Node.js from the packages of Debian for the Claude Code CLI (`apt-get install nodejs npm`, then `npm install --global @anthropic-ai/claude-code`).
3. The calls of the merge request API in `factory-merge-request`: the list of open merge requests and the creation.
