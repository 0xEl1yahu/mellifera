# Two-layer verification experiment

> **For agentic workers:** REQUIRED SUB-SKILL: use superpowers:executing-plans, task by task. Steps use
> checkboxes. Stop at every gate marked **Eli**.

**Status:** proposed, 24 December 2026. Nothing below has been built or run.

**Goal:** find out whether Lean (checking plans) and Bend (checking functions agents write) can work as two
layers around Mellifera, without changing Mellifera.

**Approach:** Lean's layer already has evidence, so the experiment is about Bend. Bend can't read Rust, so we
measure what it can honestly offer: proofs about a Bend copy, plus a tested link from that copy to the real
Rust. A pilot on two functions decides whether the full trial is worth running.

**Tools:** the installed Lean 4.37.1 and Bend 2.0.41, Docker, Python and the existing blind runner. New, if
approved: Rust 1.100.1 inside a container (D2) and Kani 0.69.0 (D3).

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

## Decisions for Eli

| | Question | Recommendation |
|---|---|---|
| **D1** | Bend can't prove your Rust directly. Continue anyway, testing the two weaker roles above? | Yes, pilot only. Drop the claim "Bend verifies the Rust" now |
| **D2** | This Mac has no Rust compiler, so no variant can be built. Put Rust 1.100.1 (the version CI uses) in a container? | Yes. Nothing is installed on the Mac itself |
| **D3** | Add Kani as a comparison in the pilot? It is a new tool, but it checks the real Rust | Yes, pilot only. Without it, nothing here tests the actual Rust formally |
| **D4** | Task state changes live in Go (`internal/work`), not Rust. Use a small Rust stand-in? | Yes, reported separately and never described as Mellifera's code |
| **D5** | Cap the pilot's model spending at $20? | Yes. This is a limit, not an estimate: I have no cost data for writing proofs |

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
| **Proved checker on a result** | One real output | "This order, from the Rust, is valid" |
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
| **F5** | State changes | **None in Rust.** Rules from `claim.go`, `start.go`, `release.go` (D4) | Landed is final; two attempts at most; only the holder ends a claim, unless forced; only some releases use an attempt |

F1 to F4 are tested by building the real worker and using its normal JSON input, so no function is copied or
simplified. The critical path stays out until Eli rules on it.

**Specifications come first and separately.** For each function: a plain-English rule quoting `docs/SPEC.md`, a
Bend law, and an independent Python judge. The judge and an executable form of the law must agree on every
small input. Eli reviews the plain-English rules before any variant exists.

**Nine variants each, 45 in total:** the original, two harmless refactors, three ordinary defects and three
subtle ones.

| | Ordinary defects | Subtle defects |
|---|---|---|
| **F1** | Latest in file first; newest ready first; drops a task nothing depends on | Dependency counter wraps at 256; ties broken by ID text, so T10 beats T2; newly ready tasks wait for the current batch |
| **F2** | Never reports; misses a task depending on itself; includes tasks merely blocked by the loop | Only looks when nothing is ready at the start; leaves out the closing task; misses loops over 64 long |
| **F3** | `internal/api` matches `internal/apix`; case matters; only notices the parent if it came first | `x/../a` not resolved; only English letters ignore case; `.` doesn't cover everything |
| **F4** | Ignores running tasks' areas; treats running as passed; uses file order, not priority | Two chosen tasks may clash; failure stops spreading at a passed task; `done` while something is running |
| **F5** | Landed can be claimed again; three attempts; anyone can land | Running out of credits uses an attempt; a crash doesn't; reclaiming after a failure returns the old claim |

Harmless refactors change structure only, such as a sorted set instead of a heap, or a loop instead of an
iterator chain. F2's may name a different real loop.

Every defect must be shown wrong by the Python judge on at least one input, and every refactor must pass them
all. A "defect" that never misbehaves is replaced before the freeze.

**Inputs**

| | Every small case | Larger |
|---|---|---|
| **F1, F2** | All 4,627 graphs: up to 3 tasks with self-links, 4 without | The trial's 3,988 cases; 256+ dependencies; loops over 64 |
| **F3** | All 14,400 pairs from 120 short paths | Accented letters, deep paths, stray spaces |
| **F4** | All 8,101 combinations up to 3 tasks: links, states and shared areas | Random, up to 200 tasks |
| **F5** | All 66,430 sequences of up to 5 events, from 9 kinds | Random, up to 50 events |

A third of the larger inputs, chosen by hash, is held back until scoring.

---

# Part 3. Test plan

## Four arms, reported separately, never as one score

| Arm | Judges | Method |
|---|---|---|
| **A. Proved copy** | The Rust variant, indirectly | A model translates it to Bend and proves the law. The copy is then compared with the compiled Rust |
| **B. Proved checker** | The real Rust's output | One Bend checker per function, proved once, run on every variant's output |
| **C. Kani** (D3) | The real Rust | Bounded check of the same property |
| **D. Ordinary tests** | The real Rust | The Python judge on the same inputs. This is the bar to beat |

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

## Global constraints

- No change to Mellifera's code, spec, CI or `main`. No push. Local branch `proof/two-layer` only.
- Models get text only: `claude -p` with no tools, as in `evals/run_blind.py`, with its blindness check kept.
- A model sees one variant, its law and Bend's guide. It never sees the label, other variants, the Python judge,
  scores or held-back inputs. Variant names are random.
- It gets Bend's messages back, and nothing about comparisons. At most 8 rounds per run.
- Everything untrusted runs in Docker with `--network none`, 4 CPUs, 4 GB and read-only inputs.
- Labels live in `.worktrees/fv-key/`, never mounted in a container and opened only by `score.py`.
- Nothing measured before the freeze counts.

## Review focus

1. A law too weak to exclude a defect: each law must reject every defect's known bad output (Task 2).
2. A proof that uses `@unsafe`, an open claim, a changed law or a swapped kernel: must fail (Task 1).
3. A copy that hard-codes the small cases: held-back larger inputs must expose it (Task 5).
4. A crash, timeout or empty output read as a pass: only exit 0 with the exact success line passes (Task 1).
5. A valid proof refused by Bend's own limits: reported as Unknown, with the reason (Task 1).

## Files, all in `proofs/two-layer/` on the experiment branch

| File | Does |
|---|---|
| `Dockerfile` | Pinned Rust, Bend and its Lean 4.34.0, plus Kani if approved |
| `gate.sh` | The only thing that decides pass or fail |
| `laws/F1.bend` … `F5.bend`, `rules.md` | Specifications |
| `variants/*.patch`, `f5/` | Changes to the worker, and the F5 stand-in |
| `judge.py`, `inputs.py` | Independent judge and inputs |
| `prove.py` | Runs the models |
| `score.py` | The only reader of labels |

### Task 1: The gate

**Interface:** `gate.sh LAW MODEL PROOF` → exit 0 proved, 1 refused, 3 unsupported or out of steps, 124 out of
time, 137 out of memory. Prints one JSON line with the input hashes and tool versions.

- [ ] Build the image from downloads checked by SHA-256, then record the image's own hash.
- [ ] Write the failing tests first: a true proof → 0; a false one → 1; `@unsafe`, an open claim and an edited
      law → 1; `BENDTT` pointing at a program that prints `ALL PROOFS CHECK` → no effect; a memory hog → 137; an
      endless check → 124; no output → not 0.
- [ ] Write `gate.sh`: empty environment, fresh home folder, kernel built into the image, law copied in from the
      approved version, then `bend PROOF --verdict`. Run the tests; all must pass.
- [ ] Commit locally.

### Task 2: Specifications — **Eli reviews `rules.md`**

**Produces:** `judge.py FUNCTION` → reads input and output as JSON, prints `ok` or the rule broken.

- [ ] Write `rules.md`, quoting the spec line for each rule. Where spec and code differ, stop and ask.
- [ ] Write the laws and the judge separately from the same rules.
- [ ] Check that they agree on every small input, and that each law rejects a known bad output per defect.
- [ ] Commit locally.

### Task 3: Variants and freeze

- [ ] Write the pilot's 8 variants: F2 and F3, each with the original, one refactor, one ordinary defect and one
      subtle defect. Build each in Docker.
- [ ] Confirm each label with the judge. Move the labels to `.worktrees/fv-key/`.
- [ ] Record SHA-256 hashes of variants, laws, judge, inputs, prompts, image and model name in `manifest.json`.
      Every later script refuses to run if one has changed.

### Task 4: Pilot run

- [ ] **Arm B first,** as it needs no translation: prove one checker each for F2 and F3, and run them on all 8.
- [ ] **Arm A:** one run per variant, stopping at the $20 cap.
- [ ] **Arm C:** Kani on all 8, 10 minutes each. I expect trouble with `Graph::new`, which uses hash maps and
      text. If it can't cope, that is the result.
- [ ] **Arm D:** the judge on every input.
- [ ] Record per run: outcome, rounds, tokens, cost, proof time, run time, peak memory and anything done by hand.

### Task 5: Score and stop — **Eli decides**

- [ ] Run the held-back inputs, then open the labels once. Report the four arms separately.
- [ ] Price the full trial from the pilot's real costs. Don't start it without a new yes.

### Task 6: Full trial, only if approved

- [ ] Add the other 37 variants and freeze again. Repeat Arm A three times per variant: 135 runs.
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

**For the full trial:** 0 of 30 defects accepted in any repeat, at least 12 of 15 correct variants accepted, and
identical verdicts when rerun. Zero of 30 would still allow a true miss rate of up to about 10%, so it supports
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

- Bend, Kani and Rust have not been run in the proposed container.
- Kani's Rust version may differ from CI's 1.100.1. Task 1 must confirm that it can build the worker.
- I read the parts of Bend's source named above, not all 17,000 lines.
- Whether agents can write these proofs at a sensible cost is unknown. The pilot exists to find out.
