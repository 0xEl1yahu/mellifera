#!/bin/sh
# In the Kani container: run.sh F2|F3 HARNESS SECONDS. /src is the variant's internal/ folder. Prints Kani's full output.
set -e
cp -r /cargo /tmp/c; mkdir /tmp/r; cp -r /src /tmp/r/internal; cd /tmp/r/internal/graph/rust
[ "$1" = F2 ] && f=graph || f=area
cat /kani-tests/map.rs > src/kani_map.rs
sed -i 's/^mod graph;/mod graph;\n#[cfg(kani)]\nmod kani_map;/' src/main.rs
sed -i 's/^use std::collections::{BinaryHeap, HashMap};/#[cfg(kani)]\nuse crate::kani_map::HashMap;\nuse std::collections::BinaryHeap;/; s/^use std::collections::{BTreeMap, HashMap};/#[cfg(kani)]\nuse crate::kani_map::HashMap;\nuse std::collections::BTreeMap;/' src/$f.rs
sed -i 's/^use std::collections::{BTreeSet, HashMap};/#[cfg(kani)]\nuse crate::kani_map::HashMap;\nuse std::collections::BTreeSet;/' src/$f.rs
grep -q kani_map::HashMap src/$f.rs
cat "/kani-tests/$(echo $1 | tr F f).rs" >> src/$f.rs
set +e
timeout "$3" cargo-kani --harness "pilot::$2" 2>&1
echo "exit $?"
