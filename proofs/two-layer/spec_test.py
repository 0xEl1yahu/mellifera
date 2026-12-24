#!/usr/bin/env python3
"""Do the Bend laws, the Python judge and today's Rust agree on every small input? Usage: spec_test.py"""
import concurrent.futures, itertools, json, random, shutil, subprocess, sys, tempfile
from pathlib import Path
import inputs, judge

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
BOX = ["docker", "run", "--rm", "-i", "--network", "none", "--cpus", "4", "--memory", "4g", "--tmpfs", "/tmp:exec,size=2g"]
fails = []


def check(name, bad, count):
    print(f"{'ok  ' if not bad else 'FAIL'} {name}: {count - len(bad)}/{count}", *bad[:3], sep="\n     " if bad else "", flush=True)
    fails.extend(bad)


def bend(which, spec, numbers):
    with tempfile.TemporaryDirectory(dir=Path.home() / ".cache") as d:
        shutil.copy(spec, d); shutil.copy(HERE / f"spec-tests/{which}.bend", d); Path(d).chmod(0o755)
        cmd = f"cp /w/* /tmp && cd /tmp && HOME=/tmp BEND_NO_TELEMETRY=1 /trust/bend/bin/bend {which}.bend -o t >&2 && ./t +RTS --threads 1 --gpu off"
        return subprocess.run([*BOX, "-v", f"{d}:/w:ro", "--entrypoint", "sh", "two-layer:bendc", "-c", cmd], input=" ".join(map(str, numbers)), capture_output=True, text=True, check=True).stdout


def rust(requests):
    cmd = ("cp -r /cargo /tmp/c && mkdir /tmp/r && cp -r /src /tmp/r/internal && cd /tmp/r/internal/graph/rust && CARGO_HOME=/tmp/c cargo build --release --locked --offline 2>/dev/null "
           "&& python3 /worker.py ./target/release/mellifera-graph")
    out = subprocess.run([*BOX, "-v", f"{ROOT}/internal:/src:ro", "-v", f"{HERE}/worker.py:/worker.py:ro", "two-layer:rust", "sh", "-c", cmd], input="\n".join(map(json.dumps, requests)) + "\n", capture_output=True, text=True, check=True).stdout
    return [json.loads(l) for l in out.splitlines()]


def request(tasks):
    return {"protocol": 1, "operation": "analyze", "milestones": ["M"], "tasks": [{"id": f"T{i}", "depends_on": [f"T{d}" for d in ds], "milestone": "M", "effort": "S", "area": a} for i, (ds, a) in enumerate(tasks)]}


def f2_laws():
    """Each law definition against the judge, for every graph and every answer worth asking about."""
    rnd, qs = random.Random(1), []
    for n, links in inputs.graphs():
        seqs = [s for k in range(n + 2) for s in itertools.product(range(n), repeat=k)] if n < 4 else [*itertools.permutations(range(4)), *(tuple(rnd.choices(range(4), k=rnd.randint(1, 5))) for _ in range(20)), *((*c, c[0]) for k in range(1, 5) for c in itertools.permutations(range(4), k))]
        qs += [(kind, n, links, s) for s in seqs for kind in (0, 1)]
    nums = [len(qs)]
    for kind, n, links, s in qs: nums += [kind, n, len(links), *itertools.chain(*links), len(s), *s]
    got = bend("f2", HERE / "laws/F2-copy/SPEC.bend", nums)[::-1]
    assert len(got) == len(qs), (len(got), len(qs))
    bad, loops = [], {}
    for (kind, n, links, s), g in zip(qs, got):
        key = (n, tuple(links))
        if kind: loops[key] = loops.get(key, False) or g == "1"
        cyclic = judge.has_loop(n, links)
        why = judge.f2(n, links, ("loop" if kind else "order", list(s)))
        if cyclic == bool(kind) and (g == "1") != (why is None) or cyclic != bool(kind) and g == "1": bad.append((kind, n, links, s, g, why))
    check("F2 law and judge, each answer", bad, len(qs))
    check("F2 law and judge, whether a loop exists", [k for k, v in loops.items() if v != judge.has_loop(k[0], k[1])], len(loops))


def f3_laws():
    ps = inputs.paths()
    nums = [len(ps), len(judge.LOWER), *itertools.chain(*((c, ord(l)) for c, l in judge.LOWER.items()))]
    for p in ps: nums += [len(p), *map(ord, p)]
    rows = bend("f3", HERE / "laws/F3/SPEC.bend", nums).splitlines()[::-1]
    assert len(rows) == len(ps), len(rows)
    tidy = {p: ["".join(chr(int(c)) for c in part.split()) for part in r.split("/")[:-1]] for p, r in zip(ps, rows)}
    blank = lambda p: all(ord(c) in judge.SPACE for c in p)
    law = lambda a, b: not blank(a) and not blank(b) and (tidy[a] == tidy[b][:len(tidy[a])] or tidy[b] == tidy[a][:len(tidy[b])])
    pairs = list(itertools.product(ps, ps))
    check("F3 law and judge, each pair of paths", [(a, b) for a, b in pairs if law(a, b) != judge.conflict([a], [b])], len(pairs))


def rust_f2():
    gs = list(inputs.graphs())
    bad = []
    for (n, links), r in zip(gs, rust([request([([d for t, d in links if t == i], [f"p{i}"]) for i in range(n)]) for n, links in gs]), strict=True):
        num = lambda ids: [int(i[1:]) for i in ids]
        if "result" in r: a = ("order", num(r["result"]["order"]))
        elif r.get("error", {}).get("code") == "cycle": a = ("loop", num(r["error"]["message"].removeprefix("cycle: ").removesuffix(" (each depends on the next)").split(" → ")))
        else: bad.append((n, links, r)); continue
        if why := judge.f2(n, links, a): bad.append((n, links, a, why))
    check("F2 today's Rust obeys the rules", bad, len(gs))


def rust_f3():
    ps, rnd = inputs.paths(), random.Random(2)
    areas = [([a], [b]) for a, b in itertools.product(ps, ps)] + [(rnd.choices(ps, k=rnd.randint(0, 4)), rnd.choices(ps, k=rnd.randint(0, 4))) for _ in range(2000)]
    bad = []
    for (a, b), r in zip(areas, rust([request([([], a), ([], b)]) for a, b in areas]), strict=True):
        if "result" not in r: bad.append((a, b, r)); continue
        if why := judge.f3(a, b, len(r["result"]["waves"]) == 2): bad.append((a, b, why))
    check("F3 today's Rust obeys the rules", bad, len(areas))


def judge_golden():
    """The judge against the path answers Go's own tests are held to, where both paths are allowed."""
    rows = [(a, b, w) for a, b, w in judge.TABLE["inside"] if a and not a.startswith(("/", "..")) and not b.startswith(("/", ".."))]
    check("F3 judge and Go's golden answers", [r for r in rows if judge.tidy(r[1]) != "." and ((judge.tidy(r[0]) + "/").startswith(judge.tidy(r[1]) + "/")) != r[2]], len(rows))


def planned_defects():
    """One wrong answer per planned defect, and one right answer beside it. The judge must tell them apart."""
    ring = [(i, (i + 1) % 65) for i in range(65)]
    f2 = [("never reports", 2, [(0, 1), (1, 0)], ("order", [])), ("misses a self-loop", 1, [(0, 0)], ("order", [0])),
          ("names a task merely blocked", 3, [(0, 1), (1, 2), (2, 1)], ("loop", [0, 1, 2, 1])), ("only looks when nothing is ready", 3, [(1, 2), (2, 1)], ("order", [0])),
          ("leaves out the closing task", 2, [(0, 1), (1, 0)], ("loop", [0, 1])), ("misses loops over 64", 65, ring, ("order", list(range(65))))]
    f3 = [("matches part of a name", ["internal/api"], ["internal/apix"], True), ("case matters", ["Src"], ["src/x"], False), ("parent only if first", ["a/b"], ["a"], False),
          (".. not resolved", ["x/../a"], ["a"], False), ("only English letters fold", ["É"], ["é/a"], False), (". covers too little", ["."], ["a"], False)]
    bad = [n for n, *q in f2 if judge.f2(*q) is None] + [n for n, *q, a in f3 if judge.f3(*q, a) is None or judge.f3(*q, not a)]
    bad += [q for q in [(65, ring, ("loop", [*range(65), 0])), (3, [(0, 1), (1, 2), (2, 1)], ("loop", [1, 2, 1])), (1, [(0, 0)], ("loop", [0, 0]))] if judge.f2(*q)]
    check("judge rejects a sample of every planned defect", bad, len(f2) + len(f3) + 3)


if __name__ == "__main__":
    judge_golden()
    planned_defects()
    with concurrent.futures.ThreadPoolExecutor(4) as pool:
        for f in [pool.submit(g) for g in (f2_laws, f3_laws, rust_f2, rust_f3)]: f.result()
    sys.exit(bool(fails))
