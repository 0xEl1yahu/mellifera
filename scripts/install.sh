#!/usr/bin/env bash
# Publish both executables together by switching a single link.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

bin="$(go env GOBIN)"
if [[ -z "$bin" ]]; then
  gopath="$(go env GOPATH)"
  bin="${gopath%%:*}/bin"
fi
if [[ -d "$bin/mellifera" ]]; then
  echo "Cannot install over the directory $bin/mellifera" >&2
  exit 1
fi

target="${CARGO_TARGET_DIR:-$PWD/internal/graph/rust/target}"
cargo build --release --locked --manifest-path internal/graph/rust/Cargo.toml --target-dir "$target"
mkdir -p "$bin"
stage="$(mktemp -d "$bin/.mellifera.XXXXXXXX")"
trap 'rm -rf -- "$stage"' EXIT
go build -o "$stage/mellifera" ./cmd/mellifera
cp "$target/release/mellifera-graph" "$stage/mellifera-graph"
unset MELLIFERA_GRAPH_RUST
"$stage/mellifera" plan internal/graph/testdata/corpus/diamond.json >/dev/null
"$stage/mellifera" next internal/graph/testdata/corpus/diamond.json --passed A >/dev/null

ln -s "${stage##*/}/mellifera" "$stage/entry"
mv -f "$stage/entry" "$bin/mellifera"
trap - EXIT
echo "Installed $bin/mellifera with its worker in $stage"
"$bin/mellifera" version
if [[ "$(command -v mellifera || true)" != "$bin/mellifera" ]]; then
  echo "Put $bin first on your PATH to use this installation." >&2
fi
