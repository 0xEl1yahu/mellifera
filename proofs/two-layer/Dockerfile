# Every download is pinned by SHA-256. Debian packages aren't, so the built image's own ID is what gets frozen.
FROM --platform=linux/arm64 debian:stable-slim@sha256:09afc6087a444deec19abd798c3329eb75ced50e45e37455e4fe638ef4bc84db AS base

# Bend's second checker, compiled from the source Bend ships, with the Lean version Bend names.
FROM base AS kernel
RUN apt-get update && apt-get install -y --no-install-recommends zstd
ADD --checksum=sha256:40b04fdb7fb849d3c80e10c3bbeebc7b7354b6d3f07450b9168c2149b40d2a82 https://github.com/leanprover/lean4/releases/download/v4.34.0/lean-4.34.0-linux_aarch64.tar.zst /dl/lean.tar.zst
ADD --checksum=sha256:1e4b6a30b60b5f0186d69230a3d1ffacf7fb01d00e40573880a0c44e6074ee00 https://github.com/bendlang/bend/releases/download/v2.0.41/bend-2.0.41-linux-arm64.tar.gz /dl/bend.tgz
RUN mkdir /lean /trust && tar -C /lean --strip-components=1 -xf /dl/lean.tar.zst && tar -C /trust -xzf /dl/bend.tgz \
 && cd /tmp && cp /trust/bend/bend2/bendtt.lean . && /lean/bin/lean -c bendtt.c bendtt.lean \
 && /lean/bin/leanc -O3 -DNDEBUG bendtt.c -o /trust/kernel

# The gate: Bend, the kernel and one script. No compiler, no shell tools beyond Debian's.
FROM base AS gate
COPY --from=kernel /trust /trust
COPY inside.sh /trust/inside.sh
RUN chown -R root:root /trust && chmod -R a+rX,go-w /trust && chmod 755 /trust/inside.sh /trust/kernel \
 && cd /trust && find . -type f ! -name SUMS -print0 | sort -z | xargs -0 sha256sum > SUMS

# Compiles approved Bend checkers. Never decides anything.
FROM gate AS bendc
RUN apt-get update && apt-get install -y --no-install-recommends clang

# Builds and runs the Rust worker, offline.
FROM base AS rust
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates gcc libc6-dev xz-utils python3 patch
ADD --checksum=sha256:480fe52727ce7372f0b2597c24e462bb3f25d1dc534a05c3e003cf7254e69153 https://static.rust-lang.org/dist/rust-1.100.1-aarch64-unknown-linux-gnu.tar.xz /dl/rust.tar.xz
RUN mkdir /tmp/r && tar -C /tmp/r --strip-components=1 -xf /dl/rust.tar.xz && /tmp/r/install.sh --prefix=/usr/local --components=rustc,cargo,rust-std-aarch64-unknown-linux-gnu >/dev/null && rm -rf /tmp/r
COPY --from=crate Cargo.toml Cargo.lock /fetch/
RUN mkdir /fetch/src && echo 'fn main(){}' > /fetch/src/main.rs && cd /fetch && CARGO_HOME=/cargo cargo fetch --locked && chmod -R a+rX /cargo

# Kani 0.69.0 brings its own compiler, a beta of 22 December 2026, not CI's 1.100.1.
FROM rust AS kani
RUN apt-get install -y --no-install-recommends clang
ADD --checksum=sha256:dbf9545e7a4d9c0daeb0e66ac095c3d9dd42aeb89acb976ccf942d41ea6925ec https://github.com/model-checking/kani/releases/download/kani-0.69.0/kani-0.69.0-aarch64-unknown-linux-gnu.tar.gz /dl/kani.tgz
ADD --checksum=sha256:ba2b26ff198896854a4a1fee01d571d5781d7279dc63bf0a6f6001c855ded271 https://static.rust-lang.org/dist/2026-12-22/rustc-beta-aarch64-unknown-linux-gnu.tar.xz /dl/k/
ADD --checksum=sha256:80f6aa7182b83907b756f22f34c86f18b2e78b3f4627e687d7931f775552124b https://static.rust-lang.org/dist/2026-12-22/rust-std-beta-aarch64-unknown-linux-gnu.tar.xz /dl/k/
ADD --checksum=sha256:8557aa4f51b73e43baee103d24ea0cf1b0251b83d38aea07830504c738b5112c https://static.rust-lang.org/dist/2026-12-22/cargo-beta-aarch64-unknown-linux-gnu.tar.xz /dl/k/
ADD --checksum=sha256:69d847907bec56d55a80e710649fbfe424aed20b6c2cb0955e919cb6ce3a7709 https://static.rust-lang.org/dist/2026-12-22/rustc-dev-beta-aarch64-unknown-linux-gnu.tar.xz /dl/k/
ADD --checksum=sha256:cd6f47a3bd951f8026a9a432f24cc1667a317ab201d0aa97888ccdb5d63160d3 https://static.rust-lang.org/dist/2026-12-22/llvm-tools-beta-aarch64-unknown-linux-gnu.tar.xz /dl/k/
ADD --checksum=sha256:1c7e55caf79f339c055ba1791ce21c7f43d84c939c988f07f69767ccdf406a3a https://static.rust-lang.org/dist/2026-12-22/rust-src-beta.tar.xz /dl/k/
RUN mkdir /kani && tar -C /kani --strip-components=1 -xzf /dl/kani.tgz \
 && for f in /dl/k/*.xz; do mkdir /tmp/x && tar -C /tmp/x --strip-components=1 -xf $f && /tmp/x/install.sh --prefix=/kani/toolchain >/dev/null && rm -rf /tmp/x || exit 1; done \
 && ln -s kani-driver /kani/bin/cargo-kani && chmod -R a+rX /kani
