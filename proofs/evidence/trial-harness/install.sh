#!/bin/bash
# Installs each tool in turn. Verifies checksums. Touches only .worktrees/toolchains and Docker.
set -uo pipefail
T=/Users/elibelilty/Projects/go-harnesstool/.worktrees/toolchains; R=/Users/elibelilty/Projects/go-harnesstool/.worktrees/results; : > $R/install.tsv
now(){ perl -MTime::HiRes=time -e 'printf "%.2f",time'; }
step(){ local n=$1; shift; local a=$(now); "$@" > $R/install-$n.log 2>&1; local rc=$?; printf '%s\t%s\trc=%s\n' "$n" "$(echo "$(now)-$a"|bc)" $rc | tee -a $R/install.tsv; return $rc; }
sum(){ echo "$2  $1" | shasum -a 256 -c -; }
export ELAN_HOME=$T/elan
elan_dl(){ curl -fsSL -o $T/dl/elan.tgz https://github.com/leanprover/elan/releases/download/v4.5.0/elan-aarch64-apple-darwin.tar.gz && sum $T/dl/elan.tgz 168e74a381e01c4d6d322f04dc72ab08fec416cbfb3aaa7805f209231f61acf6 && tar -xzf $T/dl/elan.tgz -C $T/elan-dl; }
elan_init(){ $T/elan-dl/elan-init -y --no-modify-path --default-toolchain none; }
step lean-elan elan_dl && step lean-init elan_init
step lean-4.37.1 $ELAN_HOME/bin/elan toolchain install leanprover/lean4:v4.37.1
bend_dl(){ curl -fsSL -o $T/dl/bend.tgz https://github.com/bendlang/bend/releases/download/v2.0.41/bend-2.0.41-darwin-arm64.tar.gz && sum $T/dl/bend.tgz b3a18025cd441230238c7e973703732686761b7d6dc7a365397174865606d8b9 && tar -xzf $T/dl/bend.tgz -C $T/bend; }
step bend-2.0.41 bend_dl
step bend-needs-lean-4.34.0 $ELAN_HOME/bin/elan toolchain install leanprover/lean4:v4.34.0
step rattle-image docker pull --platform linux/amd64 ghcr.io/rattle-tools/rattle@sha256:9786faaf086caa04caf3fe64127c41d73af601261d56923664b99c30f3c82944
du -sh $T/elan/toolchains/* $T/bend >> $R/install.tsv
