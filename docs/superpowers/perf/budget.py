"""The graph worker's time budget: at most 25 ms (p95) over Go's own Compute.

Run from the repo root, with no arguments:
    python3 docs/superpowers/perf/budget.py

For plans of 5, 50, 500 and 2,000 tasks (made as timeit.py makes them, same
seed), it runs the worker fresh 30 times each, after 3 warm-ups, exactly as
internal/work/engine.go does: `python3 -I -B -S -c <source>`, the request on
stdin. It prints p50, p95 and the limit per size, and exits 1 if any p95 is
over its limit: 25 ms plus Go's in-process Compute time at that size.
"""

import json
import os
import random
import statistics
import subprocess
import sys
import time

ROOT = os.path.normpath(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", ".."))
WORKER = os.path.join(ROOT, "internal", "graph", "py", "mellifera_graph.py")

BUDGET_MS = 25.0
# Go's graph.Compute, in process, per plan size (the frozen baseline).
GO_COMPUTE_MS = {5: 0.0, 50: 0.26, 500: 6.0, 2000: 77.6}
WARM, RUNS = 3, 30


def plan(n):
    """timeit.py's plan of n tasks."""
    r = random.Random(1)
    tasks = []
    for i in range(n):
        deps = sorted({f"T{r.randrange(i)}" for _ in range(r.randrange(4))}) if i else []
        tasks.append({"id": f"T{i}", "title": "t", "instructions": "i", "depends_on": deps,
                      "milestone": f"M{1 + r.randrange(2)}", "effort": "SML"[r.randrange(3)],
                      "intelligence": "low", "creates": [], "area": [f"a{r.randrange(20)}/"],
                      "done_when": ["true"]})
    return {"version": 1, "plan": "Bench",
            "milestones": [{"id": "M1", "name": "m"}, {"id": "M2", "name": "m"}], "tasks": tasks}


def request(p):
    """The analyze request engine.go sends for plan p."""
    return json.dumps({
        "protocol": 1, "operation": "analyze",
        "milestones": [m["id"] for m in p["milestones"]],
        "tasks": [{"id": t["id"], "depends_on": t["depends_on"], "milestone": t["milestone"],
                   "effort": t["effort"], "area": t["area"]} for t in p["tasks"]],
    }, separators=(",", ":")).encode("utf-8")


def times(cmd, body, k):
    out = []
    for _ in range(k):
        start = time.perf_counter()
        proc = subprocess.run(cmd, input=body, capture_output=True, check=False)
        out.append((time.perf_counter() - start) * 1000)
        if proc.returncode != 0 or b'"result"' not in proc.stdout:
            sys.exit("worker failed (exit %d): %s" % (proc.returncode, proc.stderr[:300]))
    return sorted(out)


def main():
    with open(WORKER, encoding="utf-8") as f:
        cmd = ["python3", "-I", "-B", "-S", "-c", f.read()]
    print("%-12s %8s %8s %8s" % ("tasks", "p50 ms", "p95 ms", "limit"))
    over = []
    for n, go_ms in GO_COMPUTE_MS.items():
        body = request(plan(n))
        times(cmd, body, WARM)
        ts = times(cmd, body, RUNS)
        p50, p95 = statistics.median(ts), ts[int(0.95 * (len(ts) - 1))]
        limit = BUDGET_MS + go_ms
        mark = "" if p95 <= limit else "  OVER"
        print("%-12d %8.2f %8.2f %8.2f%s" % (n, p50, p95, limit, mark))
        if mark:
            over.append(n)
    if over:
        print("over budget at %s tasks" % ", ".join(map(str, over)))
        return 1
    print("within budget at every size")
    return 0


if __name__ == "__main__":
    sys.exit(main())
