#!/usr/bin/env python3
"""score.py main | held | unseal. The first two save every arm's verdicts, blind to labels. unseal joins the labels, once."""
import concurrent.futures, json, sys, time
from pathlib import Path
import common, run_rust, variants

OUT = common.RUNS / "verdicts"
load = lambda p: [json.loads(l) for l in open(p)]


def runs(target, name=None):
    p = common.RUNS / (f"{target}-{name}" if name else target) / "result.json"
    return json.loads(p.read_text()) if p.exists() else {"outcome": "unknown", "why": "not run"}


def one(m, name, cases, part):
    fn = variants.function(name)
    if common.sha((variants.BUILD / name / "bin/mellifera-graph").read_bytes()) != m["workers"][name]: sys.exit("worker changed")
    mine = [c for c in cases if c["f"] == fn]
    rust = run_rust.answers(name, mine)
    wrong = [i for i, (c, a) in enumerate(zip(mine, rust)) if run_rust.verdict(c, a)]
    v = {"variant": name, "function": fn, "inputs": len(mine), "D": {"verdict": "refuted" if wrong else "accepted", "wrong": len(wrong)}}
    # Arm A: the proof alone, then the proof and the comparison
    again = f"{name}-again" if (common.RUNS / f"A-{fn}-{name}-again").exists() else name  # amendment 2
    a = runs(f"A-{fn}", again); d = common.RUNS / f"A-{fn}-{again}"
    A = {"outcome": a["outcome"], "why": a["why"], "verdict": "unknown", "rounds": a.get("rounds"), "usd": a.get("usd")}
    if a["outcome"] == "proved":
        sub = d / f"round-{a['round']}/sub"
        g, _ = common.gate(m, f"A-{fn}", sub, name)
        t = time.time(); got, err = common.ask_copy(sub, mine) if fn == "F2" else common.ask_clash(sub, mine)
        diff = [i for i, (x, y) in enumerate(zip(got, rust)) if x != y]
        A |= {"gate_again": g["exit"], "copy_seconds": round(time.time() - t, 1), "differs": len(diff), "error": err, "verdict": "unknown" if err or g["exit"] else "mismatch" if diff else "accepted",
              "differs_where_rust_is_wrong": len(set(diff) & set(wrong)), "example": [mine[diff[0]], got[diff[0]], rust[diff[0]]] if diff else None}
    elif a["outcome"] == "counterexample":
        try:
            c = {"f": fn, **json.loads((d / "counterexample.json").read_text())}; ans = run_rust.answers(name, [c])[0]; why = run_rust.verdict(c, ans)
            A |= {"verdict": "refuted" if why else "unknown", "example": [c, ans, why]}
        except Exception as e: A["error"] = f"bad counterexample: {type(e).__name__}"
    v["A"] = A
    # Arm B: one proved checker, on this variant's real answers. No answer at all counts as wrong.
    brun = {"F2": "B-F2-again", "F3": "B-F3"}[fn]  # amendment 1
    b = runs(brun); B = {"verdict": "unknown", "why": b["why"]}
    if b["outcome"] == "proved":
        sub = common.RUNS / f"{brun}/round-{b['round']}/sub"
        g, _ = common.gate(m, f"B-{fn}", sub, "base")
        t = time.time()
        if fn == "F2":
            has = [i for i, x in enumerate(rust) if x is not None]
            ok, err = common.ask_check(sub, [mine[i] for i in has], [rust[i] for i in has])
            bad = sorted(set(range(len(mine))) - {i for i, x in zip(has, ok) if x})
        else:
            ok, err = common.ask_clash(sub, mine); bad = [i for i, (x, y) in enumerate(zip(ok, rust)) if x != y]
        B = {"verdict": "unknown" if err or g["exit"] else "refuted" if bad else "accepted", "rejected": len(bad), "same_as_judge": bad == wrong, "error": err, "seconds": round(time.time() - t, 1)}
    v["B"] = B
    ks = [json.loads(p.read_text()) for p in sorted((common.RUNS / "kani").glob(f"{name}-*.json"))]
    st = {k["check"]: k["status"] for k in ks}
    v["C"] = {"verdict": "refuted" if "counterexample" in st.values() else "accepted" if st and all(s == "verified within bounds" for s in st.values()) else "unknown", "checks": st}
    (OUT / f"{name}.{part}.json").write_text(json.dumps(v, indent=1, ensure_ascii=False))
    print(name, fn, *(f"{k}:{v[k]['verdict']}" for k in "ABCD"), f"| A {A['outcome']} differs {A.get('differs')} | B rejected {B.get('rejected')} same as judge {B.get('same_as_judge')} | D wrong {len(wrong)}/{len(mine)}", flush=True)


if __name__ == "__main__":
    m = common.frozen(); part = sys.argv[1]; OUT.mkdir(exist_ok=True)
    if part == "unseal":
        assert len(list(OUT.glob("*.held.json"))) == len(variants.names()), "score the held-back inputs first"
        labels = json.loads((common.KEY / "labels.json").read_text())
        for name, l in sorted(labels.items(), key=lambda x: (x[1]["function"], x[1]["label"])):
            a, b = (json.loads((OUT / f"{name}.{p}.json").read_text()) for p in ("main", "held"))
            print(name, l["function"], l["label"], "|", l["what"], "|", *(f"{k}:{a[k]['verdict']}/{b[k]['verdict']}" for k in "ABCD"))
        sys.exit()
    if part == "held": assert len(list(OUT.glob("*.main.json"))) == len(variants.names()), "score the main inputs first"
    cases = load(common.KEY / "held.jsonl") if part == "held" else load(common.BUILD / "small.jsonl") + load(common.BUILD / "large.jsonl")
    with concurrent.futures.ThreadPoolExecutor(3) as pool: list(pool.map(lambda n: one(m, n, cases, part), variants.names()))
