# What is worth proving in the DAG worker, and how proofs connect to shipped Rust

State of the repo: `main` at `b28b4a6` (nine local commits ahead of `origin/main`), read 22-23 Dec 2026. Code is cited as `path:line`. Rust paths are under `internal/graph/rust/src/` unless given in full. External version claims are dated.

**What was run.** No Rust toolchain on PATH, so I did not run `cargo test`, Clippy or `scripts/check.sh`. I did find an already-built worker in `/private/tmp/mellifera-dag.KSmqjB/ret-bin/.mellifera.G9AE8Nv9/` whose paired CLI reports `0.1.0+b28b4a64f6e0`, and tested that binary against an independent oracle I wrote. Script: `/private/tmp/claude-501/s/026003281187/scratchpad/work/check_rust.py` (temporary, not in the repo). A log from the port, `/private/tmp/mellifera-dag.KSmqjB/main-checks.txt`, shows 10 unit and 15 protocol tests plus all four Go packages passing on 22 Dec; I read it, I did not re-run it.

## 1. What does the spec promise, what does the code do, is it tested, and what is the theorem?

### Takeaway
One real spec/code mismatch turned up, in the critical path, and it is frozen into three golden files. Every other property I tested held on thousands of small random plans. The best proof targets are the wave scheduler with area conflicts, the critical path, and `evaluate`; order, cycle and closure are easier but already well understood and cheap to check.

### Cited Findings

**Oracle run on the current Rust binary (my own test, 23 Dec 2026).** Plans had 1-7 tasks, two milestones, 1-2 areas each drawn from seven overlapping paths.

| Check | Cases | Failures |
|---|---:|---:|
| Order, blocks, leads_to, priority, waves equal brute-force definitions; critical-path weight equals the code's own rule | 5,000 | 0 |
| Critical-path weight equals the **spec's literal** rule | 5,000 | **76** |
| `evaluate`: run, skip, done, failed_above | 3,004 acyclic | 0 |
| Cycle reported if and only if one exists, and every hop of the named loop is a real dependency | 4,000 (996 cyclic) | 0 |

The oracle did not check warning text, which maximum path is chosen on ties, unusual paths, or plans over 7 tasks. This is testing, not proof.

**Ranked candidates.** Rank weighs the cost of being wrong, how weak today's tests are, and how tractable the proof looks. Difficulty and rank are my judgement (inference).

| # | Property and theorem | Spec | Code | Existing tests | Difficulty |
|---|---|---|---|---|---|
| 1 | **Critical path is a maximum-weight chain.** Over the graph of dependencies plus wait links, the path returned is a chain and no chain weighs more. Needs the lemma that every link goes to a strictly later wave, so reverse-wave order is a valid evaluation order. | `docs/SPEC.md:131` | `analyze.rs:99-127`; wait links from `analyze.rs:67-78` | Goldens; `tests/protocol.rs:170,187`. No optimality oracle | Medium. **Settle the spec first (section 3)** |
| 2 | **Waves are safe and complete.** Every task is in exactly one wave; each dependency is in an earlier wave; no two tasks in a wave overlap; a due task is deferred only if it overlaps one already placed. | `docs/SPEC.md:133` | `analyze.rs:43-97` | Best covered: 300 random plans in `internal/work/engine_test.go:111-169`, but one area per task and no check that a deferral was necessary | Medium |
| 3 | **`evaluate` is safe.** Each `run` task is pending, all its dependencies passed, no ancestor failed, and it overlaps no running task or earlier pick. `skip` is exactly the pending tasks with a failed ancestor. | `docs/SPEC.md:213-224` | `evaluate.rs:53-84` | Goldens with only the first task passed; `protocol.rs:115,135`. Random snapshots check `ranked` and `failed_above` only, **not `run` or `done`** (`engine_test.go:274-311`) | Low to medium |
| 4 | **Trie agrees with pairwise overlap.** `conflicts(A)` is true iff some path of A equals, contains or is inside some path of a placed area; `blockers(A)` returns exactly those tasks in placement order. | `docs/SPEC.md:133,756-758` | `area.rs:143-200` against `area.rs:80-88` | Six hand-written cases, `area.rs:246-272`; indirectly item 2 | Medium: vector-backed trie, hash maps |
| 5 | **Descendant bitsets equal the transitive closure.** Bit p of row i is set iff `order[p]` is reachable from i by at least one edge. | `docs/SPEC.md:130` | `rank.rs:30-54` | Diamond and bit boundaries 63/64/65/129 (`rank.rs:104,133`); corpus | Low as sets, medium at word level |
| 6 | **Priority is the specified order.** A permutation of 1..n sorted by (earliest milestone in self and descendants, chain descending, descendant count descending, file position). Corollary: a task never ranks below one that needs it. | `docs/SPEC.md:132` | `rank.rs:38-62` | `rank.rs:104,122`; corpus; corollary in `engine_test.go:142-146` | Low once 5 is done |
| 7 | **Order is the file-order-greedy topological sort.** A permutation, dependencies first, and at each step the smallest ready file index. Equivalent: the lexicographically least topological order. | `docs/SPEC.md:128` | `graph.rs:27-58` | `graph.rs:116,128`; corpus tie case. Go computes it independently at `internal/graph/graph.go:249` | Low to medium: the heap needs a model |
| 8 | **Cycle report is sound and complete.** An error iff a cycle exists, and the named loop is real. Key lemma: every unplaced task has an unplaced dependency, which also discharges the `expect` at `graph.rs:97`. | `docs/SPEC.md:109` | `graph.rs:60-99` | `graph.rs:142`; `protocol.rs:247`; two invalid corpus files | Low to medium |
| 9 | **The scheduling loop terminates.** The first due task meets an empty index, so each round places at least one; unplaced count falls. | `docs/SPEC.md:133` | `analyze.rs:54-95` | Implied by tests finishing | Low; comes with 2 |
| 10 | **Go and Rust path rules agree** for every string. | `docs/SPEC.md:756-758` | `area.rs:4-64,80-88` against `internal/graph/compute.go:76-79` | Strong per character: every Unicode scalar (`area.rs:219-228`). Weak per path: a 27-path and 29-pair table (`internal/graph/arearule_test.go:57-70`) | **Poor proof target:** needs a model of Go's `path.Clean`. Use differential fuzzing |
| 11 | **No panics** on any request that passes parsing. | `docs/SPEC.md:754` treats a crash as exit 2 | See below | Indirect | Low per site |

**Panic sites and why each looks safe** (by reading; inference):
- `graph.rs:52` `waiting[next] -= 1`: `blocks` holds exactly one entry per dependency link, and each task is popped once.
- `graph.rs:95,97` map index and `expect`: unknown dependencies already returned an error at `graph.rs:33`; the `expect` is the lemma in item 8.
- `rank.rs:9` `unreachable!` and `rank.rs:24` `index[&t.milestone]`: guarded by `request.rs:108` and `request.rs:102`.
- `analyze.rs:84`: same argument as `graph.rs:52`. `analyze.rs:197` `milestones[0]`: guarded by `request.rs:63`.
- `evaluate.rs:44` `ranked[p - 1]`: safe because priority is a permutation of 1..n (item 6).
- `area.rs:34`: parses an embedded file at first non-ASCII use; a constant, so a test settles it.
- The guards live in `request.rs`, so theorems on the core must state them as preconditions.

**Hash-map iteration.** `area.rs:177` walks children in hash order, but hits go into a `BTreeMap` keyed by placement (`area.rs:189`), so output should not depend on it. Determinism is promised at `docs/SPEC.md:45` and is worth stating as a corollary of item 4.

### Inferences
- Items 2, 3 and 4 carry the project's distinctive rules. Items 5, 7 and 8 are textbook results with published precedents (section 6).
- A wrong `run` is less dangerous than it looks: `start` rechecks dependencies, failed ancestors and area overlap itself (`docs/SPEC.md:274-291`). Most worker errors would give bad advice or a bad plan, not two agents in one folder.

### Gaps
- Large plans, warning text and tie choice on equal critical paths were not checked against an oracle.

## 2. Which properties are untested, and which past bugs would a proof have caught?

### Takeaway
Tests mostly compare against frozen answers, so they catch drift, not answers that were wrong when frozen. Proof would plausibly have caught the ordering and critical-path bugs, but not bugs that came from the spec's wording or from outside the worker.

### Cited Findings

**Gaps**
- Critical-path optimality: no test.
- `run` and `done` on random statuses: no test.
- That a deferral was necessary, and multi-path areas on random plans: no test.
- Trie against pairwise overlap on random areas: no test.
- The plan document proposed several of these oracles (tiny-DAG order, per-node reachability, trie against pairwise scans, all statuses on tiny plans) under "Independent checks" (`docs/superpowers/plans/2026-12-20-dag-validator-bandit.md`, untracked). I did not find them in the committed tests.
- The port was also compared with the Python worker on 400 random graphs with no differences (`/private/tmp/mellifera-dag.KSmqjB/independent/results.json`). That shows parity, so it carries over any error Python had.

**Past bugs**

| Commit | Bug | Would a proof have caught it? |
|---|---|---|
| `bd3d0bd` (15 Dec) | First-come queue broke the file-order tie rule | Yes, item 7. A brute-force test would too |
| `2401ac3` (15 Dec) | Critical path ignored area waits | Only once the spec said waits are links; the commit changed the spec too |
| `9767fa8` (16 Dec) | Only the first blocker in a wave counted | Yes, item 1 against the spec's wait rule. The mismatch in section 3 is its close relative |
| `17a926d` (16 Dec) | A task could be in both `run` and `skip` | Yes, item 3 |
| `third/x/../a` (found 22 Dec, fixed in the port) | Python left a doubled slash, so waves and Go claims disagreed | Yes in principle, item 10; differential fuzzing is the practical route |
| `0609af3` (16 Dec) | Benchmark generator matched `T1` inside `T10` | No: test code |
| `9003c66` (16 Dec) | Admission accepted `" /etc"` | No: Go validation, outside the worker |

- `findings.md` (20 Dec dogfooding log) lists worktree, retry and area-planning friction. None is a graph calculation error.

### Inferences
- For every bug marked "yes", a small brute-force oracle test would very likely have caught it too. My oracle found the section 3 mismatch within seconds.

### Gaps
- Commits before 15 Dec's graph work were scanned by subject line, not read in full.

## 3. Where might spec and code disagree?

### Takeaway
The critical path misses some waits the spec counts as links. This needs an owner's ruling (R1) before anyone proves anything about it.

### Cited Findings

**Mismatch A: critical path omits some area waits.**
- Spec: a task kept out of a wave by its area "waits for every task, in each wave it was kept out of, whose `area` it shares, and each of those is a link" (`docs/SPEC.md:131`).
- Code: blockers are collected when the task is considered, so only tasks **already placed** count (`analyze.rs:67-76`). An overlapping task placed later in the same wave is never added.
- Smallest example found: A (M1, S, `x/`), X (M1, S, `x/` and `y/`), Y (M2, L, `y/`), no dependencies. Waves are `[[A,Y],[X]]`. The CLI prints critical path `[Y]`, weight 4. By the spec's words Y to X is a link, giving `[Y,X]`, weight 5. Reproduced on the current Rust pair and on the older Go and Python build.
- The committed goldens contain it:

| Golden | Weight in golden | Weight by the spec's words |
|---|---:|---:|
| `generated-050` | 33 | 42 |
| `generated-200` | 108 | 133 |
| `generated-500` | 274 | 339 |

- The other 15 rendered goldens agree. The movement warning uses the same list, so it also names only the earlier blockers.
- The `waves` row says "already in the wave" (`docs/SPEC.md:133`), which matches the code. So the two rows can be read as disagreeing with each other, and the fix may belong in the wording or in the code.

**B: "Standard library only"** remains at `docs/SPEC.md:50`, but the worker uses serde and serde_json (`internal/graph/rust/Cargo.toml`), as R6 in `AGENTS.md` now allows.

**C: Choices the spec leaves open.** It fixes no tie-break for equal critical paths (code: earliest file position, `analyze.rs:106-126`) or for which loop is named (code: first unplaced task, first unplaced dependency, `graph.rs:60,91-97`). A proof has to pick one or allow any.

**D: "Ignoring case"** (`docs/SPEC.md:133`) means per-character lowercasing by a frozen Go table (`area.rs:26-46`), not full case folding.

**E: Newline in an area path (read, not run).** `badArea` does not refuse one (`internal/graph/graph.go:223-237`), but claims store areas joined and split on newlines (`internal/work/start.go:345,450-455`). Such a path would be one path to the worker and two to a claim.

**F:** `docs/MAINTAINERS.md` (untracked) still describes a Python worker.

### Inferences
- On A, the spec's reading fits the wave model: X is in wave 2 and cannot run beside Y. That is my reading, not a ruling.
- Parity testing across Go, Python and Rust preserved this mismatch because every version was checked against the last.

### Gaps
- `docs/SPEC.md` says the Notion spec must match it. I did not open Notion.

## 4. What does Go already check, and could a small output check give most of the assurance?

### Takeaway
Go checks shape and membership, not meaning. A small checker could cover most safety properties cheaply, and one of them is nearly free because Go already computes the order and does not compare it.

### Cited Findings

**Checked today** (`internal/work/engine.go`)
- Exactly one JSON object, no unknown fields, all required keys, protocol and operation echoed (`:257-335`).
- `order` and `waves` cover every task once; `tasks` follows `order`; priority is a permutation of 1..n; each task is in the wave it claims (`:348-387`).
- `ranked` is a permutation; `run` and `skip` are known, unique and disjoint; `failed_above` keys are skipped tasks (`:213-236`).

**Not checked**
- That `order` respects dependencies or ties; that `blocks`, `leads_to` or priority are right; that waves respect dependencies or areas; that `critical_path` is a chain, let alone the longest, or matches the `on_critical_path` flags; that `run` tasks are pending and ready; that every skipped task has a cause.

**The free check.** `Analyze` calls `graph.Identify` first (`:142`), which runs Go's own sort (`internal/graph/compute.go:42-51`). `fill` then overwrites those tasks in the worker's order (`:164-170`). Nothing compares the two.

### Inferences

| Output check | Cost | Property covered |
|---|---|---|
| Worker order equals Go's order | O(V) | 7 in full |
| `blocks` is the reverse of `depends_on` | O(V + E) | Direct links in full |
| `leads_to(i)` equals children plus their `leads_to` | About the size of the output, already quadratic | 5 in full, given order |
| Dependencies in earlier waves; no overlap within a wave, using `graph.InArea` | O(E) plus pairs per wave | The safety half of 2 |
| `run` tasks pending, dependencies passed, areas disjoint, not in `skip` | O(E) plus pairs | The safety half of 3 |
| Priority keys strictly increase | O(V + E) | 6 in full, but re-implements the scoring rule |
| Path is a chain and is longest | Needs the wait links, which the response carries only as warning text | 1, only with a protocol change or by recomputing waits |

- These checks prove the answer at hand, not the program, and a failure becomes a clean exit 2. They also cover serde, the compiler and the process boundary, which a proof of the Rust core would not.
- Tension: Go's scoring was deliberately deleted (`0a2a7e4`), and the spec gives these calculations to Rust (`docs/SPEC.md:746-748`). Putting the checks in Go **tests** first avoids growing production code. Production checks need the owner's yes.

### Gaps
- Checker line counts and run time were not measured.

## 5. What would obstruct verification tools, and which project rules would a toolchain meet?

### Takeaway
The algorithms already run on integer indices, so a pure core is easy to separate in concept. The obstacles sit at the edges: string-keyed maps, serde, the lazily loaded Unicode table and iterator closures.

### Cited Findings

**Code obstacles**

| Construct | Where | Avoidable in a pure core? |
|---|---|---|
| `HashMap` keyed by ID or milestone | `graph.rs:17`, `rank.rs:23` | Yes: resolve to indices first |
| `BinaryHeap<Reverse<usize>>` | `graph.rs:30` | Needs a specification, or a simpler "smallest ready index" model |
| `HashMap` in the trie and per-wave cache | `area.rs:126`, `analyze.rs:59` | Replace with an abstract `overlap(i, j)` in the model |
| Closures, `impl Iterator`, `from_fn` | `rank.rs:66-78`, `area.rs:118,161` | Yes, with plain loops |
| `sort_unstable_by_key` | `rank.rs:58`, `analyze.rs:52,91` | Needs a sorting specification; keys are distinct because file index is included |
| `LazyLock` plus embedded JSON | `area.rs:33` | Yes: stays outside |
| serde derive and visitors | `main.rs`, `wire.rs` | Yes: stays outside |
| Borrowed IDs (`Analysis<'a>`, `Placement<'a>`) | `analyze.rs:11-41` | Mostly output shaping. `Placement.waited` mixes a path string with an index |

- `Graph` already stores only index vectors (`graph.rs:7-11`). `critical_path` uses `tasks` only for weights (`analyze.rs:99-127`).
- There is no library target: the crate is one binary, so an external harness would need a `lib.rs` or in-crate annotations.

**Project rules** (`AGENTS.md`)
- **R6:** any dependency needs the owner's yes. That includes dev-dependencies such as proptest.
- **R8:** four packages; ask before adding another. A proof directory needs a decision.
- **R5:** "done" means `scripts/check.sh` passes, on Ubuntu and macOS (`.github/workflows/ci.yml`). A prover added there runs on every change. The Go suite is already the slow part: `internal/work` took 122 s on 22 Dec (`main-checks.txt`).
- **CI pin:** Rust 1.100.1 (`ci.yml`). Verifiers often bring their own toolchain (section 7).
- **R4 and the anti-goals:** thin slices, no infrastructure real use hasn't asked for. A proof project needs a first slice reviewable in one sitting.
- **R3 and R1:** refactoring shipped code only to suit a prover conflicts with surgical changes; section 3 must go to the owner first.
- **R7** (no network) binds the tool at run time, not a proof job in CI.

### Inferences
- Suggested core, all on indices: `deps: Vec<Vec<usize>>`, `weight`, `milestone`, an `overlap` relation, `state`. About five functions: order, closure, priority, waves, path, plus evaluate. The path rule becomes an assumption, tested separately.
- A separate model leaves shipped code untouched and best fits R3. Proving the source would need refactoring first.

### Gaps
- No verifier was run on this crate, so tool-specific failures are predictions.

## 6. Which precedents and integration patterns exist?

### Takeaway
Verified topological sort, cycle detection and reachability all have precedents. I found none for longest path in a DAG. Three patterns are established; proving a model and testing the Rust against it, or checking each output, fits a small shipped worker better than proving the source.

### Cited Findings

**Graph precedents**
- Topological sort: a Rocq (Coq) library verifies Tarjan's and Kosaraju's algorithms, plus topological sorting "with extended guarantees for acyclic graphs" — [rocq-community/tarjan](https://github.com/rocq-community/tarjan)
- Cycle detection: correctness and amortised cost of an incremental algorithm, proved in Coq — [Guéneau et al., ITP 2019](https://drops.dagstuhl.de/entities/document/10.4230/LIPIcs.ITP.2019.18). A search summary said the verified version was adopted by the Dune build tool; the page I opened only cites a Dune pull request, so treat adoption as unconfirmed.
- Broad library: IsaGraphLib (Isabelle/HOL, v2 dated 29 Nov 2026) covers reachability, shortest paths and more, and generates Standard ML, Scala and **Go** — [abstract](https://arxiv.org/abs/2611.20039). It is about 300,000 lines in all; directed cycle detection is a 697-line theory — [full text](https://arxiv.org/html/2611.20039) (I read about the first 70%).
- An online topological sort in Why3 appears in the [Toccata gallery](https://toccata.lri.fr/gallery/topological_sorting.en.html) (search summary only; the site was unreachable).

**Pattern 1: prove the source.** Annotate the Rust, or translate it into a prover. Verus, Creusot and Kani contracts work on Rust directly (section 7).

**Pattern 2: prove a model, then test the Rust against it.** — [Cedar, FSE 2024](https://arxiv.org/html/2407.01688v1)
- A Lean model is proved; the Rust is compared with it by differential random testing.
- Proof work found 4 bugs; differential and property testing found 21 more.
- Size: 1,673 lines of model, 5,714 of proof, 15,693 of production Rust. Proofs check in about 3 minutes.
- Each test target runs 6 hours a day.
- Stated limits: rare inputs can slip through, and bugs outside the generators' scope are missed.

**Pattern 3: prove or trust a checker for each output.**
- A certifying algorithm returns a witness with its answer, and the checker is "usually much simpler than the original algorithm". The authors verified checkers from the LEDA library with VCC and Isabelle/HOL — [Alkassar et al.](https://arxiv.org/abs/1301.7462)
- Closest scheduling example: CompCert's superblock scheduler uses untrusted oracles whose proposals a verified checker validates — [Six et al., CPP 2022](https://popl22.sigplan.org/details/CPP-2022-papers/13/Formally-Verified-Superblock-Scheduling) (search summary; page not opened).

### Inferences

| Pattern | What is guaranteed | Fit here |
|---|---|---|
| Source proof | The verified functions, for all inputs, trusting the tool | Strongest; needs refactoring and pins a toolchain |
| Model plus differential testing | The rules are right; the Rust matches on tested inputs | Good: the worker is already a pure JSON-in, JSON-out process, so the harness is simple |
| Output checker | Each answer shipped | Good for safety; weak for "longest" without extra data in the response |

- Cedar's proof work is mostly its validator (4,686 of 5,714 lines), so its proof-to-model ratio should not be used to size this project.
- Proving the model would have exposed mismatch A only if the theorem was written from the spec's words, not copied from the code.

### Gaps
- No verified longest-path-in-a-DAG or critical-path proof found; one search, so not evidence that none exists.

## 7. Is a full proof assistant needed at all? Lighter Rust-native baselines

### Takeaway
Not as a first step. Exhaustive or random small-plan tests against the spec's definitions already found a real mismatch with no new dependency. A prover adds the "for every plan" guarantee, and is worth it if the owner wants that or the practice itself.

### Cited Findings
- **proptest:** random inputs with automatic shrinking to a minimal failing case. Its docs call it close to feature-complete and under "passive maintenance" — [Proptest book](https://proptest-rs.github.io/proptest/intro.html) (read Dec 2026)
- **Kani:** model checker for Rust.
  - Loops are checked up to a bound, so bugs that need larger inputs can be missed — [loop tutorial](https://model-checking.github.io/kani/tutorial-loop-unwinding.html)
  - Loop and function contracts extend it past fixed bounds; over 16,000 harnesses run per change in the Rust standard library effort — [ASE 2026 paper](https://arxiv.org/abs/2607.01504)
  - Version 0.69.0, dated 22 Dec on the releases page, uses a Rust 1.102 beta; 0.68.0 added loop-termination checks and bounded `BTreeMap`/`BTreeSet` inputs — [releases](https://github.com/model-checking/kani/releases)
- **Verus:** SMT-based proofs in Rust syntax. Release 0.2026.12.20, published 21 Dec — [releases](https://github.com/verus-lang/verus/releases). Its guide lists `HashMap` and strings as supported, and closures, iterators and `impl` types as partial; `BinaryHeap` is not mentioned — [feature list](https://verus-lang.github.io/verus/guide/features.html)
- **Creusot:** v0.16.0 is the latest release, dated 2 Dec, with releases roughly every one to three months in 2026 — [releases](https://github.com/creusot-rs/creusot/releases)

### Inferences

| Option | New dependency | Gives | Misses |
|---|---|---|---|
| Hand-written oracle in existing Go or Rust tests | None | Strong evidence on small plans | Large plans; no proof |
| proptest | One dev crate | Shrinking and better generators | No proof |
| Kani | CI tool | Panic-freedom and exact checks at small sizes | Unbounded claims, unless contracts are written; heap and hash maps likely costly |
| Verus or Creusot | CI tool, annotated or refactored core | Proof for all inputs on the Rust itself | Proof upkeep; edge code stays trusted |
| Proof assistant model | Separate toolchain | Proof of the rules for all inputs | Link to the Rust rests on testing, unless the Rust is also translated |

**Suggested order**
1. Get a ruling on mismatch A.
2. Add the oracle as a test, and compare the worker's order with Go's.
3. Then, if "for all plans" matters, prove one thin slice on indices. Waves are the best candidate: every task placed once, after its dependencies, with no overlaps, and the loop ends. Critical path follows once A is settled.

### Gaps
- Creusot's solver setup, required toolchain and limits: its project page failed to load twice, and the releases page does not say.
- Kani on `HashMap`/`BinaryHeap`: no official statement found; "likely costly" is my expectation.
- No proof effort was measured. I have no basis for a time estimate.
