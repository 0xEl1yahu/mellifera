# Evidence index for independent review

26 December 2026. This page lists what was tested, how, what happened and where the raw evidence is. Nothing was rerun to
write it, and no acceptance rule was changed. The Rust worker under test is commit `b28b4a6`.

**Start here if you doubt the results:** [weaknesses in the method](#weaknesses-in-the-method) and
[corrections to earlier reports](#corrections-to-earlier-reports).

## Three kinds of result

Don't mix these up. Each experiment below carries one of these labels.

| Label | Meaning |
|---|---|
| **Exploratory, no sandbox** | Tried by hand or script, with full access to the Mac. Nothing was frozen first |
| **Exploratory, sandboxed** | Ran in the macOS sandbox or Docker, but with no frozen plan or pass marks |
| **Controlled, sandboxed** | Inputs, programs and pass marks were frozen and hashed first, then run in a sandbox without network access |

In the pilot, proofs, comparisons and Kani ran in Docker with no network. The model calls did not: they need the
network, and ran as `claude -p` with no tools.

## Experiments

### E1. Today's Rust against a brute-force version: exploratory, no sandbox

- **Why:** to find bugs before choosing a proof tool.
- **How:** random plans of 1 to 7 tasks, each compared with a simple, slow Python version.
- **Passed:** order, links, priority and waves (5,000 plans), `next` (3,004), loop reports (4,000).
- **Failed:** the critical path differs from the spec's wording on **76 of 5,000** plans. Still open.
- **Evidence:** `research_notes/Rattle Lean and Bend for Mellifera/check_rust.py`, and
  `reports/Rattle Lean and Bend for Mellifera.md`. The raw output wasn't saved, only the totals.

### E2. The same wave rules proved in Lean, Bend and Rattle: exploratory

- **Why:** to see which tool suits Mellifera.
- **How:** six rules (T1 to T6) proved in each tool, then four bugs planted in each to see if the proofs break.
- **Passed:** all six proved in all three. All four planted bugs were rejected by all three.
- **Sandbox:** `trial-logs/mut-*.log` and `pub-*.log` had none. `trial-logs/sbx-*.log` were sandboxed. Rattle ran in Docker.
- **Evidence:** `proofs/lean/`, `proofs/bend/`, `proofs/rattle/` (each has a `NOTES.md`), `proofs/evidence/trial-logs/*.log`,
  with planted bugs in `mutants.sh`, `mutate.sh` and `rattle_mut.sh`.

### E3. Lean and Bend on whole plans: controlled, sandboxed

- **Why:** to test the proved checkers and schedulers against Rust on many real and generated plans.
- **How:** 3,988 cases, 1,400 bad schedules in seven classes, 1,429 malformed inputs, 39,706 repeat runs.
- **Passed:** every pass mark, **but only with a second, unproved test.**
- **Failed on its own:** the proved checkers accepted all 200 schedules that delay a task for no reason.
- **Irregularities:** frozen twice, because of faults in the test scripts. The speed step was run twice, because the Mac slept.
- **Evidence:** `reports/Lean and Bend sandboxed trial.md`; raw logs in `proofs/evidence/trial-logs/trial/logs/` (numbered by step);
  raw timings and memory in `trial-logs/trial/perf/`; hashes in `trial-logs/trial/manifest.json` and `manifest-1.json`.

### E4. Speed of checking a finished plan: exploratory, sandboxed

- **Why:** E3 timed scheduling and checking together.
- **How:** E3's frozen programs, 15 runs for each of 13 plans.
- **Result:** Lean 7 to 67 ms, Bend 7 to 7,079 ms.
- **Evidence:** `proofs/evidence/multicore/check-timings.json` (every run, with memory), and `cp.py`.

### E5. Bend on several cores: exploratory

- **How:** the proved checker on 1 to 18 threads (sandboxed), then a throwaway parallel version (**no sandbox, not proved**).
- **Result:** the proved checker gained nothing. The parallel version was 7 to 13 times faster on 18 threads, but still slower
  than Lean on one. It matched the proved checker on 2,341 of 2,341 schedules, including the 200 both wrongly accept.
- **Evidence:** `proofs/evidence/multicore/`, and `proofs/evidence/recovered/multicore-*.txt`.

### E6. Blind planning on public requests

- **Why:** to see how good plans are when the planner sees only the request.
- **How:** one model (`sonnet`) with no tools, in an empty folder. Two small pilots (12 and 6 plans) were **exploratory**; the run
  of 100 was step 8 of the controlled trial. The macOS sandbox did not wrap the model calls.
- **Result:** Mellifera accepted 100 of 100. 47 matched the published answer exactly. Step match 0.90, order match 0.74. $3.09.
- **Inconclusive:** only 2 of the 100 plans had shared areas, so this says almost nothing about conflicts.
- **Evidence:** `evals/`, every draft in `proofs/evidence/blind-planning/`, scores in
  `trial-logs/trial/logs/8-score.log` and `recovered/blind-planning-*.txt`.

### E7. Two-layer pilot on Rust functions: controlled, sandboxed, amended twice

- **Why:** to see if Bend can catch bugs in functions agents write.
- **How:** two functions, four versions of each: original, harmless refactor, obvious bug, subtle bug. Four methods: **A** prove a
  Bend copy, **B** run a proved Bend checker on the Rust's answers, **C** Kani, **D** ordinary tests with a Python judge.
- **Evidence:** everything in `proofs/two-layer/`. Read `RESULTS.md`, `AMENDMENTS.md` and `rules.md` first.

"Wrong" is how many answers the Python judge rejected, on main and then held-back inputs.

| Version | What it is | Judge: wrong | A | B | C | Worker's own tests |
|---|---|---|---|---|---|---|
| `ve5e57e` | F2 original | 0 of 4,898; 0 of 147 | Accepted | Accepted | No result | Pass |
| `v3bc332` | F2 harmless refactor | 0; 0 | Accepted | Accepted | No result | **Fail** (false alarm) |
| `vb3a20c` | F2 obvious bug | 194; 5 | Refuted | Refuted | No result | Fail |
| `vc4cbf9` | F2 subtle bug | 1,334; 21 | Refuted | Refuted | No result | Fail |
| `vf8d799` | F3 original | 0 of 29,888; 0 of 998 | Accepted | Accepted | No result | Pass |
| `v6107ff` | F3 harmless refactor | 0; 0 | Accepted | Accepted | No result | Pass |
| `vb6664b` | F3 obvious bug | 6,580; 95 | Refuted | Refuted | No result | Fail |
| `vc9020b` | F3 subtle bug | 277; 125 | Refuted | Refuted | No result | Fail |

**Lean was not run on these eight versions.** Lean's results are in E2 to E4 only.

**Failures inside the pilot, all kept:**

| What failed | Where |
|---|---|
| Arm B's first F2 run: six replies cut off, $3.75, no proof checked | `evidence/pilot-runs/B-F2/` |
| Three Arm A F3 runs answered a question my law got wrong | `evidence/pilot-runs/A-F3-{v6107ff,vc9020b,vf8d799}/` |
| Proofs refused by Bend before a later round passed | `gate.txt` in each round's folder |
| All 24 Kani checks ran out of their 10 minutes | `evidence/pilot-runs/kani/` |
| Kani 0.69.0's compiler crashed on code using std's `HashMap` | `evidence/recovered/variant-choice-and-kani-compiler-crash.txt` |
| Kani reported "FAILED" when only its loop limit was too small | `evidence/recovered/spec-agreement-and-kani-unwinding.txt` |
| One pass mark, "no work by hand after the freeze" | `proofs/two-layer/RESULTS.md` |

## Proved, tested or neither

| Claim | Status |
|---|---|
| The Lean, Bend and Rattle wave checkers accept exactly the valid plans, as each defines "valid" | **Proved** in each tool |
| Their schedulers give valid plans, report loops honestly and don't delay tasks needlessly | **Proved** in each tool |
| If F2's checker accepts an order, the plan has no loop | **Proved** in Bend |
| Four Bend copies and the F3 checker follow the approved rules | **Proved** in Bend, given the laws' stated assumptions |
| The Rust worker matches any of that code | **Tested only** |
| The Rust worker is correct | **Not proved** |
| The compiled Lean or Bend programs match their source | **Not proved** |
| The second test for needless delays | **Not proved** |
| Anything about Kani's bounds | **No result** |

## What the evidence supports, and what it doesn't

| Supported | Not supported |
|---|---|
| Lean's checker is faster than *our* Bend checker | Lean is faster than Bend in general |
| Ordinary tests caught the same four bugs as Bend | Ordinary tests are as good as proofs in general |
| Models found these four bugs by reading the code | Bend proofs found those bugs |
| Kani didn't finish with these tests and limits | Kani can't check this code |
| Today's Rust passed every test but the critical path | Today's Rust is correct |

## Weaknesses in the method

1. **One author.** The same Claude session wrote the rules, laws, judge, bugs, prompts, gate and scoring. The "independent" Python
   judge is separate code, not a separate mind: a shared misunderstanding would pass everywhere. Eli approved the rules.
2. **Changes after seeing results.** Both amendments came after some results were known, and I knew the labels. The three reruns were
   chosen because their counterexample began with `/`, but no second set of versions was tested.
3. **The amendments decided the outcome.** Without them, Arm A would probably have accepted none of the four correct versions, and Arm B
   only two. This is inferred, not rerun.
4. **Tiny sample.** Four bugs, two functions, one run each. Zero of four missed still allows a true miss rate of about 50%.
5. **Copies lean on the rules.** The Bend copies reuse definitions from the laws, so part of each proof compares the rules with
   themselves. F2's checker simply calls the rules' own definitions.
6. **Crashes inflate one score.** For `vc4cbf9`, 1,018 of 1,334 rejections were crashes, not decisions by the proved checker.
7. **A scoring hole.** Short output without an error would have counted as correct. A reviewer found none was short. Not fixed.
8. **The reviewer wasn't independent either:** another Claude agent, started by the same session. It covered only the pilot.
9. **Not fresh data.** Earlier exploratory runs had already used E3's public and held-back cases.
10. **Possible training exposure.** The public planning sets are old enough for the model to have seen them.
11. **One Mac.** All speed and memory figures come from it.

## Gaps in the raw evidence

- **Tokens:** recorded for 9 of the 30 model calls. When a call hit its budget, Claude Code gave the cost but no tokens.
- **Kani logs:** each keeps only its last 200,000 characters, so the start is missing. `evidence/kani-setup/` has the complete logs of four earlier 100-second tries.
- **Per-input answers:** the pilot saved totals and one example per version, not every answer. The inputs and code can recreate them.
- **Proof transcripts:** the first prompt and every reply are saved, but not the model's private reasoning, nor each follow-up prompt.
  Follow-ups were built by `prove.py` from the saved reply and the gate's message.
- **Recovered outputs:** `evidence/recovered/` was copied word for word from the session log, because no file was saved then. Some
  outputs had been shortened by the command that made them. The command is included.
- **No raw output** was saved for E1.

## Data: what is here and what isn't

| Data | Published | How to recreate or check it |
|---|---|---|
| Public datasets, 972 MB | No | `evals/get_data.py`; hashes in `trial-logs/dataset-files.sha256` and `trial-logs/trial/manifest.json` |
| E3's 3,988 cases and 1,400 bad schedules | No: 20 MB, built from those datasets, one of which states no licence | `trial-logs/trial/trial.py`; hashes in the manifest |
| E3's 799 held-back files | No | `trial-harness/gen.py`; hash in the manifest |
| Pilot small and large inputs | No | `two-layer/inputs.py` and `two-layer/results/seed`; hashes in `two-layer/manifest.json` |
| Pilot held-back inputs | No file, but **no longer secret** | The published seed recreates them |
| Published answers to the planning requests | No | `evals/get_data.py` downloads them |
| Compiled programs, tools, Docker images | No | Versions, hashes and image IDs in both manifests, and `two-layer/Dockerfile` |

**Blindness:** every blind run here is finished, and the labels were opened on 24 December. The full trial never started. If it
ever runs, it needs new versions and a new seed, because this pilot's are public.

## Corrections to earlier reports

The reports are left as written. These points replace what they say:

- `proofs/two-layer/RESULTS.md` says the log of Kani's hash-map crash wasn't kept. An excerpt has since been recovered (see above).
- `RESULTS.md` doesn't mention that the Kani logs are cut to their last 200,000 characters.
- `docs/verification-results.md` calls section 4's timings sandboxed. They were, but were not part of the controlled trial.

## Open questions

1. The critical path: spec and code disagree (`docs/SPEC.md:131`, `internal/graph/rust/src/analyze.rs`). Kept out of every trial.
2. A path with a stray leading space passes validation but doesn't conflict with the same path without it.
3. Whether a proved "no pointless waiting" check is worth adding in Lean.
