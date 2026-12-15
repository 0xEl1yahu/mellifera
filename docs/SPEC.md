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
- **Mellifera doesn't execute anything.** Dispatching, running and checking the
  work stay with the harness.
- **Pure.** No state, no network, no files written. The same input always gives
  the same output, with ties broken by file order. Standard library only.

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
| `area` | the paths the task touches; with `milestone`, this is "where it sits" |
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
| `order` | Every task, dependencies first (Kahn's algorithm; ties broken by file order). |
| `blocks` | Tasks that list this one in `depends_on`, in file order. |
| `leads_to` | Everything downstream of this task, at any depth, in order. |
| `critical_path` | The longest chain through the graph, weighted by effort (S = 1, M = 2, L = 4). |
| `priority` | A rank from 1. Sort by: milestone order, then the weighted chain from this task to the end (longest first), then how many tasks it leads to (most first), then file order. |
| `waves` | A task's level is 1 + the highest level among its dependencies. Within a level, if two tasks share an `area` (one path equal to, or a prefix of, the other), the lower-priority one moves to the next level. Repeat until no wave has a clash. |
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

## Architecture

- `cmd/mellifera` is thin: it reads the arguments and input, calls the steps
  below, and writes the output. No logic lives here.
- `internal/graph` is the core: `Load` parses and validates; `Compute` derives
  everything in the table above, and the rule for what `next` starts.
- `internal/render` holds the output JSON shapes (for `plan` and `next`) and the
  `--text` table.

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

Running agents, containers, network walls, credentials, branches, merges,
retries, run state, resume, calling a model. Where a harness needs one of
these, the instructions file teaches the harness to do it; `mellifera` stays
pure. Not built yet, and only if real use asks: a UI, an MCP server.

## Anti-goals (a failure even if it technically works)

- Anyone writes the graph JSON by hand.
- It grows infrastructure that real use hasn't asked for.
- Its output only works with one harness.
- It starts deciding when work is done.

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
