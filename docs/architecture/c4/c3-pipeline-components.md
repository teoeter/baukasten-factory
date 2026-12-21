# Components of the pipeline

This view shows the jobs of the package `gitlab-pipeline`, what each job needs, and what it hands to the next. It is level 3 of the C4 model: the components of the container "pipeline", which the files under `packages/gitlab-pipeline/ci/` make. It is for an operator who sets up the factory in GitLab CI and for a person who reads why a branch of a run has no merge request. Every element comes from those files and from the guide [Run the factory in a pipeline](../../run-in-a-pipeline.md). The guide says that nobody has run the files on a real GitLab yet.

```mermaid
flowchart TB
  REQ["Requester<br/>[Person]"]
  REV["Reviewer<br/>[Person]"]
  FORGE["Forge<br/>[System: GitLab]"]
  subgraph PIPE["Pipeline: GitLab CI, files of gitlab-pipeline"]
    INC["factory.gitlab-ci.yml<br/>[CI file: includes the others]"]
    TOOLS[".factory-tools<br/>[Hidden job: setup of every factory job]"]
    CHANGE[".factory-change<br/>[Hidden job: script that finds the commit of the run]"]
    PRODUCE["factory-produce<br/>[Job: stage build]"]
    GATES["factory-gates<br/>[Job: stage test]"]
    MR["factory-merge-request<br/>[Job: stage deploy]"]
  end
  ENGINE["factory<br/>[Container: Go program]"]
  APM["Package manager<br/>[System: APM]"]
  CA["Coding agent<br/>[System: Claude Code CLI]"]
  JM["Judge model<br/>[System: Claude Code CLI]"]
  ART["Records of the run<br/>[Job artifacts: .factory/runs/]"]

  REQ -->|starts a pipeline on the default branch with the input intent| FORGE
  REQ -->|pushes a branch of a run made on a machine| FORGE
  FORGE -->|runs the job when the intent is set| PRODUCE
  INC -->|includes the tools and the three jobs| TOOLS
  PRODUCE -->|extends| TOOLS
  GATES -->|extends| TOOLS
  TOOLS -->|installs the engine, then factory validate| ENGINE
  TOOLS -->|apm install| APM
  PRODUCE -->|factory produce with the intent, then factory summary| ENGINE
  ENGINE -->|brief of a step| CA
  ENGINE -->|rubric and artifacts| JM
  PRODUCE -->|keeps the records for 30 days| ART
  PRODUCE -->|pushes the branch of the run| FORGE
  FORGE -->|starts a branch pipeline for a branch factory/| GATES
  GATES -->|starts its script with| CHANGE
  MR -->|starts its script with| CHANGE
  CHANGE -->|fetches the default branch, reads the trailers| FORGE
  GATES -->|factory run with the validators, the base and the request| ENGINE
  GATES -->|passes, so the next job may run| MR
  MR -->|opens a merge request through the API| FORGE
  REV -->|reviews, approves and merges| FORGE
```

The jobs do not hand anything to each other directly in one pipeline, except `factory-gates` to `factory-merge-request`. `factory-produce` runs in the pipeline of the default branch and ends with a push. The push makes the forge start a second pipeline, for the branch `factory/<run id>`, and that pipeline runs `factory-gates` and `factory-merge-request`. A branch that a requester ran on a machine and pushed starts the same second pipeline. The coding agent and the judge model are drawn once, at the engine: only `factory-produce` installs the Claude Code CLI, and `factory-gates` runs no judge.

| Element | Kind | What it does |
|---|---|---|
| Requester | Person | Starts a pipeline with the input `intent` or the variable `FACTORY_INTENT`, or runs the factory on a machine and pushes the branch of the run. |
| Reviewer | Person | Reviews the merge request in the forge. Approves and merges by the rules of the project. |
| Forge | System | Holds the repository, starts the pipelines, takes the push of a branch and holds the merge request. Today: GitLab. |
| Pipeline | System | The jobs of the package `gitlab-pipeline`, included from a mirror of the factory with `include:project` and inputs. Today: GitLab CI. |
| `factory.gitlab-ci.yml` | CI file | Declares the inputs of all files and passes them on when it includes `factory-tools.gitlab-ci.yml` and the files of the three jobs. A repository includes it from the mirror of the factory with `include:project`, or only the files of the jobs it wants. |
| `.factory-tools` | Hidden job | In `factory-tools.gitlab-ci.yml`, which turns its inputs into the variables `FACTORY_REPOSITORY`, `FACTORY_VERSION`, `FACTORY_APM_VERSION`, `FACTORY_APM_INSTALLER`, `FACTORY_NPM_REGISTRY`, `FACTORY_GOPROXY`, `FACTORY_IMAGE` and `FACTORY_PACKAGES_PATH`, and the input `runner-tags` into its tags. Its `before_script` clones the factory into `FACTORY_PACKAGES_PATH` when nothing is there, with the token of the job when the clone is on the same instance, installs APM and builds the engine from the clone unless the image has them, runs `apm install` and `factory validate`. It sets `GIT_DEPTH` to 0. |
| `.factory-change` | Hidden job | A script that sets `base`, the commit where the branch left the default branch, and `commit`, the newest commit since `base` with a trailer `Factory-Run`, else the head. |
| `factory-produce` | Job | Runs on the default branch when the input `intent` or `FACTORY_INTENT` is set, one at a time, for at most 2 hours. Installs the Claude Code CLI from the registry that an input names, unless the image has it, runs the factory from the intent, checks that the run made a branch `factory/<run id>` and pushes it. | The input `models` becomes `FACTORY_MODELS`, which the job passes to `factory produce --model` when it is set (ADR-0072). The input `workspace` names the folder of the factory, and the input `claude-token-variable` names the variable that holds the key of the CLI. The job keeps the branch of the run as `factory-run.bundle` in its artifacts before the push (ADR-0073).
| `factory-gates` | Job | Runs on a branch `factory/*`. Runs the validators of every gate again on a clean machine, with the base and the request of the run. No judge runs, so it needs no model. |
| `factory-merge-request` | Job | Runs on a branch `factory/*` after `factory-gates` passed. Opens a merge request to the default branch, with the subject of the commit of the run as title and its body as description, unless one is open. |
| `factory` | Container | The engine, built from the clone of the factory at `FACTORY_VERSION`, unless the image has it. |
| Package manager | System | Installs the packages that `apm.yml` names. Today: APM. |
| Coding agent | System | Does the work of the steps in `factory-produce`. Today: the Claude Code CLI. |
| Judge model | System | Scores the artifacts of the judges in `factory-produce`. Today: the Claude Code CLI. |
| Records of the run | Job artifacts | The directory `.factory/runs/` of `factory-produce`, kept also when the run failed, for 30 days, for members with the role Developer or higher. |

## The jobs

| Job | Stage | Runs when | Needs | Hands to the next |
|---|---|---|---|---|
| `factory-produce` | build | A pipeline on the default branch with the input `intent` or `FACTORY_INTENT` | `.factory-tools`; the Claude Code CLI, from the image or installed by the job; `git-release` installed and `sign-off` not, by the comment of the job; a token that may push, `FACTORY_PUSH_TOKEN` or the credentials of the environment | The branch `factory/<run id>` with one commit, pushed to the forge. Its message holds the request, the summary of the run and the trailers `Factory-Run` and `Factory-Request-File`. Also the job log, the summary from `factory summary latest`, and the records as artifacts |
| `factory-gates` | test | A pipeline of a branch `factory/*` | `.factory-tools`; `.factory-change`; the whole history (`GIT_DEPTH` 0); the request of the run, from the file that the trailer `Factory-Request-File` names, else from the message of the commit of the run | Its result. When it passes, `factory-merge-request` may run |
| `factory-merge-request` | deploy | A pipeline of a branch `factory/*`, after `factory-gates` passed (`needs`) | The variable `FACTORY_IMAGE` of `factory-tools.gitlab-ci.yml`, but not `.factory-tools`: the job runs no engine; `.factory-change`; the whole history; `FACTORY_PUSH_TOKEN` or the credentials of the environment for the API | A merge request in the forge. Nothing in the pipeline comes after it |

The pipeline approves nothing and merges nothing. Who may do that is a rule of the project in the forge.

## Decisions

- ADR-0015: why the run ends with a commit and the person reviews in the merge request.
- ADR-0016: why the pipeline is a package and the engine names no forge.
- ADR-0073: why the factory may be in a folder of the project, and how the job gets the key of the CLI.
- ADR-0072: why the model of a step is an input of the pipeline and not a second file of runner settings.
- ADR-0030: why the files take inputs, and every source a job fetches from is an input.
- ADR-0017: why a job calls the same commands that the workbench uses.
- ADR-0023: why the jobs set up no sandbox of their own: the environment of the operator gives it.
- ADR-0027: why the job prints the summary with an engine command.
