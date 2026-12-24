#!/usr/bin/env python3
"""Arm C. Runs every bounded check on every variant and records what each result does and doesn't mean.  kani.py [SECONDS]"""
import concurrent.futures, json, re, subprocess, sys, time
import common, variants

CHECKS = {"F2": ["bound_1", "bound_2", "bound_3"], "F3": ["bound_1", "bound_2", "letters"]}
BOUNDS = {("F2", "bound_1"): "1 task", ("F2", "bound_2"): "2 tasks, any links", ("F2", "bound_3"): "3 tasks, any links",
          ("F3", "bound_1"): "one path each, up to 1 folder from {a, b}, already tidy", ("F3", "bound_2"): "one path each, up to 2 folders from {a, b}, already tidy", ("F3", "letters"): "one letter from A, B, C, É, Я"}
UNWIND = {("F2", "bound_1"): 6, ("F2", "bound_2"): 8, ("F2", "bound_3"): 12, ("F3", "bound_1"): 6, ("F3", "bound_2"): 8, ("F3", "letters"): 6}


def classify(log, code):
    blocks = re.findall(r"Check \d+: (\S+)\n\s+- Status: (\w+)\n\s+- Description: \"(.*?)\"", log)
    count = {k: sum(s == k for _, s, _ in blocks) for k in ("SUCCESS", "FAILURE", "UNDETERMINED", "UNREACHABLE", "SATISFIED", "UNSATISFIABLE")}
    failed = sorted({d for _, s, d in blocks if s == "FAILURE"})
    real = [d for d in failed if "unwinding assertion" not in d and "not currently supported" not in d and "unsupported" not in d.lower()]
    if "internal compiler error" in log or "could not compile" in log: status = "unsupported"
    elif code == 124: status = "incomplete"
    elif any("supported" in d for d in failed) and not real: status = "unsupported"
    elif any("unwinding assertion" in d for d in failed): status = "incomplete"
    elif real: status = "counterexample"
    elif "VERIFICATION:- SUCCESSFUL" in log and count["UNDETERMINED"] == 0 and count["SATISFIED"] and not count["UNSATISFIABLE"]: status = "verified within bounds"
    else: status = "incomplete"
    return status, count, failed[:5]


def run(name, check, seconds):
    fn = variants.function(name)
    t = time.time()
    p = subprocess.run(["docker", "run", "--rm", "--network", "none", "--memory", "6g", "--cpus", "3", "--tmpfs", "/tmp:exec,size=3g", "--user", "65534", "-e", "HOME=/tmp", "-e", "CARGO_NET_OFFLINE=true", "-e", "CARGO_HOME=/tmp/c",
                        "-e", "PATH=/kani/toolchain/bin:/kani/bin:/usr/bin:/bin", "-v", f"{variants.BUILD / name}/src/internal:/src:ro", "-v", f"{common.HERE}/kani:/kani-tests:ro", "two-layer:kani", "sh", "/kani-tests/run.sh", fn, check, str(seconds)], capture_output=True, text=True, errors="replace")
    log = p.stdout + p.stderr
    code = int(m[1]) if (m := re.search(r"^exit (\d+)$", log, re.M)) else p.returncode
    status, count, failed = classify(log, code)
    unsupported = re.findall(r"^\s+- (.*\(\d+\))$", log.split("unsupported constructs:")[1][:3000], re.M) if "unsupported constructs:" in log else []
    rec = {"variant": name, "function": fn, "check": check, "status": status, "bounds": BOUNDS[fn, check], "unwind": UNWIND[fn, check], "stubs": "HashMap replaced by a list (kani/map.rs)", "assumptions": "those bounds, written as kani::assume or fixed sizes",
           "unsupported_listed": unsupported, "compiler": "beta-2026-12-22, not CI's 1.100.1", "limits": f"{seconds} s, 6 GB, 3 CPUs", "checks": count, "failed": failed, "exit": code, "seconds": round(time.time() - t, 1)}
    d = common.RUNS / "kani"; d.mkdir(parents=True, exist_ok=True)
    (d / f"{name}-{check}.json").write_text(json.dumps(rec, indent=1)); (d / f"{name}-{check}.log").write_text(log[-200000:])
    print(name, fn, check, status, f"{rec['seconds']}s", failed[:2], flush=True)


if __name__ == "__main__":
    common.frozen()
    seconds = int(sys.argv[1]) if len(sys.argv) > 1 else 600
    # Smallest bounds first; several at a time, within Docker's memory.
    jobs = [(v, CHECKS[variants.function(v)][i]) for i in range(3) for v in variants.names()]
    with concurrent.futures.ThreadPoolExecutor(3) as pool: list(pool.map(lambda j: run(*j, seconds), jobs))
