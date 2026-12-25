# Verified waves in Rattle and AnTT

T1 to T6 are all proved. `check.sh` accepts them, and the program is built from the same proved source.

## What is proved

The theorems are the contracts of three functions in `waves/src/lib.rt`. The definitions are in `waves/specs/Lib.antt`
(`Valid` at line 43, `Stuck` at 47, `Fits` at 57, `Prompt` at 67).

| | Contract in `waves/src/lib.rt` | Main lemma |
|---|---|---|
| T1 sound | `check`, `ensures sound`, line 94 | `sound`, `waves/proofs/Checker.antt:225` |
| T2 complete | `check`, `ensures complete`, line 95 | `puts` and `complete`, `Checker.antt:247` and `:255` |
| T3 terminates | `#![total]`, line 4. No step limit is used. | `fewer`, `Scheduler.antt:310`, answers the loop's goal at `Lib.antt:128` |
| T4 right | `schedule`, `ensures right`, line 173 | `next-wave` and `finished`, `Scheduler.antt:116` and `:198` |
| T5 honest | `schedule`, `ensures honest`, line 174 | `is-stuck` and `nothing-due`, `Scheduler.antt:269` and `:317` |
| T6 no pointless waiting | `schedule`, `ensures prompt`, line 175 | `no-waiting`, `Scheduler.antt:210`, from `next-wave` |

`schedule` requires `Fits` (P is a permutation of the tasks, and E and C stay below n). The program calls `fits` first
and prints `bad` if it says no. `fits` is proved exact too (lines 214 and 215), and the build proves that `main` only
calls `schedule` when `Fits` holds.

**How the proofs meet the code.** The small loops are proved equal to pure functions in `waves/specs/Model.antt`, by the
default tactic and one-line invariants in `waves/proofs/Invariants.antt`. AnTT lemmas then prove those functions right.
The outer loop of `schedule` has no pure twin: its invariant is the record `Going` (`Scheduler.antt`). The contracts of
`check`, `fits` and `schedule` don't mention the model.

**How the definitions are written.**
- `wave W a` is the empty wave past the end of W, and "t is in W[a]" is membership in it, so such an `a` is always a real wave.
- "Permutation" is the `Perm` of AnTT's own library, and `Mem` its membership.
- S is a list, and may in principle repeat a task. Nothing in `Stuck` depends on that.
- "Already due in wave j" (T6) is: each d that t depends on is in some wave before j.

## What is not proved

- Reading and printing (`cli/src/main.rt`, in the Rust dialect): proved free of undefined behaviour only. Malformed input
  panics, with exit status 132 and not a message on standard output.
- That `Waves` answers equal the shipped Rust version's order of tasks within a wave. T6 pins down most of the greedy
  rule, but the exact order was only tested.
- Time and memory. "Total" also leaves out running out of stack or heap.
- The critical path, which is out of scope.

## What is trusted

No axiom, `proved = False`, `unproved`, unsafe block, raw-memory clause or foreign function is used, and the build prints
no axioms. What remains is Rattle's own base (`docs/THREAT_MODEL.md`): AnTT's kernel, elaborator and cache; the front end that
turns source into MIR; the definitions of the logic; its models of x86-64 and Linux; the `rattle` executable; and
Bazel. Rattle's authors say that the front end has known open bugs. Here also:

- The image is a community build (`rattle-tools`), not Anthropic's.
- The proofs of the standard library and logic come from the image's prebuilt cache. `check.sh --clean` rechecks ours, not those.
- Rosetta or QEMU runs the x86-64 checker and program.

## Size

Lines without blanks and comments:

| Part | Lines |
|---|---|
| Verified functions, `waves/src/lib.rt`, with contracts | 205 |
| Reading and printing, `cli/src/main.rt` | 90 |
| Definitions, `waves/specs/Lib.antt` | 43 |
| Pure model, `waves/specs/Model.antt` | 49 |
| Proofs, `waves/proofs/` and `cli/proofs/`, with about 160 lines of imports | 1350 |

## Timeline (23 December 2026, GMT)

| | |
|---|---|
| 14:24 | Start: brief and documentation |
| 14:26 | First proved example, 50 s cold, then 5 s |
| 14:31 | The checker's loops equal the model |
| 14:35 | T1 and T2 (full build at 14:36) |
| 14:40 | T3, T4, T5 and T6, together, since they share one invariant |
| 14:42 | Program built with all proofs, 173 of 173 cases pass |

The times of T1 to T6 are of the first `.dev` run that accepted them. The first full build that covered T3 to T6 was the one at 14:42.

## Failed attempts

About 17 of some 30 checks failed. Three only listed the goals still to prove. The rest were syntax, imports, missing
implicit arguments or tuple shapes. No lemma turned out false, and no definition or contract was changed to get a pass.

## Checking that the proofs bite

Five bugs planted in `lib.rt` were all refused: `>` for `>=` in the order test, one direction of a clash
dropped, the wave number not advanced, a stuck plan returned as finished, and an off-by-one bound. So was V3 without the
word "different".

## Working on it

`docker exec rattle-trial bazel run //waves:waves.dev` rechecks what changed in about 5 seconds and prints open goals. It gives no
verdict: `check.sh` does, in about 10 seconds after an edit and 35 to 105 with `--clean`.

## What was awkward

- Bazel's disk cache outlives `bazel clean`, so a "clean" check at first reran nothing. The `no-cache` tags fix that.
- `Mem` is a truncated type, so a proof can take a witness out of it only into a proposition. `find` in `Scheduler.antt` searches for it instead.
- A tuple type is flat, a lambda or tuple often needs a typed `let`, and ordinary words (`open`, `as`, `yes`) may be reserved or taken.
- Nothing can be run natively on this Mac: each check and each run goes through `docker exec`.
- Pleasant: errors name the import or the text to write, and the default tactic closed nearly every loop, bounds and overflow goal.
