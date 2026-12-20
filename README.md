# Mellifera

Mellifera is a command-line tool that takes the tasks an AI coding agent has drafted for a plan and works out what order to run them in: which can run side by side, which matter most, and what to skip if one fails.

It runs no agents and calls no model, needs no API key and has no network access. The agent does the thinking and the work. Mellifera does the ordering, and for a run it also keeps the claims, worktrees and records in git, so a run survives the agent's session ending. `plan` and `next` write nothing, and give the same answer every time for the same input.

## How it works

1. You ask your agent for something with several parts, in plain English.
2. The agent drafts the tasks and gives them to `mellifera run new`, which names the run and saves the draft. If Mellifera finds problems, the agent fixes them and tries again.
3. The agent shows you a table of the plan, and you approve it once. `mellifera approve` then freezes the plan into git.
4. For each task, the agent claims it with `mellifera start`, which makes the task its own git worktree, and hands a subagent the brief from `mellifera brief`. Tasks that can run side by side each work in their own folder.
5. When a subagent says it's finished, the agent runs `mellifera land`. Landing checks the task: it must have changed only its own `area`, it must merge into the run's branch without a conflict, and every `done_when` command must pass on the merged result. Only then does the run's branch move.
6. If a task fails, it's retried once, and the retry is told what went wrong. A task that runs out of attempts is failed, and what depends on it is skipped. `mellifera next` says what to do at each step.
7. You get a report: what was built, which checks passed, what changed, and what failed or was skipped and why.

You never read or write the JSON. The instructions that teach the agent all this are in [`skills/mellifera/SKILL.md`](skills/mellifera/SKILL.md).

This is the table you approve:

```
Add rate limiting to the API
5 tasks in 4 waves. Critical path: T1 → T2 → T4 → T5
Waves show what can run side by side. During the run, each task starts as soon
as what it needs has passed, so some may start earlier.

WAVE  TASK  TITLE                    MILESTONE  EFFORT  INTELLIGENCE  NEEDS
1     T1    Token bucket             M1         S       standard      –
2     T2    Limit one endpoint       M1         M       standard      T1
2     T3    Load limits from config  M2         S       low           T1
3     T4    Limit all endpoints      M2         M       high          T2, T3
4     T5    Log refused requests     M2         S       low           T1

Milestones
  M1  Thin slice: one endpoint limited, proven
  M2  All endpoints, configurable

Warnings
  T5  moved from wave 2 to wave 4: shares internal/api/ with T2, T4
```

## Set it up

You need [Go](https://go.dev/dl/) 1.27 or later. Mellifera uses only Go's standard library, so there's nothing else to install.

Install the command:

```bash
go install github.com/0xEl1yahu/mellifera/cmd/mellifera@latest
```

Go puts it in `~/go/bin`. If your terminal can't find `mellifera` afterwards, add that folder to your PATH (for zsh; use `~/.bashrc` for bash), then open a new terminal:

```bash
echo 'export PATH="$HOME/go/bin:$PATH"' >> ~/.zshrc
```

Check it works:

```bash
mellifera version
```

Then give your agent the instructions. For Claude Code, clone the repo and run the install script. It copies the instructions to `~/.claude/skills/mellifera` and also runs `go install`, so it installs the command too and you can skip the `go install` step above:

```bash
git clone https://github.com/0xEl1yahu/mellifera.git
```

```bash
mellifera/scripts/install-skill.sh
```

Run the script again after pulling a new version. For other agents, see [Compatibility](#compatibility).

Start a new agent session after installing, so it picks up the command and the instructions.

## Use it

Ask your agent for work with a few parts, for example "add rate limiting to the API, starting with one endpoint". The agent decides to use Mellifera when the work splits into several tasks, and skips it for a single fix.

You can also run the commands yourself. Here is a whole run, using a plan with one task, `T1`, that creates `hello.txt`. Output is trimmed.

### The plan's life

A plan goes through three steps, and each is a command:

1. **Draft.** `mellifera run new` checks the tasks and names the run from the plan's title. It copies the draft to `.mellifera/<run>/plan.json` in your repo, which git ignores. It's the one file Mellifera writes outside git references. `mellifera plan --run NAME` checks and shows the draft as often as it's edited.
2. **Approve.** `mellifera approve --run NAME --by NAME` freezes the draft into git and records who approved it. From then on every command reads the frozen plan. Edits to the draft change nothing until you approve again. Before the first approval, every command that reads the run refuses.
3. **Run.** `start`, `brief`, `land`, `release`, `next`, `clean`, `log` and `report`.

Because the draft is in the repo and everything else is in git, a run survives the agent's session ending. A new session can pick up with `next --run NAME`, which reads where the work stands from git.

```bash
mellifera run new tasks.json --harness claude-code --provider anthropic --model claude-sonnet-5-5 --text
```

```
export MELLIFERA_RUN=add-a-greeting-1
export MELLIFERA_AGENT=claude-code-add-a-greeting-1
export MELLIFERA_HARNESS=claude-code
export MELLIFERA_PROVIDER=anthropic
export MELLIFERA_MODEL=claude-sonnet-5-5
```

Set those, and you can leave `--run`, `--agent`, `--harness` and the rest off the commands below. Without `--text` you get the same lines as JSON.

```bash
mellifera approve --by Eli
```

```json
{
  "ok": true,
  "run": "add-a-greeting-1",
  "plan_id": "pl_092b8c2743be",
  "version": 1,
  "approved_by": "Eli",
  "added": true
}
```

`--by` is always given: who approved is never taken from a variable.

### The loop

- **`next --run`** says what to start now, what to skip, and the next action for each task, with the exact commands to run:

  ```bash
  mellifera next --run add-a-greeting-1
  ```

  ```json
  {
    "ok": true,
    "run": ["T1"],
    "skip": [],
    "done": false,
    "claims": [],
    "actions": [
      {
        "task": "T1",
        "do": "start",
        "why": "not started",
        "commands": [
          "mellifera start T1 --run add-a-greeting-1",
          "mellifera brief T1 --run add-a-greeting-1"
        ]
      }
    ]
  }
  ```

  `do` is one of `start`, `land`, `retry`, `widen-area`, `switch-provider`, `skip`, `give-up` or `none`. A retry's `why` reads like "check-failed, attempt 1 of 2". Mellifera only names the commands. Launching subagents and choosing their models stay with your agent.

- **`start`** claims a task and makes its worktree and branch. It refuses if another agent holds the claim, if a task it depends on hasn't landed, if it is downstream of a failed task, if both attempts are used, or if another claimed task shares its `area`.

  ```bash
  mellifera start T1
  ```

  ```json
  {
    "ok": true,
    "task": "T1",
    "worktree": "/path/to/repo/.mellifera/add-a-greeting-1/5431",
    "branch": "mellifera-work/add-a-greeting-1/5431"
  }
  ```

- **`brief`** is what to hand the subagent: the instructions, the worktree, the only paths it may change, the checks that will run, what its dependencies left behind, and on a retry the last error. `--text` gives it as a plain prompt:

  ```bash
  mellifera brief T1 --text
  ```

  ```
  Task T1: Write greeting (attempt 1)

  Instructions
  Create hello.txt containing hello.

  Work here
    worktree: /path/to/repo/.mellifera/add-a-greeting-1/5431
    branch: mellifera-work/add-a-greeting-1/5431

  You may change only these paths
    - hello.txt

  Checks that run when it lands, in order
    1. test -f hello.txt

  Rules
    - Work only in the worktree above, never in the main folder.
    - Change only the paths in your area. If the work needs more, stop and say so.
    - Say when you are finished.
    - Do not run `land`: the harness does.
  ```

- **`land`** is run by the agent that holds the claim, once the subagent is finished. It commits what's left in the worktree, checks the area, merges into a temporary copy of the run's branch, runs every `done_when` there, and only then moves the run's branch and removes the worktree.

  ```bash
  mellifera land T1
  ```

  ```json
  {
    "ok": true,
    "task": "T1",
    "landed": true
  }
  ```

  If a check fails, `land` exits 3 and prints the failing command and its output. The run's branch is untouched, and the worktree is kept for inspection:

  ```json
  {
    "ok": false,
    "errors": [
      {
        "task": "T1",
        "field": "done_when",
        "problem": "test -f hello.txt\nexit 1\n"
      }
    ],
    "warnings": []
  }
  ```

  Landing is refused for a check that fails, a merge conflict, or a change outside the task's `area`. Each ends the attempt, and `next` then offers a retry.

- **`release`** gives a claim up. The reason is `agent-failed`, `out-of-credits`, `blocked-by` or `released`. Only `agent-failed` uses up an attempt. `--force` releases another session's claim, and the record says so.

  ```bash
  mellifera release T1 --reason out-of-credits
  ```

- **`clean`** removes the worktrees, branches and locks that landed, released or crashed work left behind, and the worktrees of tasks with no attempts left (their branches stay, for inspection). It keeps other work that never landed unless you give `--force`. It never removes the draft.

  ```bash
  mellifera clean
  ```

  ```json
  {
    "ok": true,
    "removed": [],
    "kept": []
  }
  ```

- **`log`** shows the plan's approved versions and every task's attempts, with the agent, model, worktree, checks and result. `--text` gives a table:

  ```bash
  mellifera log --text
  ```

  ```
  Run add-a-greeting-1

  Plan versions
    1  pl_092b8c2743be  approved by Eli

  TASK  ATTEMPT  RESULT   ERROR_TYPE  AGENT                         MODEL              CHECKS  DURATION
  T1    1        success  –           claude-code-add-a-greeting-1  claude-sonnet-5-5  1/1     4s

  Totals
    tasks: 1 landed, 0 failed, 0 running, 0 not started
    attempts: 1
  ```

  (Trimmed: the real table also shows each worktree's path.)

- **`report`** is what your agent shows you at the end, built from the run's records and not from what an agent said. It works part-way through a run too.

  ```bash
  mellifera report --text
  ```

  ```
  Report for run add-a-greeting-1

  Built
    T1  creates hello.txt

  Checks passed
    T1  test -f hello.txt

  Failed
    none

  Skipped
    none
  ```

  A failed task's error is cut to its last 20 lines in `--text`. The JSON keeps all of it.

### Without a run

`plan` and `next` also work on a plain file, with no run, no git and no state. This is for a harness that does its own tracking:

```
mellifera plan [FILE | -] [--text]
mellifera next [FILE | -] [--passed IDS] [--running IDS] [--failed IDS]
```

- **`plan`** checks the tasks and prints the full plan as JSON, or as the table above with `--text`. `-`, or no file, reads from stdin.
- **`next`** takes the same file plus where the work stands, and says what to start now and what to skip:

  ```bash
  mellifera next tasks.json --passed T1 --failed T2 --running T3
  ```

  ```json
  {
    "ok": true,
    "run": ["T5"],
    "skip": ["T4"],
    "done": false
  }
  ```

### The variables

`approve`, `start`, `brief`, `land`, `release`, `clean`, `log` and `report` take anything left off from these, so the agent sets them once. `run new` takes `--harness`, `--provider` and `--model` from them. `plan` and `next` read a run only from `--run`.

| Variable | Stands for |
|---|---|
| `MELLIFERA_RUN` | The run's name, from `run new` |
| `MELLIFERA_AGENT` | The session's ID. A claim belongs to the agent that made it |
| `MELLIFERA_HARNESS` | The harness: `claude-code` or `codex` |
| `MELLIFERA_WORKER` | The name of the subagent doing the task (optional) |
| `MELLIFERA_PROVIDER` | The model provider, such as `anthropic`. Switch it when a task runs out of credits |
| `MELLIFERA_MODEL` | The model the task runs on |

Exit codes: `0` valid, `1` the plan has problems (listed on stdout as JSON), `2` the command couldn't run (the reason is on stderr), `3` refused by a claim, an attempt limit, a check, or a missing approval (the reason is on stdout as JSON).

### What the agent writes

Each task has a title, instructions, the tasks it depends on, a milestone, a size (`S`, `M` or `L`), a model tier (`low`, `standard` or `high`), the paths it will touch (`area`), what it leaves behind (`creates`) and the commands that prove it worked (`done_when`). The first milestone is the smallest version that works end to end, and its tasks always go first. [`docs/SPEC.md`](docs/SPEC.md) has the full format, every rule and an example.

## What it does today

- **Checks the plan** against every rule at once: missing fields, unknown or misspelled fields, bad values, unknown dependencies, duplicate IDs, and loops (naming one, such as `T1 → T3 → T2 → T1`).
- **Orders the tasks** so each one comes after everything it depends on.
- **Groups them into waves** that can run side by side. Two tasks whose `area` paths overlap never share a wave.
- **Ranks them:** the first milestone first, then the longest chain of work still to come, then how many tasks each one leads to.
- **Finds the critical path:** the chain of tasks, weighted by size, that decides how long the whole plan takes.
- **Lists, for each task,** what it blocks and everything downstream of it, so the agent knows what to skip if it fails.
- **Fingerprints each task and the plan,** so a task keeps its fingerprint unless it or something it depends on changes.
- **Warns** when a task was moved to a later wave because of a shared area, and when the first milestone has a large task.
- **Says what to start next** part-way through a run, and what to skip after a failure.
- **Gives each task its own worktree** and lands it only through its checks, so a run's branch only ever holds work that passed.
- **Keeps a record of every attempt:** who did it, with which model, and how it ended, including the last of any failing command's output.
- **Names the next command** for each task, hands each subagent a brief, and writes the report from its records.

## Compatibility

- **Agents:** any agent that can run a shell command can call Mellifera, and the output is plain JSON. The instructions name no particular agent and use no agent-only features.
  - **Claude Code:** tested. The install script sets it up.
  - **Codex, Antigravity and others:** expected to work, but not tested yet. Point the agent at `skills/mellifera/SKILL.md` as its instructions, or copy the file to wherever it reads skills from.
- **Systems:** the command is plain Go, so it should build anywhere Go runs. It has only been tested on macOS (Apple silicon). The install script needs bash, so on Windows you'd copy the file by hand.

## Limits

- **It can't judge the plan.** If the agent lists the wrong files in `area` or writes a check that proves nothing, Mellifera will accept it. It never judges the work beyond running each task's own `done_when`.
- **It runs nothing but git and your checks.** It starts no agents and picks no models. The agent follows the instructions; if it ignores a step, Mellifera can't stop it. It can't stop an agent editing the main folder instead of its worktree: `start` and `land` refuse only when the main folder has uncommitted changes inside the task's area, and changes elsewhere go unseen. It can't stop an agent giving another's name with `--agent`, either. Claims stop accidents, not misuse. And it can do nothing about a harness that never calls `start` and `land`.
- **Records stay on your machine.** Claims, attempts and plan versions live in git references in your repo and are never pushed by Mellifera. A failing check's output is kept in them, and it can contain secrets. If you push them yourself, check what's in them first.
- **Shared files are only as safe as `area`.** Tasks are kept apart by the paths they list, so overlap is avoided only if each task lists every path it will change.
- **It isn't cheap to use on small jobs.** Each task gets its own subagent, which costs tokens. A one-part change doesn't need it.
- **Not yet tested in real use:** retries, skipping and tasks running side by side in a live run, and any agent other than Claude Code. It has run end to end once, in its own repo, with every task passing first time.

## Support

Mellifera is a small project with no guaranteed support. To report a bug or ask a question, [open an issue](https://github.com/0xEl1yahu/mellifera/issues) with the command you ran and what it printed. Plans that gave a surprising order are especially useful.

To work on it, read [`AGENTS.md`](AGENTS.md) for the rules and [`docs/SPEC.md`](docs/SPEC.md) for the design. Before a change, run:

```bash
gofmt -l . && go vet ./... && go test -race ./...
```
