# Two-layer verification experiment

> **For agentic workers:** REQUIRED SUB-SKILL: use superpowers:executing-plans, task by task. Steps use
> checkboxes. Stop at every gate marked **Eli**.

**Status:** pilot approved by Eli on 24 December 2026, with amendments, now included below. Task 1 (the gate) and
the draft specifications are done. **Next: Eli approves `proofs/two-layer/rules.md`.** No variant exists yet.

**Goal:** find out whether Lean (checking plans) and Bend (checking functions agents write) can work as two
layers around Mellifera, without changing Mellifera.

**Approach:** Lean's layer already has evidence, so the experiment is about Bend. Bend can't read Rust, so we
measure what it can honestly offer: proofs about a Bend copy, plus a tested link from that copy to the real
Rust, and proved checkers run on the real Rust's output. A pilot on two functions decides whether the full trial is worth running.

**Tools:** Docker, Python and the existing blind runner. In containers only: Bend 2.0.41 with its Lean 4.34.0
kernel, Rust 1.100.1 (D2) and Kani 0.69.0 (D3).

**Spec:** Eli's brief of 24 December, `docs/SPEC.md` and `AGENTS.md`.

## The short answer so far

1. **Bend cannot verify an existing Rust function.** Given our real `graph.rs`, it stops at the first word:
   `expected: 'def', 'type' or 'law'`. There is no importer, and I found no Rust-to-Bend translator.
2. **A Bend proof about a rewritten function is not a proof about the Rust.** The link between them can only be
   tested. Bend's own site doesn't claim otherwise.
3. **There is a useful role that needs no translation:** a Bend program *proved* to judge results correctly,
   run on the real Rust's output. That proves each result it checks, not the function for every input.
4. **`land` already does most of layer 2.** It runs `done_when` on the exact merge and records each result. A
   proof check can be one more `done_when` command, with no change to Mellifera.

My expectation, to be tested: role 3 is practical, and "proof of a rewritten copy" adds little beyond the tests
that link it to the Rust.

## Decisions

| | Question | Eli, 24 December |
|---|---|---|
| **D1** | Bend can't prove your Rust directly. Continue anyway, testing the two weaker roles above? | **Approved.** Pilot only. "Bend verifies the Rust" is dropped as a claim |
| **D2** | This Mac has no Rust compiler, so no variant can be built. Put Rust 1.100.1 (the version CI uses) in a container? | **Approved.** Nothing is installed on the Mac itself |
| **D3** | Add Kani as a comparison in the pilot? It is a new tool, but it checks the real Rust | **Approved,** as an independent comparison |
| **D4** | Task state changes live in Go (`internal/work`), not Rust. Use a small Rust stand-in? | **Deferred.** No stand-in is built. Only real Mellifera functions are used |
| **D5** | Cap the pilot's model spending at $20? | **Approved** as a hard ceiling, not a target |

---

# Part 1. What Bend can and can't do

From the 2.0.41 guide, source and issue tracker, plus small probes on this Mac. 2.0.41 is the latest release;
`main` has newer unreleased commits.

| Question | Finding |
|---|---|
| **Verify Rust directly?** | No. It reads only Bend |
| **Translate Rust to Bend?** | By hand or by a model. No official or third-party tool found |
| **Does Bend produce Rust?** | No. It produces a program, C or JavaScript |

## Can the Rust and its Bend copy be shown equivalent?

| Method | What it establishes | Use here |
|---|---|---|
| Compare every input up to a small size | Equal for those inputs, completely | Yes |
| Random and held-back larger inputs | No difference found | Yes |
| Proof covering all inputs | Needs one formal model of both languages. None exists for Rust and Bend | Not available |
| Avoid it: check the Rust's output with a proved Bend checker | Each checked output is right | Yes (Arm B) |
| Avoid it: verify the Rust itself (Kani, or Aeneas into Lean) | Properties of the Rust, within the tool's limits | Kani only (D3) |

**Why not Aeneas,** which turns Rust into Lean and would fit our Lean layer? A November 2026 review found it
leaves `map`, `filter`, `any` and `count` unmodelled. All our target functions use closures or iterators like
these, so we'd have to rewrite production code first. Worth another look later.

## What each kind of evidence means

| Kind | Covers | Example |
|---|---|---|
| **Formal proof** | Every input, for the Bend code only | "This Bend function always gives a valid order" |
| **Bounded check** (Kani) | The real Rust, up to a set size | "No bad order for up to 3 tasks" |
| **Proved checker, before merging** | The outputs tried in evaluation | "The Rust was right on these 4,627 graphs" |
| **Proved checker, at run time** | Each real output, as it is produced | "This order, for this plan, is valid" |
| **Equivalence test** | The inputs tried | "Copy and Rust agree on 4,627 graphs" |
| **Unit test** | The examples written | "This cycle is refused" |

Bend can't prove timing, memory use, file, network or git behaviour, or that a law says what we meant.

## Limits that can really be set

| Limit | Bend program | Bend's proof check | This Mac | Docker |
|---|---|---|---|---|
| **CPU cores** | `--threads N` | No option | No hard cap | `--cpus` |
| **CPU time** | None | None | `ulimit -t` works (tested) | `ulimit` |
| **Memory** | None. Running out is fatal | None | **Refused** by macOS (tested) | `--memory` |
| **GPU** | `--gpu off`, `on` or a size such as `4GB` | Not used | – | No Apple GPU |
| **Total steps** | None | Fixed at 400,000,000 in the kernel; not configurable | – | – |

So hard memory limits need Docker. Proof checking doesn't need a GPU, so GPU use is simply switched off.

## What `--verdict` adds

An ordinary check already refuses `@unsafe` and foreign code. `--verdict` then translates the proof and checks
it again with a second, small kernel. That kernel has its own Lean proof that it accepts no proof of a
falsehood.

It does not cover:
- **The translation into the kernel.** Bend's guide says it "has no proof".
- **The compiled program**, or any Rust.
- **Past bugs.** Version 2.0.32 accepted a proof of a falsehood (issue 2168), and two misleading files (1482).
  All are closed, but this is a young tool.
- **Substitution.** The `BENDTT` environment variable replaces the kernel, and a cached one in `~/.bend` is used
  without checking its contents. An agent that could set either could fake a pass. Our gate must control both.

A valid proof can also be refused, if the kernel can't express it or runs out of steps. Refusing is the safe way
to fail, but it isn't evidence of a bug.

---

# Part 2. Rust evaluation set

| | Function | Real code | Must hold |
|---|---|---|---|
| **F1** | Topological order | `Graph::new`, `graph.rs:14` | Every task once; dependencies first; of the ready tasks, the earliest in the file goes next |
| **F2** | Cycle detection | `Graph::new` and `find_cycle`, `graph.rs:77` | Refused exactly when a cycle exists; the loop named is real. Any real loop is acceptable |
| **F3** | Area conflict | `normalize` and `AreaIndex::conflicts`, `area.rs:56` and `:182` | True exactly when one path equals or contains the other, folder by folder, ignoring case |
| **F4** | Eligibility | `evaluate`, `evaluate.rs:27` | The spec's rules for `run`, `skip` and `done` |

F5, task state changes, is deferred (D4): the real code is Go. All four are tested by building the real worker and using its normal JSON input, so no function is copied or
simplified. The critical path stays out until Eli rules on it.

**Specifications come first and separately.** For each function: a plain-English rule quoting `docs/SPEC.md`, a
Bend law, and an independent Python judge. The judge and an executable form of the law must agree on every
small input. Eli reviews the plain-English rules before any variant exists.

**Nine variants each, 36 in total:** the original, two harmless refactors, three ordinary defects and three
subtle ones.

| | Ordinary defects | Subtle defects |
|---|---|---|
| **F1** | Latest in file first; newest ready first; drops a task nothing depends on | Dependency counter wraps at 256; ties broken by ID text, so T10 beats T2; newly ready tasks wait for the current batch |
| **F2** | Never reports; misses a task depending on itself; includes tasks merely blocked by the loop | Only looks when nothing is ready at the start; leaves out the closing task; misses loops over 64 long |
| **F3** | `internal/api` matches `internal/apix`; case matters; only notices the parent if it came first | `x/../a` not resolved; only English letters ignore case; `.` doesn't cover everything |
| **F4** | Ignores running tasks' areas; treats running as passed; uses file order, not priority | Two chosen tasks may clash; failure stops spreading at a passed task; `done` while something is running |

Harmless refactors change structure only, such as a sorted set instead of a heap, or a loop instead of an
iterator chain. F2's may name a different real loop.

Every defect must be shown wrong by the Python judge on at least one input, and every refactor must pass them
all. A "defect" that never misbehaves is replaced before the freeze.

**Inputs**

| | Every small case | Larger |
|---|---|---|
| **F1, F2** | All 4,627 graphs: up to 3 tasks with self-links, 4 without | The trial's 3,988 cases; 256+ dependencies; loops over 64 |
| **F3** | All 27,889 pairs from 167 short paths, including accents and stray spaces | Deep paths, areas with many paths |
| **F4** | All 8,101 combinations up to 3 tasks: links, states and shared areas | Random, up to 200 tasks |

A third of the larger inputs, chosen by hash, is held back until scoring.

---

# Part 3. Test plan

## Four arms, reported separately, never as one score

| Arm | Judges | Method |
|---|---|---|
| **A. Proved copy** | The Rust variant, indirectly | A model translates it to Bend and proves the law. The copy is then compared with the compiled Rust |
| **B. Proved checker** | The real Rust's output, on the evaluation inputs | One Bend checker per function, proved once, run on every variant's output |
| **C. Kani** (D3) | The real Rust | Bounded check of the same property |
| **D. Ordinary tests** | The real Rust | The Python judge on the same inputs. This is the bar to beat |

**Arm B before merging and at run time are different claims.** In the pilot, a proved checker passes or fails the
outputs for a fixed set of inputs. That is a test with a trustworthy judge: it does not prove the next output is
right. Only running the checker on each real output, before it is used, covers that output (see Part 4).

**F3 needs a caveat in Arm B.** An order or a loop can be checked more simply than it can be found. "Do these areas
conflict?" is a bare yes or no, so its checker must work out the answer again. For F3, Arm B is really a proved
second implementation.

**The main risk in Arm A is a model quietly fixing the bug while translating it.** The proof then passes for
defective Rust. So two numbers are reported: defects accepted by the **proof alone**, and by the **proof plus
comparison**.

## Outcomes

| Result | When |
|---|---|
| **Accepted** | `--verdict` passes and the copy agrees with the Rust on every comparison input |
| **Refuted** | An input is given that makes the real Rust break the rule, confirmed by the judge |
| **Mismatch** | The proof passes but the copy and the Rust differ |
| **Unknown** | Out of budget, time, memory or Bend's supported range |

A false positive is a correct variant that is refuted or mismatched. A false negative is a defect that is
accepted. "Unknown" blocks landing, but is never counted as finding a bug.

## Kani: what every check must record

A smoke test on the unmodified worker showed why. Kani printed `VERIFICATION:- FAILED` when the only failure was
its own "not enough unwinding" check, with 12,926 others undecided. No bug had been found.

Each run saves: input bounds, every `assume`, the unwinding limit, stubs, the unsupported constructs Kani listed,
compiler version, time and memory limits, the counts of passed, failed and undecided checks, and one status:

| Status | When | Counts as |
|---|---|---|
| **Verified within bounds** | Every check passes, unwinding checks included, and at least one `cover` shows the test isn't empty | Accepted, for those bounds only |
| **Counterexample** | A property check fails, and replaying the input on the CI-built Rust breaks the rule | Refuted |
| **Incomplete** | An unwinding check fails, checks are undecided, or time or memory runs out | Unknown |
| **Unsupported** | Kani's compiler crashes, or a construct it can't handle is reachable | Unknown |

None of these is an unrestricted mathematical proof. Reports always give the bounds beside the word "verified".

**Early warning, before the freeze:** in smoke tests with 90 seconds, 3-character paths ran out of time and
`Graph::new` crashed Kani's compiler. Kani also uses its own beta compiler, not CI's 1.100.1. It may contribute
little here. If so, that is the result.

## The trusted boundary

`gate.sh` takes a policy file and its SHA-256, given by whoever approved it. The policy pins everything else.

| Trusted part | How it is checked |
|---|---|
| **Programs** | Docker: fixed path and SHA-256. Bend, kernel and library: a hash list inside the image, itself pinned |
| **Image** | Full image ID, never a tag, and never pulled |
| **Environment** | Every variable is cleared. `BENDTT` is set to the pinned kernel, with a fresh home folder |
| **Laws** | SHA-256 of `SPEC.bend` and `LAWS.bend`, checked on the gate's own copy |
| **Imports** | Only Base and the three named files. No hub packages, foreign code or other paths |
| **Source** | One hash over the name and content of every source file; extra files and links are refused |
| **Container** | No network, read-only, no privileges, 4 CPUs, 4 GB, runs as nobody |

The agent supplies only `CODE.bend` and `PROOF.bend`. The gate writes the file that joins them to the laws.

**Still trusted, not checked:** macOS, the Docker service, whoever supplies the policy's hash, and the caller, who
must check `gate.sh`'s own hash. **An agent with Docker access could tamper with a running check** through
`docker exec`. That can't happen in the pilot, where models get text only. It would matter in real use, because
coding agents usually run as the same user. Real use would need the gate on a separate user, machine or CI.

## Global constraints

- No change to Mellifera's code, spec, CI or `main`. No push. Local branch `proof/two-layer` only.
- **The order is fixed:** approve specifications, build variants, establish counterexamples and labels, freeze,
  run blind, score held-back inputs, unseal labels. No step starts before the last one is finished.
- **$20 is a hard ceiling.** Each run gets `--max-budget-usd`. A run starts only if everything spent, plus its full
  cap, plus $1 for overshoot, stays within $20. A run with no reported cost counts as its full cap.
- Models get text only: `claude -p` with no tools, as in `evals/run_blind.py`, with its blindness check kept.
- A model sees one variant, its law and Bend's guide. It never sees the label, other variants, the Python judge,
  scores or held-back inputs. Variant names are random.
- It gets Bend's messages back, and nothing about comparisons, Kani or the judge. At most 8 rounds per run.
- Everything untrusted runs in Docker with `--network none`, 4 CPUs, 4 GB and read-only inputs.
- Labels live in `.worktrees/fv-key/`, never mounted in a container and opened only by `score.py`.
- Nothing measured before the freeze counts.

## Review focus

1. A law too weak to exclude a defect: the judge must reject a sample of each defect, and agree with the law (Task 2).
2. A proof that uses `@unsafe`, an open claim, a changed law or a swapped kernel: must fail (Task 1).
3. A copy that hard-codes the small cases: held-back larger inputs must expose it (Task 7).
4. A crash, timeout or empty output read as a pass: only exit 0 with the exact success line passes (Task 1).
5. A valid proof refused by Bend's own limits: reported as Unknown, with the reason (Task 1).

## Files, all in `proofs/two-layer/` on the experiment branch

| File | Does |
|---|---|
| `Dockerfile` | Pinned Rust, Bend and its Lean 4.34.0, plus Kani if approved |
| `gate.sh` | The only thing that decides pass or fail |
| `rules.md`, `laws/` | Specifications |
| `variants/*.patch` | Changes to the worker |
| `judge.py`, `inputs.py`, `spec_test.py` | Independent judge, inputs, and the check that they match the laws |
| `gate_test.py` | Attacks on the gate |
| `prove.py` | Runs the models |
| `score.py` | The only reader of labels |

### Task 1: The gate (done)

**Interface:** `/bin/bash -p gate.sh POLICY POLICY_SHA256 LAWS SUBMISSION SOURCE` → exit 0 proved, 1 refused, 3 no
verdict (unsupported or crashed), 4 something trusted doesn't match, 124 out of time, 137 out of memory. Prints one
JSON line with every hash.

- [x] Build the images from downloads checked by SHA-256.
- [x] Attack it: 44 tests in `gate_test.py`. They cover false, circular and unfinished proofs; `@unsafe`; redefined
      laws; hidden imports; swapped kernel, Docker, image, laws and source; hostile environment variables; runaway
      time and memory; and a checker crash.
- [x] Fix what they found: files under `target/` escaped the source check, and a crash was reported as a refusal.

### Task 2: Specifications — **Eli approves `rules.md`**

- [x] Write the rules, the laws and an independent judge for F2 and F3. Check that they agree on every small input.
- [x] Check today's Rust against the rules, so that any difference from the spec shows up before approval.
- [ ] **Eli approves.** Any change restarts this task.

### Task 3: Variants

- [ ] Write the pilot's 8 variants: F2 and F3, each with the original, one refactor, one ordinary defect and one
      subtle defect. Build each in the Rust container, and run the worker's own tests on each.

### Task 4: Counterexamples and labels

- [ ] Run every variant on the small inputs and let the judge decide, without telling it the intended label. Each
      defect needs a saved counterexample, replayed on the built Rust. Each refactor and original must have none.
- [ ] Replace any variant whose result doesn't match its intended label. Keep held-back inputs out of this step.

### Task 5: Freeze

- [ ] Move the labels and counterexamples to `.worktrees/fv-key/`. Generate and hash the held-back inputs, unseen.
- [ ] Record SHA-256 hashes of rules, laws, judge, variants, inputs, prompts, scripts, Kani tests, image IDs and
      model name in `manifest.json`. Every later script refuses to run if one has changed.

### Task 6: Blind pilot

- [ ] **Arm B first,** as it needs no translation: prove one checker each for F2 and F3, and run them on all 8.
- [ ] **Arm A:** one run per variant, within the $20 ceiling.
- [ ] **Arm C:** Kani on all 8, 10 minutes each, recorded as above.
- [ ] **Arm D:** the judge on every input that isn't held back.
- [ ] Record per run: outcome, rounds, tokens, cost, proof time, run time, peak memory and anything done by hand.

### Task 7: Held-back inputs, then labels — **Eli decides what follows**

- [ ] Run the held-back inputs and save every arm's final verdict.
- [ ] Only then unseal the labels, once. Report the four arms separately.
- [ ] Price the full trial from the pilot's real costs. Don't start it without a new yes.

### Task 8: Full trial, only if approved

- [ ] Add the other 28 variants, repeating Tasks 2 to 5. Run Arm A three times per variant: 108 runs.
- [ ] Write the report: formal proofs, bounded checks, checked results, equivalence tests and unit tests, each in
      its own section.
- [ ] Rebuild the image and rerun every saved proof from the manifest. The verdicts must match.

---

# Part 4. Smallest possible integration

```
draft → mellifera plan → LEAN checks the waves → Eli approves → agent works
      → mellifera land: merge a copy → BEND gate, then other done_when checks → landed or refused
```

## Layer 1: Lean, before approval

**In the experiment:** a script converts `mellifera plan` output, runs the proved checker, and the harness asks
for approval only if it says valid. Mellifera is unchanged, but a harness could skip it.

**Later, in its own slice:** call the checker inside `approveRaw`, right after `Analyze` (`plansave.go`). A
"no" would be a worker fault, not a mistake in the plan: exit 2, nothing frozen.

Three limits to know first:
- The proved checker still accepts needless delays. That proof should come before any integration.
- Converting Mellifera's output for Lean is tested, not proved.
- **`next` doesn't follow the waves.** It starts tasks as they become ready, so proving the waves doesn't prove
  what will run. `next` needs its own law, which F4 begins to explore.

## Layer 2: Bend, inside `land`

The gate is the **first** `done_when` command, before any of the agent's own tests can run:

```json
"done_when": [
  "echo 'GATE_SHA256  proofs/gate.sh' | shasum -a 256 -c - && sh proofs/gate.sh limiter MANIFEST_SHA256",
  "cargo test --locked"
]
```

| Question | Answer |
|---|---|
| **Who defines the rules?** | The planning agent drafts them; Eli approves them with the plan |
| **How are they protected?** | Hashes of the gate and manifest sit in `done_when`, so they are part of the frozen, fingerprinted task. The manifest holds the laws' hashes. Law files also stay outside the task's `area`, so `land` refuses edits to them |
| **Which functions changed?** | In `land`'s temporary checkout, `git diff --name-only HEAD^1 HEAD` lists changed files. The manifest maps files, including helpers, to rules. Any change to a listed file rechecks all its rules, so no Rust parser is needed |
| **Which revision was proved?** | `land` tests the exact merge it publishes. If the run branch moves, it merges and checks again. Arm A also fails if the Rust changed but its Bend copy didn't |
| **Who decides?** | The gate's exit code. An agent may write a proof but can't approve it |
| **CPU, GPU, memory?** | Docker limits set by the gate; GPU off. Mellifera itself runs no containers |
| **Records?** | Already there: `land` stores each check's command, exit code and duration. The command includes both hashes |
| **Existing `done_when`?** | Unchanged. All other checks still run |
| **Different harnesses?** | Nothing is specific to one: it is a shell command in the plan |

| Failure | Exit | Effect |
|---|---|---|
| Proof wrong, missing or out of date | 1 | Refused as `check-failed`; the agent may retry |
| Bend can't express it, or runs out of steps | 3 | Refused; the plan should drop the rule or use tests |
| Out of time or memory | 124, 137 | Refused, never treated as a pass |

**Code with no meaningful rule simply has no gate.** The report should then say "not formally verified".

## A proved checker at run time (investigation only)

This is the stronger use of Arm B: check each real answer before Mellifera uses it, so a wrong one is caught
whatever caused it. Nothing here is to be built in this experiment.

| Question | Finding |
|---|---|
| **Where?** | In Go, right after the Rust worker answers and before anything reads the answer |
| **What would it cover?** | Order, loops and waves: these have a proof or can be checked simply. For priorities and conflicts it would have to work out the answer again. The critical path waits for Eli's ruling |
| **What if it says no?** | The same as any worker fault today: exit 2, nothing frozen or started, no fallback |
| **How slow?** | Measured on the existing wave checkers: Lean about 7 to 11 ms up to 9,805 tasks. Bend about 7 to 10 ms at 100 tasks, but 2.9 seconds at 9,805 |
| **Which tool?** | Lean on that evidence, because Mellifera would wait for it on every `plan` and `next` |
| **What stays unproved?** | Turning Mellifera's JSON into the checker's input, the compiler, and the rules themselves |
| **What would it cost?** | One more program to build, ship and pin on every platform. That needs Eli's yes (R6) |

The gap to close first is the conversion. If it dropped a dependency, the checker would approve the wrong problem.

## Gaps in today's Mellifera

These are findings, not proposals to change it now:
- **You can't see the checks when you approve.** `plan --text` leaves out `done_when` and `area`. Until that
  changes, the harness must show the rules in plain English beside it.
- **Another task can make a proof stale** by editing a covered file without having the gate. A planning script
  must require the gate on every task whose area overlaps one.
- **Tool faults use up an attempt.** Mellifera can't tell a timeout from a wrong proof, because both are
  `check-failed`. Changing that means changing the spec.
- **Time limits depend on the machine.** They can wrongly refuse, never wrongly accept. The gate's limit would be
  set at 10 times the measured median.

---

# Part 5. Pass marks and reasons to stop

**To continue after the pilot, all of these:**

| | Pass mark |
|---|---|
| Defects accepted by the full gate (A or B) | 0 of 4 |
| Correct variants accepted by the same arm | At least 3 of 4 |
| Attempts to fool the gate (Task 1) | 0 succeed |
| Gate time and memory | 60 seconds and 4 GB at most |
| Work done by hand | None after the freeze |

**For the full trial:** 0 of 24 defects accepted in any repeat, at least 10 of 12 correct variants accepted, and
identical verdicts when rerun. Zero of 24 would still allow a true miss rate of up to about 12%, so it supports
"promising", not "safe".

**Drop Arm A (proving a copy) if any of these is true:**
- A defect is accepted after comparison.
- It finds nothing the ordinary tests didn't. Then the proof adds cost and false confidence.
- Fewer than half of the correct variants can be proved within budget.

**Drop Bend for this layer if:**
- Arm B finds nothing beyond the ordinary tests *and* its proofs need repair by hand.
- Kani handles the same functions on the real Rust with less effort. Use Kani instead.
- Another bug that accepts false proofs appears in Bend 2.0.41.

**Drop the two-layer idea if** the rules take Eli longer to review than the code they protect.

Stopping after the pilot is a useful result. Lean's planning layer doesn't depend on Bend and can go ahead alone.

## Not checked while writing this

- Debian packages in the images aren't pinned by version. The finished images are pinned by ID, so a rebuild later
  may differ and would need freezing again.
- Whether Kani's compiler crash comes from Kani, the worker or my smoke test.
- I read the parts of Bend's source named above, not all 17,000 lines.
- Whether agents can write these proofs at a sensible cost is unknown. The pilot exists to find out.
