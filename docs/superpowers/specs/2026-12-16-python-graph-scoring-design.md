# Mellifera Python graph scoring design

**Status** The full migration replaced the trial (Eli, 16 Dec). Decisions: skip wins, so a task downstream of a failed task is skipped and never runnable; the worker is embedded in the binary and run as `python3 -I -B -S -c <source>`, one interpreter per command; Go's scoring (`Compute`, `Ready`, `NotRun`, `Done`, `FailedAbove`) was deleted after parity was proven and every case was frozen as a golden. The sections below record the original proposal and its baseline (`main` at `c91dc16`, installed as `mellifera 0.1.0+c91dc162159f`); where they differ from the current spec, [the specification](../../SPEC.md) wins. **Decided by Eli, 16 Dec:** Python 3.13+, standard library only, is approved under [R6](../../../AGENTS.md) for this worker. Adding NetworkX still requires an explicit decision.

## Decisions and pre-migration scope (16 Dec)

**Decided by Eli after a staff-engineer scope review:**
- **Acceptance.** Results must be identical (1:1) on every fixture and generated case, compared byte for byte through the existing renderers. Performance has a budget: with the worker unset, no measurable slowdown. With it set, the p95 of the added time stays under 25 ms at 5–50 tasks, and Python is no slower than Go at 500 tasks and above. Comparison mode runs both engines, so its overhead is reported, not gated.
- **Location (R8).** The worker lives in `internal/graph/py/`. The Go adapter that launches it lives in `internal/work`, the only package that runs commands.
- **R5 and CI.** R5 gains the Python test suite and the Go parity tests run with the worker set. A GitHub Actions workflow runs both on macOS and Linux.
- **Sequence.** A Go-only pre-migration PR comes first, so the baseline Python must match is frozen. The parity trial follows as its own PR.

**What the review found the trial must cover (each confirmed in code):**
1. **Area rule parity.** `inside` lowercases rune by rune with `strings.ToLower(path.Clean(..))` (`internal/graph/compute.go`). `blank` uses Go's `TrimSpace`. Python's `.lower()`, `.casefold()`, `.strip()` and `posixpath.normpath` all differ on some inputs (for example `ΟΔΟΣ/İx` against `οδοσ/ix`, and a leading `//`). `start` and `land` keep using Go's `InArea`, so a drift would make waves and `start` disagree. Python must copy Go's rules, checked against a Go-generated golden over all runes.
2. **Boundary.** Add `order` to the response. `Ready`, `NotRun`, `FailedAbove`, `done`, `Frozen` and `Approve` all stay in Go for the trial. In the later `next` slice, `report`'s skipped list must move together with `next`'s `skip`.
3. **Reachability.** In `plan`, Go rejects invalid plans and cycles before Python runs, so the worker's own cycle and invalid-input handling needs direct tests. The corpus is generated in Go and committed with goldens, because Python can't reproduce Go's `math/rand`.
4. **Encoding.** `-I` ignores `PYTHONUTF8`, and UTF-8 mode is only the default from 3.15. The worker reads and writes UTF-8 bytes itself, tested under a non-UTF-8 locale.
5. **Still to measure:** Linux; Python 3.13; peak memory; `next --run` with its git reads; one area shared by every task; a dependency chain over 1,000 tasks.

**Pre-migration PR (Go only, done on branch `premig/freeze-graph-baseline`; `chain-1200` has an input but no rendered golden, because its output is 12 MB, quadratic in chain length, so the trial compares it live):**
- A Go-generated corpus with committed goldens: nested and overlapping areas, case variants, `.`, Go files, several areas and milestones per task, chains, diamonds, cycles and invalid plans.
- `benchPlan`'s dependency check uses `strings.Contains`, so `T1` matches inside `T10`. Fix it, and widen the generator.
- Close the admission hole: `" /etc"` is accepted, because the leading-`/` check runs before trimming.
- Fix the `Order()` comment, which says FIFO while the code orders by file position. Make the spec's `waves` and `critical_path` rows describe what the code does.
- Move `done` from `cmd/mellifera` into `internal/graph`, so the later `next` slice compares one Go function.

## Goal

Use Python to construct and score Mellifera's task graph through a separate, directly invoked runtime. Keep the existing `mellifera` commands, JSON schemas, textual output contracts, identity rules, and worktree behavior. First prove parity with the Go engine. Then use Python to test whether a new scoring policy finishes the thin slice sooner and makes better use of parallel work.

The first slice is an opt-in comparison inside `mellifera plan` with measurable parity and startup cost. Go emits its existing result after a successful comparison. Runtime dispatch, provider choice, claim safety, and evaluation of `done_when` stay under the existing harness and Go worktree contracts. Scope excludes a daemon, a new public command, and changes to frozen plans or claim refs for parity.

## Build baseline and findings

Slice 7, its cleanup and the Go fixes in PR #14 are merged. The run loop supports draft and approval, claim-aware scheduling, worktree commands, briefs, logs, and reports. The slice 7 PR records 12 tasks landed over 14 attempts. PR #14 was itself run through Mellifera: 5 tasks, one approval, all landed first time, three side by side. Retries, `give-up` and `switch-provider` have still not run live. The current graph pass builds reverse dependencies and downstream reachability, ranks by inherited milestone and dependency effort, assigns waves greedily, and computes a weighted critical path with file-area waits. [Slice 7](https://github.com/0xEl1yahu/mellifera/pull/12) · [Cleanup](https://github.com/0xEl1yahu/mellifera/pull/13) · [Graph computation](../../../internal/graph/compute.go)

| Case | Current result | What it establishes |
|---|---|---|
| Four independent S tasks in input order A, D, B, C. Areas A=x, D=z, B=x+y, C=y+z. All in M1. | Waves `[A,D] [B] [C]`. Exhaustive enumeration found `[A,C] [D,B]`. | Greedy waves can use three slots where two suffice even with the same milestone and constraints. |
| A is M1/S in x, B is M2/L in y, C is M2/S in x+y. No explicit dependencies. | **Fixed in #14.** Waves `[A,B] [C]`. Critical path `[B,C]`, weight 5 (was `[B]`, weight 4). | `waves()` stopped at the first overlapping task in a wave. Eli ruled the spec right ("waits for the tasks that kept it out"); every overlapping task is now a link. This is the legacy policy Python must match. |
| `next internal/render/testdata/input.json --failed T1 --passed T2,T3` | `run [T4]`, `skip [T4,T5]`. | Still present. The snapshot is contradictory (T2 passed though T1 failed), and the two calculations disagree on it. The spec promises skipped tasks never run. Resolve it explicitly before making Python authoritative for `next`. |

These observations were rechecked against the installed `c91dc16` binary. The existing Go suite separately covers deterministic plans, reverse dependencies, area overlap, cycle witnesses, CLI output and the Git run loop. The run-loop gaps this draft listed (same-run `start` overlap, landed revision, crash-attempt accounting) were fixed in #14. One leftover: the landed revision is stored as a `landed_revision` key on landed records rather than an `Event` field. None of these touch the worker boundary. [Run-loop tests](../../../cmd/mellifera/loop_test.go) · [Known worktree gaps](../../SPEC.md#known-gaps-after-slice-7)

## Approaches

| Approach | Consequence |
|---|---|
| **Go CLI invokes one private Python command directly** | Recommended and consistent with Eli's preference. Go still owns the established CLI, and Python owns the calculation. The process boundary carries typed JSON in one direction and one result back. |
| Python CLI calls individual Go commands | This puts argument translation, exit codes and workflow coordination in Python. It requires a Go subprocess for each repository operation and gives the two binaries shared responsibility for the public CLI. |
| Go CLI embeds Python or contacts a persistent worker | This can save repeated startup. It adds runtime packaging, lifecycle management and recovery work before we have shown that process startup exceeds the planning budget. |

## Component boundaries

```mermaid
flowchart LR
    H["Harness"] --> G["Existing mellifera CLI"]
    G --> V["Go plan validation and identity"]
    G --> W["Go Git records and worktree operations"]
    V --> A["Go subprocess adapter in internal/work"]
    W --> A
    A -->|"JSON request over stdin"| P["Isolated Python graph worker"]
    P -->|"JSON result over stdout"| A
    A --> R["Existing Go renderers"]
    R --> H
```

**Go owns admission and identity.** Keep strict plan decoding, existing aggregated diagnostics, the original frozen plan bytes, task fingerprints, and plan ID in Go. Keep canonicalization there because matching hashes for escaped strings, numeric fields and optional values is a compatibility requirement. When Python becomes authoritative, extract the existing identity steps from the Go compute pass so the adapter can stamp a plan without also scoring it in Go. Keep Git state, claims, attempts, checks, action command strings, and public rendering in Go. The subprocess adapter belongs in `internal/work`, the existing package authorized to launch commands. Use a narrow typed projection at the boundary. [Go validator](../../../internal/graph/graph.go) · [Fingerprint calculation](../../../internal/graph/compute.go) · [Frozen plan reader](../../../internal/work/plansave.go)

**Python owns analysis and policy.** Construct dependency and reverse adjacency, compute dependency order, find cycles, derive downstream sets, score tasks, assign waves, and derive critical paths. For the later dispatch slice, compute ready and skipped sets, their failure attribution, and completion from a supplied snapshot. The Python worker receives IDs, dependencies, milestone order, effort and areas. It needs no worktree paths, prompts, command strings, credentials, or access to Git.

**Go still enforces worktree safety.** It checks claims and landed prerequisites again when a caller acts. For parity, keep Go's existing admission-time cycle pass so invalid-plan messages and the order of aggregated diagnostics stay exact. Python's ordering and cycle checks cover the worker's own inputs. If removing the duplicate cycle pass is worth doing, move cycle reporting in a separate slice that proves diagnostic parity first.

## Commands and JSON boundary

| Public command | First slice | After parity and dispatch approval |
|---|---|---|
| `mellifera plan FILE`, `plan -`, `plan --run NAME` | Go admits, fingerprints and scores the plan. The developer opt-in invokes Python `analyze` once and compares derived fields before Go renders the result. A mismatch exits 2 with the differing field on stderr. | The same invocations can apply Python's derived fields to the existing JSON and text renderers for the selected policy. Preview reads the draft for the named run. |
| `mellifera next FILE`, `next --run NAME` | Existing Go behavior. Capture status fixtures for the second slice. Python `evaluate` enters in that slice. | Go supplies caller statuses or one Git read per task. Python returns the scheduling decision. Go derives `claims`, `actions` and command strings from that same snapshot and decision. |
| `run new`, `approve`, `start`, `land`, `release`, `clean`, `brief`, `log`, `report` | Existing public commands, formats and Go ownership. | Approval must validate the same policy the run will use. Worktree commands and reporting can use Go's structural facts or the shared graph decision as needed. They keep all state and mutating operations in Go. |

The worker is embedded in the binary and run as `python3 -I -B -S -c <source>` (or the interpreter named by `MELLIFERA_GRAPH_PYTHON`), one interpreter per command. Go writes one UTF-8 JSON object to stdin, closes it, and reads one UTF-8 JSON object from stdout. The request carries an integer `protocol` (1), a string `operation` (`analyze` or `evaluate`), ordered `milestones` and `tasks`, and, for `evaluate` only, a `statuses` map of task ID to `running`, `passed` or `failed`; absent statuses are pending. There is no `policy` field. Area paths are repo-relative and come from the admitted plan. Neither side constructs shell commands from request data.

The response echoes `protocol` and `operation` and carries exactly one of `result` or `error`; an error is `{code, message}`. A Python older than 3.13 gets the error code `python-version` with `operation` null, reported by the worker itself. For `analyze`, `result` contains the ordered task projections and the plan-level derived fields; for `evaluate`, it also carries `run`, `skip` and `done`. Go adds the original task fields, fingerprints, plan ID, claim data and action data, then writes the public schema. Invalid user plans keep the current error schema and exit 1. Any engine failure (startup, protocol, execution, too-old Python) exits 2. Worktree refusals keep exit 3.

For `next --run`, validate the frozen plan and read its Git snapshot in Go before issuing one `evaluate` request. During parity, keep Go's canonical dependency order for reading claims and reuse the same snapshot for every downstream consumer. The worker calculates static and dynamic graph fields in that single request. It never calls `mellifera` back. [Public plan JSON](../../../internal/render/render.go) · [Public next JSON](../../../internal/render/next.go) · [Current action construction](../../../internal/work/actions.go)

## Graph libraries

| Library | Useful here | Recommendation |
|---|---|---|
| **Python standard library** | `graphlib.TopologicalSorter` includes topological sorting, ready batches and cycle detection. `heapq` supports the existing rule of always choosing the earliest source position from the entire current ready set. `json`, `posixpath` and `unittest` cover the transport, path primitives and initial tests. | Use for the parity engine. Define Mellifera's own area comparison, deterministic cycle witness, node-effort DP, successor counts and readiness rules. `TopologicalSorter.static_order()` batches ready nodes, so it cannot directly substitute for Go's file-ordered heap. [Python graphlib](https://docs.python.org/3/library/graphlib.html) |
| **NetworkX** | `DiGraph`, descendants, keyed topological sorting and DAG algorithms make an independent reference implementation straightforward. `dag_longest_path` takes **edge** weights. To cross-check Mellifera's node weights, use a zero-weight virtual source and put each task's weight on the edge entering it, including edges from that source to every graph root. | First external candidate for optional reference tests. Require separate approval and pin a release before installing it. Its graph primitives still leave milestone policy, named file-area exclusion, deterministic tie rules and schedule optimization to Mellifera. [NetworkX DAG API](https://networkx.org/documentation/stable/reference/algorithms/dag.html) · [Longest-path weights](https://networkx.org/documentation/stable/reference/algorithms/generated/networkx.algorithms.dag.dag_longest_path.html) · [Distribution](https://pypi.org/project/networkx/) |
| **rustworkx** | Python's graph API backed by Rust, with DAG algorithms and platform wheels. | Revisit if profiling shows graph traversal itself is a bottleneck. It adds a compiled dependency and platform-specific distribution. [rustworkx DAG API](https://www.rustworkx.org/apiref/rustworkx.dag_longest_path.html) · [Distribution](https://pypi.org/project/rustworkx/) |

Python supplies a general dependency sorter in its standard library. Mellifera's current Go implementation supplies the corresponding traversal itself. That difference makes Python convenient for a trial. The scheduling decisions and their tests determine accuracy.

## Runtime and startup

- Install a versioned, standard-library-only Python worker into a dedicated virtual environment outside the target repo. Proposed trial floor is CPython 3.13. Pin the worker artifact and interpreter version in the test matrix. Developers and CI opt in with `MELLIFERA_GRAPH_PYTHON` set to the trusted absolute path of that environment's interpreter. An unset variable uses Go alone. Only the launching environment sets it. Plans and run records cannot select an executable, and harnesses need no new setup for the trial. Recreate the environment per machine and complete installation before invoking Mellifera. [Python venv](https://docs.python.org/3/library/venv.html)
- Use `-I` to isolate imports from the caller's working directory and user site, and `-B` to avoid bytecode writes. Pass the small graph projection as data. Keep state out of the worker. Log subprocess failures only on stderr. [CPython command-line flags](https://docs.python.org/3/using/cmdline.html)
- Launch at most one worker per opted-in command. Measure fresh-process wall time from spawn through receipt and validation of the last response byte. Measure total public command time as well, and report startup/imports, serialization, algorithm time and Git reads separately where present.
- The earlier draft proposed **p95 at or below 150 ms for the worker round trip on 5–50 tasks**. Eli has since asked for no loss of performance against Go. The measured baseline below shows the two conflict for small plans, so the target is an open decision. Measure with 30 or more fresh invocations per supported platform, and check 500 and 2,000 tasks for scaling. [Go benchmark](../../../internal/work/engine_bench_test.go) (now `BenchmarkAnalyze`; the budget check is [budget.py](../perf/budget.py): p95 added time under 25 ms against Go's old in-process compute at every size from 5 to 2,000 tasks, machine-dependent and not part of CI)

## Measured baseline (16 Dec, `c91dc16`)

Apple M5 Pro, macOS. CLI rows are 30 fresh processes after 3 warm-ups, plans generated like `benchPlan` (up to three dependencies each, 20 areas, two milestones). Python is Homebrew CPython 3.15.3; the trial floor of 3.13 is not yet measured.

| Measure | 5 tasks | 50 tasks | 500 tasks | 2,000 tasks |
|---|---|---|---|---|
| `mellifera plan FILE`, p50 / p95 | 2.65 / 2.78 ms | 3.35 / 3.70 ms | 13.8 / 14.3 ms | 104.6 / 106.4 ms |
| `mellifera next FILE --passed T0`, p50 / p95 | 2.51 / 2.99 ms | 3.21 / 3.36 ms | 13.0 / 13.6 ms | 100.8 / 101.6 ms |
| Go `Compute` in-process (`BenchmarkCompute`, 5 runs) | – | 0.26 ms, 245 KB | 6.0 ms, 3.7 MB | 77.6 ms, 33.7 MB |

| Python process, p50 / p95 | |
|---|---|
| `python3 -I -B -c pass` | 10.6 / 11.4 ms |
| `python3 -I -B -c "import json, graphlib, heapq"` | 16.0 / 16.8 ms |

Tests: 197 top-level tests pass under `go test -race -count=1` (graph 24, render 23, work 118, cmd 32). Package wall time 2.9 s, 1.7 s, 58.1 s and 10.5 s.

What this means for the acceptance criterion:
- At 5–50 tasks, where real plans sit, the whole Go command takes about 3 ms. A fresh Python process alone takes about 16 ms before any graph work. A worker launched per command cannot match Go's wall time there, whatever the algorithm.
- At 2,000 tasks Go's `Compute` grows faster than linearly (77.6 ms, 33.7 MB). Python could plausibly match or beat it there. That is unmeasured.
- Correctness parity can be 1:1 (identical derived fields and diagnostics on every fixture and generated case). Wall-time parity at small sizes would need the worker to stay resident or be embedded, which this draft rejected as premature.
- Default Go behavior gives existing installs a rollback path during parity. If an explicitly enabled worker is missing or fails, return exit 2 with the runtime location and failure reason. Quietly substituting a different scoring policy would change an approved plan's meaning. A runtime deadline, if adopted, is an execution error and requires an explicit R7 decision. Search limits inside a deployed policy use deterministic work bounds.

## Scoring trial

**Parity policy.** Preserve the approved milestone inheritance, weights `S=1/M=2/L=4`, ranking precedence, Go path matching and source-order tie breaks. Use the installed Go build at `c91dc16` as the comparison baseline, with separately named fixtures for known defects. This records what the Go build does and leaves it visible to reviewers. The shared-area critical-path discrepancy is resolved: the legacy policy counts every overlapping task in a wave as a link. Treat effort units as relative size. They become durations only inside the experiment's declared model.

**Candidate policy.** Corrected conflict attribution within a wave landed in Go (#14). A candidate can go further: orient each overlapping pair from its earlier assigned wave to its later one across all waves, not only the wave a task was kept out of, preserving explicit dependencies. Then test better packing and dispatch priorities in a replay simulator. Use integer effort units, fixed worker counts, dependency completion and exclusive area locks across each task's simulated interval.

Compare schedules lexicographically by completion of M1 and its prerequisite closure, then total completion time, then source order for reproducibility. For unit-effort wave previews, use minimum wave count as a diagnostic. For small cases of up to eight tasks, an exhaustive reference can enumerate feasible starts within the serial schedule's horizon, including intentional idle time. Use the oracle to measure the candidate's gap to the optimum. Require the stated results on the two regression fixtures. An exhaustive run that exceeds its experiment budget must report that its optimum is unknown. For larger cases compare against Go on existing fixtures, generated contention cases and frozen plans from real runs. Record both regressions and improvements at worker counts 1, 2 and 4. Compare with observed durations when reliable telemetry exists so improvements in the model can be distinguished from prediction accuracy in a real run.

Approval for Python parity does not approve a new policy. Before a new policy becomes authoritative, name and pin it with each approved run version in Git. Old approvals without a policy use the legacy policy. New policy selection requires explicit approval, even if the draft bytes match the previous version. Preserve raw plan bytes and content fingerprints. Keep draft preview, approval, and run-time consumers on the same selected policy. Rollback stops adopting the new policy for future runs and retains the matching worker for any run already pinned to it. This storage and approval change gets a separate spec amendment and PR.

## Before and after verification

| Test | Before | After and acceptance |
|---|---|---|
| **Public contract** | Freeze the installed Go build and run the plan, invalid-plan, next, next-actions, text, brief and report fixtures. | Compare parsed JSON fields, array order and empty-array behavior. Compare text goldens and exit codes exactly. Exercise file, stdin, draft and frozen modes. Assert identical `plan_id` and task fingerprints, including Unicode, floats and optional values. |
| **Graph parity** | Capture current sorter and cycle witnesses on chains, diamonds, disconnected graphs, multiple cycles and ties where a newly ready earlier task outranks a queued one. | Differential test deterministic generated DAGs and invalid plans. Expect identical order, diagnostics, downstream links, inherited milestone ranks, waves and critical path under legacy policy. Exercise distinct `PYTHONHASHSEED` values in unit tests outside isolated mode as well as real worker subprocesses in isolated mode. |
| **Area and statuses** | Capture case-insensitive folder boundaries, normalized paths, running-task exclusion, transitive skips and the known contradictory snapshot. | Match normal cases including `pkg/api` versus `pkg/apix`, case-only names and root `.`. Keep the contradictory snapshot visible as a known baseline defect. A later approved fix must reject it with exit 2 or guarantee disjoint `run` and `skip` by a spec-approved rule. |
| **Scoring quality** | Greedy wave fixture takes three waves. Blocker fixture yields `B → C`, weight 5, since #14. | Legacy policy matches both exactly. Candidate reaches two valid waves in the first fixture and keeps weight 5 in the second. Property tests verify dependency and area safety, deterministic output and the candidate's M1/overall objective against the small exact reference. |
| **Adapter and runtime** | Captured: see "Measured baseline". Re-run [the same script](../perf/timeit.py) (`python3 -I docs/superpowers/perf/timeit.py OUTDIR`) for every comparison. | Test absent interpreter, nonzero exit, truncated or multiple JSON objects, incorrect protocol/policy, unknown or duplicated IDs, and stdout/stderr separation. Check zero or one worker invocation using a stub and the real isolated runtime on macOS and Linux before promotion. Verify the startup target and report full round-trip distributions. |
| **Stateful workflow** | Run the existing Git integration suite. Capture a claim, a landed task, a retry and one independent branch still runnable. | In a temporary Git repo, verify approval, the same pending and claimed actions, `done_when`, retry and landing behavior with the selected engine. Run one real Codex trial before making Python the default, with contention and a retry. |

For any implementation slice, run R5 and the Python test suite in its isolated environment. Keep correctness parity results separate from intentional policy-delta results.

## Migration sequence

1. **Planner parity trial.** Capture the current baseline and add the stdlib worker's `analyze` operation plus a one-way Go adapter. Opt in for comparison on `plan` and run differential tests. Go supplies the public output. This is the first proposed PR.
2. **Claim-aware scheduler parity.** Route `next` through a single `evaluate` operation with replay and temporary-repo tests. Keep Go's worktree checks and use the same scheduler result in `run`, `skip` and actions. Resolve the contradictory-snapshot contract before promoting this path.
3. **Scoring experiment.** Compare the corrected area edges and alternate schedules against the baseline offline. Use NetworkX only if an approved independent reference provides enough value. Review measured schedule quality and runtime before adopting a candidate.
4. **Policy adoption.** Amend the authoritative spec and approval records, then enable the chosen policy for approved new runs. Promote Python as the default only after parity, startup and real-use gates pass. Retain the legacy path for old approvals.

Python itself is approved. The open decisions are the performance acceptance criterion, runtime packaging, and an authoritative scoring policy. The baseline checks below passed on `c91dc16`. Python migration tests are proposed acceptance tests.

```text
gofmt -l .               (no output)
go vet ./...             (no output)
go test -race -cover ./...
ok  github.com/0xEl1yahu/mellifera/cmd/mellifera   coverage: 92.6%
ok  github.com/0xEl1yahu/mellifera/internal/graph  coverage: 98.5%
ok  github.com/0xEl1yahu/mellifera/internal/render coverage: 98.8%
ok  github.com/0xEl1yahu/mellifera/internal/work   coverage: 86.8%
```
