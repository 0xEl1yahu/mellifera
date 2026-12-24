#!/usr/bin/env python3
"""Runs built variants on inputs and lets the judge decide. Knows nothing about labels.  run_rust.py FILE.jsonl [OUT.json]"""
import json, subprocess, sys
from pathlib import Path
import judge, variants

HERE = Path(__file__).resolve().parent


def request(tasks):
    return {"protocol": 1, "operation": "analyze", "milestones": ["M"], "tasks": [{"id": f"T{i}", "depends_on": [f"T{d}" for d in ds], "milestone": "M", "effort": "S", "area": a} for i, (ds, a) in enumerate(tasks)]}


def encode(case):
    if case["f"] == "F2":
        deps = [[] for _ in range(case["n"])]
        for t, d in case["links"]: deps[t].append(d)
        return request([(d, [f"p{i}"]) for i, d in enumerate(deps)])
    return request([([], case["a"]), ([], case["b"])])


def decode(case, r):
    """The variant's answer in the judge's terms, or None if it crashed or made no sense."""
    try:
        if case["f"] == "F3": return len(r["result"]["waves"]) == 2
        num = lambda ids: [int(i[1:]) for i in ids]
        if "result" in r: return ["order", num(r["result"]["order"])]
        if r["error"]["code"] == "cycle": return ["loop", num(r["error"]["message"].removeprefix("cycle: ").removesuffix(" (each depends on the next)").split(" → "))]
    except (KeyError, ValueError, TypeError): pass
    return None


def answers(name, cases):
    b = variants.BUILD / name / "bin"
    p = subprocess.run(["docker", "run", "--rm", "-i", "--network", "none", "--cpus", "4", "--memory", "4g", "--read-only", "--tmpfs", "/tmp", "--user", "65534", "-v", f"{b}:/bin2:ro", "-v", f"{HERE}/worker.py:/worker.py:ro", "two-layer:rust", "python3", "/worker.py", "/bin2/mellifera-graph"],
                       input="\n".join(json.dumps(encode(c)) for c in cases) + "\n", capture_output=True, text=True, check=True)
    return [decode(c, json.loads(l)) for c, l in zip(cases, p.stdout.splitlines(), strict=True)]


def verdict(case, a):
    if a is None: return "crashed or gave no usable answer"
    if case["f"] == "F2": return judge.f2(case["n"], [tuple(l) for l in case["links"]], a)
    return judge.f3(case["a"], case["b"], a)


if __name__ == "__main__":
    import concurrent.futures
    cases = [json.loads(l) for l in open(sys.argv[1])]
    def one(name):
        mine = [c for c in cases if c["f"] == variants.function(name)]
        got = answers(name, mine)
        return name, len(mine), [(c, a, why) for c, a in zip(mine, got) if (why := verdict(c, a))]
    out = {}
    with concurrent.futures.ThreadPoolExecutor(4) as pool:
        for name, n, bad in pool.map(one, variants.names()):
            first = min(bad, key=lambda b: len(json.dumps(b[0])), default=None)
            out[name] = {"function": variants.function(name), "inputs": n, "wrong": len(bad), "smallest": first}
            print(name, variants.function(name), f"{len(bad)}/{n} wrong", json.dumps(first, ensure_ascii=False) if first else "")
    if len(sys.argv) > 2: Path(sys.argv[2]).write_text(json.dumps(out, indent=1, ensure_ascii=False))
