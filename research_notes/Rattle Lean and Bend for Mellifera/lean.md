# Lean 4 for verifying the Rust graph worker

Evidence gathered 23 December 2026. The research agent for this strand was stopped before it wrote anything up. These notes were written afterwards from the sources it had fetched, so some are its summaries of pages, not direct readings. Nothing was installed or run.

## Status

- Lean 4.37.1 was the latest stable release (17 Dec 2026), Apache-2.0. Stable releases came roughly monthly through 2026: 4.33.0 on 10 Aug, 4.34.0 on 14 Sep, 4.35.0 on 12 Oct, 4.36.0 on 16 Nov, 4.37.0 on 14 Dec. [Releases](https://github.com/leanprover/lean4/releases)
- The Lean FRO's current roadmap keeps investing in `grind`, `bv_decide` and the verification-condition generator. It doesn't directly address backward compatibility. [Roadmap](https://lean-lang.org/fro/roadmap/y4-1)

## Route 1: translate the Rust into Lean (Aeneas, Hax)

- Aeneas translates a subset of safe Rust, through Charon, into Lean. It has no stable release, only nightlies. [Aeneas](https://github.com/AeneasVerif/aeneas)
- It pins its own versions: Lean 4.36.0 with Mathlib 4.36.0, and Charon on Rust nightly-2026-11-25.
- Stated limits: `return` inside nested loops, `break`/`continue` to outer loops, and generic types instantiated with mutable references. External functions without a model need a hand-written, trusted one.
- Open issues cover closures that mutate captured variables ([#1576](https://github.com/AeneasVerif/aeneas/issues/1576)), a `break` in a `for` loop over `iter().rev()` ([#1628](https://github.com/AeneasVerif/aeneas/issues/1628)), a missing model for `Iterator::chain` ([#1511](https://github.com/AeneasVerif/aeneas/issues/1511)) and functions on strings ([#838](https://github.com/AeneasVerif/aeneas/issues/838)).
- A code search of the repo returned no hits for `BinaryHeap`. The `HashMap` hits include its own hash-map test case; no model of the standard library's `HashMap` was seen, but this was not checked exhaustively.
- Hax 0.5.1 (tagged 16 Dec 2026) uses a modified Aeneas for its Lean backend. It trusts the Rust compiler, Charon, Aeneas, its library models and Lean. [Trust page](https://pereq.dev/hax/manual/faq/trust/)
- Production use: Microsoft verified ML-KEM and SHA-3 Rust code used in Windows insider builds (13 Jul 2026). [Microsoft](https://www.microsoft.com/en-us/research/blog/verifying-rust-cryptography-in-symcrypt-from-standards-to-code)
- Scale of that project: 25,729 lines of Rust and 237,160 lines of Lean, of which 30,253 were generated. [Paper](https://arxiv.org/abs/2609.15648)
- An outside team reported having to replace a generic function with a single-type model, and version mismatches between Aeneas, Hax and Mathlib. [Experience report](https://arxiv.org/html/2605.30106)

## Route 2: prove a Lean model, then test the Rust against it

- AWS's Cedar does this: 1,673 lines of Lean model, 5,714 of proof, 15,693 of production Rust. Proofs check in about 3 minutes. Proof work found 4 bugs; differential and property testing found 21. [Paper](https://arxiv.org/html/2407.01688v1)
- The same paper lists 9 bugs that testing missed.
- CI in Cedar's spec repo installs Lean, builds the proofs, lints for unchecked theorems, then runs differential tests. [cedar-spec](https://github.com/cedar-policy/cedar-spec)

## Route 3: run compiled Lean (a proven checker or worker)

- The C interface "should be considered unstable". [Reference](https://lean-lang.org/doc/reference/latest/Run-Time-Code/Foreign-Function-Interface/) A separate process avoids it.
- A minimal binary is about 6 MB. Importing Lean's own JSON module took one to 119 MB on Linux in Oct 2026; a relinking workaround gave 4.6 MB. [Issue #5274](https://github.com/leanprover/lean4/issues/5274)
- Lean's runtime is trusted, not proved. In April 2026 a fuzzer found a buffer overflow in it while testing a verified zip library. [Write-up](https://kirancodes.me/posts/log-who-watches-the-watchers.html)

## Existing material for DAGs

- `mbrcic/algodesign` states and proves Kahn's algorithm in Lean 4: a topological order, or the set of stuck vertices. Its Kahn file is 559 lines and a text search found no `sorry`. It uses a first-come queue, not lowest index first. [Repo](https://github.com/mbrcic/algodesign)
- `exaspec/leanexe` has a topological sort with a 753-line proof file. [Repo](https://github.com/exaspec/leanexe)
- Neither was built or reviewed. No proof of the critical path or of area-aware waves was found.

## Mathlib cost

- One project reported 5.7 GB for Mathlib in its build folder, an 8.2 GB total, and 50-minute uncached CI builds (Nov 2025). [Zulip](https://leanprover-community.github.io/archive/stream/113488-general/topic/Cache.20on.20GitHub.20Actions.html)

## How well AI writes Lean proofs

- Microsoft: agents wrote about 5,100 theorems. On 7 hard proofs, Opus 5 closed all 7 at a mean of $15.40 each. The authors stress that people must still review theorem statements. [Paper](https://arxiv.org/abs/2609.15648)
- Vero (repository-scale benchmark): the best agent fully solved 24 of 43 projects. [Paper](https://arxiv.org/abs/2608.13522)
- Galois (Sept 2025): one practitioner found AI formalisation "way slower than if I'd done it by hand". [Article](https://www.galois.com/articles/claude-can-sometimes-prove-it)

## Gaps

- No startup time for compiled Lean executables was found.
- How often monthly upgrades break proofs was not quantified.
- No attempt was made to run Aeneas on this crate.
