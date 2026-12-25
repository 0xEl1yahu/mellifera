# Verified waves in Lean 4.37.1

T1 to T6 are proved in full, about the same `check` and `schedule` the program runs.

| | Says | Where |
|---|---|---|
| T1 | check says yes => Valid | CheckProof.lean:210 |
| T2 | Valid => check says yes | CheckProof.lean:214 |
| T3 | the loop ends within (tasks left + 1) steps, from any state | ScheduleProof.lean:472 |
| T4 | schedule returns W => Valid | ScheduleProof.lean:487 |
| T5 | schedule returns stuck => some S is Stuck | ScheduleProof.lean:491 |
| T6 | no pointless waiting | ScheduleProof.lean:495 |
| extra | schedule says `bad` exactly when the input breaks the brief's assumptions | ScheduleProof.lean:445 |

The definitions to compare with the brief are all in Spec.lean (43 lines).

## Encoding choices

- A set S is a list; only its members matter. "Before in P" is by position in the list.
- The assumptions on P, E and C are checked at run time (`bad`), so T4 to T6 need no hypotheses.
- T3: Lean won't accept a function unless it terminates on every input, so this is already
  forced when `loop` is defined (Waves.lean:74). A theorem can't say that directly, so T3 states
  a bound: a copy of the loop with a step limit never hits it and gives the same answer.

## Trusted

- Spec.lean says what the brief means.
- Lean's kernel, and its three standard axioms: propext, Classical.choice, Quot.sound. nanoda,
  a second kernel in Rust, checks the same proofs. Both must be wrong for a false proof to pass.
- For the program: Lean's compiler and runtime (arrays, big numbers), clang, and the unproved
  reading and printing in Main.lean. The proofs are about the Lean source, not the machine code.

## Not proved

- Speed. That the output is the greedy rule itself: T4 and T6 are strong but don't say that
  tasks inside a wave come out in P's order. The shared cases do test that.
- Anything about the shipped Rust scheduler.

## check.sh

Compiles every file from source with warnings as errors (so `sorry` fails), prints and checks the
axioms, replays the proofs in Lean's kernel, then runs nanoda over the theorems and everything
they rest on. `--full` also re-checks Lean's own library from nothing. Tried on altered copies: it
failed on a `sorry`, on an added axiom, and on `<` changed to `<=` in the due test.
`--clean` removes the built program too, so run build.sh after it.

## Size (lines, with blanks and comments)

- Program: Waves.lean 94 (13 of them the termination proof), Main.lean 60.
- Statements: Spec.lean 43, plus the theorem statements.
- Proof: CheckProof.lean 215, ScheduleProof.lean 497. Audit.lean 15.

## Timeline (23 Dec 2026, from `date`)

- 14:24:32 start
- 14:26:06 program built, 173/173 shared cases
- 14:26:59 T1 and T2
- 14:28:42 T3, T4, T5 and T6 (one file, first clean compile)
- 14:32:28 check.sh, altered copies, extra cases and timings done

Failed proof attempts: 6 compiles with errors (3 for T1/T2, 3 for T3 to T6), plus one for the
definitions.

## Awkward about Lean

- An unknown name in a statement is silently treated as a new variable (`autoImplicit`), so one
  mistyped or clashing name gave a page of misleading errors. `Inv` clashed with a library name.
- `split` and `simp` were unpredictable on nested matches; naming the case by hand fixed it.
- Core lemma names change: `if_pos` and `if_neg` are now deprecated.
- `leanchecker --help` printed nothing and was still running after two minutes, so it was stopped.
- leanexport and nanoda_bin are in the toolchain but not on elan's PATH; check.sh uses full paths.
