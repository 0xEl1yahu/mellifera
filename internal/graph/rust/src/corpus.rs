//! Read existing plan fixtures and CLI goldens without invoking the worker.
use super::*;
use std::{fs, path::Path};

fn read(path: &Path) -> Value {
    serde_json::from_slice(&fs::read(path).unwrap()).unwrap()
}

#[test]
fn analyses_and_next_steps_match_corpus() {
    let root = Path::new(env!("CARGO_MANIFEST_DIR"));
    let mut checked = 0;
    for file in fs::read_dir(root.join("../testdata/corpus")).unwrap() {
        let path = file.unwrap().path();
        let name = path.file_name().unwrap().to_str().unwrap();
        if !name.ends_with(".json") || name.starts_with("invalid-") {
            continue;
        }
        let plan = read(&path);
        let tasks: Vec<_> = plan["tasks"]
            .as_array()
            .unwrap()
            .iter()
            .map(|t| Task {
                id: t["id"].as_str().unwrap().into(),
                depends_on: serde_json::from_value::<Option<Vec<String>>>(t["depends_on"].clone())
                    .unwrap()
                    .unwrap_or_default(),
                milestone: t["milestone"].as_str().unwrap().into(),
                effort: t["effort"].as_str().unwrap().into(),
                area: serde_json::from_value(t["area"].clone()).unwrap(),
            })
            .collect();
        let g = Graph::new(&tasks).unwrap();
        let milestones = plan["milestones"]
            .as_array()
            .unwrap()
            .iter()
            .map(|m| m["id"].as_str().unwrap().to_owned())
            .collect::<Vec<_>>();
        let rank = rank::Rank::new(&tasks, &milestones, &g).unwrap();
        let expected = if name == "chain-1200.json" {
            // The CLI stores only hashes for the quadratic output.
            Value::Array(
                (1..=1200)
                    .map(|i| {
                        let blocks = if i < 1200 {
                            vec![format!("T{}", i + 1)]
                        } else {
                            vec![]
                        };
                        json!({"id":format!("T{i}"),"blocks":blocks,"priority":i})
                    })
                    .collect(),
            )
        } else {
            read(&root.join("../../render/testdata/corpus").join(name))["tasks"].take()
        };
        assert_eq!(g.order.len(), expected.as_array().unwrap().len(), "{name}");
        for (position, &i) in g.order.iter().enumerate() {
            let want = &expected[position];
            assert_eq!(want["id"], tasks[i].id, "{name} at {position}");
            assert_eq!(want["priority"], rank.priority[i], "{name} at {position}");
            let downstream: Vec<_> = rank.descendants(i).map(|p| &tasks[g.order[p]].id).collect();
            if name == "chain-1200.json" {
                let suffix = g.order[position + 1..].iter().map(|&j| &tasks[j].id);
                assert!(downstream.into_iter().eq(suffix));
            } else {
                assert_eq!(want["leads_to"], json!(downstream), "{name} at {position}");
            }
            let blocks: Vec<_> = g.blocks[i].iter().map(|&b| &tasks[b].id).collect();
            assert_eq!(want["blocks"], json!(blocks), "{name} at {position}");
        }
        let req = Request {
            protocol: json!(1),
            operation: "analyze".into(),
            tasks,
            milestones,
            statuses: None,
        };
        if name != "chain-1200.json" {
            let answer = serde_json::to_value(analyze::analyze(&req, &g).unwrap()).unwrap();
            let passed = BTreeMap::from([(req.tasks[g.order[0]].id.clone(), "passed".into())]);
            let next =
                serde_json::to_value(evaluate::evaluate(&req, &g, &passed).unwrap()).unwrap();
            let expected_next = read(
                &root
                    .join("../../render/testdata/corpus")
                    .join(name)
                    .with_extension("next.json"),
            );
            for key in ["run", "skip", "done"] {
                assert_eq!(next[key], expected_next[key], "{name} {key}");
            }
            for t in answer["tasks"].as_array().unwrap() {
                let pos = t["priority"].as_u64().unwrap() as usize - 1;
                assert_eq!(next["ranked"][pos], t["id"], "{name} ranking");
            }
            let golden = read(&root.join("../../render/testdata/corpus").join(name));
            for key in ["warnings", "critical_path", "waves"] {
                assert_eq!(answer[key], golden[key], "{name} {key}");
            }
            assert_eq!(answer["tasks"].as_array().unwrap().len(), g.order.len());
            for (p, task) in answer["tasks"].as_array().unwrap().iter().enumerate() {
                assert_eq!(answer["order"][p], expected[p]["id"]);
                for field in [
                    "id",
                    "blocks",
                    "leads_to",
                    "priority",
                    "wave",
                    "on_critical_path",
                ] {
                    assert_eq!(task[field], expected[p][field], "{name} {p} {field}");
                }
            }
        }
        checked += 1;
    }
    assert_eq!(checked, 19);
}
