use serde_json::{Value, json};
use std::io::Write;
use std::process::{Command, Stdio};

fn run(request: &[u8]) -> Vec<u8> {
    let mut child = Command::new(env!("CARGO_BIN_EXE_mellifera-graph"))
        .env("LC_ALL", "C")
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .stderr(Stdio::piped())
        .spawn()
        .unwrap();
    child.stdin.take().unwrap().write_all(request).unwrap();
    let output = child.wait_with_output().unwrap();
    assert_eq!(output.status.code(), Some(0), "{:?}", output.stderr);
    assert!(output.stdout.ends_with(b"\n"));
    assert_eq!(output.stdout.iter().filter(|&&b| b == b'\n').count(), 1);
    let reply: Value = serde_json::from_slice(&output.stdout).unwrap();
    assert_eq!(reply["protocol"], 1);
    assert_ne!(reply.get("result").is_some(), reply.get("error").is_some());
    let diagnostic = match reply.get("error") {
        None => String::new(),
        Some(err) => format!(
            "mellifera_graph: {}: {}\n",
            err["code"].as_str().unwrap(),
            err["message"].as_str().unwrap()
        ),
    };
    assert_eq!(output.stderr, diagnostic.as_bytes());
    output.stdout
}

fn invoke(request: &[u8]) -> Value {
    serde_json::from_slice(&run(request)).unwrap()
}

fn single(id: &str) -> Value {
    json!({"protocol":1,"operation":"analyze","milestones":["M1"],
        "tasks":[{"id":id,"depends_on":[],"milestone":"M1","effort":"S","area":["src"]}]})
}

#[test]
fn python_wire_format() {
    // Captured from the embedded worker at 2b173f8 via the Go adapter.
    let input = br#"{"protocol":1,"operation":"analyze","milestones":["M1"],"tasks":[{"id":"A","depends_on":[],"milestone":"M1","effort":"S","area":["src"]}]}"#;
    let expected = concat!(
        r#"{"protocol":1,"operation":"analyze","result":{"order":["A"],"#,
        r#""tasks":[{"id":"A","blocks":[],"leads_to":[],"priority":1,"wave":1,"on_critical_path":true}],"#,
        r#""waves":[["A"]],"critical_path":["A"],"warnings":[]}}"#,
        "\n"
    );
    assert_eq!(String::from_utf8(run(input)).unwrap(), expected);
}

#[test]
fn one_task() {
    for id in ["A", "build_2.v1-rc"] {
        let reply = invoke(&serde_json::to_vec(&single(id)).unwrap());
        assert_eq!(
            reply,
            json!({
                "protocol":1, "operation":"analyze", "result":{
                    "order":[id], "waves":[[id]], "critical_path":[id], "warnings":[],
                    "tasks":[{"id":id, "blocks":[], "leads_to":[], "priority":1,
                              "wave":1, "on_critical_path":true}]
                }
            })
        );
    }
}

#[test]
fn duplicate_keys_fail_before_operation_is_echoed() {
    for (input, key) in [
        (
            r#"{"protocol":1,"operation":"evaluate","milestones":["M"],"tasks":[],"statuses":{"A":"passed","A":"failed"}}"#,
            "A",
        ),
        (
            r#"{"operation":"analyze","tasks":[{"id":"A","\u0069d":"B"}]}"#,
            "id",
        ),
        (r#"{"protocol":1,"protocol":1}"#, "protocol"),
    ] {
        assert_eq!(
            invoke(input.as_bytes()),
            json!({"protocol":1, "operation":null,
            "error":{"code":"bad-request","message":format!("duplicate key \"{key}\"")}})
        );
    }
}

#[test]
fn invalid_protocol_echoes_decoded_operation() {
    for protocol in [json!(true), json!(1.0)] {
        let mut req = single("A");
        req["protocol"] = protocol;
        assert_eq!(
            invoke(&serde_json::to_vec(&req).unwrap()),
            json!({
            "protocol":1,"operation":"analyze",
            "error":{"code":"bad-request","message":"protocol: want a whole number"}})
        );
    }
}

fn evaluate(tasks: Value, statuses: Value) -> Value {
    let request = json!({"protocol":1,"operation":"evaluate","milestones":["M1"],"tasks":tasks,"statuses":statuses});
    let reply = invoke(&serde_json::to_vec(&request).unwrap());
    assert_eq!(reply["operation"], "evaluate");
    reply["result"].clone()
}

#[test]
fn go_claim_paths_also_block_running_and_selected_tasks() {
    let mut tasks = json!([task("A", &[]), task("B", &[])]);
    tasks[0]["area"] = json!(["third/x/../a"]);
    tasks[1]["area"] = json!(["third/a"]);
    for (state, run, done) in [
        (json!({}), json!(["A"]), false),
        (json!({"A":"running"}), json!([]), false),
        (json!({"A":"passed"}), json!(["B"]), false),
        (json!({"A":"passed","B":"passed"}), json!([]), true),
    ] {
        assert_eq!(
            evaluate(tasks.clone(), state),
            json!({
                "ranked":["A","B"],"run":run,"skip":[],"done":done,"failed_above":{}
            })
        );
    }
}

#[test]
fn skip_wins_across_passed_tasks_and_uses_topological_failure_order() {
    let tasks = json!([
        task("C", &["B"]),
        task("A", &["Z"]),
        task("Y", &[]),
        task("B", &["A", "Y"]),
        task("Z", &[]),
        task("D", &["C"])
    ]);
    let got = evaluate(
        tasks,
        json!({"Z":"failed","Y":"failed","A":"failed","B":"passed"}),
    );
    assert_eq!(
        got,
        json!({"ranked":["Z","A","Y","B","C","D"],
        "run":[],"skip":["C","D"],"done":true,"failed_above":{"C":"Y","D":"Y"}})
    );
}

#[test]
fn chain_failure_returns_a_compact_response() {
    let mut tasks = vec![task("T1", &[])];
    for i in 2..=1200 {
        tasks.push(task(&format!("T{i}"), &[&format!("T{}", i - 1)]));
    }
    let request = json!({"protocol":1,"operation":"evaluate","milestones":["M1"],"tasks":tasks,"statuses":{"T1":"failed"}});
    let raw = run(&serde_json::to_vec(&request).unwrap());
    assert!(raw.len() < 40 * 1200);
    let reply: Value = serde_json::from_slice(&raw).unwrap();
    assert_eq!(reply["result"]["skip"].as_array().unwrap().len(), 1199);
    assert_eq!(reply["result"]["failed_above"]["T1200"], "T1");
}

#[test]
fn normalized_areas_add_a_wait_to_the_critical_path() {
    let mut req = single("A");
    req["tasks"] = json!([task("A", &[]), task("B", &[])]);
    req["tasks"][0]["area"] = json!(["third/x/../a"]);
    req["tasks"][1]["area"] = json!(["third/a"]);
    let reply = invoke(&serde_json::to_vec(&req).unwrap());
    let result = &reply["result"];
    assert_eq!(result["waves"], json!([["A"], ["B"]]));
    assert_eq!(result["critical_path"], json!(["A", "B"]));
    assert_eq!(
        result["warnings"],
        json!([{"task":"B","field":"area",
        "problem":"moved from wave 1 to wave 2: shares third/a with A"}])
    );
}

#[test]
fn every_blocker_can_extend_the_path() {
    let mut req = single("A");
    req["tasks"] = json!([task("A", &[]), task("B", &[]), task("C", &[])]);
    req["tasks"][0]["area"] = json!(["a"]);
    req["tasks"][1]["area"] = json!(["b"]);
    req["tasks"][1]["effort"] = json!("M");
    req["tasks"][2]["area"] = json!(["a", "b"]);
    let reply = invoke(&serde_json::to_vec(&req).unwrap());
    let result = &reply["result"];
    assert_eq!(result["waves"], json!([["B", "A"], ["C"]]));
    assert_eq!(result["critical_path"], json!(["B", "C"]));
    assert_eq!(
        result["warnings"][0]["problem"],
        "moved from wave 1 to wave 2: shares b with B; a with A"
    );
}

#[test]
fn malformed_input_never_returns_a_plan() {
    for input in [b"{} {}".as_slice(), b"{", b"\xff", b"[]"] {
        let reply = invoke(input);
        assert_eq!(reply["operation"], Value::Null);
        assert_eq!(reply["error"]["code"], "bad-request");
    }
}

#[test]
fn reject_invalid_task_shapes_and_fields() {
    let mut req = single("A");
    let task = req["tasks"][0].clone();
    req["tasks"][0] = json!(["A", [], "M1", "S", ["src"]]);
    let check = |req: &Value| {
        let reply = invoke(&serde_json::to_vec(req).unwrap());
        assert_eq!(reply["error"]["code"], "bad-request", "{req}");
    };
    check(&req);
    for (field, invalid) in [
        ("id", json!("A B")),
        ("area", Value::Null),
        ("effort", json!("XL")),
        ("depends_on", json!(true)),
        ("milestone", json!("M2")),
        ("unexpected", json!(42)),
    ] {
        req["tasks"][0] = task.clone();
        req["tasks"][0][field] = invalid;
        check(&req);
    }
    req["tasks"][0] = task;
    req["milestones"] = json!(["M1", "M1"]);
    check(&req);
}

fn task(id: &str, deps: &[&str]) -> Value {
    let mut t = single(id)["tasks"][0].take();
    t["depends_on"] = json!(deps);
    t
}

#[test]
fn graph_errors_are_identical_on_both_operations() {
    let cases = [
        (
            vec![task("A", &["Z"]), task("A", &[])],
            "duplicate-id",
            r#"task "A": duplicate id"#,
        ),
        (
            vec![task("A", &["A"]), task("B", &["Z"])],
            "unknown-dependency",
            r#"task "B": unknown dependency "Z""#,
        ),
        (
            vec![task("A", &["B", "B"]), task("A", &[])],
            "bad-request",
            r#"tasks[0].depends_on: duplicate dependency "B""#,
        ),
        (
            vec![task("A", &["A"])],
            "cycle",
            "cycle: A → A (each depends on the next)",
        ),
        (
            vec![
                task("X", &["P", "C", "A"]),
                task("P", &[]),
                task("A", &["A"]),
                task("B", &["C"]),
                task("C", &["B"]),
            ],
            "cycle",
            "cycle: C → B → C (each depends on the next)",
        ),
    ];
    for (tasks, code, message) in cases {
        let mut req = single("A");
        req["tasks"] = json!(tasks);
        for operation in ["analyze", "evaluate"] {
            req["operation"] = json!(operation);
            if operation == "evaluate" {
                req["statuses"] = json!({});
            }
            assert_eq!(
                invoke(&serde_json::to_vec(&req).unwrap()),
                json!({
                    "protocol":1,"operation":operation,"error":{"code":code,"message":message}
                })
            );
        }
    }
}

#[test]
fn statuses_are_validated_before_graph_errors() {
    let mut req = single("A");
    req["tasks"] = json!([task("A", &["A"])]);
    req["operation"] = json!("evaluate");
    for bad in [
        Value::Null,
        json!([]),
        json!({"A":"pending"}),
        json!({"B":"failed"}),
    ] {
        req["statuses"] = bad;
        let reply = invoke(&serde_json::to_vec(&req).unwrap());
        assert_eq!(reply["error"]["code"], "bad-request");
    }
}

#[test]
fn invalid_input_keeps_python_diagnostics() {
    for (raw, op, message) in [
        (
            b"{".as_slice(),
            Value::Null,
            "not valid JSON: Expecting property name enclosed in double quotes: line 1 column 2 (char 1)",
        ),
        (b"{\"a\":NaN}", Value::Null, "not valid JSON: NaN"),
        (b"[Infinity]", Value::Null, "not valid JSON: Infinity"),
        (b"[-Infinity]", Value::Null, "not valid JSON: -Infinity"),
        (
            b" \xff",
            Value::Null,
            "not valid UTF-8: 'utf-8' codec can't decode byte 0xff in position 1: invalid start byte",
        ),
        (
            br#"{"protocol":1,"operation":"analyze","milestones":["\ud800"],"tasks":[]}"#,
            json!("analyze"),
            "milestones[0]: not valid Unicode",
        ),
        (
            br#"{"protocol":1,"operation":"analyze","milestones":["M"]}"#,
            json!("analyze"),
            "request: missing field tasks",
        ),
    ] {
        assert_eq!(
            invoke(raw),
            json!({"protocol":1,"operation":op,"error":{"code":"bad-request","message":message}})
        );
    }
}

#[test]
fn task_diagnostics_include_the_index_and_field() {
    for (field, bad, detail) in [
        ("id", json!(7), "id: want a string"),
        ("area", Value::Null, "area: want a list of strings"),
        (
            "depends_on",
            json!(["A", 2]),
            "depends_on[1]: want a string",
        ),
        ("effort", json!([]), "effort: want S, M or L"),
    ] {
        let mut input = single("A");
        input["tasks"][0][field] = bad;
        let reply = invoke(&serde_json::to_vec(&input).unwrap());
        assert_eq!(reply["error"]["message"], format!("tasks[0].{detail}"));
    }
}
