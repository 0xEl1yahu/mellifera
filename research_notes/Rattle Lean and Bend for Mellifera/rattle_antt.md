# Rattle and AnTT for verifying the Rust graph worker

Checked 23 December 2026. "Primary" means read in the official repo at its only commit, `3237c149` (17 Dec 2026). Nothing was installed or run. Line counts marked "own count" are `wc -l` over a partial checkout that skips symlinked files, so treat them as approximate. Statements about our worker come from reading `internal/graph/rust/src` locally.

## Who makes it, how current and how stable is it?

### Takeaway
Anthropic makes it (confirmed). It is a six-day-old, single-commit research preview, declared unmaintained, closed to contributions and unfit for production.

### Cited Findings
- The repo is in Anthropic's own GitHub organisation, is "Copyright 2026 Anthropic PBC", and is Apache 2.0 apart from folders with their own notices. — [README](https://github.com/anthropics/rattle)
- "Research preview. Not maintained and not accepting contributions." Not security audited; "Please do not use either for production use cases." — [README](https://github.com/anthropics/rattle)
- One commit, "Initial release", 17 Dec 2026. The GitHub API returned no tags or releases, so there is no version number: the commit hash is the version. — [commits](https://github.com/anthropics/rattle/commits/main)
- 23 Dec snapshot: about 31,900 stars and 676 open issues plus PRs (405 issues and 306 PRs ever filed). Many are jokes or spam, so the count is not a quality signal. — [issues](https://github.com/anthropics/rattle/issues)
- Contract syntax "is still changing". — [REFERENCE.md](https://github.com/anthropics/rattle/blob/main/rattle/docs/REFERENCE.md)
- Accounts writing as the team on Hacker News include sujayakar, bdrisc and rohany. — [HN thread](https://news.ycombinator.com/item?id=50953345). Press names Sujay Jayakar, Ben Driscoll and Rohan Yadav (search summary only, article not opened). — [NewsBytes](https://www.newsbytesapp.com/news/science/anthropic-unveils-new-programming-language-rattle/story)

### Inferences
- With no release cadence, fixes would come from community forks or from us.

### Gaps
- No Anthropic blog announcement was found; the repo is the primary source. The New Stack article returned 403.

## What is plain Rattle versus the Rust dialect, and which Rust features work?

### Takeaway
A `.rs` file is read in the "Rust dialect" and can be proved memory safe with no contracts. Functional proofs need lawful types and contracts in `.rt` files. The std pieces we use exist; serde is the main blocker.

### Cited Findings
- **Dialect:** overflow and bad indices panic, and safety is often proved with no manual proof. That "only shows that the program is safe, so it may still panic, run forever or print the wrong answer". — [GUIDE.md](https://github.com/anthropics/rattle/blob/main/rattle/docs/GUIDE.md)
- **Plain Rattle:** overflow, bounds and casts are proof obligations with no run-time check; types are linear unless they have `Drop`. — [GUIDE.md](https://github.com/anthropics/rattle/blob/main/rattle/docs/GUIDE.md)
- No contract can be written in a `.rs` file; rename it to `.rt` and add `#![dialect(Rust)]`. `.rs` files default to edition 2024 rules. — [dialect README](https://github.com/anthropics/rattle/blob/main/rattle/tests/dialect/README.md)
- In the dialect, `Ord`, `HashMap`, the heap and sorting are "loose": they have no laws and "are proved only safe". Lawful versions come from `std::lang::rust::native`. — [dialect README](https://github.com/anthropics/rattle/blob/main/rattle/tests/dialect/README.md)
- **Missing:** procedural macros, build scripts, a package manager, `union`, `asm!`; the build assumes Bazel, with no registry. — [GUIDE.md](https://github.com/anthropics/rattle/blob/main/rattle/docs/GUIDE.md), [README](https://github.com/anthropics/rattle)
- `rattle/third_party/serde` and `serde_json` hold only licence files, not a usable port. — [third_party](https://github.com/anthropics/rattle/tree/main/rattle/third_party)
- `BinaryHeap` (lawful version) has real contracts: `push` gives a permutation, and `pop` removes a greatest element. — [binary_heap.rt](https://github.com/anthropics/rattle/blob/main/rattle/library/std/src/collections/binary_heap.rt)
- `HashMap` and `BTreeMap` have contracts, including entries and many iterators; a hash map is seen as an unordered entry list. Sorting is specified as a sorted permutation. `LazyLock` is proved safe, but only tests check whom it lets through. Equal heap elements come out in no promised order. — [std README](https://github.com/anthropics/rattle/blob/main/rattle/library/std/README.md), [sort.rt](https://github.com/anthropics/rattle/blob/main/rattle/library/core/src/slice/sort.rt)
- `checked_add` has an exact contract. — [arithmetic.rt](https://github.com/anthropics/rattle/blob/main/rattle/library/core/src/num/unsigned/arithmetic.rt)
- "Iterator chains, closures that capture `&mut`, `dyn`, `Cell` and match guards are hard to prove things about. Use `for` loops". — [rattle skill](https://github.com/anthropics/rattle/blob/main/skills/rattle/SKILL.md)
- A closure for `map` or `filter` that needs a fact about its items gets no generated proof. — [proof-terms README](https://github.com/anthropics/rattle/blob/main/rattle/compiler/proving/proof-terms/README.md)
- **Independent test of unmodified crates:** of 20 small dependency-free libraries, 12 compiled and 9 were proved, for memory safety only, each through one small program. — [rust-on-rattle](https://github.com/vibed-and-tested/rust-on-rattle)

### Inferences
- An existing Cargo crate is not consumed as such: sources can be reused, but Cargo metadata, dependencies and derives cannot.
- Our worker derives `Serialize`/`Deserialize` and uses `serde_json` in `wire.rs`, `request.rs`, `main.rs`, `area.rs`, `analyze.rs` and `evaluate.rs`, plus `json!` in `graph.rs`. All of that needs replacing.
- Definitions exist in the library for the less common methods checked: `flat_map`, `iter::from_fn`, `try_reserve_exact`, `div_ceil`, `or_insert_with`, `sort_unstable_by_key`, `trim_end_matches`. Existence does not show that our calls type-check.
- For functional proofs, `Rank::descendants` (`flat_map`/`from_fn`) and `AreaIndex::visit` (a `FnMut` capturing `&mut`) should become loops. The heap's unspecified order for equal elements does not matter to `Graph::new`, because it pushes distinct indices.

### Gaps
- Whether `graph.rs` and `rank.rs` compile in the dialect once serde is removed is untested.

## What is AnTT like, and what libraries and automation exist?

### Takeaway
AnTT is an Agda-like cubical type theory with tactics, built for agent-written proofs. Finite sets, multisets, permutations and sorting are available; no topological-sort or DAG-scheduling library was found.

### Cited Findings
- It implements predicative Cartesian cubical type theory. Unlike Lean it has no mutable goal state; unlike Agda it has a kernel that rechecks elaborated terms. Definitions are opaque by default. Classical axioms are opt-in. — [AnTT README](https://github.com/anthropics/rattle/blob/main/antt/README.md)
- Automation includes `grind`, `grind_qf`, `omega`, `simp`, `rw` and a default tactic, but "Tactics do no induction". — [rattle skill](https://github.com/anthropics/rattle/blob/main/skills/rattle/SKILL.md)
- `port/collections` has `Finset`, `Multiset` (lists up to permutation), `Fintype`, orders and lattices. — [collections README](https://github.com/anthropics/rattle/blob/main/antt/port/collections/README.md)
- The Mathlib translation covers all but 88 of 230,940 theorems outside tactics and deprecated names, and has `SimpleGraph` examples. — [mathlib README](https://github.com/anthropics/rattle/blob/main/antt/mathlib/README.md), [Graphs.antt](https://github.com/anthropics/rattle/blob/main/antt/mathlib/examples/src/Graphs.antt)
- Rattle's Bazel rules "have no target for the full Mathlib translation", so it is not readily usable from Rattle proofs. — [REFERENCE.md](https://github.com/anthropics/rattle/blob/main/rattle/docs/REFERENCE.md)

### Inferences
- We would define dependency edges, reachability, longest chain and wave validity ourselves, over lists of naturals.

### Gaps
- The search for DAG material covered file names and a partial checkout, not every file of the translation.

## What does the verified backend cover, and what is trusted?

### Takeaway
The proof runs from the compiler's intermediate form (MIR) to x86-64 Linux bytes. Source-to-MIR, AnTT and the machine model are trusted. macOS arm64 is not supported officially.

### Cited Findings
- A verified build promises no undefined behaviour, that `main`'s contract holds, and termination if `main` is total. It may still abort on stack or heap exhaustion, and says nothing about time or memory. — [THREAT_MODEL.md](https://github.com/anthropics/rattle/blob/main/rattle/docs/THREAT_MODEL.md)
- **Trusted:** AnTT's kernel, elaborator and cache; the front end; specifications and library contracts; the x86/Linux models; the driver; the unverified `rattle` executable; Bazel. The borrow checker and proof generator are not trusted. "No person has read the kernel line by line." — [THREAT_MODEL.md](https://github.com/anthropics/rattle/blob/main/rattle/docs/THREAT_MODEL.md)
- The front end "silently miscompiles some programs"; a proof then describes the MIR, not the source as read. — [THREAT_MODEL.md](https://github.com/anthropics/rattle/blob/main/rattle/docs/THREAT_MODEL.md)
- An AI-agent audit found no backend miscompilation in proved builds without foreign code, but about 40 front-end bugs, some still open. — [THREAT_MODEL_DETAILS.md](https://github.com/anthropics/rattle/blob/main/rattle/docs/THREAT_MODEL_DETAILS.md)
- **AnTT soundness:** its authors count 31 cases since 31 Aug where a false statement was checked, 21 of them through the cache; 8 are open and none was met by users. They say the main kernel has "days of attack behind it, not months, and may have holes", and no outsider has audited it. — [AnTT overview](https://github.com/anthropics/rattle/blob/main/antt/docs/overview.md)
- A second, slow kernel has a consistency proof made via Aeneas, but that proof is unpublished and excludes axioms. — [AnTT overview](https://github.com/anthropics/rattle/blob/main/antt/docs/overview.md)
- **Targets:** "We currently only support x86-64 Linux with no glibc." — [README](https://github.com/anthropics/rattle)
- **Unofficial Mac ports:** rattle-arm checks proofs on the Mac up to MIR, but "No theorem covers the ARM executables". — [rattle-arm](https://github.com/jiayaoqijia/rattle-arm). rattle-mac links unproved builds, according to a community index. — [awesome-rattle](https://github.com/mikamika06/awesome-rattle)

### Inferences
- On the user's Mac, the headline machine-code guarantee is unavailable. On Linux x86-64 it would apply only to a whole Rattle executable with no foreign code.

### Gaps
- The full soundness ledger and the community ports' claims were not checked.

## What is the tooling like?

### Takeaway
The official route is heavy: hours to bootstrap, Bazel, Linux only. Community prebuilt compilers and CI actions shorten it but add trust.

### Cited Findings
- Bootstrapping takes 4 to 6 hours on 12 cores with 32 GiB. Ordinary use needs x86-64 Linux with AVX2, 16 GiB, about 10 GB of disk, gcc and Bazelisk. The first check of the logic and library takes about 5 minutes on 12 cores. — [Rattle README](https://github.com/anthropics/rattle/blob/main/rattle/README.md)
- `.dev` targets recheck only what changed; the skill says a small crate takes seconds. — [rattle skill](https://github.com/anthropics/rattle/blob/main/skills/rattle/SKILL.md)
- Unofficial: rattleup (prebuilt x86-64 Linux compiler), hiss (Cargo-like, no Bazel) and setup-rattle GitHub Actions. — [awesome-rattle](https://github.com/mikamika06/awesome-rattle)
- AnTT ships a language server and editor grammars. — [AnTT README](https://github.com/anthropics/rattle/blob/main/antt/README.md)
- Two official agent skills ship with the repo. The Rattle one says to "expect twenty runs or more" and warns agents not to pass by weakening contracts. — [rattle skill](https://github.com/anthropics/rattle/blob/main/skills/rattle/SKILL.md)

### Gaps
- No independent benchmark of agents' proof success was verified.

## What real uses exist, and what do proofs cost?

### Takeaway
Official demos are substantial, but none is a graph scheduler. In the examples counted, AnTT text is several times the code.

### Cited Findings
- Official demos: an expression compiler, zlib (three implementations against a specification of about 500 lines) and a ray tracer. — [README](https://github.com/anthropics/rattle)
- Own counts, code / specs / other AnTT lines: `cat` 139 / 106 / 717; `quadratic` 40 / 50 / 324; [`exprc`](https://github.com/anthropics/rattle/tree/main/rattle/examples/exprc) 858 / 513 / 6,972; [`zlib`](https://github.com/anthropics/rattle/tree/main/rattle/examples/zlib) 5,693 / 6,506 / 13,470.
- "Most proofs come to a few short lemmas by induction." — [rattle skill](https://github.com/anthropics/rattle/blob/main/skills/rattle/SKILL.md)

### Inferences
- Specs plus proofs come to about 3.5 to 9 times the code in those four. Our algorithmic files are roughly 650 non-test lines, so full functional proof could mean about 2,000 to 6,000 lines of AnTT. This is a rough extrapolation, not a quote; a few chosen properties would cost less.

### Gaps
- No published person-hours or token costs were found. GitHub repo searches for a Rattle topological sort and for verified graph algorithms returned nothing.

## How could it slot in?

### Takeaway
Replacing the executable is the only option that keeps Rattle's end-to-end guarantee, and it means a port. Linking a proven core into Rust loses the verdict. Proofs over the existing Rust need a third-party prototype.

### Cited Findings
- "A program that foreign code calls into needs `proved = False`." Calls out to C or Rust take their contracts as axioms, and no theorem covers the executable. — [GUIDE.md](https://github.com/anthropics/rattle/blob/main/rattle/docs/GUIDE.md)
- Incremental adoption inside a Rust crate graph is listed as an open question. — [README](https://github.com/anthropics/rattle)
- `cargo-antt` checks ordinary Rust through Charon, Aeneas and AnTT. It covers a small safe subset (monomorphic types, slices, some `Vec`/`VecDeque`), runs on x86-64 Linux, and its integration code has no licence. — [author's post](https://gavinray97.github.io/blog/bringing-anthropics-rattle-proof-checker-rust)

### Inferences
| Route | What it gives | What it costs |
|---|---|---|
| Replace the worker executable | Contracts down to x86-64 Linux bytes; Go still launches a process and speaks JSON | Rewrite JSON handling, Bazel build, no official Mac binary |
| Proven core linked into Rust | Contracts checkable in a separate proved crate; the linked program has no verdict | FFI plus two toolchains |
| Proofs over existing Rust | Rust stays the shipped code | The prototype's listed subset omits our `HashMap`, `BinaryHeap` and general closures |
| Side model or port, compared with the worker by tests | Low risk; can start with `Graph::new` | Shows agreement on tests, not proof of the Rust |

- The least committing trial is a Linux-only CI port of `Graph::new` over integer indices, proving that the order is a permutation, respects every edge and picks the lowest ready index, then comparing it with the Rust worker on the existing corpus.

## What do independent critics say?

### Takeaway
The main criticisms are that specifications can be wrong, that the guarantees are hard to assess, and that the project is very new.

### Cited Findings
- Modestas Valauskas (19 Dec) found three cases where the verified parser rejects reasonable programs because its specification says so: a proof "can't prove that the specification says what its authors meant". Two are fixed in a community fork. — [post](https://modulovalue.com/blog/bugs-in-a-verified-parser/)
- Commenter johnbender wrote that the compiler's guarantees "are afaict not well articulated", in contrast to CompCert's. — [HN thread](https://news.ycombinator.com/item?id=50953345)
- Commenter semolinapudding questioned choosing cubical type theory, citing efficiency and less-understood metatheory. Separately, bdrisc (writing as a team member) defended the kernel by pointing to red teaming and the second, proved kernel. — [HN thread](https://news.ycombinator.com/item?id=50953345)

### Gaps
- A "lineage audit" on Hacker News (235 points) timed out and was not read. — [link](https://www.garygitton.com/notes/rattle-lineage-audit)
- The third-party tutorial sites named in the brief were not used as evidence for anything here.
