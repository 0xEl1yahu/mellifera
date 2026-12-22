# Rust graph worker trial

The default Go build still uses the embedded Python worker. The `rustgraph`
build tag selects a standalone Rust worker for both protocol-1 operations.
It reads one request from stdin, writes a single JSON line and exits. The
tagged CLI uses the executable beside it, with no Python fallback.

Build a local pair from the repository root with Rust 1.100.1 and Go 1.27.
Use a fresh directory so the installed CLI stays unchanged.

```sh
stage="$(mktemp -d)"
export CARGO_TARGET_DIR="$stage/target"
cargo build --release --locked --manifest-path internal/graph/rust/Cargo.toml
cp "$stage/target/release/mellifera-graph" "$stage/"
go build -tags rustgraph -o "$stage/mellifera" ./cmd/mellifera
"$stage/mellifera" plan internal/graph/testdata/corpus/diamond.json
"$stage/mellifera" next internal/graph/testdata/corpus/diamond.json --passed A
```

Run the Rust tests and both Go configurations. Go places test binaries in
temporary directories. Use an absolute worker path only for the tagged test
command. The default build uses `MELLIFERA_GRAPH_PYTHON` as before.

```sh
cargo test --locked --all-targets --manifest-path internal/graph/rust/Cargo.toml
go test -race -cover ./...
MELLIFERA_GRAPH_RUST="$stage/mellifera-graph" go test -tags rustgraph -race -cover ./...
```

Keep both artifacts from the same revision together. Record their checksums
before transfer. The adapter checks the protocol but cannot distinguish two
different builds speaking the same protocol. For rollback, return to the
existing untagged CLI.

The approved difference concerns parent path components. The worker uses
Go's lexical path rules so `third/x/../a` overlaps `third/a`. The two tasks
wait for each other in priority order, consistent with Go's claim check.
The Unicode tables come from the repository's Go-generated area fixture,
which is embedded at Rust compile time.
