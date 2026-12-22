//! Standalone protocol-1 trial. The Go CLI still uses the Python worker.
mod analyze;
mod area;
#[cfg(test)]
mod corpus;
mod evaluate;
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
struct Response<'a> {
    protocol: u8,
    operation: Option<String>,
    #[serde(flatten)]
    body: Body<'a>,
}

#[derive(Serialize)]
#[serde(rename_all = "lowercase")]
enum Body<'a> {
    #[serde(rename = "result")]
    Analysis(analyze::Analysis<'a>),
    #[serde(rename = "result")]
    Evaluation(evaluate::Evaluation<'a>),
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

fn solve(req: &Request) -> Result<Body<'_>, Failure> {
    let graph = Graph::new(&req.tasks)?;
    if let Some(statuses) = &req.statuses {
        evaluate::evaluate(req, &graph, statuses).map(Body::Evaluation)
    } else {
        analyze::analyze(req, &graph).map(Body::Analysis)
    }
    .map_err(Failure::bad_request)
}

fn main() -> io::Result<()> {
    let mut input = Vec::new();
    io::stdin().read_to_end(&mut input)?;
    let mut operation = None;
    let parsed = wire::decode(&input).and_then(|value| {
        operation = value["operation"].as_str().map(str::to_owned);
        parse(value)
    });
    let body = match parsed {
        Ok(ref req) => solve(req).unwrap_or_else(Body::Error),
        Err(message) => Body::Error(Failure::bad_request(message)),
    };
    let response = Response {
        protocol: 1,
        operation,
        body,
    };
    if let Body::Error(Failure { code, message }) = &response.body {
        eprintln!("mellifera_graph: {code}: {message}");
    }
    let mut out = io::stdout().lock();
    serde_json::to_writer(&mut out, &response)?;
    writeln!(out)
}
