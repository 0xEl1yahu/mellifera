# Mellifera graph worker

The Go CLI launches `mellifera-graph` once per command that needs analysis or
evaluation. The process reads a protocol-1 JSON request from stdin and writes
one response to stdout. A handled error includes a diagnostic on stderr.
Go keeps plan validation, identity, claims, rendering and the public exit codes.

Use `scripts/install.sh` at the repository root. It stages a matching CLI and
worker, tests both operations and switches the `mellifera` symlink only after
success. Previous installation directories remain available for rollback.
To revert, run the earlier checkout’s installer or point the link at the
previous pair. An absolute `MELLIFERA_GRAPH_RUST` overrides worker discovery
for tests. Leave it unset for normal use.

## Development

Run `scripts/check.sh` from the repository root with Go 1.27+, Rust, Cargo,
rustfmt and Clippy. The script uses the locked crate versions and builds a
release worker for Go’s temporary test binaries. Cargo needs registry access
on first use unless the dependencies have been cached or vendored. The CLI
and worker never build or download anything.

For an isolated build and performance checks, run the following from the
repository root.

```sh
export CARGO_TARGET_DIR="$(mktemp -d)"
cargo build --locked --release --manifest-path internal/graph/rust/Cargo.toml
export MELLIFERA_GRAPH_RUST="$CARGO_TARGET_DIR/release/mellifera-graph"
go test ./internal/work -run '^$' -bench 'Benchmark(Analyze|Evaluate)' -benchmem
```

These benchmarks include process startup and the Go adapter. The worker
embeds Go’s Unicode tables from `../testdata/arearule.json`. Go verifies that
fixture against its own path rules. A toolchain change that modifies them
needs a joint review of claim checks and worker scheduling.
