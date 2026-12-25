# Bend (HigherOrderCO / bendlang) as a verification option for a small Rust worker

Evidence as of 23 December 2026. Repo files were read at commit `6dda2093` (18 Dec 2026). Nothing was installed, built or run: statements about behaviour come from source, docs and issue threads. "Verified" means read in a primary source.

## Which "Bend" exists now?

### Takeaway
"Bend" now means Bend 2, a released (17 Sep 2026) rewrite with dependent types and a proof checker. It is not the 2024 GPU language on HVM2, and Bend 1 programs and HVM do not carry over.

### Cited Findings
- Current: `bendlang/bend`, latest release v2.0.41 (10 Dec 2026), latest commit 18 Dec 2026, Apache-2.0, not archived — [repo](https://github.com/bendlang/bend), [release](https://github.com/bendlang/bend/releases/tag/v2.0.41)
- "Bend 2 is a new language. Bend 1 programs and HVM do not carry over." — [README](https://github.com/bendlang/bend#limitations)
- Bend 1 (2024): the original parallel language, labelled "superseded by github.com/bendlang/bend" — [Bend1](https://github.com/HigherOrderCO/Bend1). Its author says it "has no significant active userbase" and "was never meant to be used in production" — [HN comment](https://news.ycombinator.com/item?id=49755063)
- HVM2: last commit Aug 2024 — [HVM2](https://github.com/HigherOrderCO/HVM2)
- HVM3: README says "Work In Progress"; last commit 29 Jan 2026 — [HVM3](https://github.com/HigherOrderCO/HVM3)
- HVM4: README says "you're here before launch. Use at your own risk"; last commit 30 May 2026 — [HVM4](https://github.com/HigherOrderCO/HVM4)
- The author says Bend 2 supersedes HVM for raw speed, while HVM remains for lambda-calculus research — [HN comment](https://news.ycombinator.com/item?id=49759386)
- Kind / Kind2, the earlier proof language: last commit Dec 2024, last tagged release v2.0.3-alpha (Dec 2022), not archived — [Kind](https://github.com/HigherOrderCO/Kind)
- SupGen: described by the author as proprietary code — [HN comment](https://news.ycombinator.com/item?id=49747015)
- `HigherOrderCO/Bend2` is only a pointer to the new repo — [Bend2](https://github.com/HigherOrderCO/Bend2)

### Inferences
- Pre-September 2026 articles on Bend (GPU speedups, 24-bit numbers, HVM) do not describe the current language.
- HVM2, HVM3 and Kind look dormant from commit dates; no formal abandonment notice was found.

### Gaps
- No public SupGen release was found, but it was not searched for exhaustively.

## Project health: repo, licence, activity, company

### Takeaway
Very active and very young: about three months since launch, with a small core team, frequent releases and a large open queue.

### Cited Findings
- 26,463 stars and 295 open issues plus PRs; a search showed 161 open issues and 134 open PRs — [repo](https://github.com/bendlang/bend)
- The repo was created 29 Aug 2023, before Bend 2 — [API](https://api.github.com/repos/bendlang/bend)
- About 852 commits since 17 Sep 2026 — [commits](https://github.com/bendlang/bend/commits/main)
- Release pace: v2.0.8 to v2.0.10 all on 18 Sep; v2.0.40 on 6 Nov; v2.0.41 on 10 Dec — [releases](https://github.com/bendlang/bend/releases)
- Top contributors by commits: VictorTaelin 901, nicolas-abril 435, LunaAmora 363 (whole repo history) — [contributors](https://github.com/bendlang/bend/graphs/contributors)
- The project calls itself young: "EXPECT BUGS"; "The compiler (not kernel) is 99% AI-written and not yet fully audited" — [README](https://github.com/bendlang/bend#limitations)
- higherorderco.com now redirects (301) to bend-lang.com — [site](https://higherorderco.com/)
- Business model, quoted from Taelin second-hand: "we ship without a product" — [Akita](https://akitaonrails.com/en/2026/09/19/new-ai-language-just-released-bend-2/)
- History was squashed at launch, drew criticism, and was restored — [HN thread](https://news.ycombinator.com/item?id=49746163)

### Inferences
- The star count includes stars earned by Bend 1, so it overstates Bend 2 adoption.

### Gaps
- No reliable 2026 source on funding, headcount or company finances.

## Does it have dependent types and a proof checker, and how strong is it?

### Takeaway
Yes, shipped today. The kernel has a machine-checked consistency proof in Lean, but the everyday command uses a separate unproven checker, and the translation into the kernel is unproven. At least one real hole in that translation let a false proof through in September.

### Cited Findings
**Theory**
- BendTT: affine dependent type theory with `Type : Type`, impredicative functions and no positivity check. Consistency rests on running code being affine (it may not copy a function) and terminating; erased "dead" code may be inconsistent but cannot count as evidence — [paper source](https://github.com/bendlang/bend/blob/main/bend2/docs/BendTT/main.typ), [guide](https://github.com/bendlang/bend/blob/main/guide/GUIDE.md)
- Termination is mandatory and checked lexicographically, left to right; mutual recursion is banned. `@unsafe` disables the check, and the verdict then fails and names dependent defs — [guide](https://github.com/bendlang/bend/blob/main/guide/GUIDE.md)
- `bendtt.lean` (3,861 lines) states and proves confluence, subject reduction, progress, halting, checker soundness and consistency. A text search found no `sorry` and no `axiom` declarations; it was not compiled here — [bendtt.lean](https://github.com/bendlang/bend/blob/main/bend2/bendtt.lean)

**Two checking levels**
- `bend PROOF.bend` uses the TypeScript checker, which "has no proof and may have bugs"; its success output says "Use --verdict for mathematical validity" — [README](https://github.com/bendlang/bend#limitations), [main.ts](https://github.com/bendlang/bend/blob/main/bend2/main.ts)
- `--verdict` translates to BendTT and runs the Lean-proven kernel. The parser and TypeScript translation are unproven — [paper source](https://github.com/bendlang/bend/blob/main/bend2/docs/BendTT/main.typ)
- `--verdict` needs Lean 4.34.0 installed (elan toolchain, or `$BENDTT` pointing at a built kernel); it compiles the kernel once and caches it — [safe.ts](https://github.com/bendlang/bend/blob/main/bend2/safe.ts)
- Proofs concern Bend's semantics: "The backends can still differ" — [README](https://github.com/bendlang/bend#limitations)

**Track record**
- Issue #2168: on 2.0.32, `--verdict` printed ALL PROOFS CHECK for a file with a definition of type `Empty`. A maintainer called it "a real hole in 2.0.32"; fixed in 2.0.35 (3 Oct). `--check-only` still accepted the file in November because its template is never instantiated; calling it is rejected — [#2168](https://github.com/bendlang/bend/issues/2168)
- Several other "proof of Empty" reports were rejected as erased or unreachable code — [#1176](https://github.com/bendlang/bend/issues/1176), [#1177](https://github.com/bendlang/bend/issues/1177), [#1187](https://github.com/bendlang/bend/issues/1187)
- A bare constructor name matched on an imported type silently becomes a catch-all, so a law can mean something other than intended. Maintainers judged the proof result correct but the missing error a flaw; #1328 is open — [#1716](https://github.com/bendlang/bend/issues/1716), [#1328](https://github.com/bendlang/bend/issues/1328)
- The kernel sometimes rejects or runs out of fuel on proofs the TypeScript checker accepts — [#1193](https://github.com/bendlang/bend/issues/1193), [#2417](https://github.com/bendlang/bend/issues/2417)
- Kernel tests are not in GitHub CI; maintainers run them on their own cluster — [#1312](https://github.com/bendlang/bend/issues/1312)
- Open backend difference: one checked program prints 100 natively but stops on the JS lane — [#2181](https://github.com/bendlang/bend/issues/2181)

**Independent checks**
- A third party translated Bend's core terms to Lean and reports all 86 positive proof tests re-check in Lean's kernel, with no invalid proof accepted — [#2215](https://github.com/bendlang/bend/issues/2215)
- The paper discloses it was written by Claude Opus 5.5 and reviewed by the author; the Lean mechanization was "human-specified, AI-proven" — [paper source](https://github.com/bendlang/bend/blob/main/bend2/docs/BendTT/main.typ)

### Inferences
- Trusted base for `--verdict`: Lean, the kernel's parser, the TypeScript front end and translator, and the reader's understanding of the law. For the running binary, add the Bend compiler, clang and the C runtime.
- Any gate should use `--verdict`, not the default check.

### Gaps
- No peer-reviewed publication or independent academic review of the metatheory was found.
- The current bounty status was not confirmed (X posts were not readable).

## Libraries relevant to this worker

### Takeaway
Base covers lists, a merge sort, string-keyed maps and sets, and strings. There is no native U64 or JSON, and no verified topological sort was found.

### Cited Findings
- Base has `List.sort`, `Map` (keyed by `String`), `Set` and `Array` — [base.bend](https://github.com/bendlang/bend/blob/main/bend2/base.bend)
- "Numbers are Nat, U32 and F32 only"; no JSON or regex; strings are linked lists of characters, "so text processing is slow" — [README](https://github.com/bendlang/bend#limitations)
- U64 is planned with no date — [WONTFIX](https://github.com/bendlang/bend/blob/main/WONTFIX.txt)
- Compiled `Nat` stops the program above 2^48-1 — [WONTFIX](https://github.com/bendlang/bend/blob/main/WONTFIX.txt)
- Community: bend-kit (alpha) has JSON and `U64`, describing `U64` as slow — [bend-kit](https://github.com/paymog/bend-kit)
- Community: bend-collections lists a binary heap, bitset and hash map — [bend-collections](https://github.com/Giulio2002/bend-collections)
- Community: bend-mathlib lists 491 published lemmas on Nat, List, String and others — [bendlib](https://github.com/bendlib/bendlib)
- Official demo proves insertion sort is sorted and a permutation (by counts) — [demo](https://github.com/bendlang/bend/tree/main/demos/proof_insertion_sort)

### Inferences
- Effort sums here are far below 2^48, but Bend stops the program on overflow where Rust's `checked_add` returns an error.

### Gaps
- Community packages' laws were not audited. No graph library with topological-sort, reachability or critical-path proofs was found, but the hub was not searched exhaustively.

## Targets, platforms, interop, distribution

### Takeaway
macOS arm64 and Linux x86_64 are supported and it can emit a native binary. There is no C-ABI library output, so a Go or Rust host would run it as a separate process.

### Cited Findings
- Release archives for darwin arm64/x64 and linux arm64/x64, about 26 to 37 MB; Homebrew and Nix also available; no native Windows — [release](https://github.com/bendlang/bend/releases/tag/v2.0.41), [README](https://github.com/bendlang/bend#limitations)
- Targets: C, Metal, CUDA, JavaScript. Native output needs clang 14+; gcc is unsupported — [README](https://github.com/bendlang/bend#limitations), [WONTFIX](https://github.com/bendlang/bend/blob/main/WONTFIX.txt)
- A native library target is "planned, not scheduled"; today C output is one program with a `main` — [WONTFIX](https://github.com/bendlang/bend/blob/main/WONTFIX.txt)
- Foreign effects can be written in C and JS; proofs do not cover them — [effects guide](https://github.com/bendlang/bend/blob/main/guide/EFFECTS.md)
- The installed CLI checks for updates daily; `BEND_NO_TELEMETRY=1` disables it — [installer](https://bend-lang.com/install.sh)

### Inferences
- The existing process boundary (JSON on stdin and stdout) suits a Bend executable. No stdin effect was found by searching Base for "stdin", and one port wrote its own, so a small unproven C effect may be needed.

### Gaps
- No startup-time measurement was found.

## Is there a route from Rust to Bend?

### Takeaway
No Rust-to-Bend verifier or translator was found. The algorithm would be rewritten; a community tool goes the other way, from Bend to Rust.

### Cited Findings
- RustyBends checks laws at `cargo build`, then emits a subset of pure Bend functions as plain Rust, with law locking and mutation checks. It has 2 stars and was last pushed 2 Dec 2026 — [RustyBends](https://github.com/Josephur/RustyBends)
- bend2rattle translates Bend 2 programs and laws into Rattle — [bend2rattle](https://github.com/audreyt/bend2rattle)
- Language limits that shape a rewrite: closures are single-use, no mutual recursion, no `if`, no match on a computed value, no tactics or proof search, everything annotated — [README](https://github.com/bendlang/bend#limitations), [guide](https://github.com/bendlang/bend/blob/main/guide/GUIDE.md)

### Inferences (from reading the target's Rust source)
- `graph.rs`: the `while let Some(..) = ready.pop()` loop does not shrink a structural argument, so it needs a fuel counter plus a proof that the fuel suffices. The heap needs a community package or a sorted list.
- `rank.rs`: `u64` bitset rows become `U32` words, a package type, or lists.
- `analyze.rs`: greedy waves need a fuel or progress argument; conflict checks are more tractable stated as a predicate on output.
- `area.rs`: Unicode lowercasing and path cleaning are string-heavy, a poor fit for linked-list strings.
- Three possible shapes:
  1. Rewrite the worker in Bend: largest cost, replaces a tested Rust binary.
  2. A small Bend checker that validates the Rust output (order is a permutation, dependencies come first, no conflicts within a wave). The Rust stays as is and the proof covers only the checker.
  3. A Bend model compared with Rust by differential tests: evidence about the model, not a proof about the Rust.
- None of these proves the existing Rust source correct.

## Use, benchmarks and AI authorship

### Takeaway
Real ports exist, mostly experimental. AI agents can write Bend proofs when they can run the checker, but the evidence is vendor-run and small.

### Cited Findings
- Closest analogue: `beads_bend`, a port of a Rust dependency-aware issue tracker. At 26 Sep 2026 on Bend 2.0.20 it matched 2,726 of 2,728 captured cases, but its 73 laws each cover one fixed value, with no quantified `fast == spec` law. A native build took about 8 minutes and 19 GB of RAM. There is no release — [beads_bend](https://github.com/Dicklesworthstone/beads_bend)
- `toon_bend`, also a Rust port: 703 laws, of which 57 hold for every input; its own verdict is HOLD, not SHIP — [toon_bend](https://github.com/Dicklesworthstone/toon_bend)
- Vendor eval (10 Oct 2026): Claude Opus 5.5 passed 20/20 proof tasks with the checker and 0/20 without; $18.24 API-priced for the checker run — [checker-eval](https://github.com/bendlang/checker-eval)
- Vendor checker benchmark (Apple M4 Max, Sept 2026): 12,800 definitions in 0.295s for Bend, 36.177s for Lean, 5.985s for Rocq — [results](https://github.com/bendlang/bend/blob/main/bench/checker/_pin_/apple_m4_max.txt)
- Independent hands-on (19 Sep 2026, v2.0.16): two Rust projects ported by agents; proofs covered "a few percent" of the program, about 93 lines of laws and proofs for roughly 30 lines of code. A deliberately introduced off-by-one was rejected — [Akita](https://akitaonrails.com/en/2026/09/19/new-ai-language-just-released-bend-2/)

### Gaps
- No verified production user was found, and no independent replication of the vendor benchmarks or AI eval.

## Independent criticism

### Takeaway
The main objections are a misleading speed comparison, a novel theory without outside review, thin libraries, and laws that are easy to under-specify.

### Cited Findings
- Benchmarks: Bend skips elaboration, unification and implicit arguments, which Lean, Rocq and Agda perform, so the comparison is between different jobs — [Nezk gist](https://gist.github.com/Nezk/dda0511c492cf9bd673885f0341dca0e). The author agrees others would be faster without inference and calls Bend "very verbose" — [HN comment](https://news.ycombinator.com/item?id=49747848)
- Foundations: the same gist says `Type : Type` with impredicativity needs independent study, and that the running checker differs from the Lean model — [Nezk gist](https://gist.github.com/Nezk/dda0511c492cf9bd673885f0341dca0e)
- Alternatives: Liam Powell had an LLM recreate Bend's demo in SPARK, where GNATprove proved all 12 checks with no separate proof file, against 442 lines of proof in Bend — [blog, 18 Sep 2026](https://blog.liampwll.com/posts/bend_vibe_coding/)
- Under-specified laws: several official demos' laws still passed after behaviour-breaking edits; the reports are closed as completed — [#1904](https://github.com/bendlang/bend/issues/1904), [#1931](https://github.com/bendlang/bend/issues/1931). A similar HTTP server report is open — [#2125](https://github.com/bendlang/bend/issues/2125)

### Inferences
- For this worker Bend suits a contained experiment, not a gate that releases depend on. Its closest fit is the small output checker (shape 2). Reasons to wait: no native U64, a fast-moving language, an unproven translator with a recent real hole, and no route to verifying the existing Rust.
- Because `--verdict` needs Lean 4.34.0, choosing Bend for its strongest guarantee also brings Lean into the toolchain.

### Gaps
- Lobsters returned no usable result.
