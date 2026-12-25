# Lean and Bend: results of the controlled trial

Run on 23 December 2026, following `docs/superpowers/plans/2026-12-23-lean-bend-sandboxed-trial.md` (revision 2).
Only runs made after the freeze count. There is no combined score and no overall winner: that choice is Eli's.

**Every pass mark was met, by both tools.** Zero bad schedules were accepted, with the second test (D1) included.

| Frozen | Rust | Lean | Bend |
|---|---|---|---|
| **Commit** | `b28b4a6`, as reported, not verified | `840a360` (local only) | `23fcc7d` (local only) |
| **Version** | rustc `20ddd01716a8` | 4.37.1 | 2.0.41 |
| **Program SHA-256** | `21571d00ba788e28…` | `d628473cc4f4f0bc…` | `c5c0049b38de83f3…` |

Manifest: `.worktrees/results/trial/manifest.json`, SHA-256 `38011a6e3e011667…`, 71 entries. It was checked around
every step from the second freeze on, and never changed. Lean and Bend rebuild byte for byte from their commits.

## 1. Formal guarantees

| | Lean | Bend |
|---|---|---|
| T1 to T6 rechecked from source, in the sandbox | 6 of 6 | 6 of 6 |
| Planted bugs rejected | 4 of 4 | 4 of 4 |
| Harmless change accepted | yes | yes |
| Shortcuts found (`sorry`, `@unsafe`, extra axioms) | none | none |
| Who checks the proof | Lean's kernel, plus nanoda, a separate kernel | Bend's own kernel |
| What it also rests on | Lean's three standard axioms | the translation from Bend to that kernel, which has no proof |

These are guarantees about the Lean and Bend source. They say nothing about Rust.

## 2. Empirical correctness

| Test | Cases | Rust | Lean | Bend |
|---|---|---|---|---|
| Waves match the expected answer | 3,911 plans | all | all | all |
| Loops reported | 77 plans | all | all | all |
| Held-back files as generated | 799 | not applicable | all | all |
| Malformed text refused | 1,429 | not applicable | all | all |
| Bad JSON refused | 80 | all | not applicable | not applicable |
| Repeat runs identical | 39,706 in total | 7,988 | 15,859 | 15,859 |

**False acceptances** (a bad schedule accepted), 200 cases for each class. Lean and Bend gave the same results:

| Class | Checker alone | With the second test |
|---|---|---|
| Missing task | 0 | 0 |
| Duplicate task | 0 | 0 |
| Cyclic dependencies | 0 | 0 |
| Dependency order broken | 0 | 0 |
| Overlapping areas | 0 | 0 |
| Empty wave | 0 | 0 |
| Unjustified delay | **200** | 0 |

The 200 are by design: a needless delay doesn't break the proved definition of a valid plan. **The checker alone
does not meet the zero limit. The second test is what meets it, and it isn't proved.**

**False rejections** (a good schedule refused): 0 of 941, for both tools. Rust makes schedules but doesn't check
them, so it has no figure here. It reported the loop in all 200 cyclic cases.

**Boundaries, each tested alone:**

| Boundary | Result |
|---|---|
| Input conversion | Path rules: 66 of 66 golden cases, and 990 of 990 path pairs match the Rust worker. All 3,988 cases survive the round trip, as JSON and as numbers |
| JSON parsing (Rust) | 80 of 80 bad requests refused; 4 of 4 good ones planned |
| Output | 5 of 5 shapes read back correctly, up to 5,000 waves |
| Launching from Go | 160 of 160 existing Go tests and subtests pass with the frozen worker. For Lean and Bend: normal, refused, missing and 5.9 MB inputs behave correctly; the launcher also reports a crash and a hang |

## 3. Planner quality

100 blind prompts, one planner model (`sonnet`), $3.09. The planner had no tools and an empty folder. Plans were
hashed before any answer was opened.

- Mellifera accepted 100 of 100 plans. Lean and Bend accepted its waves for all 100, with both tests.
- 47 of 100 plans matched the published answer exactly.
- Average match on steps: 0.90. Average match on order: 0.74 (1.00 is perfect).

Only 2 of the 100 plans had shared areas, so this says little about clashes. These scores are about the planner,
not Rust, Lean or Bend.

## 4. Operational performance

Milliseconds, median / p95, started from Go in the sandbox. About 6 ms of each figure is launch cost.

| Plan | Tasks | Rust | Lean | Bend |
|---|---|---|---|---|
| Random, some clashes | 100 | 6.6 / 7.3 | 6.9 / 8.2 | 6.5 / 7.3 |
| Random, some clashes | 1,200 | 9.2 / 10.3 | 7.3 / 8.4 | 40.8 / 42.8 |
| Random, some clashes | 5,000 | 21.4 / 22.3 | 9.1 / 10.4 | 623 / 631 |
| No dependencies | 5,000 | 13.8 / 15.0 | 7.4 / 8.5 | 436 / 443 |
| Chain | 1,200 | 29.3 / 30.6 | 10.7 / 11.8 | 54.3 / 57.1 |
| Chain | 5,000 | 393 / 412 | 79.5 / 83.2 | 869 / 877 |
| Every task clashes | 100 | 6.6 / 7.8 | 7.8 / 9.0 | 12.6 / 13.9 |
| Every task clashes | 1,200 | 26.1 / 27.5 | 2,090 / 2,134 * | 12,714 / 13,402 * |
| Real workflow, middle | 428 | 8.1 / 9.1 | 7.1 / 8.2 | 11.8 / 12.9 |
| Real workflow, largest | 9,805 | 125 / 130 | 10.1 / 11.3 | 2,978 / 3,007 * |

\* 30 runs instead of 100, so p95 is rough. At 10 tasks or fewer, all three take 6 to 7 ms. The full table,
with every size, is in `.worktrees/results/trial/logs/9.log`.

**This isn't a like-for-like race.** Rust also computes priorities, links, warnings and the critical path, and
reads JSON. On "every task clashes", Rust gets one shared area name while Lean and Bend get all 719,400 pairs.

| | Rust | Lean | Bend |
|---|---|---|---|
| Peak memory, 1,200 random tasks | 5.4 MB | 4.2 MB | 2.6 MB |
| Peak memory, worst case measured | 241 MB (chain, 5,000) | 88 MB (all clash) | 231 MB (all clash) |
| Proof check from scratch, median / p95 | none | 3.20 / 3.26 s | 0.32 / 0.33 s |
| Proof check after an edit | none | 3.19 / 3.24 s | 0.32 / 0.33 s |
| Peak memory, proof check | none | 1,376 MB | 155 MB |

- **Launch cost:** 1.5 ms from Go for a program that does nothing, or 5.8 ms inside the sandbox.
- **Bend's kernel:** its proof times assume its kernel is already built. Rebuilding it and checking takes 10.7 s
  (3 runs, not sandboxed).

## What is still unproved

- That the Rust worker is correct, or that its binary came from `b28b4a6`.
- The second test, which is what catches unjustified delays.
- Converting plans, reading and printing, JSON, and launching from Go.
- That compiled programs match their source.
- The priority order, order within a wave, warnings and fingerprints.
- `next`, claims, landing and everything else that runs work.
- The critical path: out of scope until Eli rules on it.
- Speed and memory limits, measured only on this Mac.
- That the definitions say what Eli means.

## What changed along the way

1. **Before the freeze:** both readers were fixed to refuse malformed input (D2), and Lean's `check.sh` was fixed
   to run in the sandbox. The test scripts were also dry-run, on some of the same cases later used in the trial.
2. **Frozen twice.** The first official run of steps 4 to 6 exposed two faults in the test scripts: one misread a
   blank expected answer, and one had a 10-second limit that isn't in the plan, which Bend exceeded. The limit is
   now 60 seconds, as in step 9. Steps 4 to 6 were rerun in full. Tools, proofs and data didn't change,
   so steps 2 and 3 stand from the first freeze (`manifest-1.json`).
3. **Step 9 was run twice.** The Mac slept during the first run, so it was set aside and rerun with the Mac kept
   awake. The medians differ by 2% at most. The sleep log shows it slept only between the three parts of the rerun.
4. **Case count:** 3,988, against 3,947 in the exploratory run, because cases are now normalized first and include
   the held-back set. 34 dataset records were skipped as unclear (27 TaskBench, 7 WorFBench).
5. **Not fresh data:** the held-back and public cases were not new to the tools, since earlier exploratory runs had
   used them. The bad schedules were made for this trial.

**Not checked:** Rust's own unit tests (no Rust toolchain here), Bend with more than one thread, any other
computer, and Mellifera's full `scripts/check.sh`, which also needs Rust.
