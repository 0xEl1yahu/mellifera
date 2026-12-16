import json, random, statistics, subprocess, sys, time, os
S = sys.argv[1]
os.makedirs(f"{S}/perf", exist_ok=True)
def plan(n):
    r = random.Random(1)
    tasks = []
    for i in range(n):
        deps = sorted({f"T{r.randrange(i)}" for _ in range(r.randrange(4))}) if i else []
        tasks.append({"id": f"T{i}", "title": "t", "instructions": "i", "depends_on": deps,
            "milestone": f"M{1+r.randrange(2)}", "effort": "SML"[r.randrange(3)], "intelligence": "low",
            "creates": [], "area": [f"a{r.randrange(20)}/"], "done_when": ["true"]})
    return {"version": 1, "plan": "Bench", "milestones": [{"id": "M1", "name": "m"}, {"id": "M2", "name": "m"}], "tasks": tasks}
def run(cmd, k=30):
    ts = []
    for _ in range(k):
        t = time.perf_counter(); p = subprocess.run(cmd, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE)
        ts.append((time.perf_counter() - t) * 1000)
        if p.returncode not in (0,): raise SystemExit(f"{cmd} -> {p.returncode} {p.stderr[:200]}")
    ts.sort()
    return statistics.median(ts), ts[int(0.95 * (len(ts) - 1))]
print(f"{'case':38} {'p50 ms':>8} {'p95 ms':>8}")
for n in (5, 50, 500, 2000):
    f = f"{S}/perf/plan{n}.json"; json.dump(plan(n), open(f, "w"))
    for name, cmd in ((f"mellifera plan ({n} tasks)", ["mellifera", "plan", f]),
                      (f"mellifera next --passed T0 ({n} tasks)", ["mellifera", "next", f, "--passed", "T0"])):
        run(cmd, 3)  # warm
        p50, p95 = run(cmd)
        print(f"{name:38} {p50:8.2f} {p95:8.2f}")
for name, cmd in (("python3 -I -B (empty)", ["python3", "-I", "-B", "-c", "pass"]),
                  ("python3 -I -B import json,graphlib,heapq", ["python3", "-I", "-B", "-c", "import json, graphlib, heapq"])):
    run(cmd, 3); p50, p95 = run(cmd); print(f"{name:38} {p50:8.2f} {p95:8.2f}")
