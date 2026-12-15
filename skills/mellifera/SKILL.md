---
name: mellifera
description: Use when Eli asks for work that splits into several parts, such as a feature with a few pieces, a multi-step change or a small project. Turns your task list into a checked order of waves, gets one approval, then runs it through to a report. Skip it for a single fix, a question or a one-part change.
---

# Mellifera: plan in waves, then run them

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

## 4. Run every wave, without stopping

His yes covers the whole plan. Don't pause between waves or milestones. Use the
JSON from the plan he approved, and track tasks by `fingerprint`: the labels are
for people.

First note where the repo stands (the current commit, and any uncommitted
changes), so that the report can show what this run changed.

For each wave in `waves`, in order:

1. **Give each task to its own subagent, all at the same time.** If you can only
   run a few at once, start them in the order listed: most important first. If
   you have no subagents, do the tasks yourself, in that order.
2. **Match the model to `intelligence`:** your fastest model for `low`, your
   everyday one for `standard`, your strongest for `high`. If you can't choose,
   use the one you have.
3. **Tell each subagent** its `instructions`, its `area` and its `done_when`, and
   what the tasks it depends on created. It must stay inside its area, and must
   not commit or switch branches, because others are working in the same folder.
   If it can't finish without touching something else, it should stop and say so.
4. **When the whole wave has finished, run each task's `done_when` yourself.** A
   subagent saying it's done isn't proof. A task passes only if every command
   exits with 0. Never weaken a check to make it pass.

Start the next wave once every task in this one has passed, failed or been
skipped.

## 5. When a task fails

- **Retry it once.** Give a subagent the same task plus exactly what the failed
  check printed, then run its `done_when` again.
- **If it fails again, mark it failed.** Skip every task in its `leads_to`, and
  don't try a third time.
- **Carry on with everything else.** Tasks that don't depend on it still run.
- **Leave its changes in place**, unless they break another task's check. Then
  undo only that task's changes. Say which you did in the report.

## 6. Report

Finish with one short report, in plain words:

- **Built:** what now exists and works, and how to try it.
- **Checks:** each task, with the commands that passed.
- **The diff:** the files changed since the start, and where to see it in full.
- **Failed:** each task that failed twice, with what its check printed.
- **Skipped:** each task that was skipped, and the failed task that caused it.

If something wasn't checked, say so. Don't call the plan done if any task failed
or was skipped.
