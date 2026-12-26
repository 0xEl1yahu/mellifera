"""Makes the 8 pilot variants as patches with random names, and the sealed label file. Not kept with the experiment until unsealing."""
import json, random, secrets, subprocess, sys
from pathlib import Path
ROOT = Path("/Users/elibelilty/Projects/go-harnesstool/.worktrees/two-layer")
KEY = ROOT.parent / "fv-key"; OUT = ROOT / "proofs/two-layer/variants"
KEY.mkdir(mode=0o700, exist_ok=True); OUT.mkdir(exist_ok=True)
assert not list(OUT.iterdir())
G, A = "internal/graph/rust/src/graph.rs", "internal/graph/rust/src/area.rs"
def edit(f, *pairs):
    s = (ROOT / f).read_text()
    for a, b in pairs:
        assert s.count(a) == 1, (s.count(a), a); s = s.replace(a, b)
    return s
V = {
 ("F2", "original", "original"): (G, []),
 ("F2", "refactor", "sorted set instead of a heap; follows the last outstanding dependency, so it may name another real loop"): (G, [
   ("use std::cmp::Reverse;\nuse std::collections::{BinaryHeap, HashMap};", "use std::collections::{BTreeSet, HashMap};"),
   ("BinaryHeap::new()", "BTreeSet::new()"),
   ("ready.push(Reverse(i));", "ready.insert(i);"), ("ready.push(Reverse(next));", "ready.insert(next);"),
   ("while let Some(Reverse(i)) = ready.pop() {", "while let Some(i) = ready.pop_first() {"),
   ("            .iter()\n            .map(|dep| index[dep.as_str()])\n            .find(", "            .iter()\n            .rev()\n            .map(|dep| index[dep.as_str()])\n            .find(")]),
 ("F2", "ordinary", "misses a task that depends on itself"): (G, [
   ("                blocks[before].push(i);\n                deps[i].push(before);\n            }\n            waiting.push(t.depends_on.len());\n            if t.depends_on.is_empty() {",
    "                if before == i {\n                    continue;\n                }\n                blocks[before].push(i);\n                deps[i].push(before);\n            }\n            waiting.push(deps[i].len());\n            if deps[i].is_empty() {")]),
 ("F2", "subtle", "only looks for a loop when nothing is ready at the start"): (G, [
   ("        let mut order = Vec::with_capacity(tasks.len());\n        while", "        let stuck = ready.is_empty();\n        let mut order = Vec::with_capacity(tasks.len());\n        while"),
   ("        if let Some(i) = waiting.iter().position(|&n| n > 0) {", "        if let Some(i) = waiting.iter().position(|&n| n > 0).filter(|_| stuck) {")]),
 ("F3", "original", "original"): (A, []),
 ("F3", "refactor", "loops instead of iterator chains; a queue instead of a stack"): (A, [
   ("        let mut stack = vec![node];\n        while let Some(i) = stack.pop() {\n            if self.nodes[i].positions.iter().copied().any(&mut hit) {\n                return true;\n            }\n            stack.extend(self.nodes[i].children.values().copied());\n        }\n        false",
    "        let mut queue = vec![node];\n        let mut next = 0;\n        while next < queue.len() {\n            let i = queue[next];\n            next += 1;\n            for &position in &self.nodes[i].positions {\n                if hit(position) {\n                    return true;\n                }\n            }\n            for &child in self.nodes[i].children.values() {\n                queue.push(child);\n            }\n        }\n        false"),
   ("        area.paths\n            .iter()\n            .any(|(_, path)| self.visit(path, |_| true))", "        for (_, path) in &area.paths {\n            if self.visit(path, |_| true) {\n                return true;\n            }\n        }\n        false")]),
 ("F3", "ordinary", "only notices a containing folder if it came first"): (A, [
   ("        let mut stack = vec![node];\n        while let Some(i) = stack.pop() {\n            if self.nodes[i].positions.iter().copied().any(&mut hit) {\n                return true;\n            }\n            stack.extend(self.nodes[i].children.values().copied());\n        }\n        false",
    "        self.nodes[node].positions.iter().copied().any(&mut hit)")]),
 ("F3", "subtle", "only English letters ignore case"): (A, [
   ("    let mut p = clean(path);\n    if p.is_ascii() {\n        p.make_ascii_lowercase();\n        p\n    } else {\n        p.chars().map(lower).collect()\n    }", "    let mut p = clean(path);\n    p.make_ascii_lowercase();\n    p"),
   ("fn lower(c: char) -> char {\n    if c.is_ascii() {\n        return c.to_ascii_lowercase();\n    }\n    let table = &RULES.lower;\n    match table.binary_search_by_key(&(c as u32), |&(r, _)| r) {\n        Ok(i) => table[i].1,\n        Err(_) => c,\n    }\n}\n\n", "")]),
}
labels = {}
for (fn, label, what), (f, pairs) in V.items():
    name = "v" + secrets.token_hex(3)
    new = edit(f, *pairs); old = (ROOT / f).read_text()
    if label == "subtle" and fn == "F3":
        new = new.replace("    lower: Vec<(u32, char)>,\n    space: Vec<u32>,", "    space: Vec<u32>,").replace("assert_eq!(lower(c), *map.get(&rune).unwrap_or(&c), \"U+{rune:04X}\");", "")
    (ROOT / f).write_text(new)
    d = subprocess.run(["git", "diff", "--", f], cwd=ROOT, capture_output=True, text=True, check=True).stdout
    (ROOT / f).write_text(old)
    (OUT / f"{name}.{fn}.patch").write_text(d)
    labels[name] = {"function": fn, "label": label, "what": what}
(KEY / "labels.json").write_text(json.dumps(labels, indent=1)); (KEY / "labels.json").chmod(0o600)
