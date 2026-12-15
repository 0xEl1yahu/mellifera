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
  Standard library only.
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
| `order` | Every task, dependencies first (Kahn's algorithm; of the tasks ready at the same time, the one earliest in the file comes first). |
| `blocks` | Tasks that list this one in `depends_on`, in file order. |
| `leads_to` | Everything downstream of this task, at any depth, in order. |
| `critical_path` | The longest chain through the graph, weighted by effort (S = 1, M = 2, L = 4). A link is a dependency, or a wait for a shared area: a task moved to a later wave by its `area` waits for the tasks that kept it out. |
| `priority` | A rank from 1. Sort by: milestone order, taking each task's milestone as the earliest among it and everything it leads to (what the thin slice needs is part of the thin slice, so a task never ranks below one that needs it), then the weighted chain from this task to the end (longest first), then how many tasks it leads to (most first), then file order. |
| `waves` | A task's level is 1 + the highest level among its dependencies. Within a level, if two tasks share an `area` (one path equal to, or a prefix of, the other, folder by folder and ignoring case), the lower-priority one moves to the next level. Repeat until no wave has a clash. |
| `warnings` | A task pushed to a later wave by a shared area; a large (`L`) task in the first milestone. Warnings never fail the plan. |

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

Exit code 2 means a usage error (bad flags, unreadable file); a message goes to
stderr. Field names are a contract: a test fails if any of them changes.

## Commands

```
mellifera plan [FILE | -]   validate, compute, print the DAG ("-" reads stdin)
  --text                    a readable waves table, for showing to Eli
mellifera next [FILE | -] [--passed IDS] [--running IDS] [--failed IDS]
                            what to start now, given where the work stands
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
| `done` | `true` when nothing is running, nothing is runnable, and nothing is left to wait for. |

A task is runnable when it hasn't started, every task it depends on has
passed, and its `area` overlaps neither a running task nor a more important
task already in `run`. Overlap is the same test as for `waves`: one path equal
to, or a prefix of, the other. A task that isn't runnable and isn't skipped is
waiting. `done` is about what's left to schedule, not whether the work is
right: Mellifera still never decides that.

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
mellifera start FILE ID --agent NAME     claim a task and create its worktree
mellifera land FILE ID --agent NAME      check it, merge it, remove its worktree
mellifera release FILE ID --agent NAME --reason REASON [--error TEXT] [--force]
mellifera clean FILE [--force]           remove what crashed runs left behind
```

- **`start`** refuses if the task is claimed by another agent, if any task it
  depends on hasn't landed, if it's in a failed task's `leads_to`, if it has
  used both attempts, or if another plan's claimed task shares its `area`. It
  creates the run's branch, `mellifera-work/<run>/run`, from the current commit
  if it doesn't exist yet, then the task's branch, `mellifera-work/<run>/<hex of
  the ID>`, and its worktree from the run's branch. Worktrees live in
  `.mellifera/` at the repo's root, which holds a `.gitignore` that ignores
  everything in it, so the main folder stays clean and nothing is written
  outside the repo. (Not inside `.git`: many test tools skip that folder.)
  The same agent starting the same task again gets the same worktree back.
- **`land`**, by the agent holding the claim only, one land of a task at a
  time (a second is refused while one runs, and told once it has landed):
  1. commits anything uncommitted in the worktree;
  2. refuses if any changed file is outside the task's `area`
     (`outside area`);
  3. merges the task into a temporary copy of the run's branch, refusing on a
     conflict (`conflict`);
  4. runs every `done_when` command there, in order, and refuses on the first
     that exits with anything but 0 (`check failed`);
  5. moves the run's branch to the merge, only if it hasn't moved since step 3;
     if it has, starts again from step 3;
  6. records `landed`, and removes the worktree and the task's branch.
  A refusal records `failed` with its reason and error, leaves the run's branch
  untouched, and keeps the worktree for inspection. The branch only moves in
  step 5, in one step, so an interrupted `land` changes nothing.
- **`release`** gives a claim up, by its holder, or by anyone with `--force`;
  the record says who forced it. `agent failed` uses up the attempt.
  `out of credits` and `blocked by` don't: the task can be claimed again as the
  same attempt.
- **`clean`** removes the worktrees of landed and released tasks. It keeps one
  with unlanded work unless given `--force`.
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
| WARN (13) | A command refused, and nothing changed | `claimed`, `not-holder`, `not-ready`, `dirty-area`, `wrong-branch`, `land-running`, `already-landed`, `no-attempts-left`, `plan-changed`, `area-in-other-run`, `run-branch-checked-out` |
| WARN (13) | `land` succeeded but couldn't clean up after itself | `cleanup-failed` |
| ERROR (17) | `clean` found what a crash left behind (a landing lock, a worktree with no claim) | `crashed` |
| INFO (9) | A claim forced away from its holder with `--force` | `forced` |

Records live in `refs/mellifera/<run>/...`: one chain per task (the
attempts and their events, as claims already are) and one per run for log
records, which any agent in the run can add to.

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
  | `unknown-value` | An `error.type`, result or field this spec doesn't list, or a newer schema version | Kept as written; treated as `error` for status |
  | `incomplete` | A required field missing, such as the agent or the attempt | Kept; missing values shown as unknown |
  | `orphaned` | A record for a task the plan doesn't have, or a worktree that no longer exists | Kept; not counted in the run's totals |
  | `old-build` | Claims, but no resource record: the run was driven by a build that records no version, and may not have recorded its refusals | Nothing; it says the records may be incomplete |
  | `mixed-builds` | Resource records from more than one build | Nothing; it names the builds. An older build used partway through a newer run can't be told apart |

- **Partial runs are normal.** A task with no records hasn't started. An
  attempt with no end is still running, and shows how long ago it started.
  Reading while agents write sees each record whole: every record is one
  git commit, and each chain is read from a single tip.
- **Noise is contained.** A body keeps its last 64 KiB and says it was cut.
  Bytes that aren't text, control codes and line breaks are escaped in JSON
  and removed from `--text`. With many records, `--text` counts refusals by
  `error.type` instead of listing each one; the JSON keeps them all.
- **Commands that act on a claim don't guess either.** If a record in a task's
  claim can't be read, `start`, `land` and `release` refuse it (exit 3, field
  `claim`), naming the record and pointing at `mellifera log`; `clean` keeps
  that task's work, even with `--force`, and says why.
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
- **7 · Instructions:** the harness uses worktrees, switches provider when one
  runs out, and a live run with tasks side by side.

### Known gaps after slice 6

Found while slice 6 ran through Mellifera's own worktrees. Each is small and
should be patched as development goes on:

- **Areas miss a predictable kind of file.** Four times, a task that changed
  a shared type or signature also had to change another file's tests, outside
  its area; each time `land` refused it, correctly. Candidates: `plan` warns
  when an area lists `x.go` but not `x_test.go`, and the instructions say to
  include the tests of everything whose behaviour changes.
- **Unlisted values use up an attempt.** `log` treats an unlisted state,
  result or `error.type` as an error that uses the attempt, so a run can't
  retry forever. The rules above only say "treated as error"; confirm.
- **`log --text` reads the clock** to say how long a running attempt has been
  going. It decides nothing, but R7 says nothing depends on the clock;
  confirm.
- **A bad run name is caught after the plan is read,** so with an invalid
  plan too the exit code is 1, not 2.
- **"Not a repo" by exit code** also catches other refusals of the same
  check, such as git's "dubious ownership".
- **Flags are uneven:** `land` requires `--harness` but doesn't validate it,
  and `release` takes no `--worker`, `--provider` or `--model`.
- **The area check across runs skips claims made before claims recorded
  their area.**
- **Totals count `cleanup-failed` as a refusal,** since every WARN record is
  counted; it isn't one.

## Architecture

- `cmd/mellifera` is thin: it reads the arguments and input, calls the steps
  below, and writes the output. No logic lives here.
- `internal/graph` is the core: `Load` parses and validates; `Compute` derives
  everything in the table above, and the rule for what `next` starts.
- `internal/render` holds the output JSON shapes (for `plan` and `next`) and the
  `--text` table.
- `internal/work` holds everything that touches the repo: claims, worktrees,
  merges and running checks. It's the only package that runs commands.

## How Eli uses it, end to end

1. **Ask.** Eli asks his harness for the work in plain English.
2. **Plan.** The harness drafts the tasks and pipes them into `mellifera plan -`.
   On `ok: false` it fixes every listed problem and calls again. Eli doesn't
   see this step.
3. **Review.** The harness shows the `--text` table. Eli approves, or steers in
   plain English and it plans again.
4. **Execute, straight through, with no pauses.** The harness runs the tasks
   with its own subagents, starting each one when `mellifera next` says it can,
   mapping each task's `intelligence` to a model and running each task's
   `done_when`.
5. **Failure.** A task that fails its `done_when` gets one retry, using what
   the failed check printed. If it fails again, it's marked failed and
   everything in its `leads_to` is skipped. Independent tasks carry on.
6. **Report.** What was built, which checks passed, the diff, and what failed
   or was skipped and why.

Steps 4 to 6 belong to the harness and are taught by the instructions file
(`skills/mellifera/SKILL.md`), not built into `mellifera`.

## Never in `mellifera`

Running agents, containers, network walls, credentials, calling a model or
choosing one, switching providers. Where a harness needs one of these, the
instructions file teaches the harness to do it. Not built yet, and only if real
use asks: a UI, an MCP server.

## Anti-goals (a failure even if it technically works)

- Anyone writes the graph JSON by hand.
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
