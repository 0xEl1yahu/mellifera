//! Mellifera’s protocol-1 DAG worker. Read one request and emit one response.
mod analyze;
mod area;
#[cfg(test)]
mod corpus;
mod evaluate;
mod graph;
mod rank;
mod request;
mod wire;

use graph::Graph;
use std::collections::BTreeMap;

use serde::Serialize;
use std::io::{self, Read, Write};

struct Request {
    milestones: Vec<String>,
    tasks: Vec<Task>,
    statuses: Option<BTreeMap<String, String>>,
}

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
    let parsed = wire::decode(&input, &mut operation).and_then(|value| {
        operation = value["operation"].as_str().map(str::to_owned);
        request::parse(value)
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
