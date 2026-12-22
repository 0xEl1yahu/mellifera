//! Standalone protocol-1 trial. The Go CLI still uses the Python worker.
// Exercise the area index independently before connecting wave placement.
#[cfg(test)]
mod area;
#[cfg(test)]
mod corpus;
mod graph;
mod rank;
mod wire;

use graph::Graph;
use std::collections::{BTreeMap, HashSet};

use serde::{Deserialize, Serialize};
use serde_json::{Value, json};
use std::io::{self, Read, Write};

#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct Request {
    protocol: Value,
    operation: String,
    milestones: Vec<String>,
    tasks: Vec<Task>,
    statuses: Option<BTreeMap<String, String>>,
}

#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct Task {
    id: String,
    depends_on: Vec<String>,
    milestone: String,
    effort: String,
    area: Vec<String>,
}

#[derive(Serialize)]
struct Response {
    protocol: u8,
    operation: Option<String>,
    #[serde(flatten)]
    body: Body,
}

#[derive(Serialize)]
#[serde(rename_all = "lowercase")]
enum Body {
    Result(Analysis),
    Error(Failure),
}

#[derive(Debug, Serialize)]
struct Failure {
    code: &'static str,
    message: String,
}

impl Failure {
    fn bad_request(message: String) -> Self {
        Self {
            code: "bad-request",
            message,
        }
    }
}

// Serialize in the same field order as the Python worker.
#[derive(Serialize)]
struct Analysis {
    order: Vec<String>,
    tasks: Vec<Planned>,
    waves: Vec<Vec<String>>,
    critical_path: Vec<String>,
    warnings: Vec<Value>,
}

#[derive(Serialize)]
struct Planned {
    id: String,
    blocks: Vec<String>,
    leads_to: Vec<String>,
    priority: usize,
    wave: usize,
    on_critical_path: bool,
}

fn parse(input: Value) -> Result<Request, String> {
    // Serde also accepts positional arrays for structs. Protocol 1 requires objects.
    if let Some(tasks) = input["tasks"].as_array()
        && let Some(i) = tasks.iter().position(|task| !task.is_object())
    {
        return Err(format!("tasks[{i}]: want an object"));
    }
    if input["operation"] == "evaluate" {
        if input.get("statuses").is_none() {
            return Err("request: missing field statuses".into());
        }
        if !input["statuses"].is_object() {
            return Err("statuses: want an object".into());
        }
    } else if input.get("statuses").is_some() {
        return Err(r#"request: unknown field "statuses""#.into());
    }
    let req: Request = serde_json::from_value(input).map_err(|e| e.to_string())?;
    if !req.protocol.is_u64() && !req.protocol.is_i64() {
        return Err("protocol: want a whole number".into());
    }
    if req.protocol != 1 {
        return Err(format!("protocol: unsupported {}: must be 1", req.protocol));
    }
    if !matches!(req.operation.as_str(), "analyze" | "evaluate") {
        return Err("operation: want analyze or evaluate".into());
    }
    if req.milestones.is_empty() {
        return Err("milestones: want at least one".into());
    }
    let mut milestones = HashSet::new();
    for (i, m) in req.milestones.iter().enumerate() {
        if m.is_empty() || !milestones.insert(m) {
            return Err(format!("milestones[{i}]: empty or repeated"));
        }
    }
    let mut seen = HashSet::new();
    for (i, task) in req.tasks.iter().enumerate() {
        let id = &task.id;
        if id.is_empty()
            || !id
                .bytes()
                .all(|b| b.is_ascii_alphanumeric() || b"._-".contains(&b))
        {
            return Err(format!("tasks[{i}].id: bad id {}", json!(id)));
        }
        seen.clear();
        for dep in &task.depends_on {
            if !seen.insert(dep) {
                return Err(format!(
                    "tasks[{i}].depends_on: duplicate dependency {}",
                    json!(dep)
                ));
            }
        }
        if !milestones.contains(&task.milestone) {
            return Err(format!(
                "tasks[{i}].milestone: undeclared milestone {}",
                json!(task.milestone)
            ));
        }
        if !matches!(task.effort.as_str(), "S" | "M" | "L") {
            return Err(format!("tasks[{i}].effort: want S, M or L"));
        }
    }
    if let Some(statuses) = &req.statuses {
        let ids: HashSet<_> = req.tasks.iter().map(|t| &t.id).collect();
        for (id, status) in statuses {
            if !ids.contains(id) {
                return Err(format!("statuses: unknown task {}", json!(id)));
            }
            if !matches!(status.as_str(), "running" | "passed" | "failed") {
                return Err(format!(
                    "statuses[{}]: want running, passed or failed",
                    json!(id)
                ));
            }
        }
    }
    Ok(req)
}

fn analyze(req: &Request, graph: &Graph) -> Result<Analysis, String> {
    let &[i] = graph.order.as_slice() else {
        return Err("this trial supports one task".into());
    };
    let task = &req.tasks[i];
    let id = &task.id;
    // Until scoring and warning generation land, refuse any input
    // that could need them. Never return a plausible but incomplete plan.
    if (task.effort == "L" && task.milestone == req.milestones[0])
        || task
            .area
            .iter()
            .any(|p| p.ends_with(".go") && !p.ends_with("_test.go"))
    {
        return Err("this trial requires an independent task without potential warnings".into());
    }
    let rank = rank::Rank::new(&req.tasks, &req.milestones, graph)?;
    Ok(Analysis {
        order: vec![id.clone()],
        tasks: vec![Planned {
            id: id.clone(),
            blocks: graph.blocks[i]
                .iter()
                .map(|&b| req.tasks[b].id.clone())
                .collect(),
            leads_to: rank
                .descendants(i)
                .map(|p| req.tasks[graph.order[p]].id.clone())
                .collect(),
            priority: rank.priority[i],
            wave: 1,
            on_critical_path: true,
        }],
        waves: vec![vec![id.clone()]],
        critical_path: vec![id.clone()],
        warnings: vec![],
    })
}

fn handle(raw: &[u8]) -> Response {
    let mut operation = None;
    let result = wire::decode(raw)
        .map_err(Failure::bad_request)
        .and_then(|value| {
            operation = value["operation"].as_str().map(str::to_owned);
            let req = parse(value).map_err(Failure::bad_request)?;
            let graph = Graph::new(&req.tasks)?;
            if req.operation == "evaluate" {
                return Err(Failure::bad_request(
                    "evaluation is not implemented yet".into(),
                ));
            }
            analyze(&req, &graph).map_err(Failure::bad_request)
        });
    let body = match result {
        Ok(value) => Body::Result(value),
        Err(error) => Body::Error(error),
    };
    Response {
        protocol: 1,
        operation,
        body,
    }
}

fn main() -> io::Result<()> {
    let mut input = Vec::new();
    io::stdin().read_to_end(&mut input)?;
    let response = handle(&input);
    if let Body::Error(Failure { code, message }) = &response.body {
        eprintln!("mellifera_graph: {code}: {message}");
    }
    let mut out = io::stdout().lock();
    serde_json::to_writer(&mut out, &response)?;
    writeln!(out)
}
