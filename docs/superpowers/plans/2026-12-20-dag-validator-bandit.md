# Phase 1 · Move Mellifera’s DAG calculations to Rust

**Review only · 22 December 2026 · main at `2b173f82f3ea2a013d7207b66e11e52bbb204511`**

Build one Rust worker that can replace the Python worker behind the existing Go CLI. Compare both workers on identical inputs. **Phase 1 ends with a tested candidate, a parity report and Ubuntu measurements for Eli to review.** The installed CLI stays on Python throughout the trial.

| Step | Result to review |
|---|---|
| 1. Freeze Python (M0) | A read-only copy of main, the exact requests Go sends and the answers Python gives. Include failures and status snapshots. |
| 2. Prove the process boundary (M1) | A standalone Rust executable reads a one-task `analyze` request from stdin and writes the expected protocol-1 response. A second test checks the error response for a duplicate key. No Go changes. |
| 3. Port the calculations (M2–M6) | One shared graph implementation serves `analyze` for the plan and `evaluate` for the current run. Both work without Python. |
| 4. Check compatibility (M7–M8) | Compare both workers directly. If they agree on every case except explicitly approved differences, point an isolated copy of the Go CLI at Rust and compare the public results. |
| 5. Measure and stop (M9) | Report correctness, latency, CPU, memory and installation impact. Keep the current release in place while Eli reviews the evidence. |

**What moves.** Rust computes order, direct dependants, descendants, priority, waves, critical path, warnings, runnable and skipped tasks, completion and failure causes. Go retains plan admission, fingerprints, plan IDs, run records, claims, worktrees, command execution and output formatting. Each CLI command that needs the worker still starts one process.

**What is ready today.** The [source inventory](#complete-python-inventory), [calculation map](#calculation-map), [proposed Cargo manifest](#rust-dependency-kit-for-the-worktrees) and [five draft Rust tests](#rust-test-suite) are in this document. The lockfile, dependency bundle, worktrees, worker and full test port are future work. The earlier Mac prototype timings are preliminary.

## Decisions before implementation

1. **Architecture and dependencies.** The [current architecture](../../SPEC.md#architecture) specifies embedded Python. Review the isolated Rust trial and its two proposed crates, `serde` and `serde_json`, against [R1, R6 and R8](../../../AGENTS.md), the [spec](https://app.notion.com/p/43438d3412268136b6e0c42b3798b66a) and [build order](https://app.notion.com/p/43638d34122681fa82a2cb90f9ae5153). Keep the four Go packages. Reserve any change to the default runtime for the release decision.
2. **One known scheduling discrepancy.** I recommend using Go’s path rule so `plan`, `next` and `start` agree. This would be a deliberate change from Python. Record the decision before changing expected results.

### The regression case

Give two independent S tasks in the same milestone, A first and B second, the areas `third/x/../a` and `third/a`. [Go admission](../../../internal/graph/graph.go#L220) permits both. [Python](../../../internal/graph/py/mellifera_graph.py#L163) leaves a doubled slash after removing `x/..`. [Go](../../../internal/graph/compute.go#L76) cleans both paths to `third/a`. When A holds a claim, [`start` checks overlap](../../../internal/work/start.go#L432) and can refuse B as `area-in-use`.

| Observable result | Frozen Python | Recommended Rust result |
|---|---|---|
| `plan` waves | `[[A,B]]` | `[[A],[B]]` with a movement warning for B |
| `plan` critical path | `[A]` | `[A,B]` because B waits for A |
| `next` with no statuses | `run=[A,B]` | `run=[A]` |
| `next` with A running | `run=[B]` | `run=[]` and `done=false` |

Keep the original Python output. If Eli accepts the change, save the approved result alongside it and test all four observations plus the Go claim check. Report the difference separately. Any other mismatch blocks integration until explained and resolved.

## One migration DAG

Arrows show prerequisites. Work through M0 to M9 in numerical order, one reviewable slice at a time. M3 and M4 feed both operations. M7 starts once both operations are complete. Use one branch and PR per code slice.

```mermaid
flowchart TD
    M0["M0 · Agree contract and freeze Python inputs"] --> M1["M1 · Rust protocol and one-task analyze"]
    M1 --> M2["M2 · Task indices, order, blocks and errors"]
    M2 --> M3["M3 · Descendants, effort and rank"]
    M2 --> M4["M4 · Area matching and blocker witnesses"]
    M3 --> M5["M5 · Analyze waves, path and warnings"]
    M4 --> M5
    M3 --> M6["M6 · Evaluate statuses, run and skip"]
    M4 --> M6
    M5 --> M7["M7 · Compare both operations with frozen answers"]
    M6 --> M7
    M7 --> M8["M8 · Go adapter · Analyze, Evaluate and NextActions"]
    M8 --> M9["M9 · Measure on Ubuntu and review cutover"]
```

| ID | Proposed change and owner | Evidence required to close |
|---|---|---|
| M0 | Coordinator pins the reference and records the decisions above. Comparison agent captures requests and responses. | Verify the six hashes below. Record the corpus, status snapshots, process outputs and tool versions. Separate shared development fixtures from cases reserved for independent comparison. |
| M1 | Engine agent owns `internal/graph/rust/`, the Cargo files, `src/main.rs` and `src/wire.rs`. | Resolve and lock the crates once, rebuild offline and pass the first two process tests below. Keep this partial worker isolated from the CLI. |
| M2 | Engine agent adds `src/graph.rs` and graph tests. | Exact tie order, direct links, deterministic cycle text and error precedence on both operations. |
| M3 | Engine agent adds `src/rank.rs` and reachability tests. | Diamond counted once, inherited milestone wins, all rank ties settled by file position. |
| M4 | Engine agent adds `src/area.rs` and area tests. | All Unicode scalars and path goldens pass. Show every blocker in order and the approved parent-path result. |
| M5 | Engine agent adds `src/analyze.rs` and analysis tests. | Match all five fields, every warning and every task field including the chain of 1,200. |
| M6 | Engine agent adds `src/evaluate.rs` and run-state tests. | Match all five fields across statuses, including the compact failure response. |
| M7 | Comparison agent replays immutable inputs against the candidate in a separate checkout. | Publish per-field differences, minimum reproductions and the 37-test coverage ledger. Zero unapproved differences. |
| M8 | Integration agent switches the isolated CLI launcher in `internal/work`, adapts its tests and stages both binaries together. | Pass adapter faults, one launch per command, all 69 CLI golden comparisons, run lifecycle tests and offline package smoke tests. |
| M9 | Coordinator measures matched builds and delivers a recommendation to Eli. | Show latency, CPU, memory, sizes, remaining exceptions and rollback. Stop for review before changing the default distribution or removing Python. |

### Worktrees after approval

| Worktree | Starting point and write access |
|---|---|
| `dag-python-ref` | Detached at pinned main. Read-only reference for fixture capture and paired measurements. Python stays unchanged. |
| `dag-rust` | Engine agent starts at pinned main. Writes the Rust crate and its tests only. Base each slice on its reviewed predecessor. |
| `dag-replay` | Comparison agent starts at pinned main. Writes only the comparison harness and reports. Receives the exact candidate binary and its digest for M7. |
| `dag-adapter` | Integration agent starts at the reviewed M7 candidate. Writes only launcher, test and staging changes for the trial. |

The coordinator supplies identical read-only inputs to both workers and records commit and binary digests. Keep the reserved cases with the comparison agent until M7. Restrict each agent’s writes with a sandbox or mounts because linked worktrees share Git metadata. Keep the original checkout untouched and use private scratch repositories for claim and run tests.

## Where the worker fits

| Go entry | What crosses the boundary |
|---|---|
| [`plan FILE`, `plan --run`](../../../cmd/mellifera/main.go#L242), [`run new`](../../../cmd/mellifera/main.go#L705) | `graph.Load` admits the full input. `work.Analyze` calls `graph.Identify`, asks for `analyze` once, checks the answer and fills the plan. |
| [`approve`](../../../internal/work/plansave.go#L93) and [`Frozen`](../../../internal/work/plansave.go#L200) | Analysis also feeds plan freezing and the frozen-plan path for `start`, `brief`, `land`, `release`, `clean` and `log`. Keep writes and work decisions in Go. |
| [`next FILE`](../../../cmd/mellifera/main.go#L363) | Load and identify, then `work.Evaluate` with supplied statuses. Return run, skip, done and failure causes. Avoid constructing the full analysis. |
| [`next --run`](../../../internal/work/actions.go#L47) | `FrozenIdentified` and `NextActions` read the run and call private `evaluate`. Go needs `ranked` here to order actions alongside claims. Changing only the public wrapper misses this path. |
| [`report`](../../../cmd/mellifera/main.go#L613) | `FrozenIdentified` and `RunLog` supply statuses to `Evaluate`. Go renders skipped tasks and their causes. |

**Go owns the original task.** [Admission](../../../internal/graph/graph.go) handles full-plan validity and cycles. [Identity](../../../internal/graph/compute.go#L42) keeps the canonical `tk_` fingerprints, `pl_` ID and dependency order. [Area checks](../../../internal/graph/area.go) still protect work operations. [Rendering](../../../internal/render) keeps public JSON and text. Changing the worker must leave all of these stable.

**Request.** [`request`](../../../internal/work/engine.go#L230) emits protocol integer `1`, operation, milestone IDs in declaration order and tasks in file order. Each task has exactly `id`, `depends_on`, `milestone`, `effort` and `area`. A missing Go slice becomes `[]`. Only `evaluate` receives `statuses`, even when empty (`{}`). Go omits pending and out-of-plan IDs, maps known statuses to `running`, `passed` or `failed` and refuses an invalid enum. A raw worker request naming a foreign status ID must be refused.

**Launch.** [`WorkerSource`](../../../internal/graph/worker.go) embeds the file. [`call`](../../../internal/work/engine.go#L248) runs `MELLIFERA_GRAPH_PYTHON` or `python3` with `-I -B -S -c <source>`. Replace only discovery and launch in the candidate. Resolve a packaged sibling `mellifera-graph` relative to the installed CLI, launch it directly and keep stdin, stdout and stderr separate. No runtime compilation, network, extraction, fallback or extra process. Keep all Go command execution in `internal/work`.

**Response.** Preserve one UTF-8 JSON object plus newline. Echo `protocol` and `operation`, with exactly one of `result` or `error`. A handled worker error returns exit 0 and a diagnostic on stderr. A crash exits nonzero. [Go’s decoder](../../../internal/work/engine.go#L287) rejects unexpected fields, trailing values and missing result, task or warning keys. Preserve typed engine errors and CLI exit 2, invalid plans at exit 1 and work refusals at exit 3.

- [Analysis checks](../../../internal/work/engine.go#L343) cover task order, ID membership, unique priorities, wave membership, full coverage and known warning tasks. [`fill`](../../../internal/work/engine.go#L149) restores original fields and fingerprints, keeps empty `blocks` as `[]`, converts empty `leads_to` and path to nil and maps `problem` to warning text.
- [Evaluation checks](../../../internal/work/engine.go#L185) cover the rank permutation, known unique run and skip lists, disjointness and valid failure-map entries. The public wrapper normalizes empty run and skip. These checks alone cannot tell whether a legal priority, path or failure cause is correct. Compare every field at M7.

## Complete Python inventory

The six tracked Python files contain **2,025 lines and 86,904 bytes**. One file runs in production. The [Go error stub](../../../internal/work/engine_test.go#L270) also embeds a short snippet simulating Python 3.12.9. [CI](../../../.github/workflows/ci.yml) runs the suite on 3.13. The production graph code uses its own heap, sets, integers and trie. The only `graphlib` import is part of the startup benchmark.

| File | Lines | Role |
|---|---:|---|
| [mellifera_graph.py](../../../internal/graph/py/mellifera_graph.py) | 937 | Embedded worker, Python 3.13+, standard library |
| [test_mellifera_graph.py](../../../internal/graph/py/tests/test_mellifera_graph.py) | 612 | 25 tests covering Unicode, path witnesses, corpus results, ordering, large chains, statuses, errors, JSON and process behavior |
| [test_ported_go_tables.py](../../../internal/graph/py/tests/test_ported_go_tables.py) | 357 | 12 tests preserving the former Go tables, including 300 seeded randomized plans |
| [tests/__init__.py](../../../internal/graph/py/tests/__init__.py) | 0 | Test package marker |
| [budget.py](../perf/budget.py) | 88 | Seeded fresh-worker analysis benchmark, 3 warm-ups and 30 samples. Limits use historical Go times plus 25 ms. |
| [timeit.py](../perf/timeit.py) | 31 | Generates plans and times the installed CLI and interpreter startup. Its graphlib import is a timing probe. |

<details>
<summary>Six SHA-256 checksums for the reference worktree</summary>

```text
52a86bd717b696251d20c744f4534942ef6c45bb946d5b4decdce2663172f631  internal/graph/py/mellifera_graph.py
6ef7d146983027706c614c6592867fda6f399ca38b402846d90fdf705fe8bd5e  internal/graph/py/tests/test_mellifera_graph.py
3ef7741024c773a06b85c9bf67de2f9719d7cf99849568c8c3242b6f313f7259  internal/graph/py/tests/test_ported_go_tables.py
e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855  internal/graph/py/tests/__init__.py
d04fa19746e792c790f03993e7e51129cc3af3be78abd761c3edd7db60ed2905  docs/superpowers/perf/budget.py
436cfaf5b7cf401a7420b6b2b7a08ee839347627cc3dfff3c33bd718fbebd3e4  docs/superpowers/perf/timeit.py
```

</details>

## Calculation map

Let `file(t)` be the input position, `pos(t)` the topological position and `B(t)` the direct dependants of task t. Use file indices internally, keep a separate topological index and emit the original IDs. Do not let hash iteration determine output.

| Python source | Behavior to reproduce | Rust implementation to test |
|---|---|---|
| [1–60](../../../internal/graph/py/mellifera_graph.py#L1) | Protocol 1, startup version check, worker errors, heap imports. An old interpreter replies before reading input. | Typed errors and an operation enum. The interpreter check remains a baseline test. Exercise binary discovery and protocol mismatch on Rust. |
| [61–235](../../../internal/graph/py/mellifera_graph.py#L61) | Go Unicode 17 single-rune lowercase and whitespace, lexical slash cleaning, blank filtering, case-insensitive containment by component. `.` covers everything, `/` only absolute paths. Cache each exact ordered area list. | Keep the Go tables pinned. ASCII fast path, component stack and cached original strings. No filesystem lookups. Test `İ`, U+001C, repeated slashes, parent segments and `api` versus `apix`. |
| [236–295](../../../internal/graph/py/mellifera_graph.py#L236) | `AreaIndex` finds ancestors, exact matches and descendants. `conflicts` can stop early. `blockers` returns each placed task once in placement order, with the first matching original path from the waiting task. | Trie in a vector with child indices, iterative traversal, ordered witness collection. Keep boolean and witness queries distinct. |
| [296–454](../../../internal/graph/py/mellifera_graph.py#L296) | Decode a single object. Reject duplicate keys at every depth, incorrect fields, malformed strings, duplicate dependencies, undeclared milestones, unknown statuses and bad efforts. Require unique nonempty milestones and task IDs matching `[A-Za-z0-9._-]+`. | Preserve input field order and error precedence with a [Serde map visitor](https://serde.rs/deserialize-map.html). Check missing, unknown and duplicate fields before projecting typed records. A plain JSON value map would lose duplicates. Keep worker-only cases such as empty task lists. |
| [455–535](../../../internal/graph/py/mellifera_graph.py#L455) | CPython `_json` scanner and encoder with standard-library fallbacks. Compact UTF-8, strict constants and trailing data checks. | `serde_json` byte input and buffered output. Reject `true` or `1.0` as protocol, invalid UTF-8, NaN, Infinity and lone surrogates. Test Python-specific parser diagnostics and raw number edge cases explicitly. |
| [536–613](../../../internal/graph/py/mellifera_graph.py#L536) | `Structure` builds lookups. Refuse duplicate IDs before unknown dependencies before cycles. Kahn’s algorithm always picks the earliest file position currently ready. To name a cycle, follow the first unresolved dependency from the first unresolved task, trim the prefix and close the loop. | Indexed vectors and `BinaryHeap<Reverse<usize>>`. Enqueue newly eligible tasks immediately. Iterative cycle walk preserving dependency order and exact arrow text. |
| [614–643](../../../internal/graph/py/mellifera_graph.py#L614) | `blocks` is direct, in file order. `leads_to` is the union of each child and its descendants, once per ID in topological order. | Build outgoing lists in one pass. In reverse order union packed `u64` rows indexed by `pos`. Enumerate set bits in order for analysis. |
| [644–678](../../../internal/graph/py/mellifera_graph.py#L644) | `in_area` checks containment. Weights S/M/L are 1/2/4. Chain score equals own weight plus the largest child score, default 0. Inherit the earliest milestone of self and all descendants. | Reverse dynamic programming with checked sums. Sort by inherited milestone ascending, dependency chain descending, unique descendant count descending, then file position ascending. Priority is rank plus one. |
| [679–739](../../../internal/graph/py/mellifera_graph.py#L679) | Tasks become due after their last dependency’s wave. In rank order place nonconflicting tasks. Record first due wave and every blocker across missed waves. Merge deferred and newly due tasks by rank. | Remaining counts, wave-local trie and cache keyed by area kind and number placed. Keep wait lists in wave order. Never let a child share its parent’s wave. |
| [740–814](../../../internal/graph/py/mellifera_graph.py#L740) | Group adjacent identical witness paths in movement messages. Compute the longest weighted path over dependencies **and all waits**. Earliest file position wins ties at the start and at each hop. Emit warnings per topological task, movement first, then uncovered Go test files in area order, then L in the first milestone. | Reverse-wave score and successor vectors. Keep priority’s dependency-only score separate. For each non-test `.go` entry check whether the area covers its `_test.go` companion, including containing directories. Preserve text and separators. |
| [815–842](../../../internal/graph/py/mellifera_graph.py#L815) | `analyze` returns `order`, `tasks`, `waves`, `critical_path` and `warnings`. Each ordered task has `id`, `blocks`, `leads_to`, `priority`, `wave` and `on_critical_path`. Warnings have `task`, `field` and `problem`. | Serialize ordered results using borrowed IDs. Both wave and priority start at 1. A chain of 1,200 emits 719,400 descendant references. Avoid duplicating those strings. |
| [843–904](../../../internal/graph/py/mellifera_graph.py#L843) | `evaluate` ranks all tasks by the same rule using integer bit counts. Propagate the earliest topological failure through passed intermediates. Skip pending descendants in topological order. From pending tasks with all dependencies passed, greedily pick by rank, excluding skipped tasks and overlaps with running or already picked tasks. | Use `count_ones` without materializing descendant IDs. Keep a failure index per task. Return `ranked`, `run`, `skip`, `done` and `failed_above`. Map only skipped IDs to their first failure. `done` means no running tasks and an empty `run`, even if `skip` is nonempty. |
| [905–937](../../../internal/graph/py/mellifera_graph.py#L905) | `handle` echoes a string operation after successful object decoding, otherwise null. `encode_response` and `main` frame output and diagnostics. | A thin process around a pure function. Preserve `bad-request`, `duplicate-id`, `unknown-dependency` and `cycle` messages and assert exit behavior. |

**Worked example.** Take tasks A, B, C, D in file order, all S and in one milestone. B and C require A. D requires both B and C. Only B and C share an area. A has two direct dependants and three unique descendants. Its dependency score is 3. File order breaks the B/C tie, so the waves are `[[A],[B],[C],[D]]`. The wait adds B → C, making the critical path worth 4. With A passed, only B can start. With A failed and B passed, C and D are skipped, both cite A and the run is done.

**Cost to watch.** Heap-based topological ordering over V tasks and E dependency edges costs O(E + V log V). Dense descendant rows take `8 × V × ceil(V/64)` bytes plus metadata, 512,000 bytes at 2,000 tasks. Union work can reach O((V + E) × ceil(V/64)). Widely shared areas can produce quadratic wait evidence. Measure sparse graphs and high contention separately. Use checked allocation sizes and iterative walks throughout.

## Rust dependency kit for the worktrees

**Two proposed direct dependencies.** The graph algorithms, process I/O and test runner use Rust’s standard library. Pin the previously benchmarked Rust 1.100.1 toolchain with Cargo, rustfmt and Clippy in the build image, plus a native linker and the matching Rust standard library for each host. Check target availability during provisioning. Keep the existing Go toolchain and Git for integration. Only the reference and existing R5 checks need Python 3.13+.

Proposed `internal/graph/rust/Cargo.toml`, with the binary automatically discovered from `src/main.rs`.

```toml
[package]
name = "mellifera-graph"
version = "0.1.0"
edition = "2024"
publish = false

[dependencies]
serde = { version = "=1.0.230", features = ["derive"] }
serde_json = "=1.0.157"
```

| Crate | Purpose | Source archive |
|---|---|---|
| [serde 1.0.230](https://docs.rs/serde/1.0.230/serde/) | Typed input and output records, enums and custom map handling. Replaces manual Python object projection. | [Download serde](https://crates.io/api/v1/crates/serde/1.0.230/download) |
| [serde_json 1.0.157](https://docs.rs/serde_json/1.0.157/serde_json/) | UTF-8 wire format, compact serialization, fixture parsing and test assertions. Replaces `_json` and `json`. | [Download serde_json](https://crates.io/api/v1/crates/serde_json/1.0.157/download) |

**Transitive inventory.** The earlier prototype resolved `serde_core`, `serde_derive`, `proc-macro2`, `quote`, `syn`, `unicode-ident`, `itoa`, `memchr` and `zmij` for this pair. Cargo should resolve and checksum the isolated manifest once. Review the resulting dependency tree, licenses and checksums, then commit its `Cargo.lock` with M1. The prototype lock also includes unrelated graph crates. Keep it separate. No downloads or new lockfile are part of this draft.

**Why start with standard collections?** The earlier macOS arm64 release prototype measured the following medians in ms for 2,000 mixed tasks, three warm-ups and 30 fresh processes. These were admitted inputs. The prototype lacked full error handling and exposed the parent-path discrepancy. Treat these as selection evidence only.

| Worker | Analyze | Evaluate | What the extra dependency buys |
|---|---:|---:|---|
| Frozen Python | 50.425 | 22.962 | Reference behavior |
| Rust indexed heap and packed words | 14.384 | 4.349 | Direct control over file ties, cycle witnesses and descendant enumeration |
| Rust with FixedBitSet | 14.476 | 4.608 | Library bitset union and counting in place of manual word loops |
| Rust with rustworkx-core and FixedBitSet | 14.547 | 4.727 | Lexicographical topological ordering over a petgraph representation |
| Rust with petgraph closure | 14.671 | 4.698 | Library transitive closure for reachability |

The small differences between Rust variants give little reason to add another graph dependency now. None removes Mellifera’s area rules, wait edges or status policy. Start with `cargo test`, fixed fixtures and an independent small-graph reference algorithm. No development crates are required.

### Provision once after approval

Use a fresh staging directory mounted as `/opt/mellifera-deps` in the coordinator’s build container. Run from the proposed crate directory after adding its first target. Only this provisioning step needs registry access. Review the lock before distributing the bundle.

```sh
cargo generate-lockfile
cargo tree --locked
cargo fetch --locked
cargo vendor --locked --versioned-dirs /opt/mellifera-deps/vendor > /opt/mellifera-deps/config.toml
```

Mount the resulting bundle read-only at the same absolute path for each agent. Give each worktree a private, writable scratch mount at `/scratch` and a preinstalled toolchain. Copy the generated config into the private Cargo home. Run with networking disabled. A missing package or stale lock must fail the build. [Cargo fetch](https://doc.rust-lang.org/cargo/commands/cargo-fetch.html) · [Cargo vendor](https://doc.rust-lang.org/cargo/commands/cargo-vendor.html) · [Cargo test](https://doc.rust-lang.org/cargo/commands/cargo-test.html)

```sh
export CARGO_HOME=/scratch/cargo
export CARGO_TARGET_DIR=/scratch/target
mkdir -p "$CARGO_HOME"
cp /opt/mellifera-deps/config.toml "$CARGO_HOME/config.toml"
cargo fmt --all -- --check
cargo clippy --frozen --all-targets -- -D warnings
cargo test --frozen --all-targets
cargo test --frozen --release --all-targets
cargo build --frozen --release
```

## Rust test suite

### First process tests

The following is proposed content for `internal/graph/rust/tests/protocol.rs`. Add the single-task and duplicate-key cases at M1, the cycle at M2, the shared-area case at M5 and the status case at M6. [Cargo supplies the binary path to integration tests](https://doc.rust-lang.org/cargo/reference/environment-variables.html). These examples exercise the public process from stdin through exit status. They have not been compiled.

```rust
use serde_json::{Value, json};
use std::io::Write;
use std::process::{Command, Stdio};

fn invoke(input: &[u8]) -> Value {
    let mut child = Command::new(env!("CARGO_BIN_EXE_mellifera-graph"))
        .env("LC_ALL", "C")
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .stderr(Stdio::piped())
        .spawn().unwrap();
    child.stdin.take().unwrap().write_all(input).unwrap();
    let out = child.wait_with_output().unwrap();
    assert_eq!(out.status.code(), Some(0), "{:?}", out.stderr);
    assert!(out.stdout.ends_with(b"\n"));
    assert_eq!(out.stdout.iter().filter(|&&b| b == b'\n').count(), 1);
    let reply: Value = serde_json::from_slice(&out.stdout).unwrap();
    assert_eq!(reply["protocol"], 1);
    assert_ne!(reply.get("result").is_some(), reply.get("error").is_some());
    assert_eq!(out.stderr.is_empty(), reply.get("error").is_none());
    reply
}

fn task(id: &str, deps: &[&str], area: &str) -> Value {
    json!({"id":id, "depends_on":deps, "milestone":"M", "effort":"S", "area":[area]})
}

fn analyze(tasks: Vec<Value>) -> Value {
    let req = json!({"protocol":1, "operation":"analyze", "milestones":["M"], "tasks":tasks});
    invoke(&serde_json::to_vec(&req).unwrap())
}

#[test]
fn one_task() {
    assert_eq!(analyze(vec![task("A", &[], "src")]), json!({
        "protocol":1, "operation":"analyze", "result":{
            "order":["A"], "waves":[["A"]], "critical_path":["A"], "warnings":[],
            "tasks":[{"id":"A", "blocks":[], "leads_to":[], "priority":1,
                      "wave":1, "on_critical_path":true}]
        }
    }));
}

#[test]
fn duplicate_status_key() {
    let raw = br#"{"protocol":1,"operation":"evaluate","milestones":["M"],"tasks":[],"statuses":{"A":"passed","A":"failed"}}"#;
    assert_eq!(invoke(raw), json!({"protocol":1, "operation":null,
        "error":{"code":"bad-request","message":"duplicate key \"A\""}}));
}

#[test]
fn closed_cycle() {
    let reply = analyze(vec![task("A", &["B"], "a"), task("B", &["A"], "b")]);
    assert_eq!(reply["operation"], "analyze");
    assert_eq!(reply["error"], json!({"code":"cycle",
        "message":"cycle: A → B → A (each depends on the next)"}));
}

#[test]
fn wait_is_a_path_edge() {
    let reply = analyze(vec![task("A", &[], "Src"), task("B", &[], "src/api")]);
    let result = &reply["result"];
    assert_eq!(result["waves"], json!([["A"],["B"]]));
    assert_eq!(result["critical_path"], json!(["A","B"]));
    assert_eq!(result["warnings"], json!([{"task":"B","field":"area",
        "problem":"moved from wave 1 to wave 2: shares src/api with A"}]));
}

#[test]
fn skip_through_passed_parent() {
    let req = json!({"protocol":1, "operation":"evaluate", "milestones":["M"],
        "tasks":[task("A",&[],"a"),task("B",&["A"],"b"),task("C",&["B"],"c")],
        "statuses":{"A":"failed","B":"passed"}});
    assert_eq!(invoke(&serde_json::to_vec(&req).unwrap()), json!({
        "protocol":1, "operation":"evaluate", "result":{
            "ranked":["A","B","C"], "run":[], "skip":["C"],
            "done":true, "failed_above":{"C":"A"}
        }
    }));
}
```

### Coverage ledger for all 37 existing tests

Track each original method by file and line in the comparison report. Within the Rust crate use unit tests for pure calculations and integration tests for subprocess behavior. Keep the Go suite as an independent observer.

| Source methods | Count | Proposed Rust coverage and acceptance |
|---|---:|---|
| [Worker L98–175](../../../internal/graph/py/tests/test_mellifera_graph.py#L98) | 3 | `area.rs` checks every Unicode scalar against [arearule.json](../../../internal/graph/testdata/arearule.json), shared paths, first witness per blocker and blocker order. |
| [L176–233](../../../internal/graph/py/tests/test_mellifera_graph.py#L176) | 3 | `graph.rs` and `tests/corpus.rs` check order, blocks, closure and chain. File order E←R, Q, R, S must yield Q, R, E, S. Preserve the chain’s under-five-second check on the release build. |
| [L234–318](../../../internal/graph/py/tests/test_mellifera_graph.py#L234) | 3 | `analyze.rs` checks complete corpus answers, wave and warning order, 128 fully shared and 128 disjoint tasks. |
| [L319–427](../../../internal/graph/py/tests/test_mellifera_graph.py#L319) | 6 | `evaluate.rs` checks the corpus, skip precedence, status tables, diamond counts, first failure by topological position and root failure on 1,200 tasks with response size below 48,000 bytes. |
| [L428–557](../../../internal/graph/py/tests/test_mellifera_graph.py#L428) | 6 | `wire.rs` and `tests/protocol.rs` cover graph errors, request errors, evaluate shape, codec agreement, refused and accepted raw JSON. Keep malformed bytes as bytes. Include `1e999`, nesting, duplicate keys and escaped surrogate pairs. Distinguish raw JSON acceptance from request validity. |
| [L558–612](../../../internal/graph/py/tests/test_mellifera_graph.py#L558) | 4 | `tests/protocol.rs` checks C-locale UTF-8 and error processes. Retain interpreter version and import-cost checks on the baseline. Replace those two in candidate packaging tests with wrong or missing executable and successful offline startup without Python. |
| [Former Go tables L79–246](../../../internal/graph/py/tests/test_ported_go_tables.py#L79) | 6 | `tests/plan_tables.rs` covers computation, every wait blocker, links, blocks, cycle refusal for both operations and all 300 seeded shuffled plans. Freeze the generated inputs themselves so Rust need not reproduce Python’s random generator. |
| [L247–357](../../../internal/graph/py/tests/test_ported_go_tables.py#L247) | 6 | `tests/run_tables.rs` covers readiness, shared areas, skip precedence, done, not-run and failed-above tables. |

**Independent checks.** Enumerate tiny DAGs and choose the lexicographically earliest valid file-index ordering by brute force. Compare reachability with per-node walks and trie witnesses with pairwise path scans. Enumerate pending, running, passed and failed states on tiny plans. Check bit boundaries at 63, 64 and 65 tasks. Re-run shuffled input cases to detect accidental dependence on hash order.

**M7 comparison.** Use the M0 fixture set containing raw stdin, stdout, stderr, exit status, input hash and expected operation. Feed exactly the same input to both workers. Compare decoded objects with array order, exact warning and error text, missing versus null versus empty, and newline framing. Report serialization differences separately. Use [25 plans](../../../internal/graph/testdata/corpus) including 19 valid plans and six invalid full plans. Test the latter through Go admission, and separately send invalid protocol requests directly to the worker. Preserve the [rendered goldens](../../../internal/render/testdata/corpus) unchanged.

**M8 adapter tests.** Stage the candidate worker beside the test CLI. Keep interpreter-specific assertions on the frozen baseline and adapt the executable stubs for the candidate. A protocol mismatch must fail. Two different builds speaking protocol 1 can still look compatible, so verify the packaged pair against the recorded build digests before testing. Reuse [engine faults](../../../internal/work/engine_test.go#L252), [launch counting](../../../cmd/mellifera/main_test.go#L603) and [CLI parity](../../../cmd/mellifera/parity_test.go#L28). Exercise missing worker, crash, wrong protocol or operation, malformed response, extra values, missing fields, duplicate or foreign IDs, inconsistent waves, overlapping run and skip, and stderr forwarding. Check exactly one launch on each successful worker path and zero after admission failure. Compare CLI bytes and exit codes for 18 × 3 normal outputs, 6 × 2 invalid outputs and three chain digests. Also verify `next --run` with claims, `report` explanations, plan approval and identity across restarts.

## Ubuntu trial and release review

Use native `linux/amd64` for timing. Pin the [Ubuntu 26.04 LTS base](https://raw.githubusercontent.com/docker-library/repo-info/master/repos/ubuntu/remote/26.04.md) for the build and runtime environments.

```dockerfile
FROM ubuntu:26.04@sha256:59ece4bf6b7ecc5850550e13c2703fd252715fa4b0108bddb402651f68274c4c
```

Record the final image digests, host kernel, CPU, memory limits, toolchains and fixture hashes. The container pins userspace. Run paired measurements in a prestarted offline benchmark container with both workers available. Separately demonstrate the candidate package on a clean runtime image with Git, the Go CLI and Rust worker, without Python or Cargo. Check native macOS arm64 packaging separately.

1. Reuse `budget.py`’s exact seed-1 requests at 5, 50, 500 and 2,000 tasks. Add chains, diamonds, 1,000 independent tasks with disjoint or shared areas, mixed statuses and the [existing Go adapter benchmarks](../../../internal/work/engine_bench_test.go). The two generators use different random streams. Freeze each input once per pair.
2. Measure decoded computation, fresh worker with JSON and pipes, and full CLI separately for both operations. Use three warm-ups per build and 30 paired samples, 15 of each execution order shuffled with a recorded seed. Compare output outside the timed region. Preserve raw samples.
3. Report median, p95 using sorted zero-based index 27 for 30 runs, paired speedups, CPU time, peak RSS, throughput and bytes in and out. Record clean build cost and binary size separately. Keep existing fresh analyze p95 limits of 25, 25.26, 31 and 102.6 ms respectively. Report evaluation and CLI regressions separately before deciding on cutover.

### How to judge the results

- **Stop and fix** any unapproved output difference, changed fingerprint, incorrect error or failed offline launch. Rerun the affected cases and full comparison before scoring a revised build.
- **Report performance by operation and size.** Show Python and Rust p50 and p95 side by side and the paired latency differences. A faster worker can still leave the CLI unchanged. Show both. Flag any missed analysis budget or regression. There is no agreed minimum speedup for `evaluate` or the CLI.
- **Hand off for review** with the tested commit, binary and image digests, dependency lock, all test output, differences, raw timings and proposed upgrade and rollback steps. Eli decides whether the evidence warrants changing the installed CLI.

**Checks for each implementation slice under current [R5](../../../AGENTS.md).** Save the output of these commands alongside the Rust suite above. Revisit the Python command only when its coverage has transferred and the rules have been revised.

```sh
gofmt -l .
go vet ./...
go test -race -cover ./...
python3 -I -B -m unittest discover -s internal/graph/py/tests -t internal/graph/py
```

<details>
<summary>22 December 2026 · R5 output for the current Go CLI and Python worker</summary>

Formatting and vet exited 0 with no output. The graph package result came from the Go test cache. The three direct Python requests in the regression case also reproduced the frozen results above. These checks cover the existing implementation.

```text
$ gofmt -l .
$ go vet ./...
$ go test -race -cover ./...
ok  	github.com/0xEl1yahu/mellifera/cmd/mellifera	31.911s	coverage: 93.0% of statements
ok  	github.com/0xEl1yahu/mellifera/internal/graph	(cached)	coverage: 97.6% of statements
ok  	github.com/0xEl1yahu/mellifera/internal/render	9.686s	coverage: 98.9% of statements
ok  	github.com/0xEl1yahu/mellifera/internal/work	131.052s	coverage: 86.1% of statements
$ python3 -I -B -m unittest discover -s internal/graph/py/tests -t internal/graph/py
.....................................
----------------------------------------------------------------------
Ran 37 tests in 0.894s

OK
```

</details>

## Release decision after Phase 1

A sibling binary changes installation. The [README](../../../README.md#L44) currently describes a Go-only install even though the worker already requires Python. Plain `go install` cannot supply a Rust executable alongside the CLI. Review paired release artifacts, the [skill installer](../../../scripts/install-skill.sh), CI staging for temporary Go test binaries, replacement of the [embedding test](../../../internal/graph/worker_test.go) and retirement of `MELLIFERA_GRAPH_PYTHON`. Test an upgrade, a mismatched pair and rollback to the complete previous release. Keep Python intact until Eli accepts the parity report, performance measurements and installation path.
