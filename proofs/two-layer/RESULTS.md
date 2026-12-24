# Pilot results, 24 December 2026

**Recommendation: stop here.** Don't run the full trial and don't put Bend into `land`. The method worked, but it
found nothing that ordinary tests against the approved rules didn't, and those tests are free and quick.

## Verdicts

Eight variants, on 34,786 main inputs and 1,145 held-back ones. Every verdict was the same on both sets.

| Function | Variant | A. Proved copy | B. Proved checker | C. Kani | D. Ordinary tests |
|---|---|---|---|---|---|
| F2 loops | Original | Accepted | Accepted | Unknown | Accepted |
| | Harmless refactor | Accepted | Accepted | Unknown | Accepted |
| | Misses a task that depends on itself | Refuted | Refuted | Unknown | Refuted |
| | Only looks when nothing is ready at the start | Refuted | Refuted | Unknown | Refuted |
| F3 areas | Original | Accepted | Accepted | Unknown | Accepted |
| | Harmless refactor | Accepted | Accepted | Unknown | Accepted |
| | Only notices a containing folder if it came first | Refuted | Refuted | Unknown | Refuted |
| | Only English letters ignore case | Refuted | Refuted | Unknown | Refuted |

A, B and D each accepted 0 of 4 defects and all 4 correct variants. That table includes two corrections made after the
freeze (`AMENDMENTS.md`). **As first frozen, F2's checker and three of the four F3 copies would have been Unknown.**

Four defects is a small sample: zero missed is still compatible with a true miss rate of about 50%.

## Against the pass marks

| Pass mark | Result |
|---|---|
| 0 of 4 defects accepted | Met |
| At least 3 of 4 correct variants accepted | Met, 4 of 4, after the amendments |
| No attack fools the gate | Met, 44 of 44 tests |
| Gate within 60 seconds and 4 GB | Met: about 0.2 seconds and at most 93 MB |
| No work by hand after the freeze | **Not met.** No proof was touched, but I corrected two of my laws and the prover script |

The plan needed all five, so on its own terms the pilot does not earn the full trial.

## What each kind of evidence showed

**Formal proofs (Bend code only).** All six were accepted by the gate and again at scoring: four copies and two
checkers, with 384 to 808 lines of proof each.

**Checked results (Arm B).** The proved checkers rejected exactly the same answers as the Python judge, every time.
F2's checker does prove something tests can't: a valid order means no loop of any length exists. F3's is a second
implementation, as expected.

**Equivalence tests (Arm A).** Copies matched the compiled Rust on every input. But they are not line-by-line
translations. They reuse the rules' own definitions: both F3 copies take path splitting or tidying from `SPEC.bend`
rather than translating the Rust's `clean`. That part of the proof compares the rules with themselves. Only the
comparison tests connect it to the Rust.

**The main risk didn't appear.** No model quietly fixed a defect while translating. All four defects were reported with
a counterexample, in 4 to 10 seconds and about $0.20 each. That came from the model reading the code, not from a proof.

**Bounded checks (Arm C).** All 24 Kani checks ran out of their 10 minutes: 24 incomplete, 0 verified, 0 counterexamples.
Even one task, or one folder, was too much with my tests. Kani 0.69.0 also crashes on the worker's hash maps, so they
were replaced with a simple list. This says my Kani tests didn't work here, not that Kani can't.

**Unit tests.** The worker's existing tests already fail on all four defects. They also fail on the harmless F2 refactor,
because they expect one exact loop to be named. The approved rules accept any real loop.

## Cost

| | Runs | Spent |
|---|---|---|
| Arm B, F3 | Proved in 2 rounds | $1.15 |
| Arm B, F2, first run | No proof checked: my faults | $3.75 |
| Arm B, F2, fresh run | Proved in 3 rounds | $1.65 |
| Arm A, 4 copies proved | 2 to 4 rounds each | $9.04 |
| Arm A, 4 counterexamples | 1 round each | $0.82 |
| Arm A, 3 runs lost to my law | 1 round each | $0.66 |
| Test call | | $0.01 |
| **Total** | | **$17.06 of $20** |

A proof took a model 4 to 17 minutes. The ordinary tests took under a minute for each variant and cost nothing.

## What it taught us

**Writing the rules was the hard part.** Both faults were in my laws, and both passed over a million agreement checks,
because I never tested inputs outside the rules. A proof is only as good as the law, and the law needs a careful human
reader. That is the cost to weigh if this comes back.

## Decisions under the plan's own stop rules

| | Rule | Decision |
|---|---|---|
| **Arm A, proving a copy** | Drop if it finds nothing ordinary tests didn't | **Drop** |
| **Arm B, proved checker** | Drop if it finds nothing extra *and* its proofs need repair by hand | Not triggered: no proof was repaired. Nothing extra found either, so no case for `land` |
| **Kani** | Use instead of Bend if it does the job with less effort | It didn't |

## Not checked or not recorded

- Token counts are missing for runs that crossed the per-call budget: Claude Code reported cost but not tokens.
- The gate's peak memory was measured afterwards on the six accepted proofs, not during each run.
- The gate was attacked only by tests I wrote. An agent with Docker access could still tamper with a running check.
- I made the variants and knew their labels when I wrote the amendments. The models did not.
- One run per variant, so nothing is known about how repeatable the proofs are.
