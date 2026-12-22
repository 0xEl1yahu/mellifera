use crate::{
    Graph, Request, Task,
    area::{AreaIndex, Areas},
    rank::{Rank, weight},
};
use serde::Serialize;
use std::{cmp::Reverse, collections::HashMap, fmt::Write};

// Borrow task ids throughout, especially for the quadratic leads_to output.
#[derive(Serialize)]
pub struct Analysis<'a> {
    order: Vec<&'a str>,
    tasks: Vec<Planned<'a>>,
    waves: Vec<Vec<&'a str>>,
    critical_path: Vec<&'a str>,
    warnings: Vec<Warning<'a>>,
}

#[derive(Serialize)]
struct Planned<'a> {
    id: &'a str,
    blocks: Vec<&'a str>,
    leads_to: Vec<&'a str>,
    priority: usize,
    wave: usize,
    on_critical_path: bool,
}

#[derive(Serialize)]
struct Warning<'a> {
    task: &'a str,
    field: &'static str,
    problem: String,
}

#[derive(Default)]
struct Placement<'a> {
    due: usize,
    wave: usize,
    waited: Vec<(&'a str, usize)>,
}

fn schedule<'a>(
    graph: &Graph,
    rank: &Rank,
    areas: &Areas<'a>,
) -> (Vec<Vec<usize>>, Vec<Placement<'a>>) {
    let n = graph.order.len();
    let mut placements: Vec<_> = (0..n).map(|_| Placement::default()).collect();
    let mut waiting: Vec<_> = graph.deps.iter().map(Vec::len).collect();
    let mut due: Vec<_> = (0..n).filter(|&i| waiting[i] == 0).collect();
    due.sort_unstable_by_key(|&i| rank.priority[i]);
    let mut waves = Vec::new();
    while !due.is_empty() {
        let number = waves.len() + 1;
        let mut placed = Vec::new();
        let mut deferred = Vec::new();
        let mut index = AreaIndex::new();
        let mut clashes = HashMap::new();
        for i in due {
            let placement = &mut placements[i];
            if placement.due == 0 {
                placement.due = number;
            }
            let area = areas.get(i);
            // Reuse witnesses only while the set of placed tasks is unchanged.
            let blockers = clashes
                .entry(areas.kind[i])
                .or_insert_with(|| index.blockers(area));
            if blockers.is_empty() {
                placement.wave = number;
                placed.push(i);
                index.add(i, area);
                clashes.clear();
            } else {
                placement.waited.extend_from_slice(blockers);
                deferred.push(i);
            }
        }
        // A dependency placed now can only release a task for the next wave.
        let previous = deferred.len();
        for &i in &placed {
            for &child in &graph.blocks[i] {
                waiting[child] -= 1;
                if waiting[child] == 0 {
                    deferred.push(child);
                }
            }
        }
        if previous != deferred.len() {
            deferred.sort_unstable_by_key(|&i| rank.priority[i]);
        }
        waves.push(placed);
        due = deferred;
    }
    (waves, placements)
}

fn critical_path(
    tasks: &[Task],
    graph: &Graph,
    waves: &[Vec<usize>],
    placements: &[Placement<'_>],
) -> Result<Vec<usize>, String> {
    // Reverse waves put all successors, including waits, before their predecessors.
    let mut best: Vec<Option<(u64, Reverse<usize>)>> = vec![None; tasks.len()];
    let mut start = None;
    for &i in waves.iter().rev().flatten() {
        let tail = best[i].map_or(0, |s| s.0);
        let score = Some((
            tail.checked_add(weight(&tasks[i]))
                .ok_or("effort sum overflow")?,
            Reverse(i),
        ));
        start = start.max(score);
        let blockers = placements[i].waited.iter().map(|&(_, b)| b);
        for prev in graph.deps[i].iter().copied().chain(blockers) {
            best[prev] = best[prev].max(score);
        }
    }
    let mut path = Vec::new();
    while let Some((_, Reverse(i))) = start {
        path.push(i);
        start = best[i];
    }
    Ok(path)
}

fn movement(tasks: &[Task], p: &Placement<'_>) -> String {
    let mut msg = format!("moved from wave {} to wave {}: shares ", p.due, p.wave);
    let mut last = None;
    for &(path, i) in &p.waited {
        if last == Some(path) {
            msg.push_str(", ");
        } else {
            if last.is_some() {
                msg.push_str("; ");
            }
            write!(msg, "{path} with ").unwrap();
        }
        msg.push_str(&tasks[i].id);
        last = Some(path);
    }
    msg
}

pub fn analyze<'a>(req: &'a Request, graph: &Graph) -> Result<Analysis<'a>, String> {
    let tasks = &req.tasks;
    let id = |i: usize| tasks[i].id.as_str();
    let ids = |list: &[usize]| list.iter().copied().map(id).collect::<Vec<_>>();
    let rank = Rank::new(tasks, &req.milestones, graph)?;
    let areas = Areas::new(tasks);
    let (waves, placements) = schedule(graph, &rank, &areas);
    let path = critical_path(tasks, graph, &waves, &placements)?;
    let mut on_path = vec![false; tasks.len()];
    for &i in &path {
        on_path[i] = true;
    }
    let mut planned = Vec::with_capacity(tasks.len());
    let mut warnings = Vec::new();
    for &i in &graph.order {
        let t = &tasks[i];
        planned.push(Planned {
            id: id(i),
            blocks: ids(&graph.blocks[i]),
            leads_to: rank.descendants(i).map(|p| id(graph.order[p])).collect(),
            priority: rank.priority[i],
            wave: placements[i].wave,
            on_critical_path: on_path[i],
        });

        let mut warn = |field, problem| {
            warnings.push(Warning {
                task: id(i),
                field,
                problem,
            })
        };
        if !placements[i].waited.is_empty() {
            warn("area", movement(tasks, &placements[i]));
        }
        for file in &t.area {
            if let Some(base) = file.strip_suffix(".go")
                && !base.ends_with("_test")
            {
                let test = format!("{base}_test.go");
                if !areas.get(i).covers(&test) {
                    warn(
                        "area",
                        format!(
                            "lists {file} but not {test}: changing a file usually changes its tests"
                        ),
                    );
                }
            }
        }
        if t.effort == "L" && t.milestone == req.milestones[0] {
            warn(
                "effort",
                format!(
                    "large task in the first milestone ({}): the thin slice should be small",
                    t.milestone
                ),
            );
        }
    }
    Ok(Analysis {
        order: ids(&graph.order),
        tasks: planned,
        waves: waves.iter().map(|w| ids(w)).collect(),
        critical_path: ids(&path),
        warnings,
    })
}
