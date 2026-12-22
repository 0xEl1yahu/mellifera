//! Standalone protocol-1 trial. The Go CLI still uses the Python worker.
mod wire;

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
    Error { code: &'static str, message: String },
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

fn analyze(input: Value) -> Result<Analysis, String> {
    // Serde also accepts positional arrays for structs. Protocol 1 requires objects.
    if let Some(tasks) = input["tasks"].as_array()
        && let Some(i) = tasks.iter().position(|task| !task.is_object())
    {
        return Err(format!("tasks[{i}]: want an object"));
    }
    let req: Request = serde_json::from_value(input).map_err(|e| e.to_string())?;
    if !req.protocol.is_u64() && !req.protocol.is_i64() {
        return Err("protocol: want a whole number".into());
    }
    if req.protocol != 1 {
        return Err(format!("protocol: unsupported {}: must be 1", req.protocol));
    }
    if req.operation != "analyze" {
        return Err("expected analyze".into());
    }
    let [task] = req.tasks.as_slice() else {
        return Err("this trial supports one task".into());
    };
    let id = &task.id;
    if id.is_empty()
        || !id
            .bytes()
            .all(|b| b.is_ascii_alphanumeric() || b"._-".contains(&b))
    {
        return Err(format!("tasks[0].id: bad id {}", json!(id)));
    }
    if req.milestones.is_empty() {
        return Err("milestones: want at least one".into());
    }
    for (i, m) in req.milestones.iter().enumerate() {
        if m.is_empty() || req.milestones[..i].contains(m) {
            return Err(format!("milestones[{i}]: empty or repeated"));
        }
    }
    if !req.milestones.contains(&task.milestone) {
        return Err(format!(
            "tasks[0].milestone: undeclared milestone {}",
            json!(task.milestone)
        ));
    }
    if !matches!(task.effort.as_str(), "S" | "M" | "L") {
        return Err("tasks[0].effort: want S, M or L".into());
    }

    // Until graph traversal and warning generation land, refuse any input
    // that could need them. Never return a plausible but incomplete plan.
    if !task.depends_on.is_empty()
        || (task.effort == "L" && task.milestone == req.milestones[0])
        || task
            .area
            .iter()
            .any(|p| p.ends_with(".go") && !p.ends_with("_test.go"))
    {
        return Err("this trial requires an independent task without potential warnings".into());
    }
    Ok(Analysis {
        order: vec![id.clone()],
        tasks: vec![Planned {
            id: id.clone(),
            blocks: vec![],
            leads_to: vec![],
            priority: 1,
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
    let result = wire::decode(raw).and_then(|value| {
        operation = value["operation"].as_str().map(str::to_owned);
        analyze(value)
    });
    let body = match result {
        Ok(value) => Body::Result(value),
        Err(message) => Body::Error {
            code: "bad-request",
            message,
        },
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
    if let Body::Error { code, message } = &response.body {
        eprintln!("mellifera_graph: {code}: {message}");
    }
    let mut out = io::stdout().lock();
    serde_json::to_writer(&mut out, &response)?;
    writeln!(out)
}
