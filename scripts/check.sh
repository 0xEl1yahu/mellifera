#!/usr/bin/env bash
# Go tests run from temporary directories, away from the installed pair.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
manifest=internal/graph/rust/Cargo.toml
export CARGO_TARGET_DIR="${CARGO_TARGET_DIR:-$PWD/internal/graph/rust/target}"

unformatted="$(gofmt -l .)"
if [[ -n "$unformatted" ]]; then
  printf '%s\n' "$unformatted" >&2
  exit 1
fi
go vet ./...
cargo fmt --manifest-path "$manifest" --all -- --check
cargo clippy --manifest-path "$manifest" --locked --all-targets -- -D warnings
cargo test --manifest-path "$manifest" --locked --all-targets
cargo test --manifest-path "$manifest" --locked --release --all-targets
cargo build --manifest-path "$manifest" --locked --release
export MELLIFERA_GRAPH_RUST="$(cd "$CARGO_TARGET_DIR/release" && pwd)/mellifera-graph"
go test -race -cover ./...
