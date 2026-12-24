# Proof checking for Mellifera: all results

23 and 24 December 2026, Rust worker at `b28b4a6`, on one Mac (M5 Pro, 18 cores, 48 GB). Mellifera's own code was not
changed. This page collects every result; the detail is in the reports listed at the end.

**Status: a separate agent has reviewed the pilot. No verdict changed, and its corrections are included. The other sections
were not part of that review.**

## Where things stand

| Question | Answer |
|---|---|
| **Is the Rust worker wrong anywhere?** | One known mismatch with the spec: the critical path. There is also a gap the spec doesn't settle, about stray spaces in paths |
| **Best tool for checking plans** | Lean: fast on one core, and the shorter proof |
| **Is Bend worth using on agents' functions?** | Not on this evidence: it found nothing ordinary tests didn't |
| **Kani** | Got no result: every check ran out of time |
| **Rattle** | Works in Docker, but heavy, and can't take the existing Rust as it is |
| **Best next step** | Turn the approved rules into ordinary tests |

## 1. Research, and testing today's Rust (23 December)

A simple brute-force version was compared with the Rust worker on small random plans:

| Checked | Plans | Failures |
|---|---:|---:|
| Order, blocks, leads-to, priority, waves | 5,000 | 0 |
| `next` decisions | 3,004 | 0 |
| Loop reports | 4,000 | 0 |
| Critical path, against the spec's wording | 5,000 | **76** |

**The critical-path mismatch is still open.** `docs/SPEC.md:131` counts every task in a wave that shares an area. The code
counts only those already placed. It was kept out of every trial until Eli rules on it.

**Stray spaces in paths (found on 24 December):** ` internal/api`, with a space in front, passes validation but doesn't
conflict with `internal/api`. Two tasks using the same folder could then run side by side. The spec doesn't say whether
to trim, so the pilot's rules kept today's behaviour.

## 2. Setting up the three tools (23 December)

| | Lean 4.37.1 | Bend 2.0.41 | Rattle (Docker) |
|---|---|---|---|
| Install time | 70 s | 48 s | 181 s |
| Disk | 3.3 GB | 2.8 GB, mostly Lean | 12.1 GB |
| Check all proofs from scratch | 3.2 s | 0.3 s | 59 s |
| Proved all six wave rules | Yes | Yes | Yes |
| Rejected 4 planted bugs | 4 of 4 | 4 of 4 | 4 of 4 |
| Kept as | `proof/lean`, `840a360` | `proof/bend`, `23fcc7d` | Uncommitted, in its worktree |

Bend's time assumes its kernel is already built; with that, it takes 10.7 s. Rattle was left out of the later trials.

## 3. Controlled trial: Lean and Bend on whole plans (23 December)

Both tools met every pass mark.

| Test | Cases | Rust | Lean | Bend |
|---|---:|---|---|---|
| Waves match the expected answer | 3,911 | All | All | All |
| Loops reported | 77 | All | All | All |
| Malformed text refused | 1,429 | n/a | All | All |
| Good schedules accepted | 941 | n/a | All | All |
| Bad schedules rejected, checker alone | 1,400 | n/a | 1,200 | 1,200 |
| Bad schedules rejected, with a second test | 1,400 | n/a | All | All |

**The known gap:** the proved checkers accept all 200 plans that delay a task for no reason. The second test catches them,
but it isn't proved.

**Planner quality:** from 100 blind prompts, Mellifera accepted 100 of 100 plans, and 47 matched the published answer
exactly. That cost $3.09.

## 4. Speed of checking a finished plan (23 December)

Median milliseconds over 15 sandboxed runs, one core. About 6 ms of each is launch time.

| Plan | Tasks | Lean | Bend |
|---|---:|---:|---:|
| Chain | 100 | 7.2 | 7.1 |
| Chain | 1,200 | 8.1 | 34.7 |
| Chain | 5,000 | 9.1 | 497.3 |
| No dependencies | 100 | 7.3 | 7.1 |
| No dependencies | 1,200 | 8.0 | 25.5 |
| No dependencies | 5,000 | 7.9 | 333.1 |
| Random, some clashes | 100 | 7.5 | 7.3 |
| Random, some clashes | 1,200 | 7.6 | 44.0 |
| Random, some clashes | 5,000 | 8.9 | 685.6 |
| Every task clashes | 100 | 7.7 | 10.1 |
| Every task clashes | 1,200 | 67.3 | 7,079.2 |
| Real workflow | 428 | 7.3 | 12.5 |
| Real workflow | 9,805 | 10.5 | 2,851.9 |

Bend is slow on big plans because our version searches lists from the start each time, while Lean's uses a lookup table.
That is how our checker was written, not a limit of Bend.

### Bend on more cores

The proved checker takes the same time on 1 or 18 cores, because it never asks for parallel work. A throwaway version
that splits the three slow checks does speed up. Medians of 3 runs (Lean: 9), without the sandbox:

| Bend cores | 5,000 random tasks | Real workflow, 9,805 | 1,200 that all clash |
|---|---:|---:|---:|
| 1 | 682 ms | 2,865 ms | 7,260 ms |
| 2 | 354 ms | 1,470 ms | 3,811 ms |
| 4 | 191 ms | 766 ms | 2,083 ms |
| 6 | 139 ms | 537 ms | 1,468 ms |
| 8 | 113 ms | 402 ms | 1,182 ms |
| 12 | 88 ms | 304 ms | 1,083 ms |
| 18 | 70 ms | 216 ms | 998 ms |
| **Lean, 1 core** | **4 ms** | **6 ms** | **65 ms** |

It gave the same answers as the proved checker on all 2,341 schedules tried. **The parallel version isn't proved.** The
GPU, and a Bend version with a lookup table, were not tested.

## 5. Two-layer pilot: Bend on agents' functions (24 December)

Eight versions of two Rust functions: two originals, two harmless refactors and four with a planted bug.

| Method | Bugs caught | Correct versions accepted |
|---|---|---|
| A. Prove a Bend copy, then compare it with the Rust | 4 of 4 | 4 of 4 |
| B. Run a proved Bend checker on the Rust's output | 4 of 4 | 4 of 4 |
| C. Kani on the Rust itself | 0 of 4 | 0 of 4: all 24 checks ran out of time |
| D. Ordinary tests against the approved rules | 4 of 4 | 4 of 4 |

- **Same verdicts on 1,145 held-back inputs.** Model spending was $17.06 of the $20 limit.
- **One pass mark was missed:** I corrected two laws and the prover script after the freeze. Without that, method A
  would probably have accepted none of the four correct versions, and method B only two. This is inferred, not rerun.
- **Small sample:** catching four of four bugs still allows a true miss rate of about 50%.
- **The gate held:** it passed all 44 of its own tests, and refused 12 more attacks by the reviewer. Accepting a
  proof took 1 to 6 s, using at most 93 MB.
- **The worker's existing tests also catch all four bugs,** but fail one harmless refactor of loop detection.

### Every version tested

"Wrong" is how many of the Rust's answers broke the approved rules.

| Version | Function | What was changed | Wrong, main | Wrong, held back |
|---|---|---|---:|---:|
| `ve5e57e` | F2 loops | Original | 0 of 4,898 | 0 of 147 |
| `v3bc332` | F2 loops | Harmless refactor | 0 of 4,898 | 0 of 147 |
| `vb3a20c` | F2 loops | Misses a task that depends on itself | 194 of 4,898 | 5 of 147 |
| `vc4cbf9` | F2 loops | Only looks when nothing is ready at the start | 1,334 of 4,898 | 21 of 147 |
| `vf8d799` | F3 areas | Original | 0 of 29,888 | 0 of 998 |
| `v6107ff` | F3 areas | Harmless refactor | 0 of 29,888 | 0 of 998 |
| `vb6664b` | F3 areas | Only notices a containing folder if it came first | 6,580 of 29,888 | 95 of 998 |
| `vc9020b` | F3 areas | Only English letters ignore case | 277 of 29,888 | 125 of 998 |

### Every model run

| Run | Outcome | Rounds | Cost | Model time |
|---|---|---:|---:|---:|
| B, F2 checker, first run | Unknown: every reply was cut off | 6 | $3.75 | 1,391 s |
| B, F2 checker, fresh run | Proved | 3 | $1.65 | 360 s |
| B, F3 checker | Proved | 2 | $1.15 | 261 s |
| A, `ve5e57e` | Proved | 2 | $1.68 | 503 s |
| A, `v3bc332` | Proved | 4 | $3.89 | 1,007 s |
| A, `vb3a20c` | Counterexample: task 0 depends on itself | 1 | $0.19 | 4 s |
| A, `vc4cbf9` | Counterexample: tasks 1 and 2 depend on each other | 1 | $0.19 | 4 s |
| A, `vb6664b` | Counterexample: `a/b` and `a` | 1 | $0.21 | 7 s |
| A, `vf8d799`, first run | Unknown: my law was too wide | 1 | $0.22 | 12 s |
| A, `vf8d799`, fresh run | Proved | 2 | $1.34 | 314 s |
| A, `v6107ff`, first run | Unknown: my law was too wide | 1 | $0.22 | 8 s |
| A, `v6107ff`, fresh run | Proved | 3 | $2.13 | 516 s |
| A, `vc9020b`, first run | Unknown: my law was too wide | 1 | $0.22 | 10 s |
| A, `vc9020b`, fresh run | Counterexample: `É` and `é` | 1 | $0.22 | 7 s |
| Test call | | 1 | $0.01 | 2 s |

### Every Kani check

Four versions each, stopped at 10 minutes. None finished, and none found a counterexample.

| Function | Largest input allowed | Loop limit | Result |
|---|---|---:|---|
| F2 | 1 task | 6 | 4 of 4 incomplete |
| F2 | 2 tasks, any links | 8 | 4 of 4 incomplete |
| F2 | 3 tasks, any links | 12 | 4 of 4 incomplete |
| F3 | One path each, up to 1 folder | 6 | 4 of 4 incomplete |
| F3 | One path each, up to 2 folders | 8 | 4 of 4 incomplete |
| F3 | One letter from A, B, C, É, Я | 6 | 4 of 4 incomplete |

## What none of this proves

- That the Rust worker itself is correct. The proofs cover Lean and Bend code; tests connect them to the Rust.
- That a plan never delays a task without reason.
- The critical path, `next`, claims, landing, or reading and writing JSON.
- Speed on any other computer.

## Decisions waiting for Eli

1. Whether to stop the Bend work here. Recommended: yes.
2. Whether to add the approved rules as ordinary tests, as a small separate slice. Recommended: yes.
3. The critical path: follow the spec, or change it to match the code. Recommended: follow the spec.
4. Whether Mellifera should trim or refuse stray spaces in paths.
5. Whether to prove the missing "no pointless waiting" check in Lean.
6. How to publish the nine Rust commits, which exist only on this Mac.

## Where the detail is

| | Where |
|---|---|
| Pilot write-up, and changes after the freeze | `proofs/two-layer/RESULTS.md`, `AMENDMENTS.md` |
| Pilot evidence: verdicts, proofs, spending | `proofs/two-layer/results/` |
| Pilot plan | `docs/superpowers/plans/2026-12-24-two-layer-verification.md` |
| Controlled trial, in full | Main checkout, not committed: `reports/Lean and Bend sandboxed trial.md` |
| Research | Main checkout, not committed: `reports/Rattle Lean and Bend for Mellifera.md` |
| Raw trial logs | `.worktrees/results/`, not committed |
