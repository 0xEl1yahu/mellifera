#!/usr/bin/env python3
"""Runs blind provers under one hard spending ceiling.  prove.py runs whatever has not run yet

The model gets text only and no tools. It never sees labels, the judge, comparisons, Kani or other variants.
"""
import concurrent.futures, json, os, re, subprocess, sys, tempfile, threading, time
from pathlib import Path
import common, variants

HERE = Path(__file__).resolve().parent
MODEL, EFFORT, ROUNDS = "claude-opus-5-6", "medium", 8
CEILING, STOP, RESERVE = 20.00, 0.50, 1.10  # dollars; a call stops at STOP plus at most one reply, and RESERVE is held for that
SHARE = 1.80                            # kept for every unfinished run; what finished runs leave over goes to the others
TOKENS = "40000"
CLAUDE = ["claude", "-p", "--safe-mode", "--tools", "", "--strict-mcp-config", "--setting-sources", "", "--disable-slash-commands", "--no-session-persistence",
          "--output-format", "stream-json", "--verbose", "--model", MODEL, "--effort", EFFORT, "--system-prompt", "You write Bend programs and proofs. Follow the reply format exactly."]
lock, flying, open_runs = threading.Condition(), set(), set()
LEDGER = common.RUNS / "spend.jsonl"


def spent(run=None):
    rows = [json.loads(l) for l in LEDGER.read_text().splitlines()] if LEDGER.exists() else []
    return sum(r["usd"] for r in rows if run in (None, r["run"]))


def call(run, text):
    """One model call, or None if the ceiling could be passed."""
    def fits():
        others = sum(max(RESERVE if o in flying else 0, SHARE - spent(o)) for o in open_runs | flying if o != run)
        return spent() + others + RESERVE <= CEILING
    with lock:
        while not fits():
            if not flying: return None
            lock.wait()
        flying.add(run)
    usd, reply, err, use, t = RESERVE, "", None, {}, time.time()
    try:
        with tempfile.TemporaryDirectory(prefix="prove-") as empty:
            p = subprocess.run([*CLAUDE, "--max-budget-usd", str(STOP)], input=text, cwd=empty, capture_output=True, text=True, timeout=1200, env={**os.environ, "CLAUDE_CODE_MAX_OUTPUT_TOKENS": TOKENS})
        events = [json.loads(l) for l in p.stdout.splitlines() if l.startswith("{")]
        init = next(e for e in events if e.get("type") == "system" and e.get("subtype") == "init")
        given = {k: init[k] for k in ("tools", "mcp_servers", "skills", "memory_paths") if init.get(k)}
        used = [c["name"] for e in events if e.get("type") == "assistant" for c in e["message"]["content"] if c["type"] == "tool_use"]
        end = next(e for e in events if e.get("type") == "result")
        if end.get("total_cost_usd") is not None: usd = end["total_cost_usd"]
        said = "".join(c["text"] for e in events if e.get("type") == "assistant" for c in e["message"]["content"] if c["type"] == "text")
        use, reply = end.get("usage", {}), end.get("result") or said
        if given or used or init.get("model") != MODEL: err = f"not blind or wrong model: {given} {used} {init.get('model')}"
        elif end.get("subtype") == "error_max_budget_usd": pass  # the reply that crossed STOP still counts
        elif end.get("is_error") or end.get("subtype") != "success": err = f"{end.get('subtype')}: {reply[:200]}"
    except Exception as e: err = f"{type(e).__name__}: {e}"[:300]
    with lock:
        flying.discard(run)
        LEDGER.parent.mkdir(exist_ok=True)
        with LEDGER.open("a") as f: f.write(json.dumps({"run": run, "usd": usd, "seconds": round(time.time() - t, 1), "in": use.get("input_tokens", 0) + use.get("cache_read_input_tokens", 0) + use.get("cache_creation_input_tokens", 0), "out": use.get("output_tokens", 0), "error": err}) + "\n")
        lock.notify_all()
    return reply, err


def shown(name):
    """The variant's file without its tests or comments, which could give away what it was meant to do."""
    f = variants.BUILD / name / "src/internal/graph/rust/src" / {"F2": "graph.rs", "F3": "area.rs"}[variants.function(name)]
    s = f.read_text().split("#[cfg(test)]")[0]
    return "\n".join(l for l in re.sub(r"^\s*//.*$", "", s, flags=re.M).splitlines() if l.strip())


def parse(reply):
    if m := re.search(r"^=== COUNTEREXAMPLE (\{.*\})\s*$", reply, re.M): return {"counterexample": m[1]}
    m = re.search(r"^=== CODE\.bend\n(.*?)^=== PROOF\.bend\n(.*?)^=== END", reply, re.M | re.S)
    strip = lambda s: re.sub(r"^```.*\n?", "", s, flags=re.M)
    return {"CODE.bend": strip(m[1]), "PROOF.bend": strip(m[2])} if m else None


def prove(target, name=None, run=None):
    m = common.frozen()
    run, arm = run or (f"{target}-{name}" if name else target), target[0]
    d = common.RUNS / run
    d.mkdir(parents=True)  # a used name is an error, so no run is overwritten
    laws = HERE / "laws" / common.LAWS[target]
    P = lambda f: (HERE / "prompts" / f).read_text()
    fixed = [P("common.txt"), P(f"{arm}.txt")] + ([P(f"{target}.txt"), f"<rust>\n{shown(name)}\n</rust>"] if arm == "A" else [])
    fixed += [f"<{f}>\n{(laws / f).read_text()}</{f}>" for f in ("SPEC.bend", "LAWS.bend")]
    text0 = f"<guide>\n{P('guide.txt')}</guide>\n\n<base>\nPart of Base, for reference:\n{P('base.txt')}</base>\n\n" + "\n\n".join(fixed)
    (d / "prompt.txt").write_text(text0)
    part = ""
    text, out = text0, {"run": run, "outcome": "unknown", "why": "out of rounds", "rounds": 0}
    for k in range(1, ROUNDS + 1):
        got = call(run, text)
        if got is None: out["why"] = "ceiling reached"; break
        out["rounds"] = k
        reply, err = got
        r = d / f"round-{k}"; r.mkdir(); (r / "reply.txt").write_text(reply)
        if err: (r / "error.txt").write_text(err); out["last_error"] = err
        if err and err.startswith("not blind"): out["why"] = err; break
        # A reply cut off by the length limit is continued, not thrown away.
        if part and not re.search(r"^=== (CODE|COUNTEREXAMPLE)", reply, re.M): reply = part + reply
        files, part = parse(reply), ""
        if files and "counterexample" in files:
            (d / "counterexample.json").write_text(files["counterexample"]); out |= {"outcome": "counterexample", "why": ""}; break
        if not files and "=== CODE.bend" in reply:
            part = reply[reply.index("=== CODE.bend"):]
            text = f"{text0}\n\n<your-reply-so-far>\n{part}</your-reply-so-far>\n\nYour reply was cut off by the length limit exactly there. Continue from that very character, repeating nothing, and finish with === END. Think briefly.\n"; continue
        if not files:
            text = f"{text0}\n\nYour last reply was not in the required form, or was cut off before === END. Keep it shorter.\n"; continue
        sub = r / "sub"; sub.mkdir()
        for f, t in files.items(): (sub / f).write_text(t)
        t = time.time(); g, msg = common.gate(m, target, sub, name or "base")
        (r / "gate.json").write_text(json.dumps(g | {"seconds": round(time.time() - t, 2)})); (r / "gate.txt").write_text(msg)
        out["gate"] = g["exit"]
        if g["exit"] == 0: out |= {"outcome": "proved", "why": "", "round": k}; break
        text = f"{text0}\n\n<your-last-attempt>\n{reply}\n</your-last-attempt>\n\n<bend-says>\n{g['why']}\n{msg}\n</bend-says>\n\nFix it and reply with both complete files.\n"
    out["usd"] = round(spent(run), 4)
    (d / "result.json").write_text(json.dumps(out))
    with lock: open_runs.discard(run); lock.notify_all()
    print(run, out["outcome"], out["why"], f"rounds {out['rounds']}", f"${out['usd']:.2f}", flush=True)


if __name__ == "__main__":
    known = {"B-F2-again": ("B-F2", None)} | {f"A-{variants.function(v)}-{v}": (f"A-{variants.function(v)}", v) for v in variants.names()}
    # Amendment 2: a fresh run where the counterexample was a path the rules don't cover.
    for r in list(known):
        c = common.RUNS / r / "counterexample.json"
        if known[r][0] == "A-F3" and c.exists() and any(p.startswith("/") for ps in json.loads(c.read_text()).values() for p in ps): known[f"{r}-again"] = known[r]
    jobs = [r for r in known if not (common.RUNS / r).exists()]
    open_runs.update(jobs)
    with concurrent.futures.ThreadPoolExecutor(4) as pool:
        for f in [pool.submit(prove, *known[r], r) for r in jobs]: f.result()
    print(f"spent ${spent():.2f} of ${CEILING:.2f}")
