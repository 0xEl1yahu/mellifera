# Verified waves in Bend 2.0.41

## Proved

All by `check.sh`, which uses `--verdict`. Definitions: `spec.bend` (Valid :87, Stuck :92,
NoWaste :108). Program functions: `code.bend` (check :63, schedule :230).

| | Theorem | Where |
|---|---|---|
| T1 | check says yes => Valid | `proof.bend:546` |
| T2 | Valid => check says yes | `proof.bend:564` |
| T3 | schedule never returns `Limit` (out of steps), on any input | `proof.bend:1551` |
| T4 | schedule returns `Waves{W}` => Valid(n, E, C, W) | `proof.bend:1638` |
| T5 | schedule returns `Jam{S}` => Stuck(n, E, S) | `proof.bend:1667` |
| T6 | no pointless waiting, for whatever waves schedule returns | `proof.bend:2109` |
| extra | input meeting the brief's assumptions never gets `Bad` | `proof.bend:1693` |

T3 has two halves: Bend's termination check says schedule always returns; the law says the step
limit (the number of tasks) is never what stops it.

T4-T6 need no hypotheses about P, E or C, because schedule tests the brief's assumptions itself and
answers `Bad` (printed as `bad`). The extra law shows `Bad` is never given to good input.

## Encoding choices to compare with the brief

- "Permutation" (V1) is "every number occurs equally often in both lists". This is the standard
  equivalent; the equivalence itself is not proved here.
- `mem`, `memp`, `nth`, `count`, `joined` are small functions in `spec.bend`, shared by the checker
  and the definitions. `examples.bend` pins them, and the whole program, on concrete cases.
- Numbers are `Nat`. A set S is a list.
- T6's "comes before t in P" is "P = xs ++ [u] ++ ys with t in ys".

## Trusted, not proved

- The BendTT kernel's Lean proof (shipped with Bend, not re-examined here), Lean 4.34, and the
  compiled kernel cached in `~/.bend/bendtt`. `check.sh` uses that cache; it does not rebuild it.
- The translation from Bend to the kernel's language. Bend's guide says it has no proof. I read
  the translated statement of T4 only.
- Bend's compiler, runtime and clang. Compiled `Nat` compares in constant time, so it is a machine
  number, not the unary number in the proofs. Behaviour above 2^48 was not tested.
- `main.bend`: parsing and printing, using Base's own file effects on `/dev/stdin`. No custom C.
  It answers `bad` to anything but digits and white space, and to too few or too many numbers.

No `@unsafe`, holes, open laws or foreign code in `spec`, `code`, `proof` or `examples`.

## Tests

- Shared cases: 173/173. Fresh cases from `gen.py` (seed 777, count 1500): 3929/3929.
- Best of 3, n = 1200, whole process: chain 0.08 s to schedule, 0.05 s to check; no edges 0.05 / 0.04;
  random 0.06 / 0.07; 60,000 clash pairs 1.19 / 0.67; about 180,000 clash pairs 3.49 / 1.78.
  Cost grows with n x (edges + clashes). `left` repeats the fitting test `wave` made, to keep the
  proofs simple; merging the two would save scheduling time.
- `check.sh`: about 0.4 s with the kernel already built.
- Breaking things on purpose made `--verdict` fail each time: five changes to the scheduler, V2
  reversed in the spec, T4 left unproved, and a lemma marked `@unsafe`.

## Size (lines, without blanks and comments)

- Program: `code.bend` 181 checker and scheduler, `main.bend` 101 reading and printing.
- Statements: `spec.bend` 70, plus 53 lines of `law` in `proof.bend`.
- Proof: about 1,700 in `proof.bend` (242 defs). `examples.bend` 56.

## Timeline (23 Dec 2026, GMT, from `date`)

| Time | |
|---|---|
| 14:24:31 | start |
| 14:30:56 | T1 and T2 pass, first with the default check, then `--verdict` |
| 14:35:06 | T3, T4, T5 pass the default check |
| 14:37:04 | T3, T4, T5 pass `--verdict` |
| 14:37:08 | T6 passes the default check |
| 14:37:30 | T6 passes `--verdict` |

Failed attempts: 7 checker runs on proof text were rejected (4 on the order part of T1/T2, 2 on
T4/T5, 1 on T6), plus 1 on `main.bend`. All were about annotations or where a match may sit. No
theorem or definition was weakened to get through.

## Awkward

- `match` works only on parameters and pattern variables, not on computed values or lambda
  parameters. Every case split goes through a helper (`either`, `pairelim`, `exelim`).
- A hypothesis that is a function ("for every x ...") can be used once. Completeness proofs had to
  be arranged so each branch uses it once (`and_by`). Boolean facts can be reused, so most of the
  proof is written as `test == True`.
- No tactics, search or arithmetic solver, and no inference: `and_l(a, b, h)` needs a and b spelled
  out, so terms are long and repeat themselves. Hard to read later.
- Marking the last part of a destructured pair as reusable (`+x`) fails with an error that points
  into Base, not at the line.
- Good: checks take a fraction of a second, and errors print the exact expected and observed terms.
