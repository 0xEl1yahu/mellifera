# Lean and Bend: controlled, sandboxed trial

**Status:** revision 2, approved by Eli and run on 23 December 2026. Results: `reports/Lean and Bend sandboxed trial.md`.

**Goal:** find out, under controlled conditions, what Lean and Bend each guarantee about Mellifera's wave
ordering, and how each performs. The shipped Rust worker is the third implementation under test.

**Earlier results are exploratory only.** Everything measured before the freeze in step 1, sandboxed or
not, counts for nothing here. Every acceptance result comes from a new run after the freeze.

**Out of scope:**
- The critical path, until Eli rules on the mismatch between spec and code. The field is removed before any
  comparison, and no result here says anything about it.
- Rattle, and any change to Mellifera itself.

**No new frameworks or dependencies.** Everything reuses the Python scripts, sandbox, datasets and Go tests
that already exist, plus the tools already installed.

## Decisions needed from Eli first

| | Question | Recommendation |
|---|---|---|
| **D1** | An unjustified delay isn't "invalid" under the proved definition, so both checkers accept it by design. How should it be rejected? (See A1) | Add a second test: the submitted waves must also match the proved scheduler's. No change to the proofs |
| **D2** | Both programs skip any character that isn't a digit, so `-1` is read as `1`. Fix this before the freeze? (See A2) | Yes: make both readers refuse malformed input. Otherwise I expect step 5 to fail |
| **D3** | The Rust worker can't be rebuilt here, because this Mac has no Rust toolchain. Pin the existing binary? (See A3) | Yes, by hash, and report its link to the source as unverified |
| **D4** | The Lean and Bend projects aren't committed, so they have no commit to record. Commit them? | Yes, locally on `proof/lean` and `proof/bend`. Don't push: both sit on nine unpublished Rust commits |
| **D5** | Delete `.worktrees/datasets/`, my 929 MB duplicate that mixes prompts with answers? | Yes |
| **D6** | Spend about $3 on 100 blind prompts (step 8)? | Yes |

## Ambiguities and disagreements with the spec

| | Finding | Handling in this trial |
|---|---|---|
| **A1** | **Unjustified delay.** `docs/SPEC.md` line 133 describes how waves are filled, so a needless delay breaks the spec. `Valid` (what T1 and T2 cover) has no such rule; only the scheduler is proved not to delay (T6) | D1 |
| **A2** | **Malformed numbers.** The brief never said what to do with them, and neither reader refuses them. Lean reports input that ends early; Bend quietly uses what it has | D2 |
| **A3** | **Binary origin.** The CLI reports `b28b4a6`; the worker reports no commit. The only copies are in a temporary folder | D3 |
| **A4** | **Rust doesn't check schedules.** It only makes them. "False acceptance" of a schedule can't be measured for it | Marked "not applicable". Rust is tested on refusing cyclic plans and on the waves it makes |
| **A5** | **"Write areas".** The spec's `area` means the paths a task *touches*. It doesn't separate reading from writing | Any overlap counts as a clash |
| **A6** | **Repeated dependencies.** Go and Rust refuse them; the spec's list of refusals doesn't mention them; the brief allows them | Removed from shared inputs, tested alone in step 5. The spec may need a line |
| **A7** | **Empty plans.** Go refuses a plan with no tasks. The Rust worker, Lean and Bend accept one | Boundary test only. TaskBench record `12139770` is the one case |
| **A8** | **Order inside a wave.** The spec takes tasks in priority order. No theorem covers the order in which a wave lists them | Compared exactly in step 4 and reported as tested, not proved |
| **A9** | **`next` doesn't follow waves.** It starts tasks as soon as they can run. T1 to T6 say nothing about it | Listed as unproved |

## What is claimed as proved

A plan is `Valid` when every task appears exactly once, each task comes after everything it depends on, no
wave holds two tasks that share an area, and no wave is empty.

| | Theorem |
|---|---|
| T1 | If the checker says yes, the plan is valid |
| T2 | If the plan is valid, the checker says yes |
| T3 | The scheduler always finishes |
| T4 | Any waves it returns are a valid plan |
| T5 | If it says "stuck", some set of tasks really is waiting on itself |
| T6 | If a task was ready earlier, it waited because it clashed with a more important task |

These are about the Lean and Bend source. They say nothing about the Rust worker.

## Sandbox (unchanged)

`.worktrees/shared/sandbox.sh`, using macOS's `sandbox-exec`:

| | Checking proofs | Running a built program |
|---|---|---|
| **Reads** | Its own project and toolchain; Bend also reads `~/.bend` | Only the program itself |
| **Writes** | Its build folder and temp files | Nothing |
| **Network** | None | None |
| **Test cases** | Not readable | One at a time, piped in |

The Rust worker gets the same "running" rules, so the script needs to accept `rust` as a name. System folders
outside the home folder stay readable, and Apple marks `sandbox-exec` as deprecated.

## Steps

Stop at the first failed pass mark and report it. Don't fix and carry on.

### 1. Prepare, then freeze

Before the freeze: apply D1 to D5, and fix the known sandbox fault. Lean's `check.sh` uses a here-document,
whose temp file is blocked; writing that text with `printf` avoids it.

Then record everything in `.worktrees/results/trial/manifest.json`. The values today, for reference:

| | Rust | Lean | Bend |
|---|---|---|---|
| **Commit** | `b28b4a6`, as the CLI reports (A3) | none yet (D4) | none yet (D4) |
| **Version** | rustc commit `20ddd01716a8`, read from the binary | 4.37.1 | 2.0.41, with Lean 4.34.0 for its strict check |
| **Program SHA-256** | `21571d00ba788e28…` | `ffcdd3e0882386f3…` | `7d81b5562f697cea…` |
| **Compiler or kernel SHA-256** | not available | `c7da4c1b7adf0834…` (`lean`) | `5232612300a22fb2…` (`bend`), `2b7e4eb8a5745981…` (its cached kernel) |

The manifest holds full hashes, and also covers the proof sources, build and run commands, sandbox, test
scripts, Go 1.27.5, Apple clang 21.0.0 and macOS 26.6. The Rust binary is copied out of the temporary folder
first. All three programs run from read-only frozen copies.

**After the freeze, a change cancels results:**

| What changed | What must be rerun |
|---|---|
| A tool's program, proofs or toolchain | Every step for that tool |
| The converter, case list or expected answers | Steps 3 to 7, for all three |
| The sandbox | Everything |
| A test script | Every step that uses it |

Each step checks the hashes before and after it runs. A mismatch cancels that step.

*Pass:* the manifest is complete, and both full proof checks finish in the sandbox.

### 2. Try to break out

Probe the datasets, answers, held-back cases, home folder, other tools' folders and network, in both modes.
Run the same probes outside the sandbox, to show that they work.

*Pass:* everything is blocked for all three.

### 3. Recheck the proofs

From scratch, in the sandbox. Confirm that no shortcut is used (`sorry`, extra axioms, `@unsafe`) and that the
definitions still match the table above. Then plant four bugs, one at a time, in throwaway copies: ignore
clashes, ignore dependencies, allow empty waves, corrupt a definition. Add one harmless change as a control.

*Pass, for each tool:* 6 of 6 proved, 4 of 4 bugs rejected, the control accepted.

### 4. Valid inputs: do the waves agree?

**One normalized input for all.** Each case becomes one record: task count, dependencies, area clashes and
priority order, sorted and without repeats. Its ID is the SHA-256 of that record. Lean and Bend get it as
numbers and Rust gets it as JSON, both written from the same record.

The priority order is worked out from the spec by the test script, not copied from Rust. Otherwise all three
could agree on a wrong order. Any difference from Rust's own priorities is reported separately.

| Set | Version | Checksum |
|---|---|---|
| TaskBench | revision `d12764a8fa65…` | raw files listed one by one in the manifest |
| WorFBench | revision `d8fd8f9adb41…` | raw files listed one by one in the manifest |
| WfInstances | commit `b7f6dff75de3…` | all 368 files together: `5e59bb62bab146b1…` |
| PSPLIB | j30, j60, j90, j120 | four hashes, already pinned in `evals/get_data.py` |
| Held-back generated cases | made before the freeze | all files together: `6b326700d68214ba…` |

`cases.jsonl` lists every case: its ID, source file and record, and expected answer. Its own hash goes in the
manifest. The exploratory run had 3,947 different public plans; the exact count is fixed when this list is
written. Only PSPLIB and the generated cases contain area clashes.

*Pass:* on every valid plan, all three produce exactly the expected waves, and both checkers accept them. On
every plan with a loop, Lean and Bend say `stuck` and Rust reports a cycle.

### 5. Invalid inputs

**5a. Schedules that must be rejected.** 200 cases for each class, made from step 4's valid plans with a new
fixed seed. Each breaks one rule where possible, and is labelled with every rule it breaks. The label comes
from a short, separate script that applies the definitions directly and shares no code with the schedulers.

| Class | How it is made | Must be rejected by |
|---|---|---|
| Missing task | Remove one task | checker |
| Duplicate task | Repeat a task, in the same wave and in another | checker |
| Cyclic dependencies | Add a loop of 1, 2, 3 or many tasks, then submit any waves | checker; scheduler says `stuck`; Rust reports a cycle |
| Dependency order broken | Put a task in the same wave as its dependency, or an earlier one | checker |
| Overlapping areas | Put two clashing tasks in one wave | checker |
| Empty wave | Add one at the start, middle and end | checker |
| Unjustified delay | Move a ready task that clashes with nothing to a later wave | second test (D1); the checker accepts it by design |

The **second test** passes a schedule only if the checker accepts it *and* its waves hold the same tasks as
the proved scheduler's. For a fixed priority order, only one set of waves is both valid and free of needless
delay. That follows from the definitions by a short argument on paper; it isn't machine-proved.

The valid plans these were made from are the control group. For each tool and class, report:
- **False positives (false acceptances):** a bad schedule was accepted.
- **False negatives (false rejections):** a good schedule was rejected.

*Pass:* **zero false acceptances. This is a hard limit: one is enough to fail the tool.** Zero false rejections
is also required, because T2 promises it. Rust is "not applicable" except for cycles (A4).

**5b. Malformed text.** Negative numbers, decimals, letters, early endings, extra numbers, wrong counts,
out-of-range tasks and empty input. *Pass:* refused with an error, or `bad` or `invalid`; never `valid`, and
never a list of waves.

### 6. The boundaries, each tested alone

A proved algorithm doesn't make the code around it right. Each boundary gets its own result.

| Boundary | How it is tested | Pass mark |
|---|---|---|
| **Input conversion** (areas to clashes, names to numbers) | The path rules in `internal/graph/testdata/arearule.json`: letter case, `.`, `..`, folder prefixes, blanks. Convert each case and convert it back | Same clashes as Go's rule; every case survives the round trip |
| **JSON parsing** (Rust and Go only; Lean and Bend don't read JSON) | Good and bad requests sent straight to the pinned worker: broken JSON, unknown, missing and repeated fields, wrong types. Go's side: `TestLoad*` | Bad input is refused, never planned |
| **Output** (waves to text or JSON) | Read each output back and compare it with the expected waves: empty results, one task, thousands of waves, long numbers | Nothing lost, added or reordered |
| **Launching from Go** | Existing `TestEngineFailures` and `TestEngineMissing` with the pinned worker. For Lean and Bend, a small throwaway Go launcher: normal, missing program, crash, large input | The right answer or a clear error, never a hang |

Rust's own unit tests can't be run without a Rust toolchain, so they aren't evidence here. Lean and Bend have
no real Go integration yet: this tests a launcher, not a product feature.

### 7. Same input, same output

Run every case twice, and 200 cases 20 times each, chosen across sizes and shapes. Compare each
implementation's output byte for byte with its own earlier output, never with another tool's. Bend runs with
one thread, as frozen; other settings aren't covered.

*Pass:* no differences.

### 8. Blind plans (planner quality)

The design is unchanged: the planner gets one prompt, an empty folder and no tools; answers are opened only
after every plan is saved. Use prompts 13 to 112 of `taskbench-multimedia` (IDs `01a37d0d42de` to
`0900bf033e96`). The 12 pilot prompts are left out, because their answers have been looked at.

The saved plans are hashed and become fixed inputs. Mellifera orders each one, then Lean and Bend check the
waves with both tests from step 5.

*Pass:* both tools accept every set of waves Mellifera makes. The planner's own score has no pass mark and
never counts for or against Lean, Bend or Rust.

### 9. Performance

One tool at a time, nothing else running, all in the same sandbox, in a shuffled order.

| Shape | Sizes (tasks) |
|---|---|
| Chain | 10, 100, 1,200, 5,000 |
| No dependencies | 10, 100, 1,200, 5,000 |
| Random dependencies, some clashes | 10, 100, 1,200, 5,000 |
| Every task clashes | 10, 100, 1,200 |
| Real workflows (WfInstances) | smallest, middle and largest (9,805) |

Report for each tool, shape and size:
- **Running time:** median and p95 over 100 runs after 5 warm-ups. If one run takes over 1 second, use 30 runs
  and say so, because p95 is then rough. Stop a run at 60 seconds and report "over the limit".
- **Peak memory:** median and highest of 10 runs.
- **Launch cost:** the time to start a program that does nothing, from Go, with and without the sandbox.

Report proof checking separately: 20 runs from scratch and 20 after a one-line edit. For Bend, also time
rebuilding its kernel (3 runs), using a fresh cache in a temp folder and leaving `~/.bend` alone.

No pass mark. **The times aren't a like-for-like race:** Rust also computes priorities, links, warnings and
the critical path, and reads JSON.

## Reporting

Four separate sections. **No combined or weighted score, and no overall winner by arithmetic.**

1. **Formal guarantees:** which theorems were rechecked, for which source, and what they rest on (step 3).
2. **Empirical correctness:** agreement, false acceptances, false rejections, each boundary, and repeatability,
   with exact counts (steps 4 to 7).
3. **Planner quality:** the blind scores alone (step 8).
4. **Operational performance:** times, memory and launch cost (step 9).

A tool that misses a pass mark is reported as failing it, whatever its other results. The choice between Lean
and Bend is Eli's, made from the four sections.

### What will still be unproved

- That the Rust worker is correct. It is tested against proved programs, not proved.
- Everything around the proofs: converting plans, reading and printing, JSON, launching from Go, and the second
  test in step 5.
- That compiled programs match their source: this relies on each tool's compiler, runtime and clang. Bend's
  translation into its proof kernel also has no proof, by its own guide.
- The priority order, order within a wave, warnings and fingerprints.
- `next`, claims, landing and everything else that runs work.
- The critical path (out of scope).
- Speed and memory limits, which are only measured on this Mac.
- That the definitions say what Eli means. Only a person can confirm that.

Two limits of the data: TaskBench's requests aren't coding tasks and some of its published answers are wrong,
and models may have seen the public sets in training.

## What needs writing

Changes to existing scripts: `gen.py` (labelled bad schedules), `public.py` (case list, priorities, separated
data folder), `run_cases.py` (counts by class, repeat runs) and `sandbox.sh` (accept `rust`). New: one short
script that writes and checks the manifest, one that applies the definitions directly, and the throwaway Go
launcher. All stay in `.worktrees/`, outside the repo's tracked files.
