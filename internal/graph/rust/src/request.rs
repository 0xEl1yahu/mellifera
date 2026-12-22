//! Keep the Python protocol's validation order and field-specific diagnostics.
use super::{Request, Task};
use serde_json::{Value, json};
use std::collections::{BTreeMap, HashSet};

fn fields(value: &Value, at: &str, names: &[&str]) -> Result<(), String> {
    let object = value
        .as_object()
        .ok_or_else(|| format!("{at}: want an object"))?;
    for key in object.keys() {
        if !names.contains(&key.as_str()) {
            return Err(format!("{at}: unknown field {}", json!(key)));
        }
    }
    for &name in names {
        if !object.contains_key(name) {
            return Err(format!("{at}: missing field {name}"));
        }
    }
    Ok(())
}

fn string(value: Value, at: &str) -> Result<String, String> {
    match value {
        Value::String(s) => Ok(s),
        _ => Err(format!("{at}: want a string")),
    }
}

fn strings(value: Value, at: &str) -> Result<Vec<String>, String> {
    let Value::Array(values) = value else {
        return Err(format!("{at}: want a list of strings"));
    };
    values
        .into_iter()
        .enumerate()
        .map(|(i, v)| match v {
            Value::String(s) => Ok(s),
            _ => Err(format!("{at}[{i}]: want a string")),
        })
        .collect()
}

pub fn parse(mut input: Value) -> Result<Request, String> {
    let evaluate = input["operation"] == "evaluate";
    let names = ["protocol", "operation", "milestones", "tasks", "statuses"];
    fields(
        &input,
        "request",
        if evaluate { &names } else { &names[..4] },
    )?;
    let protocol = &input["protocol"];
    if !protocol.is_u64() && !protocol.is_i64() {
        return Err("protocol: want a whole number".into());
    }
    if protocol != 1 {
        return Err(format!("protocol: unsupported {protocol}: must be 1"));
    }
    if !evaluate && input["operation"] != "analyze" {
        return Err("operation: want analyze or evaluate".into());
    }
    let milestones = strings(input["milestones"].take(), "milestones")?;
    if milestones.is_empty() {
        return Err("milestones: want at least one".into());
    }
    let mut declared = HashSet::new();
    for (i, m) in milestones.iter().enumerate() {
        if m.is_empty() || !declared.insert(m) {
            return Err(format!("milestones[{i}]: empty or repeated"));
        }
    }
    let Value::Array(values) = input["tasks"].take() else {
        return Err("tasks: want a list".into());
    };
    let mut tasks = Vec::with_capacity(values.len());
    for (i, mut t) in values.into_iter().enumerate() {
        let at = format!("tasks[{i}]");
        fields(
            &t,
            &at,
            &["id", "depends_on", "milestone", "effort", "area"],
        )?;
        let id = string(t["id"].take(), &format!("{at}.id"))?;
        if id.is_empty()
            || !id
                .bytes()
                .all(|b| b.is_ascii_alphanumeric() || b"._-".contains(&b))
        {
            return Err(format!("{at}.id: bad id {}", json!(id)));
        }
        let depends_on = strings(t["depends_on"].take(), &format!("{at}.depends_on"))?;
        let mut seen = HashSet::new();
        for dep in &depends_on {
            if !seen.insert(dep) {
                return Err(format!(
                    "{at}.depends_on: duplicate dependency {}",
                    json!(dep)
                ));
            }
        }
        let milestone = string(t["milestone"].take(), &format!("{at}.milestone"))?;
        if !declared.contains(&milestone) {
            return Err(format!(
                "{at}.milestone: undeclared milestone {}",
                json!(milestone)
            ));
        }
        let effort = match t["effort"].take() {
            Value::String(e) if matches!(e.as_str(), "S" | "M" | "L") => e,
            _ => return Err(format!("{at}.effort: want S, M or L")),
        };
        let area = strings(t["area"].take(), &format!("{at}.area"))?;
        tasks.push(Task {
            id,
            depends_on,
            milestone,
            effort,
            area,
        });
    }
    let statuses = if evaluate {
        let Value::Object(entries) = input["statuses"].take() else {
            return Err("statuses: want an object".into());
        };
        let ids: HashSet<_> = tasks.iter().map(|t| &t.id).collect();
        let mut statuses = BTreeMap::new();
        for (id, v) in entries {
            if !ids.contains(&id) {
                return Err(format!("statuses: unknown task {}", json!(id)));
            }
            match v {
                Value::String(s) if matches!(s.as_str(), "running" | "passed" | "failed") => {
                    statuses.insert(id, s);
                }
                _ => {
                    return Err(format!(
                        "statuses[{}]: want running, passed or failed",
                        json!(id)
                    ));
                }
            }
        }
        Some(statuses)
    } else {
        None
    };
    Ok(Request {
        milestones,
        tasks,
        statuses,
    })
}
