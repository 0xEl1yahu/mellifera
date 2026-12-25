# Rattle, Lean and Bend for Mellifera

23 December 2026. Repo read at `b28b4a6`.

## Recommendation

**Choose Lean if you want proofs, but add a brute-force test first.** None of the three can take the Rust worker as it stands and prove it.

1. **Rule on the critical-path mismatch** (below). Nobody can prove a rule the spec and code disagree on.
2. **Add the brute-force test and a check that the worker's order equals Go's.** Neither needs a new dependency. The brute-force script found the mismatch.
3. **If "true for every plan" is worth a new toolchain, prove one slice in Lean: waves.** Every task is placed once, after its dependencies, with no shared areas in a wave, and the loop ends. Then test the Rust worker against that Lean model.
4. **Leave Rattle and Bend for now.** What would change that is listed below.

Steps 1 and 2 are worth doing even if you never adopt a prover.

## The three compared

| | Lean 4 | Rattle / AnTT | Bend 2 |
|---|---|---|---|
| **What it is** | Established proof assistant and language | Rust-like language with its own proof assistant | Small proof language with its own checker |
| **Maker** | Lean FRO and community | Anthropic | HigherOrderCO |
| **Age and status** | Roughly monthly stable releases; 4.37.1 on 17 Dec | One commit, 17 Dec; "Not maintained" research preview | Rewritten and released 17 Sep; v2.0.41 on 10 Dec |
| **Can it prove your existing Rust?** | Partly, through Aeneas, after refactoring | Not directly; needs a port and new JSON code | No; needs a rewrite |
| **Your Mac (arm64)** | Yes | Unofficial ports only | Yes |
| **What you must trust** | Lean's small kernel, plus any translator or runtime used | Compiler front end, AnTT, machine model | Parser and translator, plus a kernel proved in Lean |
| **Known soundness trouble** | Kernel: none found in this research. Runtime: buffer overflow found Apr 2026 | 31 cases since August where a false statement was checked; 8 open | One real hole in `--verdict`, fixed 3 Oct |
| **DAG material** | Two Lean topological-sort proofs on GitHub | None found | None found |
| **Real-world use** | AWS Cedar; Microsoft SymCrypt | Official demos | No verified production user found |
| **Best role here** | Proven model, tested against the Rust | Side experiment on Linux | Small checker of the worker's output |

Sources: [Lean releases](https://github.com/leanprover/lean4/releases), [Rattle README](https://github.com/anthropics/rattle), [AnTT overview](https://github.com/anthropics/rattle/blob/main/antt/docs/overview.md), [Bend](https://github.com/bendlang/bend), [Bend #2168](https://github.com/bendlang/bend/issues/2168), [Lean runtime bug](https://kirancodes.me/posts/log-who-watches-the-watchers.html).

## What the codebase needs

### The mismatch to settle first

`docs/SPEC.md:131` says a task kept out of a wave waits for *every* task in that wave whose area it shares. `analyze.rs:67-76` counts only tasks already placed when the task is considered.

| Task | Milestone | Effort | Area |
|---|---|---|---|
| A | M1 | S | `x/` |
| X | M1 | S | `x/`, `y/` |
| Y | M2 | L | `y/` |

The waves are `[A, Y]` then `[X]`. The code gives critical path `[Y]`, weight 4. The spec gives `[Y, X]`, weight 5. Three goldens hold the lower weight: `generated-050` (33, spec 42), `generated-200` (108, spec 133) and `generated-500` (274, spec 339).

The Go, Python and Rust versions share the behaviour, so comparing each with the last could not reveal it. The 16 December fix covered a related case, where the missed task was already in the wave.

**Suggested ruling:** follow the spec. X cannot run beside Y, so the chain is real.

### What is already solid

A brute-force version was compared with an already-built Rust worker on random plans of 1 to 7 tasks:

| Checked | Plans | Failures |
|---|---:|---:|
| Order, blocks, leads-to, priority, waves | 5,000 | 0 |
| `next` decisions (run, skip, done, cause) | 3,004 | 0 |
| Cycle reports | 4,000 | 0 |
| Critical path against the spec's wording | 5,000 | 76 |

This is testing, not proof, and says nothing about larger plans.

### What is worth proving, in order

1. **Waves:** safe, complete, and the loop ends (`analyze.rs:43-97`).
2. **Critical path:** no heavier chain exists, once the rule is settled (`analyze.rs:99-127`).
3. **`evaluate`:** never runs a task that is blocked, failed upstream or sharing an area (`evaluate.rs:53-84`).
4. **Path lookup:** the trie agrees with comparing every pair of paths (`area.rs:143-200`).

Order, cycles and descendants are easier and well understood. Matching Go's path rules is a poor proof target; random comparison testing suits it better.

### What gets in the way

- The core already works on integer positions, which suits proof. JSON handling, hash maps, the Unicode table and closures sit mostly at the edges.
- **R6** needs your yes for any new toolchain. **R8** needs your yes for a new package or directory.
- **R5** would run a prover on every change, on two systems, unless it gets its own CI job.
- **R3** argues against reshaping shipped code to suit a prover.

## Lean

There are three ways to use it.

**Model plus testing (recommended).** Write the wave rule in Lean, prove it, and compare the Rust worker with the model on random plans. AWS's Cedar works this way: proof work found 4 bugs and testing found 21, and its proofs check in about 3 minutes ([paper](https://arxiv.org/html/2407.01688v1)). The shipped Rust stays untouched. The limit is that the proof covers the model; the link to the Rust rests on tests.

**Translate the Rust.** Aeneas turns safe Rust into Lean, and Microsoft used it on SymCrypt code in Windows insider builds ([Microsoft](https://www.microsoft.com/en-us/research/blog/verifying-rust-cryptography-in-symcrypt-from-standards-to-code)). This gives a stronger result, but fits this crate poorly today:
- No `BinaryHeap` support turned up in its repo, and no model of the standard `HashMap` was seen.
- Closures that change captured variables and some iterator loops have open bugs ([#1576](https://github.com/AeneasVerif/aeneas/issues/1576), [#1628](https://github.com/AeneasVerif/aeneas/issues/1628)).
- It pins its own Rust nightly, Lean and Mathlib versions.

**Ship a Lean checker.** It would validate each answer at run time. Avoid Lean's built-in JSON module, which took a small program to 119 MB ([issue](https://github.com/leanprover/lean4/issues/5274)). It also adds a second executable to install.

**Cost.** Skip Mathlib if possible: one project reported 5.7 GB for it, and 50-minute uncached builds ([thread](https://leanprover-community.github.io/archive/stream/113488-general/topic/Cache.20on.20GitHub.20Actions.html)). AI agents now write useful proofs, but Microsoft's team stresses that people must still review what each theorem says ([paper](https://arxiv.org/abs/2609.15648)). That review would be your part.

**Head start.** [algodesign](https://github.com/mbrcic/algodesign) already proves Kahn's algorithm in Lean, though with first-come order, not your lowest-in-file rule. It has not been built or reviewed here.

## Rattle / AnTT

The idea fits best on paper: Rust-like code proved down to the machine code. Its lawful `HashMap`, `BinaryHeap` and sorting contracts cover what `graph.rs` uses. It isn't usable for this worker yet:

- **Platform:** x86-64 Linux only, officially.
- **Dependencies:** no Cargo, no procedural macros and no serde port found.
- **Linking:** if Rust or Go calls into a Rattle library, the result gets no proof verdict. Only a whole Rattle program keeps the guarantee.
- **Trust:** its own [threat model](https://github.com/anthropics/rattle/blob/main/rattle/docs/THREAT_MODEL.md) says the front end "silently miscompiles some programs".
- **Cost:** the official bootstrap takes 4 to 6 hours on 12 cores. Proving the full core might take 2,000 to 6,000 lines, extrapolated from four demos.

**Look again when** it has maintained releases, macOS arm64 support, and a way to prove part of a Cargo project.

## Bend

Bend 2 is a real proof language now, and it runs on your Mac. It has no route from Rust, no built-in 64-bit integers and no JSON.

The default check "has no proof and may have bugs", by its own [README](https://github.com/bendlang/bend#limitations). The stronger `--verdict` mode uses a kernel proved in Lean and needs Lean or a prebuilt kernel. So using Bend seriously can bring in Lean anyway.

**Look again when** it has a stable release line, 64-bit integers and an outside review of its theory.

## Do you need a proof assistant at all?

Not to catch the kind of bug found so far. For the past ordering, critical-path and run/skip bugs, a small brute-force test would very likely have been enough.

| Option | Adds | Gives | Misses |
|---|---|---|---|
| Brute-force test | Nothing | Strong evidence on small plans | Large plans |
| Checks on the worker's output in Go | A little Go | Confidence in each answer | "Longest path", without more data |
| Kani | A CI tool | Exact checks up to a size limit | Larger plans |
| Verus or Creusot | A CI tool and a reshaped core | Proof of the Rust itself | JSON and path edges |
| Lean model | A separate toolchain | Proof of the rules for every plan | Direct proof of the Rust |

If proving the actual Rust matters more to you than learning Lean, compare Verus before committing. It works on Rust directly, though its support for closures and iterators is partial ([features](https://verus-lang.github.io/verus/guide/features.html)).

## A first Lean slice, if you want one

- **Scope:** waves only, on integer positions, with area overlap taken as a given yes/no relation.
- **Theorems:** each task placed exactly once; dependencies in earlier waves; no overlap within a wave; the loop always ends.
- **Link to Rust:** compare the model's waves with the worker's on random plans and the existing corpus.
- **Placement:** its own directory and CI job, outside `scripts/check.sh`, so normal work doesn't need Lean.
- **Stop if** it needs Mathlib, forces changes to shipped Rust, or can't be reviewed in one sitting.

## What was not checked

- No prover was installed or run, so how this code behaves in Lean, Aeneas, Rattle or Bend is a prediction.
- `scripts/check.sh` was not run: no Rust toolchain was found on this machine.
- The Lean research agent was stopped before writing up. Its section was written from the sources it had fetched, partly page summaries, and is the least cross-checked.
- The Notion copy of the spec was not compared with `docs/SPEC.md`.
- No time estimate is given for the Lean slice, because no comparable effort was measured.

## Notes

The detailed notes are in `research_notes/Rattle Lean and Bend for Mellifera/`: `codebase_and_patterns.md`, `rattle_antt.md`, `lean.md` and `bend.md`. The brute-force script is there as `check_rust.py`; it still points at a temporary worker build.
