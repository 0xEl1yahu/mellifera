use super::{
    Graph, Request,
    area::{AreaIndex, Areas},
    rank::Rank,
};
use serde::{Serialize, Serializer};
use std::collections::BTreeMap;

#[derive(Serialize)]
pub struct Evaluation<'a> {
    ranked: Vec<&'a str>,
    run: Vec<&'a str>,
    skip: Vec<&'a str>,
    done: bool,
    failed_above: Causes<'a>,
}

// Keep failure keys in skip order, including when file order and ID order differ.
struct Causes<'a>(Vec<(&'a str, &'a str)>);

impl Serialize for Causes<'_> {
    fn serialize<S: Serializer>(&self, serializer: S) -> Result<S::Ok, S::Error> {
        serializer.collect_map(self.0.iter().copied())
    }
}

pub fn evaluate<'a>(
    req: &'a Request,
    graph: &Graph,
    statuses: &BTreeMap<String, String>,
) -> Result<Evaluation<'a>, String> {
    let tasks = &req.tasks;
    let id = |i: usize| tasks[i].id.as_str();
    let state: Vec<_> = tasks
        .iter()
        .map(|t| statuses.get(&t.id).map(String::as_str))
        .collect();
    let n = tasks.len();
    // Drop the reachability bitsets before processing statuses. Evaluation
    // only needs the permutation, never the full descendant lists.
    let priority = Rank::new(tasks, &req.milestones, graph)?.priority;
    let mut ranked = vec![0; n];
    for (i, p) in priority.into_iter().enumerate() {
        ranked[p - 1] = i;
    }

    let areas = Areas::new(tasks);
    let mut busy = AreaIndex::new();
    let mut running = false;
    let mut skip = Vec::new();
    let mut causes = Vec::new();
    let mut failed = vec![None; n];
    for (position, &i) in graph.order.iter().enumerate() {
        // Propagate through *all* states, even a passed task. Compare
        // topological positions so dependency-list order cannot pick a cause.
        failed[i] = graph.deps[i]
            .iter()
            .filter_map(|&d| failed[d])
            .min()
            .or_else(|| (state[i] == Some("failed")).then_some(position));
        if state[i] == Some("running") {
            busy.add(i, areas.get(i));
            running = true;
        } else if state[i].is_none()
            && let Some(first) = failed[i]
        {
            skip.push(id(i));
            causes.push((id(i), id(graph.order[first])));
        }
    }

    let mut run = Vec::new();
    for &i in &ranked {
        if state[i].is_some()
            || failed[i].is_some()
            || graph.deps[i].iter().any(|&d| state[d] != Some("passed"))
            || busy.conflicts(areas.get(i))
        {
            continue;
        }
        run.push(id(i));
        busy.add(i, areas.get(i));
    }
    let done = !running && run.is_empty();
    Ok(Evaluation {
        ranked: ranked.into_iter().map(id).collect(),
        run,
        skip,
        done,
        failed_above: Causes(causes),
    })
}
