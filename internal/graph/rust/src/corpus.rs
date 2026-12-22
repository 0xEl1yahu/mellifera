//! Read existing plan fixtures and CLI goldens without invoking the worker.
use super::*;
use std::{fs, path::Path};

fn read(path: &Path) -> Value {
    serde_json::from_slice(&fs::read(path).unwrap()).unwrap()
}

#[test]
fn order_and_direct_links_match_corpus() {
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
                        json!({"id":format!("T{i}"),"blocks":blocks})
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
            let blocks: Vec<_> = g.blocks[i].iter().map(|&b| &tasks[b].id).collect();
            assert_eq!(want["blocks"], json!(blocks), "{name} at {position}");
        }
        checked += 1;
    }
    assert_eq!(checked, 19);
}
