---
name: mellifera
description: Use when Eli asks for work that splits into several parts, such as a feature with a few pieces, a multi-step change or a small project. Turns your task list into a checked order of waves, gets one approval, then runs it through to a report. Skip it for a single fix, a question or a one-part change.
---

# Mellifera: plan in waves, then run the tasks

`mellifera` is a command that takes your list of tasks and returns the order to
run them in: waves that can run side by side, what matters most, and what each
task leads to. You do the thinking and the work. It runs nothing, remembers
nothing, and never decides that a task is done.

Eli asks once, approves once and reads one report. **Never show Eli the JSON,
and never ask him to write or edit it.**

If the `mellifera` command isn't found, stop and tell Eli it needs installing.
Don't work the graph out by hand instead.

## 1. Draft the tasks

Read enough of the repo to name real paths and real commands. Then write the
plan as JSON, in a temporary file outside the repo:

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

Four things make a plan good. `mellifera` can't check any of them:

- **Small tasks.** One task is one clear result. Split an `L` if you can,
  above all in the first milestone.
- **The thin slice first.** The first milestone is the smallest version that
  works from end to end and can be used. Everything else comes after it.
- **Honest areas.** Two tasks whose areas overlap never run side by side. So
  list every path a task will change, shared files such as lock files, routes
  and generated code included. Name folders or files, not patterns like `*`.
  Split the work so that tasks which could run together don't share files.
- **A `done_when` that really proves it.** It must fail if the work wasn't done
  and pass if it was. "It builds" rarely proves anything. Watch for commands
  that pass when no test ran. If the check needs a new test, say so in
  `instructions`.

## 2. Check the plan

```
mellifera plan - < FILE
```

If the answer has `"ok": false`, fix **every** entry in `errors` and run it
again, until it says `"ok": true`. Don't bring Eli into this. If the command
exits with code 2, it couldn't run at all: read its message on stderr.

Then read `warnings`. They don't block the plan, but each is worth a look:

- A task moved to a later wave shares an area with another. If they don't
  really touch the same files, make the areas more exact.
- A large task in the first milestone usually means the thin slice isn't thin.
  Try splitting it.

## 3. Show Eli the plan, and get one approval

```
mellifera plan - --text < FILE
```

Show Eli that table exactly as printed, with a sentence or two on what he'll
have at the end. Then ask once whether to go ahead, and wait for his yes.

If he wants changes ("drop T3", "split T2"), edit the tasks yourself, go back to
step 2 and show the new table. Nothing starts before he approves.

## 4. Run the tasks, without stopping

His yes covers the whole plan. Don't pause between tasks or milestones, and
don't wait for a whole wave to finish: `mellifera next` says what can start as
soon as it can. It reads the same FILE, so don't change that now.

First note where the repo stands (the current commit, and any uncommitted
changes), so that the report can show what this run changed.

`next` remembers nothing. Keep a note of every task you've started, by `id`,
with one status each:

- **running:** from its start until it has passed or failed. That includes
  waiting for its check and being retried, so nothing else starts in its area.
- **passed:** you ran its `done_when` and every command exited with 0.
- **failed:** it failed again after its retry.

Repeat these steps until `done` is true:

1. **Ask what to start,** leaving out any list that's empty:

   ```
   mellifera next FILE --passed T1 --running T2,T3 --failed T4
   ```

   Start what is in `run`. Never start what is in `skip`: something it depends
   on failed. If there's nothing to start, go to 5.
2. **Give each task to its own subagent, all at the same time.** If you can only
   run a few at once, start them in the order listed: most important first. Only
   the ones you start are running; `next` will list the rest again. If you have
   no subagents, do the first task yourself.
3. **Match the model to `intelligence`:** your fastest model for `low`, your
   everyday one for `standard`, your strongest for `high`. If you can't choose,
   use the one you have.
4. **Tell each subagent** its `instructions`, its `area` and its `done_when`, and
   what the tasks it depends on created. It must stay inside its area, and must
   not commit or switch branches, because others are working in the same folder.
   If it can't finish without touching something else, it should stop and say so.
5. **As soon as any one task finishes, run its `done_when` yourself,** if the
   rule below lets you. A subagent saying it's done isn't proof. A task passes
   only if every command exits with 0. Never weaken a check to make it pass.
   If it fails, start its retry (see "When a task fails"). Then go back to 1.

**When a check can run.** A neighbour's half-finished edit can break a check
that reaches beyond its own task.

- **It covers only the task's own area,** and things no running task may change,
  counting all it builds or imports: run it straight away.
- **It reaches further, or you aren't sure:** wait until no subagent is working.
  Until it has run, start nothing from `run`, only retries. Otherwise new tasks
  could keep it waiting for ever.

With the three tasks above, if T3 finishes before T2:

```
mellifera next FILE                               start T1
mellifera next FILE --passed T1                   start T2 and T3
mellifera next FILE --passed T1,T3 --running T2   nothing to start: wait for T2
mellifera next FILE --passed T1,T2,T3             done
```

T3's check covers only its own area, so it didn't wait. Had it been
`go test ./...`, T3 would have stayed in `--running` until T2's subagent
finished and the check could run.

## 5. When a task fails

- **Retry it once.** Give a subagent the same task plus exactly what the failed
  check printed, then run its `done_when` again.
- **If it fails again, mark it failed.** `next` will put every task in its
  `leads_to` in `skip`. Don't try a third time.
- **Carry on with everything else.** Tasks that don't depend on it still run.
- **Leave its changes in place**, unless they break another task's check. Then
  undo only the failed task's changes. Say which you did in the report. If a
  later task shares its area, tell that subagent what was left there.
- **Blame the right task.** If a check fails only because of another task that
  is failing, that isn't a try. Run it again once the other task has passed or
  its changes are undone.

## 6. Report

Finish with one short report, in plain words:

- **Built:** what now exists and works, and how to try it.
- **Checks:** each task, with the commands that passed.
- **The diff:** the files changed since the start, and where to see it in full.
- **Failed:** each task that failed twice, with what its check printed.
- **Skipped:** each task that was skipped, and the failed task that caused it.

If something wasn't checked, say so. Don't call the plan done if any task failed
or was skipped.
