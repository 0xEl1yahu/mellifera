use crate::{Failure, Task};
use serde_json::json;
use std::cmp::Reverse;
use std::collections::{BinaryHeap, HashMap};

// Indices always refer to file positions. Only order is topologically sorted.
pub struct Graph {
    pub order: Vec<usize>,
    pub deps: Vec<Vec<usize>>,
    pub blocks: Vec<Vec<usize>>,
}

impl Graph {
    pub fn new(tasks: &[Task]) -> Result<Self, Failure> {
        // Check *all* ids before resolving any edge. A later duplicate wins
        // over an earlier unknown dependency.
        let mut index = HashMap::with_capacity(tasks.len());
        for (i, t) in tasks.iter().enumerate() {
            if index.insert(t.id.as_str(), i).is_some() {
                return Err(Failure {
                    code: "duplicate-id",
                    message: format!("task {}: duplicate id", json!(t.id)),
                });
            }
        }

        let mut deps = vec![Vec::new(); tasks.len()];
        let mut blocks = vec![Vec::new(); tasks.len()];
        let mut waiting = Vec::with_capacity(tasks.len());
        let mut ready = BinaryHeap::new();
        for (i, t) in tasks.iter().enumerate() {
            for dep in &t.depends_on {
                let Some(&before) = index.get(dep.as_str()) else {
                    return Err(Failure {
                        code: "unknown-dependency",
                        message: format!("task {}: unknown dependency {}", json!(t.id), json!(dep)),
                    });
                };
                blocks[before].push(i);
                deps[i].push(before);
            }
            waiting.push(t.depends_on.len());
            if t.depends_on.is_empty() {
                ready.push(Reverse(i));
            }
        }

        let mut order = Vec::with_capacity(tasks.len());
        while let Some(Reverse(i)) = ready.pop() {
            order.push(i);
            for &next in &blocks[i] {
                waiting[next] -= 1;
                if waiting[next] == 0 {
                    // A newly ready task can outrank one already waiting.
                    ready.push(Reverse(next));
                }
            }
        }

        if let Some(i) = waiting.iter().position(|&n| n > 0) {
            let cycle = find_cycle(tasks, &index, &waiting, i);
            return Err(Failure {
                code: "cycle",
                message: format!("cycle: {cycle} (each depends on the next)"),
            });
        }
        Ok(Self {
            order,
            blocks,
            deps,
        })
    }
}

// Follow the first outstanding dependency at each step. The prefix before
// the first repeated task is blocked by the cycle but isn't part of it.
fn find_cycle(
    tasks: &[Task],
    index: &HashMap<&str, usize>,
    waiting: &[usize],
    mut i: usize,
) -> String {
    let mut visited = vec![None; tasks.len()];
    let mut path = Vec::new();
    loop {
        if let Some(start) = visited[i] {
            path.push(tasks[i].id.as_str());
            return path[start..].join(" → ");
        }
        visited[i] = Some(path.len());
        path.push(tasks[i].id.as_str());
        i = tasks[i]
            .depends_on
            .iter()
            .map(|dep| index[dep.as_str()])
            .find(|&d| waiting[d] > 0)
            .expect("an unplaced task has an unplaced dependency");
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn task(id: &str, deps: &[&str]) -> Task {
        Task {
            id: id.into(),
            depends_on: deps.iter().map(|d| d.to_string()).collect(),
            milestone: "M1".into(),
            effort: "S".into(),
            area: vec![],
        }
    }

    #[test]
    fn newly_ready_tasks_compete_immediately() {
        let tasks = [
            task("E", &["R"]),
            task("Q", &[]),
            task("R", &[]),
            task("S", &[]),
        ];
        assert_eq!(Graph::new(&tasks).unwrap().order, [1, 2, 0, 3]);
        assert!(Graph::new(&[]).unwrap().order.is_empty());
    }

    #[test]
    fn direct_links_keep_file_order_even_when_execution_order_differs() {
        let tasks = [
            task("D", &["A", "C"]),
            task("A", &[]),
            task("C", &["A"]),
            task("B", &["C"]),
        ];
        let g = Graph::new(&tasks).unwrap();
        assert_eq!(g.order, [1, 2, 0, 3]);
        assert_eq!(g.blocks[1], [0, 2]);
        assert_eq!(g.blocks[2], [0, 3]);
    }

    #[test]
    fn deep_blocked_prefix_needs_no_recursion() {
        let mut tasks: Vec<_> = (0..10000)
            .map(|i| task(&i.to_string(), &[&(i + 1).to_string()]))
            .collect();
        tasks.push(task("10000", &["9999"]));
        let Err(err) = Graph::new(&tasks) else {
            panic!("accepted a cycle")
        };
        assert_eq!(
            err.message,
            "cycle: 9999 → 10000 → 9999 (each depends on the next)"
        );
    }
}
