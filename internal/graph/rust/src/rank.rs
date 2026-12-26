use super::{Graph, Task};
use std::{cmp::Reverse, collections::HashMap};

pub fn weight(task: &Task) -> u64 {
    match task.effort.as_str() {
        "S" => 1,
        "M" => 2,
        "L" => 4,
        _ => unreachable!("effort checked during request validation"),
    }
}

pub struct Rank {
    pub priority: Vec<usize>,
    // Rows use file indices. Within a row each bit denotes a position
    // in graph.order, so visiting set bits yields canonical leads_to order.
    rows: Vec<Vec<u64>>,
}

impl Rank {
    pub fn new(tasks: &[Task], milestones: &[String], graph: &Graph) -> Result<Self, String> {
        let n = tasks.len();
        let index: HashMap<_, _> = milestones.iter().enumerate().map(|(i, m)| (m, i)).collect();
        let mut earliest: Vec<_> = tasks.iter().map(|t| index[&t.milestone]).collect();
        let mut position = vec![0; n];
        for (p, &i) in graph.order.iter().enumerate() {
            position[i] = p;
        }

        let mut rows: Vec<Vec<u64>> = vec![vec![]; n];
        let mut chain = vec![0_u64; n];
        let mut count = vec![0_usize; n];
        let words = n.div_ceil(64);
        for &i in graph.order.iter().rev() {
            let mut row = Vec::new();
            row.try_reserve_exact(words)
                .map_err(|_| "descendant row too large")?;
            row.resize(words, 0_u64);
            let mut longest = 0;
            for &child in &graph.blocks[i] {
                earliest[i] = earliest[i].min(earliest[child]);
                longest = longest.max(chain[child]);
                let p = position[child];
                row[p / 64] |= 1 << (p % 64);
                for (a, b) in row.iter_mut().zip(&rows[child]) {
                    *a |= b;
                }
            }
            chain[i] = longest
                .checked_add(weight(&tasks[i]))
                .ok_or("effort sum overflow")?;
            count[i] = row.iter().map(|w| w.count_ones() as usize).sum();
            rows[i] = row;
        }

        // The dependency-only score must not include waits introduced by waves.
        let mut ranked: Vec<_> = (0..n).collect();
        ranked.sort_unstable_by_key(|&i| (earliest[i], Reverse(chain[i]), Reverse(count[i]), i));
        let mut priority = vec![0; n];
        for (p, i) in ranked.into_iter().enumerate() {
            priority[i] = p + 1;
        }
        Ok(Self { priority, rows })
    }

    pub fn descendants(&self, i: usize) -> impl Iterator<Item = usize> + '_ {
        self.rows[i].iter().enumerate().flat_map(|(word, &bits)| {
            let mut remaining = bits;
            std::iter::from_fn(move || {
                if remaining == 0 {
                    return None;
                }
                let bit = remaining.trailing_zeros() as usize;
                remaining &= remaining - 1;
                Some(word * 64 + bit)
            })
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    fn task(id: &str, deps: &[&str]) -> Task {
        Task {
            id: id.into(),
            depends_on: deps.iter().map(|s| s.to_string()).collect(),
            effort: "S".into(),
            milestone: "early".into(),
            area: vec![],
        }
    }

    fn rank(tasks: &[Task]) -> Rank {
        Rank::new(
            tasks,
            &["early".into(), "late".into()],
            &Graph::new(tasks).unwrap(),
        )
        .unwrap()
    }

    #[test]
    fn diamond_counts_shared_descendant_once() {
        let tasks = [
            task("X", &[]),
            task("A", &[]),
            task("Y", &["X"]),
            task("Z", &["Y"]),
            task("W", &["X"]),
            task("B", &["A"]),
            task("C", &["A"]),
            task("D", &["B", "C"]),
        ];
        // Both roots have a chain of three and three distinct descendants.
        let r = rank(&tasks);
        assert_eq!(&r.priority[..2], &[1, 2]);
        assert_eq!(r.descendants(1).collect::<Vec<_>>(), [5, 6, 7]);
    }

    #[test]
    fn inherit_milestone_before_comparing_effort() {
        let mut tasks = [task("L", &[]), task("A", &[]), task("B", &["A"])];
        tasks[0].milestone = "late".into();
        tasks[0].effort = "L".into();
        tasks[1].milestone = "late".into();
        assert_eq!(rank(&tasks).priority, [3, 1, 2]);
        tasks[0].milestone = "early".into();
        assert_eq!(rank(&tasks).priority, [1, 2, 3]);
    }

    #[test]
    fn bit_boundaries_follow_topological_positions() {
        for n in [63, 64, 65, 129] {
            let mut tasks: Vec<_> = (1..n).map(|i| task(&i.to_string(), &["root"])).collect();
            tasks.push(task("root", &[]));
            let r = rank(&tasks);
            assert!(r.descendants(n - 1).eq(1..n));
            assert_eq!(r.priority[n - 1], 1);
        }
    }
}
