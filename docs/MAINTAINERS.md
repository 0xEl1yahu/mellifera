# Mellifera: maths, mechanics and know-how

A short reference for working on Mellifera. `docs/SPEC.md` is the source of truth.

A harness sends a plan's tasks as JSON. Mellifera checks them and returns a task DAG. For a run, it also tracks claims, makes a git worktree per task, and merges a task only after its checks pass. It runs no agents and calls no model. The only commands it runs are `git`, the Python worker and each task's `done_when`.

| Package | Job |
|---|---|
| `cmd/mellifera` | Arguments and output |
| `internal/graph` | Parsing, validation, fingerprints. Embeds the Python worker |
| `internal/graph/py` | Python worker: order, priority, waves, critical path, warnings, run state |
| `internal/render` | JSON and `--text` output |
| `internal/work` | Git, claims, worktrees, records, checks |

## Maths

**Identity** (computed in Go)

- Task: `tk_` + first 12 hex of SHA-256 over the task's canonical JSON (sorted keys, no extra whitespace) followed by each dependency's fingerprint, one per line.
- Plan: `pl_` + the same hash over the plan line and milestones, followed by every task fingerprint in file order. Reordering tasks changes it.
- A task's fingerprint changes only when the task or something upstream changes. Two identical fingerprints are refused.

**Structure**

- Only `depends_on` is stored. `blocks` is its reverse, in file order. `leads_to` is everything downstream.
- `order`: Kahn's algorithm, always taking the ready task earliest in the file.
- A cycle is refused, naming one loop.

**Priority**

- Effort weights: S=1, M=2, L=4.
- `chain(t) = weight(t) + max(chain(b))` over `blocks(t)`, or just `weight(t)` if nothing waits on it.
- Sort by `(milestone, -chain, -count(leads_to), file position)`. Rank starts at 1.
- A task's milestone is the earliest among it and everything it leads to.

**Waves**

- A task is due when its dependencies are in earlier waves.
- Due tasks are placed in priority order. One whose area overlaps a task already in the wave waits for a later wave.

**Areas**

- Paths are cleaned and lowercased. Two overlap if one equals the other or is a whole-folder prefix of it (`internal/api` doesn't match `internal/apix`). `.` covers everything.
- Refused: patterns (`*?[`), a leading `/`, and paths that leave the repo.

**Critical path**

- The heaviest chain by effort. Links are dependencies and area waits. Ties go to the task earlier in the file.

**Run state**

- `skip`: not started, downstream of a failed task.
- `run`: not started, not skipped, all dependencies passed, and area clear of running tasks and higher-priority picks.
- `done`: nothing running and nothing to run. It does not mean everything passed.

**Warnings** never fail a plan: a task moved by an area clash, `x.go` listed without `x_test.go`, or an L task in the first milestone.

## Mechanics

**Run lifecycle:** `run new` → `plan --run` → `approve --run R --by NAME` → loop of `next`, `start`, `brief`, `land` → `clean` → `report`.

- The draft is `.mellifera/<run>/plan.json`. The run name is a slug of the plan line plus the lowest unused number.
- `approve` freezes the draft into git. Later edits do nothing until approved again.

**Git refs**

| Ref | Holds |
|---|---|
| `refs/mellifera/<run>/<hex id>` | A task's claim: one commit per event |
| `refs/mellifera/<run>/_plan` | Approved plan versions |
| `refs/mellifera/<run>/_log` | Refusals and other records |
| `refs/mellifera-admission` | Repo-wide; serialises `start`'s area check |
| `refs/mellifera-landing/<run>/...` | Landing locks: one per task, one per run (`_run`) |
| `refs/heads/mellifera-work/<run>/...` | The run branch and task branches |

A claim is atomic because git creates a ref only if it doesn't exist.

**Start** refuses when:

- the task is claimed by another agent;
- a dependency hasn't landed (this also covers tasks below a failed one);
- both attempts are used;
- a running task, in this or another run, shares its area;
- the main folder has uncommitted changes in its area.

The same agent starting again gets the same worktree. Each new claim gets a new one.

**Land** (the holder only):

1. Refuse if the claim or plan changed, the main folder is dirty in the area, the worktree is on the wrong branch, or the run branch is checked out.
2. Commit the worktree.
3. Every changed file must be inside the area (`outside-area`).
4. Merge into a temporary copy of the run branch (`conflict`).
5. Run each `done_when` with `sh -c` there. The first non-zero exit is `check-failed`. No time limit.
6. Move the run branch and record `landed` in one git transaction. If the branch moved, redo from step 4.
7. Remove the worktree and task branch. A cleanup failure is only a warning.

A failed check, conflict or outside-area change ends the attempt. The run branch is untouched and the worktree is kept.

**Attempts:** 2 per task.

- Used by: `check-failed`, `conflict`, `outside-area`, `agent-failed`.
- Not used by release reasons `out-of-credits`, `blocked-by` or `released`.
- `release` removes the worktree and keeps the branch.

**Actions from `next --run`** (the first match wins)

| State | `do` |
|---|---|
| Landed | no action |
| No attempts left | `give-up` |
| Below a failed task | `skip` |
| Claimed, but the task changed | `start` (commands: release, start, brief) |
| Claimed | `land`, once the subagent finishes |
| Last attempt `outside-area` | `widen-area` (needs Eli's yes) |
| Not runnable yet | no action |
| Never started | `start` |
| `out-of-credits` | `switch-provider` |
| `released` or `blocked-by` | `start` |
| Any other ended attempt | `retry` |

**Exit codes:** 0 ok; 1 invalid plan; 2 can't run (usage or engine failure); 3 refused (claim, attempt limit, check, or not yet approved).

**Records** live in git refs and are never pushed by Mellifera. Check output can contain secrets. `log` lists bad records as anomalies instead of failing.

## Know-how

**Writing plans**

- Keep tasks small. Make the first milestone the thin slice.
- `done_when` must fail if the work wasn't done. Watch for commands that pass when no test ran.
- List every path a task will change, including tests and shared files.
- Parallel tasks in one Go package shouldn't add test helpers with the same name.

**Driving a run**

- The harness drafts the plan and asks Eli once. It never approves on its own.
- Subagents work only in their worktree. The harness runs `land`.
- Never weaken a check to make it pass.

**Working on the code**

- Needs Go 1.27+ and Python 3.13+ (`MELLIFERA_GRAPH_PYTHON` picks the interpreter). Standard library only.
- Before calling anything done:

```bash
gofmt -l .
go vet ./...
go test -race -cover ./...
python3 -I -B -m unittest discover -s internal/graph/py/tests -t internal/graph/py
```

- One branch and PR per slice. Never commit to `main`.

## Known disagreements

- **`crashed`:** the spec says releasing with `crashed` uses an attempt. `release` refuses that reason (exit 2). `clean` logs `crashed` but doesn't end the attempt.
- **`do: none`:** the README lists it. The code never emits it.
- **Parallel work:** the spec and README call it untested in a live run. The run records below show it has happened.

## Status

From the run records in one clone's git refs (not pushed):

- Three runs landed 5, 6 and 10 tasks, with overlapping attempts in all three.
- Two tasks were released by hand and then landed on restart.
- Those three logs show no failed checks and no skipped tasks, so retry-after-failure and skipping remain unseen there.
- The spec says a Codex run has not been done.

## How this was checked

17 December 2026, at commit `31d1a85`:

- `gofmt`, `go vet`, `go test -race` and the 37 Python tests passed.
- Both fingerprint formulas were reproduced independently and matched.
- Tried in throwaway repos: waves, priority, warnings, the refusals for approval, dependencies, area and attempts, `outside-area`, `check-failed`, `skip`, `give-up`, `widen-area`, `switch-provider`, `release` and plan changes.
- Read in the code but not tried by hand: merge conflicts, cross-run overlap, `clean` recovery and record anomalies.
- The Notion pages were not checked.
