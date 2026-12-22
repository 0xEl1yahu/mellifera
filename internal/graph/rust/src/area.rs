//! Lexical path matching shared with Go's area and claim rules.
use std::collections::{BTreeMap, HashMap};

fn clean(path: &str) -> String {
    let rooted = path.starts_with('/');
    let mut parts = Vec::new();
    for part in path.split('/') {
        match part {
            "" | "." => {}
            ".." if parts.last().is_some_and(|&p| p != "..") => {
                parts.pop();
            }
            ".." if rooted => {}
            _ => parts.push(part),
        }
    }
    if rooted {
        format!("/{}", parts.join("/"))
    } else if parts.is_empty() {
        ".".into()
    } else {
        parts.join("/")
    }
}

// Use the tables checked by Go's arearule_test.go. Rust's Unicode version
// can differ, and full lowercasing can expand a single character (İ).
#[derive(serde::Deserialize)]
struct Rules {
    lower: Vec<(u32, char)>,
    space: Vec<u32>,
}
static RULES: std::sync::LazyLock<Rules> = std::sync::LazyLock::new(|| {
    serde_json::from_str(include_str!("../../testdata/arearule.json")).expect("Go area tables")
});

fn lower(c: char) -> char {
    if c.is_ascii() {
        return c.to_ascii_lowercase();
    }
    let table = &RULES.lower;
    match table.binary_search_by_key(&(c as u32), |&(r, _)| r) {
        Ok(i) => table[i].1,
        Err(_) => c,
    }
}

fn space(c: char) -> bool {
    if c.is_ascii() {
        matches!(c, '\t'..='\r' | ' ')
    } else {
        RULES.space.binary_search(&(c as u32)).is_ok()
    }
}

fn normalize(path: &str) -> String {
    let mut p = clean(path);
    if p.is_ascii() {
        p.make_ascii_lowercase();
        p
    } else {
        p.chars().map(lower).collect()
    }
}

pub struct Area<'a> {
    paths: Vec<(&'a str, String)>,
}

impl<'a> Area<'a> {
    pub fn new(paths: impl Iterator<Item = &'a str>) -> Self {
        Self {
            paths: paths
                .filter(|p| !p.chars().all(space))
                .map(|p| (p, normalize(p)))
                .collect(),
        }
    }

    pub fn covers(&self, path: &str) -> bool {
        let p = normalize(path);
        self.paths.iter().any(|(_, parent)| {
            parent == "."
                || &p == parent
                || p.strip_prefix(parent.trim_end_matches('/'))
                    .is_some_and(|r| r.starts_with('/'))
        })
    }
}

// Tasks sharing an identical ordered area list also share its normalization.
pub struct Areas<'a> {
    kinds: Vec<Area<'a>>,
    pub kind: Vec<usize>,
}

impl<'a> Areas<'a> {
    pub fn new(tasks: &'a [crate::Task]) -> Self {
        let mut seen = HashMap::new();
        let mut kinds = Vec::new();
        let mut kind = Vec::with_capacity(tasks.len());
        for task in tasks {
            kind.push(*seen.entry(&task.area).or_insert_with(|| {
                kinds.push(Area::new(task.area.iter().map(String::as_str)));
                kinds.len() - 1
            }));
        }
        Self { kinds, kind }
    }

    pub fn get(&self, i: usize) -> &Area<'a> {
        &self.kinds[self.kind[i]]
    }
}

// "." covers the root of the trie. The empty first component of an
// absolute path keeps "/" separate from relative paths.
fn components(path: &str) -> impl Iterator<Item = &str> {
    path.trim_end_matches('/')
        .split('/')
        .filter(move |_| path != ".")
}

#[derive(Default)]
struct Node<'a> {
    children: HashMap<&'a str, usize>,
    positions: Vec<usize>,
}

pub struct AreaIndex<'a> {
    nodes: Vec<Node<'a>>,
    placed: Vec<usize>,
}

impl<'a> AreaIndex<'a> {
    pub fn new() -> Self {
        Self {
            nodes: vec![Node::default()],
            placed: Vec::new(),
        }
    }

    pub fn add(&mut self, task: usize, area: &'a Area<'_>) {
        let position = self.placed.len();
        self.placed.push(task);
        for (_, path) in &area.paths {
            let mut node = 0;
            for part in components(path) {
                let next = self.nodes.len();
                node = *self.nodes[node].children.entry(part).or_insert(next);
                if node == next {
                    self.nodes.push(Node::default());
                }
            }
            self.nodes[node].positions.push(position);
        }
    }

    // Report strict ancestors on the way down, then the exact path and
    // descendants. Stop at the first hit when only a boolean is needed.
    fn visit(&self, path: &str, mut hit: impl FnMut(usize) -> bool) -> bool {
        let mut node = 0;
        for part in components(path) {
            if self.nodes[node].positions.iter().copied().any(&mut hit) {
                return true;
            }
            let Some(&child) = self.nodes[node].children.get(part) else {
                return false;
            };
            node = child;
        }
        let mut stack = vec![node];
        while let Some(i) = stack.pop() {
            if self.nodes[i].positions.iter().copied().any(&mut hit) {
                return true;
            }
            stack.extend(self.nodes[i].children.values().copied());
        }
        false
    }

    #[cfg(test)]
    pub fn conflicts(&self, area: &Area<'_>) -> bool {
        area.paths
            .iter()
            .any(|(_, path)| self.visit(path, |_| true))
    }

    pub fn blockers<'p>(&self, area: &Area<'p>) -> Vec<(&'p str, usize)> {
        let mut found = BTreeMap::new();
        for &(original, ref path) in &area.paths {
            self.visit(path, |pos| {
                found.entry(pos).or_insert(original);
                false
            });
        }
        found
            .into_iter()
            .map(|(pos, path)| (path, self.placed[pos]))
            .collect()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::collections::{HashMap, HashSet};

    #[derive(serde::Deserialize)]
    struct Golden {
        unicode_version: String,
        lower: Vec<(u32, char)>,
        space: HashSet<u32>,
        clean: Vec<(String, String, String)>,
        inside: Vec<(String, String, bool)>,
        blank: Vec<(String, bool)>,
    }

    #[test]
    fn go_unicode_and_path_rules() {
        let rules: Golden =
            serde_json::from_str(include_str!("../../testdata/arearule.json")).unwrap();
        assert_eq!(rules.unicode_version, "17.0.0");
        let map: HashMap<_, _> = rules.lower.into_iter().collect();
        for c in char::MIN..=char::MAX {
            let rune = c as u32;
            assert_eq!(lower(c), *map.get(&rune).unwrap_or(&c), "U+{rune:04X}");
            assert_eq!(space(c), rules.space.contains(&rune), "U+{rune:04X}");
        }
        for (input, cleaned, folded) in rules.clean {
            assert_eq!(clean(&input), cleaned);
            assert_eq!(normalize(&input), folded);
        }
        for (path, parent, want) in rules.inside {
            assert_eq!(area(&[&parent]).covers(&path), want, "{path} in {parent}");
        }
        for (input, want) in rules.blank {
            assert_eq!(area(&[&input]).paths.is_empty(), want);
        }
    }

    fn area<'a>(paths: &[&'a str]) -> Area<'a> {
        Area::new(paths.iter().copied())
    }

    #[test]
    fn witnesses_keep_placement_order_and_first_original_path() {
        let placed = [
            area(&["src/main", "DOCS/API/", "Docs/API/A"]),
            area(&["pkg/api", "Src/Other/"]),
            area(&["//tmp/"]),
            area(&[" ", ""]),
        ];
        let mut index = AreaIndex::new();
        for (i, a) in placed.iter().enumerate() {
            index.add(9 - i, a);
        }
        for (paths, want) in [
            (
                vec!["src/./other/file", "docs/api/a/b", "SRC/"],
                vec![("docs/api/a/b", 9), ("src/./other/file", 8)],
            ),
            (vec!["pkg/apix"], vec![]),
            (vec!["docs/api/a"], vec![("docs/api/a", 9)]),
            (vec!["."], vec![(".", 9), (".", 8), (".", 7)]),
            (vec!["/"], vec![("/", 7)]),
            (vec![" "], vec![]),
        ] {
            let mine = area(&paths);
            assert_eq!(index.blockers(&mine), want);
            assert_eq!(index.conflicts(&mine), !want.is_empty());
        }
    }

    #[test]
    fn parent_segments_match_go_claims() {
        let a = area(&["third/x/../a"]);
        let b = area(&["third/a"]);
        assert!(a.covers("third/a/test.go"));
        let mut index = AreaIndex::new();
        index.add(0, &a);
        assert_eq!(index.blockers(&b), [("third/a", 0)]);
        assert!(index.conflicts(&b));
        assert_eq!(clean("../../x/../a"), "../../a");
        assert_eq!(clean("/a/../../b"), "/b");
    }
}
