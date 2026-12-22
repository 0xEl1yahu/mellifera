---
name: mellifera
description: Use when Eli asks for work that splits into several parts, such as a feature with a few pieces, a multi-step change or a small project. Turns your task list into a checked order of waves, gets one approval, then runs it through to a report. Skip it for a single fix, a question or a one-part change.
---

# Mellifera: plan in waves, then run the loop

`mellifera` takes your list of tasks, checks it, and at every step prints the
exact commands to run next. You draft the tasks, launch the subagents and
choose their models. Mellifera runs no agents and never judges the work: a
task passes only when `land` runs its own `done_when`.

Eli asks once, approves once and reads one report. **Never show Eli the JSON,
and never ask Eli to write it.** Eli may edit the draft if they want to.

Install `mellifera` and its companion `mellifera-graph` together with `scripts/install.sh`. Keep both executables in the same directory.

If the `mellifera` command isn't found, stop and tell Eli it needs installing.
Don't work the order out by hand instead. `mellifera help` lists every
command; `mellifera version` prints the version.

## 1. Draft the tasks

Read enough of the repo to name real paths and real commands. Write the plan
as JSON in a temporary file outside the repo:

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
      "instructions": "Implement a token bucket in internal/limit: New(rate, burst) and Allow() bool, safe for concurrent use. Write table tests for refill, burst and an empty bucket.",
      "depends_on": [],
      "milestone": "M1",
      "effort": "S",
      "intelligence": "standard",
      "creates": ["internal/limit/bucket.go", "go:limit.Bucket"],
      "area": ["internal/limit/"],
      "done_when": ["go test -race ./internal/limit/..."]
    },
    {
      "id": "T2",
      "title": "Limit the search endpoint",
      "instructions": "Put a limit.Bucket in front of GET /search in internal/api. Answer 429 when it refuses. Test both answers through the handler.",
      "depends_on": ["T1"],
      "milestone": "M1",
      "effort": "S",
      "intelligence": "standard",
      "creates": ["http:GET /search answers 429"],
      "area": ["internal/api/"],
      "done_when": ["go test ./internal/api/... -run TestSearchLimit -v | grep -q -- '--- PASS: TestSearchLimit'"]
    },
    {
      "id": "T3",
      "title": "Read limits from config",
      "instructions": "Add a limits section to internal/config: endpoint to rate and burst, with a default. Test a full file, a missing section and a bad value.",
      "depends_on": ["T1"],
      "milestone": "M2",
      "effort": "S",
      "intelligence": "low",
      "creates": ["go:config.Limits"],
      "area": ["internal/config/"],
      "done_when": ["go test ./internal/config/..."]
    }
  ]
}
```

| Field | What to write |
|---|---|
| `plan` | one line: what this is for |
| `milestones` | in order; **the first is the thin slice** |
| `id` | a short label, unique even ignoring case |
| `instructions` | everything the task needs; whoever runs it sees only this |
| `depends_on` | the tasks that must finish first, and no others |
| `effort` | `S`, `M` or `L`: size, not time |
| `intelligence` | `low`, `standard` or `high`: how hard the thinking is |
| `resources` | optional, for heavy tasks: `{ "cpu": 2, "memory": "4GiB" }` |
| `creates` | what it leaves behind: files, functions, endpoints |
| `area` | every path it will touch |
| `done_when` | commands that prove it worked |

Five things make a plan good. `mellifera` can't check them:

- **Small tasks.** One task is one clear result. Split an `L` if you can,
  above all in the first milestone.
- **The thin slice first.** The first milestone is the smallest version that
  works end to end.
- **Honest areas.** Tasks whose areas overlap never run side by side, and
  `land` refuses any change outside the area. List every path a task will
  change: the tests of everything whose behaviour it changes, and shared files
  such as lock files, routes and generated code. Name folders or files, not
  patterns.
- **A `done_when` that really proves it.** It must fail if the work wasn't
  done. Watch for commands that pass when no test ran. If it needs a new test,
  say so in `instructions`.
- **A `done_when` that sets itself up.** `land` runs it in a fresh checkout
  of the merge, with none of the gitignored files: no `node_modules`,
  `.venv` or build output. Install what it needs in the command itself, as
  in `npm --prefix web ci && npm --prefix web test`.
  A missing tool fails the check and costs an attempt, just like a failing test.

Two tasks that can run side by side in the same Go package must not both add
test helpers with the same name: `land` catches it only on the merged result,
and that costs an attempt. Tell each task to give its helpers task-specific
names.

## 2. Make the run and check the draft

```
mellifera run new - --harness NAME --provider NAME --model NAME < FILE
```

`--harness` is your harness's name; `--provider` and `--model` are the ones
you are running on. If it answers `"ok": false`, fix **every** entry in
`errors` and run it again. Exit code 2 means it couldn't run: read stderr.

On `"ok": true` it names the run and saves your file as the draft, at
`.mellifera/<run>/plan.json`. Set every line it prints (`MELLIFERA_RUN`,
`MELLIFERA_AGENT`, `MELLIFERA_HARNESS`, `MELLIFERA_PROVIDER`,
`MELLIFERA_MODEL`) in every shell you run `mellifera` from; `--text` prints
only those lines. From now on, edit the draft there, never the temporary file.
Then check it:

```
mellifera plan --run RUN
```

Fix every error, and heed every warning: a task pushed to a later wave by a
shared area (make the areas exact if they don't really share files), a large
task in the first milestone (split it), an area that lists a Go file but not
its tests (add them). Don't bring Eli into this.

## 3. Get one approval

Show Eli `mellifera plan --run RUN --text` exactly as printed, with a sentence
or two on what Eli will have at the end. Ask once whether to go ahead, and wait.

If Eli wants changes, edit the draft (Eli may too), go back to `plan --run` and
show the new table. When Eli says yes:

```
mellifera approve --run RUN --by NAME
```

`NAME` is Eli's name, given only after Eli says yes. **Never approve on your own.**
`approve` freezes the draft; every other command reads only the frozen plan.
To change the plan after that, edit the draft and approve again, only with
Eli's yes.

## 4. Run the loop, without stopping

That one yes covers the whole plan. Don't pause between tasks or waves. Repeat
until `done` is true:

1. Run `mellifera next --run RUN`.
2. For each entry in `actions`, in order, run its `commands`. When `why` has a
   step after a colon that isn't a `mellifera` command, you do that step at
   the point it says: editing the draft to widen an area, setting
   `MELLIFERA_PROVIDER` and `MELLIFERA_MODEL`, or waiting for the subagent to
   finish before `land`.
3. For each task you start (`mellifera start` claims it and makes its
   worktree), give a subagent of its own the output of
   `mellifera brief ID --run RUN --text`, all at once if you can. Choose its
   model from the task's `intelligence`: your fastest for `low`, your
   everyday one for `standard`, your strongest for `high`. If you have no
   subagents, do the task yourself in its worktree.
4. When a subagent says it's finished, run `mellifera land ID --run RUN`.
   That runs the checks and merges the task; its word alone proves nothing.

Subagents work only in their worktree and run no `mellifera` commands; you run
`land`. Never weaken a check to make it pass.

`do` names each action. `start`, `retry` and `land` are plain: run the
commands. `skip` and `give-up` need nothing. `widen-area` needs Eli's yes
before `approve`. `switch-provider` is the one choice left to you: the last
attempt ran out of credits, so set `MELLIFERA_PROVIDER` and `MELLIFERA_MODEL`
to another provider you have, with its model, then run the commands. If you
have no other provider, stop and tell Eli.

Other commands, when you need them:

- `mellifera release ID --run RUN --reason TYPE` gives up a claim (`TYPE` is
  `agent-failed`, `out-of-credits`, `blocked-by` or `released`), for example
  when a subagent fails or runs out of credits.
- `mellifera log --run RUN --text` shows every attempt, if you need to see what
  happened.
- `MELLIFERA_WORKER` (or `--worker`) names the machine or worker, if you use
  more than one.
- `mellifera next FILE` and `mellifera plan FILE` still work on a plain file,
  without a run.

## 5. Finish

When `done` is true, run `mellifera clean --run RUN`, then show Eli
`mellifera report --run RUN --text` as printed: what was built, which checks
passed, and what failed or was skipped. Add how to try what was built. If
something wasn't checked, say so. Don't call the plan done if any task failed
or was skipped.
