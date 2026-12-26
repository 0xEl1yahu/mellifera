# Mellifera: spec (a task DAG for any harness)

Status: design approved by Eli, 15 Dec 2026. The thin slice (slices 0 to 3)
is built and has been tried once, and `next` was added after it (see "Where
it stands"). This file and the Notion page
"Mellifera — spec (task DAG for any harness)" say the same thing. If they ever
disagree, stop and ask. The build order lives in Notion:
"Build order — v3 (thin slice)".

## What it is

You work in your own harness: Claude Code, Codex, Antigravity, or anything else
that can run a shell command. When there's a plan to carry out, the harness
calls `mellifera` with the tasks it has drawn up. Mellifera checks them and
hands back a task graph (a DAG). For each task, the graph says:

- its dependencies, and so its order;
- the effort and compute it needs;
- what it blocks;
- what it creates;
- what it leads to;
- where it sits;
- how important it is to clear first.

The harness then hands the tasks to its own agents or subagents, starting
each one as soon as the tasks it depends on have passed. **Mellifera never runs
an agent.**

## The principle

**Thin slice first: build the smallest thing that gets used, prove it, then
add.** This applies to Mellifera itself and to every graph it shapes: priority
always puts the thin slice's tasks first.

## Decided

- **The harness does the thinking; Mellifera does the structure.** No model
  calls, no API keys, no logins.
- **Agnostic.** Any harness can call it; the output is plain JSON.
- **Mellifera runs no agents.** Dispatching agents and doing the work stay with
  the harness. Since slice 5, Mellifera does run two kinds of command: `git`,
  to keep each task in its own worktree, and each task's own `done_when`, to
  decide whether it may land (see "Worktrees, claims and checks").
- **Pure where it can be.** `plan` and `next` keep no state, write nothing and
  use no network: the same input always gives the same output, with ties broken
  by file order. `start`, `land`, `release` and `clean` change the git repo,
  and keep a run's state there, in git references, never in files of their own.
  The one exception is the plan's draft, which `run new` writes to
  `.mellifera/<run>/plan.json` for editing until it's approved (see "The run
  loop as commands"). Standard library only.
- **No time limits.** Nothing expires on a clock: a claim lasts until it's
  landed or released, so results never depend on when a command runs.

## Input: what the harness writes

```json
{
  "version": 1,
  "plan": "Add rate limiting to the API",
  "milestones": [
    { "id": "M1", "name": "Thin slice: one endpoint limited, proven" },
    { "id": "M2", "name": "All endpoints, configurable" }
  ],
  "tasks": [
    {
      "id": "T1",
      "title": "Token bucket",
      "instructions": "Implement a token bucket in internal/limit with table tests.",
      "depends_on": [],
      "milestone": "M1",
      "effort": "S",
      "intelligence": "standard",
      "resources": { "cpu": 1, "memory": "2GiB" },
      "creates": ["internal/limit/bucket.go", "go:limit.Bucket"],
      "area": ["internal/limit/"],
      "done_when": ["go test ./internal/limit/..."]
    }
  ]
}
```

| Field | Rule |
|---|---|
| `version` | must be `1` |
| `plan` | one line saying what the plan is for; required |
| `milestones` | declared once, in order; the first one is the thin slice |
| `id` | the task's label; letters, digits, `.`, `_`, `-`; unique within the plan, compared ignoring case (`T1` and `t1` clash) |
| `title`, `instructions` | required, not empty |
| `depends_on` | the tasks this one is **blocked by**; the only dependency link that's stored |
| `milestone` | required; must be declared |
| `effort` | `S`, `M` or `L`: a size, not a time |
| `intelligence` | `low`, `standard` or `high`: tiers, not model names; each harness maps them to its own models |
| `resources` | optional hints: `cpu` above 0, `memory` with units |
| `creates` | what the task leaves behind (files, functions, endpoints) |
| `area` | the paths the task touches, at least one; required, because tasks are kept apart and landed by it; with `milestone`, this is "where it sits" |
| `done_when` | at least one command that proves the task; the harness runs it, Mellifera never decides done |

Unknown fields are refused.

## Validation

Every problem is listed at once, and nothing partial is returned. Refuse:

- bad JSON;
- an unsupported version;
- a missing or empty required field;
- a bad or duplicate ID (ignoring case);
- an unknown dependency;
- a cycle, naming one loop, for example `T1 → T3 → T2 → T1`;
- an undeclared milestone;
- a bad `effort` or `intelligence` value;
- an empty `done_when`;
- a missing or empty `area`, or an empty path in it;
- an `area` path that isn't relative to the repo's root, judged after trimming spaces, so ` /etc` is refused;
- bad `resources`;
- two tasks with the same fingerprint.

## Stored vs computed

Store each fact once and compute everything that follows from it. `depends_on`
(blocked by) is stored; `blocks` (blocking) is computed by reading it
backwards. Storing both would let them disagree.

| Computed | Meaning and rule |
|---|---|
| `fingerprint` | `tk_` plus the first 12 hex characters of SHA-256 over the task's canonical fields (label included) **plus the fingerprints of the tasks it depends on**, the way git names commits. It changes when the task or anything upstream of it changes, and stays the same when unrelated tasks change. Fingerprints show which tasks changed between two versions of a plan. Within one plan, tasks are named by their labels, like `T2`, including in `next`. |
| `plan_id` | `pl_` plus a hash over `plan`, the milestones and every task's fingerprint. |
| `order` | Every task, dependencies first (Kahn's algorithm: of the tasks ready to place, the one earliest in the file always goes next). |
| `blocks` | Tasks that list this one in `depends_on`, in file order. |
| `leads_to` | Everything downstream of this task, at any depth, in order. |
| `critical_path` | The longest chain through the graph, weighted by effort (S = 1, M = 2, L = 4). A link is a dependency, or a wait for a shared area: a task kept out of a wave by its `area` waits for every task, in each wave it was kept out of, whose `area` it shares, and each of those is a link. |
| `priority` | A rank from 1. Sort by: milestone order, taking each task's milestone as the earliest among it and everything it leads to (what the thin slice needs is part of the thin slice, so a task never ranks below one that needs it), then the weighted chain from this task to the end (longest first), then how many tasks it leads to (most first), then file order. |
| `waves` | Filled one wave at a time. A task is due once all its dependencies are in earlier waves. Due tasks are taken most important first (by `priority`). A due task whose `area` shares a path with the `area` of any task already in the wave (one path equal to, or a prefix of, the other, folder by folder and ignoring case) waits for a later wave. The first due task always gets in, so every wave has at least one task. |
| `warnings` | A task pushed to a later wave by a shared area; a large (`L`) task in the first milestone; an area that lists a Go file `x.go` but not its `x_test.go` (a folder covers both). Warnings never fail the plan. |

"Canonical" means: decode, then re-encode with sorted keys and no extra
whitespace, so formatting changes never change a fingerprint.

## Output: JSON on stdout, every time

Valid input, exit code 0:

```json
{
  "ok": true,
  "version": 1,
  "plan_id": "pl_7c1e2a9b4f00",
  "plan": "Add rate limiting to the API",
  "critical_path": ["T1", "T2", "T4"],
  "waves": [["T1"], ["T2", "T3"], ["T4"]],
  "warnings": [],
  "tasks": [
    {
      "id": "T2",
      "fingerprint": "tk_b2d41c09e7aa",
      "title": "Limit one endpoint",
      "instructions": "…",
      "milestone": "M1",
      "effort": "M",
      "intelligence": "standard",
      "creates": ["…"],
      "area": ["internal/api/"],
      "done_when": ["go test ./internal/api/..."],
      "depends_on": ["T1"],
      "blocks": ["T4"],
      "leads_to": ["T4"],
      "wave": 2,
      "priority": 2,
      "on_critical_path": true
    }
  ]
}
```

Invalid input, exit code 1:

```json
{ "ok": false,
  "errors": [ { "task": "T3", "field": "depends_on", "problem": "unknown task T9" } ],
  "warnings": [] }
```

Exit code 2 means a usage error (bad flags, unreadable file, a task ID the
plan doesn't have, for every command); a message goes to
stderr. Field names are a contract: a test fails if any of them changes.

## Commands

```
mellifera plan [FILE | -]   validate, compute, print the DAG ("-" reads stdin)
  --text                    a readable waves table, for showing to Eli
mellifera next [FILE | -] [--passed IDS] [--running IDS] [--failed IDS]
                            what to start now, given where the work stands
mellifera run new | approve | brief | report
                            the run loop (slice 7; see "The run loop as commands")
mellifera version
mellifera help
```

Candidates for later, built only if real use asks for them: `explain`,
`schema`, an MCP server.

### `next`

`next` reads the same plan as `plan` and checks it the same way. IDS is a
comma-separated list of task IDs, for example `--passed T1,T2`. A task named
in none of the three lists hasn't started. `next` is pure: it keeps no state,
so the caller passes the statuses every time.

| Field | Meaning |
|---|---|
| `ok` | `true`, as in `plan` |
| `run` | The IDs to start now, most important first (by `priority`). |
| `skip` | The IDs of tasks that haven't started and are downstream of a failed task (in its `leads_to`), in `order`. They will never run. |
| `done` | `true` when nothing is running and nothing is runnable (see below). |

A task is runnable when it hasn't started, every task it depends on has
passed, and its `area` overlaps neither a running task nor a more important
task already in `run`. Overlap is the same test as for `waves`: one path equal
to, or a prefix of, the other. A task downstream of a failed task is skipped
and never runnable, even if everything it depends on has passed. A task that
isn't runnable and isn't skipped is waiting. `done` is true when nothing is
running and nothing is runnable. It is about what's left to schedule, not
whether the work is right: Mellifera still never decides that.

Exit codes are the same as for `plan`: 0 for valid input, 1 for invalid input
(with `ok: false` and the errors, as in `plan`). An ID that isn't in the plan,
or one given two statuses, is a usage error: exit 2, with a message on stderr.

## Worktrees, claims and checks (slices 5 to 7)

Tasks that run side by side each get their own git worktree, so no two agents
edit the same folder. Mellifera enforces how work gets in and out of them.

### Claims

A task is claimed before anyone works on it. The claim is a git reference,
`refs/mellifera/<run>/<hex of the ID>` (IDs may hold characters git
refuses in a name), which git creates only if it doesn't exist
yet, in one step: if two agents claim the same task at once, exactly one wins.
It points to a chain of commits, one per event (claimed, landed, released),
each holding a JSON record:

| Field | Meaning |
|---|---|
| `task`, `fingerprint` | The task, and its fingerprint when claimed |
| `agent` | The name given with `--agent` |
| `worktree`, `branch` | Where the work happens |
| `attempt` | 1 for the first try, 2 for the retry |
| `state` | `claimed`, `landed`, `failed` or `released` |
| `reason` | Why an attempt ended: `check failed`, `conflict`, `outside area`, `agent failed`, `out of credits`, `blocked by` another task |
| `error` | What caused it: the failing command and the last 64 KiB of its output, the conflicting files, or the files outside the area |

The chain is the task's history: every attempt, and the exact error it ended
on, survives the run.

### Commands

```
mellifera start FILE ID --run NAME --agent ID --harness NAME --provider NAME --model NAME [--worker NAME]
                                         claim a task and create its worktree
mellifera land FILE ID --run NAME --agent ID --harness NAME
                                         check it, merge it, remove its worktree
mellifera release FILE ID --run NAME --agent ID --harness NAME --reason TYPE
          [--error TEXT] [--worker NAME] [--provider NAME] [--model NAME] [--force]
                                         give a claim up
mellifera clean FILE --run NAME [--force] remove what finished and crashed work left behind
mellifera log FILE --run NAME [--text]   read the run's records back
```

From slice 7, FILE is dropped from these: the run's approved plan is the plan
(see "The run loop as commands").

- **`start`** refuses if the task is claimed by another agent, if any task it
  depends on hasn't landed, if it's in a failed task's `leads_to`, if it has
  used both attempts, or if another plan's claimed task shares its `area`. It
  also refuses (`area-in-use`) if a running task in the same run shares its
  `area`. It creates the run's branch, `mellifera-work/<run>/run`, from the
  current commit if it doesn't exist yet, then the task's branch,
  `mellifera-work/<run>/<hex of the ID>`, and its worktree from the run's
  branch. Worktrees live in
  `.mellifera/` at the repo's root, which holds a `.gitignore` that ignores
  everything in it, so the main folder stays clean and nothing is written
  outside the repo. (Not inside `.git`: many test tools skip that folder.)
  The same agent starting the same task again gets the same worktree back.
  The per-task claim ref prevents two agents claiming the same task. A
  repository-wide admission ref makes the overlap test safe for different
  tasks and runs: each start reads it before checking areas and advances
  it in the same Git transaction that publishes its claim. If another
  start advances it first, the later writer checks the claims again.
  The transaction also verifies the previous admission's claim ref as
  read, because a reader can see only part of a Git ref transaction.
  Worktree setup and task execution happen outside this transaction.
- **`land`**, by the agent holding the claim only, one land of a task at a
  time (a second is refused while one runs, and told once it has landed).
  A separate Git ref named `refs/mellifera-landing/<run>/_run` gives one land
  at a time the run's integration slot. A competing land returns
  `land-running` before staging any files and can be tried again without
  using the attempt. This avoids checking several merges of the same tip
  when only one could publish. Task work and landings in other runs can
  still proceed in parallel. The holder:
  1. commits anything uncommitted in the worktree, and refuses
     (`nothing-to-land`) if the task's branch then has no commit the run's
     branch lacks: the checks would only test the run's branch. Like
     `wrong-branch`, this records nothing, so the claim and its attempt stay
     open for the work to be added;
  2. refuses if any changed file is outside the task's `area`
     (`outside area`);
  3. merges the task into a temporary copy of the run's branch, refusing on a
     conflict (`conflict`);
  4. runs every `done_when` command there, in order, and refuses on the first
     that exits with anything but 0 (`check failed`);
  5. moves the run's branch to the merge, only if it hasn't moved since step 3
     (if it has, starts again from step 3), and records `landed`, only if the
     claim hasn't changed since it was read and the approval still matches the
     checked task. One Git transaction verifies the slot owner's token and
     the approval and moves both the branch and the claim. A new approval
     of an unchanged task keeps its checked merge if the run branch is
     still current;
  6. removes the worktree and the task's branch.
  A refusal records `failed` with its reason and error, leaves the run's branch
  untouched, and keeps the worktree for inspection. If a new approval changed
  the task, `land` refuses with `plan-changed` and keeps the claim and its
  attempt, even if a check for the old task failed. An interruption before
  step 5 leaves the run branch and claim state as they were. Once
  the interrupted process has stopped, `clean --force` can recover its locks
  and leftover worktrees. The run lock has no expiry. Forced recovery
  replaces its owner token during cleanup, so a stale land cannot publish or
  release a successor's lock.
- **`release`** gives a claim up, by its holder, or by anyone with `--force`;
  the record says who forced it. It holds the same landing lock as `land`, so
  it is refused (`land-running`) while the task is landing. `agent failed` uses up the attempt.
  `out of credits` and `blocked by` don't: the task can be claimed again as the
  same attempt.
- **`clean`** removes the worktrees of landed and released tasks, and of
  tasks with no attempts left, whose branches it keeps for inspection. It
  keeps other unlanded work unless given `--force`.
- **`next`** reads the claims: a landed task counts as passed, a claimed one as
  running, and a task that has used both attempts as failed. The `--passed`,
  `--running` and `--failed` flags stay, for harnesses that don't use
  worktrees. Its output adds `claims`: each claimed task's ID, agent, attempt
  and worktree.

Exit codes add 3: refused by a claim, an attempt limit or a check. The reason is
on stdout as JSON, in the same shape as `errors`, so the harness can act on it.

### What this can't enforce

- An agent editing the main folder instead of its worktree. `start` and `land`
  refuse when the main folder has uncommitted changes inside the task's area,
  but changes elsewhere go unseen.
- An agent giving another's name with `--agent`. Claims stop accidents, not
  deliberate misuse.
- A harness that never calls `start` and `land`.

### Runs, agents and telemetry (slice 6)

*Decided by Eli, 15 Dec.* Every run keeps a record of who did what, with
which model, under which contract, where and when, and how each attempt ended.
The shape follows OpenTelemetry's traces and logs, without using its code: the
same field names where the meaning is the same, `mellifera.*` for the rest.
Records stay in the repo's git references and are never pushed by Mellifera:
check output can contain secrets.

**A run has a name.** `--run NAME` on `start`, `land`, `release`, `clean`,
`next` and `log`. Claims, branches and records are keyed by it, not by
`plan_id`, so editing the plan mid-run keeps the claims of tasks that didn't
change; `land` refuses a task whose fingerprint changed (`plan-changed`).

**Agents are named in two parts**, as OpenTelemetry does:

| Flag | Field | What it is | Example |
|---|---|---|---|
| `--harness` | `gen_ai.agent.name` | Which harness: few distinct values | `claude-code`, `codex` |
| `--agent` | `gen_ai.agent.id` | Which session: unique, chosen once per run by the harness, and the lock holder | `claude-code-7f3a` |
| `--worker` | `mellifera.worker` | Which subagent made the attempt (optional) | `T2-sonnet` |
| `--provider` | `gen_ai.provider.name` | Whose model (required on `start`) | `anthropic` |
| `--model` | `gen_ai.request.model` | Which model (required on `start`) | `claude-sonnet-5-5` |

A flag left out is taken from the environment, so a harness can set who it
is once per session: `MELLIFERA_RUN`, `MELLIFERA_AGENT`, `MELLIFERA_HARNESS`,
`MELLIFERA_WORKER`, `MELLIFERA_PROVIDER`, `MELLIFERA_MODEL`. A flag given
wins. `start` refuses (exit 2) without a provider and a model from either.
`start` and `release` take all five; `land` takes `--agent` and `--harness`
only (the attempt's worker, provider and model are the claim's), and its
refusal and cleanup records name both, as `start`'s do.

**The records form a tree**, like a trace:

```
run "rate-limits"                       trace: the run
├── task T1                             span
│   └── attempt T1#1                    span: one try, by one worker
│       ├── event claimed
│       ├── step merge                  span
│       ├── step check "go test ./..."  span
│       └── event landed
└── task T2
    ├── attempt T2#1  → failure, error.type check-failed
    └── attempt T2#2  → success
        links: T1#1 (depends_on)        why it started when it did
```

IDs are predictable, not random: the trace is `run:<name>`, a task
`task:<id>`, an attempt `<id>#<attempt>`. Links record dependencies and
waits for a shared area (`mellifera.link`: `depends_on` or `area`).

**Every attempt records:**

| Question | Fields |
|---|---|
| Which agent | `gen_ai.agent.name`, `gen_ai.agent.id`, `mellifera.worker` |
| Which model | `gen_ai.provider.name`, `gen_ai.request.model`, and the plan's `mellifera.intelligence` tier |
| Which contract | `mellifera.task.fingerprint` (the task's instructions, area and checks), `mellifera.plan.id`, and each check that ran, with its command and exit code |
| Which worktree | `mellifera.worktree.path`, `vcs.ref.head.name` (the task's branch), `mellifera.base.revision` (the run commit it started from), `mellifera.landed.revision` |
| When | `start_time` and `end_time`, from the git record's timestamp. Shown, and summed by `log`; never used to decide anything |
| What ran | Each step `land` took for it, recorded as an INFO record on the attempt's span: the merge, and every check, passing or not, with `mellifera.step.name`, `mellifera.check.command`, `mellifera.check.exit_code` and `mellifera.step.duration_ms`. `log` shows them under the attempt, and the table shows checks passed of checks run |
| How it ended | `mellifera.task.run.result` and `error.type`, below; the detail (a check's last 64 KiB of output, the conflicting files) in the body |

Each build that touches a run (`start`, `land`, `release`, `clean`) writes,
the first time, an INFO *resource* record, as OpenTelemetry calls what's true
for all of a run: `mellifera.version` (the version and the commit it was built
from, as `mellifera version` prints it), `mellifera.schema.version` (1),
`mellifera.run.name` and `mellifera.plan.id`. It's the one record without an
`error.type`.

**How an attempt ends**, after OpenTelemetry's CI/CD task results:

| `mellifera.task.run.result` | Meaning | `error.type` |
|---|---|---|
| `success` | Landed | none |
| `failure` | The work didn't pass | `check-failed`, `conflict`, `outside-area` |
| `error` | Something other than the work broke | `agent-failed`, `out-of-credits`, `crashed` |
| `skip` | Never started: a task it needs failed | `blocked-by` |
| `cancellation` | Released by hand | `released` |

There is no `timeout`: Mellifera has no time limits. `error.type` is always
one of the values in this spec, so a harness can act on it: retry a
`check-failed` with its output, switch provider after `out-of-credits`, pick
another task after `claimed`.

**Refusals are log records**, tied to the task they were about, with
OpenTelemetry's severity numbers:

| Severity | When | `error.type` |
|---|---|---|
| WARN (13) | A command refused, and nothing changed | `claimed`, `not-holder`, `not-ready`, `dirty-area`, `wrong-branch`, `nothing-to-land`, `land-running`, `already-landed`, `no-attempts-left`, `plan-changed`, `area-in-other-run`, `area-in-use`, `run-branch-checked-out` |
| WARN (13) | `land` succeeded but couldn't clean up after itself | `cleanup-failed` |
| ERROR (17) | `clean` found what a crash left behind (a landing lock, a worktree with no claim) | `crashed` |
| INFO (9) | A claim forced away from its holder with `--force` | `forced` |

Records live in `refs/mellifera/<run>/...`: one chain per task (the
attempts and their events, as claims already are) and one per run for log
records, which any agent in the run can add to. From slice 7, a third,
`_plan`, holds the approved versions of the plan; it is not a task's chain.

**`mellifera log FILE --run NAME [--text]`** reads them back: per task, each
attempt with its agent, model, worktree, times, result and error; the
refusals; and totals. Mid-run it's the progress view; at the end, the
harness's report is built from it, so "checks passed" means Mellifera saw
them pass.

**Reading imperfect records.** Records can be duplicated, contradictory,
out of order, noisy, incomplete or partial: written by an older or newer
Mellifera, by a crash, by hand, or read while agents are still writing.
`log` and `next --run` never fail or guess on them:

- **Nothing is dropped or merged quietly.** Every record is shown as it is,
  and each problem is listed under `anomalies`, with the record it's about
  and one of these kinds:

  | Kind | Example | What decides the task's status |
  |---|---|---|
  | `duplicate` | The same event recorded twice | Counted once |
  | `contradictory` | An event after `landed`; `landed` twice; `landed` with no claim | The first `landed`; later events are ignored for status |
  | `out-of-order` | A record whose timestamp is earlier than the one before it | Order is the chain's, never the timestamps'; the duration shows as unknown |
  | `unreadable` | A record that isn't JSON, or a reference that isn't a record | Skipped for status; shown raw |
  | `unknown-value` | An `error.type`, result or field this spec doesn't list, or a newer schema version | Kept as written; treated as an `error` that uses up the attempt, so a run can't retry forever |
  | `incomplete` | A required field missing, such as the agent or the attempt | Kept; missing values shown as unknown |
  | `orphaned` | A record for a task the plan doesn't have, or a worktree that no longer exists | Kept; not counted in the run's totals |
  | `old-build` | Claims, but no resource record: the run was driven by a build that records no version, and may not have recorded its refusals | Nothing; it says the records may be incomplete |
  | `mixed-builds` | Resource records from more than one build | Nothing; it names the builds. An older build used partway through a newer run can't be told apart |

- **Partial runs are normal.** A task with no records hasn't started. An
  attempt with no end is still running, and `log --text` shows how long ago it
  started: the one place Mellifera reads the clock, for display only.
  Reading while agents write sees each record whole: every record is one
  git commit, and each chain is read from a single tip.
- **Noise is contained.** A body keeps its last 64 KiB and says it was cut.
  Bytes that aren't text, control codes and line breaks are escaped in JSON
  and removed from `--text`. With many records, `--text` counts refusals by
  `error.type` instead of listing each one; the JSON keeps them all.
- **Commands that act on a claim don't guess either.** If a record in a task's
  claim can't be read, `start`, `land` and `release` refuse it (exit 3, field
  `claim`), naming the record and pointing at `mellifera log`; `clean` keeps
  that task's work, even with `--force`, and says why. In another run, an
  unreadable claim can't be compared, so `start` refuses as for any claim that
  may overlap (`area-in-other-run`), naming that run and how to end it.
- **Ending an unreadable claim is explicit:** `release --force` in its run.
  It appends a release after the claim's last record, so every record is kept,
  the unreadable one too, writes the INFO `forced` record, and leaves the
  worktree for `clean`. That task still can't be started again in its run,
  since its history can't be read whole; other runs can start again.
- **Mellifera never writes what it would flag.** Writers check every field
  against this spec first, and a write retried after a race never lands
  twice.

**Later, only if real use asks:** `mellifera stats` across runs (first-try
results by intelligence tier, which errors retries fix, effort against time
taken), and writing the same records as OpenTelemetry's JSON (OTLP) so a run
can be opened in a trace viewer.

### Slices

- **5 · Start and land:** claims, `start`, `land` with the area check, the
  checks and the merge. Tests first: two agents claiming one task at once, and
  one agent landing another's task.
- **6 · Runs, retries and records:** named runs and agents, the records
  above and `log`; `release`, attempts and errors, retries in a
  fresh worktree, `clean`, `next` reading claims. Tests first: an agent failing
  midway, and an out-of-credits release not using up the attempt. Also from
  slice 5's review (all done in slice 6):
  - **Editing the plan mid-run loses its claims.** Claims are keyed by
    `plan_id`, which changes when any task does. Decide what a run is keyed
    by, so unchanged tasks keep their claims.
  - **`start`'s area check across plans** (refuse a task whose `area`
    overlaps another plan's claimed task) isn't built yet.
  - **A land that crashes** leaves its landing lock behind
    (`refs/mellifera-landing/...`), and the task can't land until `clean`
    removes it.
  - **After a refused land,** landing again says the task is "not claimed",
    and starting again says it's "claimed (failed)". Both should say the task
    is stuck in `failed` and needs `release`.
  - **A land that has landed can still exit 2** if removing its worktree or
    branch fails afterwards. Once `landed` is recorded, it should report the
    cleanup problem and still succeed.
  - **Landing while the run's branch is checked out** in the main folder makes
    that folder look changed, and later starts and lands there refuse. `land`
    should refuse while the run's branch is checked out anywhere.
  - **"Not a repo" is found by reading git's message,** against R6. Find it
    from a git command's exit code instead.
  - **`StateReleased` is defined but unused** until `release` exists, against
    R4. It arrives with `release`.
- **7 · The run loop as commands:** `run new`, the draft and `approve`,
  `next`'s actions, `brief` and `report` (see "The run loop as commands"),
  and instructions that drive a run with them: worktrees, switching provider
  when one runs out, and a live run with tasks side by side. Tests first:
  one per row of the actions table; approving again mid-run refusing only the
  tasks that changed; the same repo always giving `run new` the same name.

### Known gaps after slice 6

Found while slice 6 ran through Mellifera's own worktrees. All but one were
fixed before slice 7 (the fixes' pull request lists each):

- **Areas miss the tests of other files.** `plan` now warns when an area lists
  `x.go` but not `x_test.go`. A change to a shared type can still need a test
  file elsewhere. Slice 7's instructions carry the advice: when drafting, put
  in each area the tests of everything whose behaviour changes.

## The run loop as commands (slice 7)

*Decided by Eli, 15 Dec.* Up to slice 6 the harness learned the loop from the
instructions file and pieced it together itself. From slice 7 Mellifera
computes each step and prints the exact commands for it. `next` may recommend
actions; Mellifera still runs no agents and judges no work. Launching
subagents, choosing their models and switching providers stay with the
harness: Mellifera only names the commands to run around them.

### The plan's life

| Step | Command | What happens |
|---|---|---|
| Draft | `mellifera run new FILE` | Names the run, checks the plan, copies it to `.mellifera/<run>/plan.json` |
| Edit | `mellifera plan --run NAME [--text]` | Checks the draft and shows it, as often as it's edited |
| Approve | `mellifera approve --run NAME --by NAME` | Freezes the draft into git and records who approved it |
| Run | `start`, `land`, `release`, `clean`, `next`, `brief`, `report`, `log` | Read only the latest frozen version |

- **The draft** lives inside the repo, in `.mellifera/`, which git ignores, so
  it survives the agent's session ending. It is the one file Mellifera writes
  outside git references. The agent drafts it; editing it is Eli's option.
  `clean` never removes it.
- **`approve`** checks the draft as `plan` does (exit 1 with the problems,
  and nothing frozen, if it's invalid). It then adds a commit to the chain
  `refs/mellifera/<run>/_plan`: each version is the exact file, plus, as the
  commit's JSON message, its `plan_id`, its version number (1, 2, ...) and
  `approved_by`. A draft identical to the latest version adds nothing. It
  records the approval in the run's log as an INFO record with
  `mellifera.plan.id`, `mellifera.plan.version` and `mellifera.approved_by`;
  like the resource record, it has no `error.type`. `--by` is required and
  has no `MELLIFERA_*` fallback: who approved is given every time.
- **Only the plan is stored.** The graph is always computed from the frozen
  file. JSON stays the only format: no dependency.
- **Edits after approval change nothing** until approved again. Approving
  again after the run started freezes a new version; the `plan-changed` rule
  refuses the tasks whose fingerprints changed, and the rest keep their
  claims.
- **Before any approval,** every command that reads the run refuses
  `not-approved` (exit 3, field `plan`). It is the one refusal shown only in
  the command's output, never written to the run's log: before approval
  there may be no log yet, and a refusal record would name a plan that
  doesn't exist.

**Command shape.** With a run, FILE is not given: the run's frozen plan is the
plan, and the only positional argument is the task ID where the command takes
one. A FILE given with `--run` is a usage error (exit 2).

```
mellifera run new FILE --harness NAME --provider NAME --model NAME [--text]
mellifera plan --run NAME [--text]
mellifera approve --run NAME --by NAME
mellifera next --run NAME
mellifera start ID --run NAME      (--agent, --harness, --provider, --model, --worker as before)
mellifera brief ID --run NAME [--text]
mellifera land ID --run NAME
mellifera release ID --run NAME --reason TYPE
mellifera clean --run NAME [--force]
mellifera log --run NAME [--text]
mellifera report --run NAME [--text]
```

`approve`, `brief`, `report` and the commands of slices 5 and 6 take `--run`
from `MELLIFERA_RUN` when it's left out, as before. `plan` and `next` read a
run only from the flag: without it they stay pure readers of a FILE, and
`next FILE --passed ...` works as it always has.

### `mellifera run new FILE`

Names the run and the session, and prints the `MELLIFERA_*` lines to set.
FILE may be `-` for stdin. `--harness`, `--provider` and `--model` fall back
to their `MELLIFERA_*` variables, as for `start`; it refuses (exit 2)
without all three. An invalid plan exits 1 with its problems, and nothing is
written.

- **The run's name** is the plan's `plan` line as a ref-safe slug (lower
  case; every run of characters other than letters and digits becomes one
  `-`; no `-` at either end; cut to 40 characters), plus `-<n>`, where n is the
  lowest number from 1 not yet used by a run in the repo: a run is used once
  it has a draft folder or any reference. A slug that comes out empty is
  `run`. "Add rate limiting to the API" gives `add-rate-limiting-to-the-api-1`.
- **The session** (`--agent`) is `<harness>-<run>`.
- No clock, no randomness: the same repo and plan always give the same name.

Output, exit 0:

```
{ "ok": true, "run": "add-rate-limiting-to-the-api-1",
  "agent": "claude-code-add-rate-limiting-to-the-api-1",
  "lines": ["export MELLIFERA_RUN=add-rate-limiting-to-the-api-1",
            "export MELLIFERA_AGENT=claude-code-add-rate-limiting-to-the-api-1",
            "export MELLIFERA_HARNESS=claude-code",
            "export MELLIFERA_PROVIDER=anthropic",
            "export MELLIFERA_MODEL=claude-sonnet-5-5"] }
```

With `--text`, only the `export` lines, one per line.

### `next --run`: actions

`next --run` keeps `run`, `skip`, `done` and `claims`, and adds `actions`:
one per task that needs one, each `{task, do, why, commands}`, listed by the
task's `priority`. `commands` are the exact `mellifera` commands, in order,
with the run's name filled in. `why` names the state, the last `error.type`
and the attempts, for example "check-failed, attempt 1 of 2". `done` stays as
it is. Everything `next --run` prints comes from one read of each task's
records, so a task's status, claim and action agree. Tasks are read one after
another, not at one instant (git can't read many refs at once), so a land
finishing mid-read can leave an earlier task's line older than a later one's:
`next` only advises, and `start` and `land` check again for themselves. The
first row that fits a task decides its action:

| Task's state | `do` | `commands` |
|---|---|---|
| Landed | none | – |
| No attempts left | `give-up` | none: it's failed; the report says so |
| Downstream of a failed task (in `skip`) | `skip` | none |
| Claimed, but its fingerprint changed since (an approval mid-run) | `start` | `mellifera release ID --run R --reason released`, then `mellifera start ID --run R`, then `mellifera brief ID --run R` |
| Claimed (running) | `land` | `mellifera land ID --run R`, once its subagent says it's finished |
| Attempt ended with `outside-area`, an attempt left | `widen-area` | Edit the draft to widen ID's area, then, with Eli's yes, `mellifera approve --run R --by NAME`, then `mellifera start ID --run R` and `mellifera brief ID --run R` |
| Released with `out-of-credits`, runnable | `switch-provider` | Set `MELLIFERA_PROVIDER` and `MELLIFERA_MODEL` to another provider, then `mellifera start ID --run R` and `mellifera brief ID --run R` |
| Attempt ended with `check-failed`, `agent-failed` or `conflict`, an attempt left, runnable | `retry` | `mellifera start ID --run R` (the next attempt), then `mellifera brief ID --run R`, which includes the previous error. After a conflict, the new attempt starts from the updated run branch |
| Not started, released by hand or `blocked-by`; runnable | `start` | `mellifera start ID --run R`, then `mellifera brief ID --run R` |
| Not started, waiting on a dependency or a running task's area | none | – |

"Runnable" is `next`'s rule: every dependency landed, and the area free. A
released task counts as not started for it, so a `blocked-by` task comes back
once what blocked it is gone. An attempt that ended with any other
`error.type` (`crashed`, or a value this spec doesn't list) is treated as
`agent-failed`. A task that is waiting gets no action. Out of credits and
released by hand don't use up the attempt (see `release`).

### `mellifera brief ID --run NAME`

The subagent's brief: what the harness hands the subagent it launches. It
reads and writes nothing, and works only on a claimed task (otherwise exit 2:
start it first).

| Field | What it is |
|---|---|
| `task`, `title`, `attempt` | Which task and which try |
| `instructions` | The task's instructions, from the frozen plan |
| `area` | The only paths it may change; anything else fails `land` (`outside-area`) |
| `worktree`, `branch` | Where to work; never the main folder |
| `done_when` | The checks `land` will run, in order |
| `dependencies` | Each task it depends on, with what it `creates` and its landed revision |
| `previous` | On a retry only: the previous attempt's number, `error.type` and `error` |
| `earlier_work` | On any later claim of the task (a retry or a restart), where the claim before it left work this claim's new worktree doesn't have: its `worktree` while still on disk, and its `branch` and `commit` while that branch holds commits the run's branch lacks. Left out when neither is left. The agent decides whether to reuse it |

With `--text`, the same as a plain prompt, ending with fixed rules: work only
in the worktree; change only the area, and if the work needs more, stop and
say so; say when it's finished; don't run `land`, the harness does.

### `mellifera report --run NAME`

Built from the records only, so it shows what Mellifera saw, never what an
agent claimed. It works mid-run too.

| Section | What it holds |
|---|---|
| `built` | Each landed task, its landed revision and what it `creates` |
| `checks_passed` | Each check that ran and passed, from the step records: task, command, exit code |
| `failed` | Each task out of attempts: every attempt's `error.type` and `error` |
| `skipped` | Each task never started because a task it needs failed, naming that task |
| `anomalies` | As in `log` |

`--text` is what the harness shows Eli at the end: the sections as short
lists, with each error cut to its last 20 lines (the JSON keeps all of it).

### Known gaps after slice 7

Found while slice 7 ran through Mellifera's own worktrees. Both are fixed:

- **The landed revision is recorded.** `land` writes the merge commit as
  `mellifera.landed.revision` on the landed event, and `brief` and `report`
  show it.
- **A crashed attempt uses an attempt.** A release with `crashed` uses an
  attempt, as `agent-failed` does, so a task that keeps crashing runs out of
  attempts.

## Architecture

- `cmd/mellifera` is thin: it reads the arguments and input, calls the steps
  below, and writes the output. No logic lives here.
- `internal/graph` is the core: `Load` parses and validates, checks for cycles,
  and fixes identity. It also owns area matching for `start` and `land`.
  Its `rust/` directory contains the `mellifera-graph` worker. Rust computes
  ordering, direct links, descendants, priorities, waves, the critical path,
  warnings and run evaluation. A task’s identity stays in Go.
- The CLI and worker install together. `internal/work` resolves the worker
  beside the actual CLI executable after following symlinks. Tests can set
  `MELLIFERA_GRAPH_RUST` to an absolute executable path. Each command needing
  computation sends one protocol-1 JSON request to one worker via stdin.
  The worker returns one JSON response on stdout. Diagnostics go to stderr.
  A missing executable, failed process or protocol violation exits the CLI
  with code 2. There is no fallback. The worker runs offline.
- Wave scheduling, readiness and Go claims use the same lexical path rule.
  Clean slash-separated components before case folding, so `third/x/../a`
  overlaps `third/a`. Match whole folder names and ignore blank entries.
- `internal/render` holds the output JSON shapes (for `plan` and `next`) and the
  `--text` table.
- `internal/work` holds everything that touches the repo: claims, worktrees,
  merges and running checks. It's the only package that runs commands.

## How Eli uses it, end to end

1. **Ask.** Eli asks his harness for the work in plain English.
2. **Draft.** The harness drafts the tasks and calls `mellifera run new -`,
   then sets the `export` lines it prints. On `ok: false` it fixes every
   listed problem and calls again. Eli doesn't see this step.
3. **Review.** The harness shows `mellifera plan --run R --text`. Eli steers
   in plain English, and the harness edits the draft and shows it again; Eli
   may edit the draft himself. When he's happy, the harness calls
   `mellifera approve --run R --by Eli`.
4. **Execute, straight through, with no pauses.** The harness calls
   `mellifera next --run R` and carries out its `actions`: for each task to
   start, it runs the listed `start` and `brief`, launches a subagent of its
   own with the brief, choosing a model for the task's `intelligence`, and
   runs `land` once the subagent says it's finished. Then it calls `next`
   again, until `done`.
5. **Failure.** `next` names the action: `retry` with the previous error in
   the brief, `switch-provider` after running out of credits, `widen-area`
   (asking Eli before approving again), or `give-up` once both attempts are
   used, with everything in its `leads_to` skipped. Independent tasks carry on.
6. **Report.** The harness shows `mellifera report --run R --text`: what was
   built, which checks passed, and what failed or was skipped and why.

Mellifera computes every step; the harness launches the subagents, chooses
their models and switches providers. The instructions file
(`skills/mellifera/SKILL.md`) teaches the harness this loop.

## Never in `mellifera`

Running agents, containers, network walls, credentials, calling a model or
choosing one, switching providers. Where a harness needs one of these, the
instructions file teaches the harness to do it; `next` may name the action
(`switch-provider`), but the harness carries it out. Not built yet, and only
if real use asks: a UI, an MCP server.

## Anti-goals (a failure even if it technically works)

- Nobody has to write the plan by hand: the agent drafts it, and editing the
  draft is Eli's option. A run that needs hand-written JSON is a failure.
- It grows infrastructure that real use hasn't asked for.
- Its output only works with one harness.
- It judges the work itself. It decides a task may land only by running that
  task's own `done_when`.

## Where it stands (15 Dec 2026)

The thin slice counts as done when:

1. In a real repo, Eli asks Claude Code to build something with a few parts.
   Claude drafts the tasks, calls `mellifera plan`, shows the waves, and runs
   them through to a report. **Done once, in Mellifera's own repo:** a 5-task
   plan for `next`, one approval, every task passed first time. Nothing failed
   and little ran side by side, so retries, skipping and parallel work are
   untested.
2. The same works once from Codex. **Not done yet.**
3. Eli never opens or writes the JSON. **Done.**

After it: `next` (slice 4) gave `Ready` and `NotRun` a caller, and the
instructions now start tasks as soon as they can rather than wave by wave.
