#!/usr/bin/env python3
"""Drafts plans blind, orders them with Mellifera, then scores them.

  run_blind.py draft NAME --set taskbench-multimedia --count 12
  run_blind.py score NAME

draft reads data/prompts only. The planner gets the skill's drafting section and one request. It runs
in an empty folder with no tools, so it has no way to open the answers. Mellifera gets only the draft.
score is a separate step: it is the only code that opens data/answers.
"""
import argparse, concurrent.futures, hashlib, json, re, subprocess, sys, tempfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
SKILL = HERE.parent / "skills/mellifera/SKILL.md"
# No tools, no MCP servers, no memory, no project files, no saved session.
CLAUDE = ["claude", "-p", "--safe-mode", "--tools", "", "--strict-mcp-config", "--setting-sources", "",
          "--disable-slash-commands", "--no-session-persistence", "--output-format", "stream-json", "--verbose",
          "--system-prompt", "You plan work. Answer with one JSON object and nothing else."]
RULES = """Draft the plan for the request below, following the guide. You have no tools and no repo: work only from
the request. Don't do the work. Where the guide needs paths or commands, make up sensible ones.
If the request lists tools, make one task per tool call, with the tool's exact name as the title.
Reply with the plan's JSON only."""


def blind_check(events):
    """The session's own report of what it was given. Anything but nothing is an error."""
    init = next(e for e in events if e.get("type") == "system" and e.get("subtype") == "init")
    given = {k: init[k] for k in ("tools", "mcp_servers", "skills", "memory_paths") if init.get(k)}
    if extra := [p["name"] for p in init.get("plugins", []) if p.get("path") != "builtin"]:
        given["plugins"] = extra
    used = [c["name"] for e in events if e.get("type") == "assistant" for c in e["message"]["content"] if c["type"] == "tool_use"]
    if given or used:
        raise RuntimeError(f"not blind: given {given}, used {used}")


def draft_one(row, guide, a, out):
    text = f"{RULES}\n\n<guide>\n{guide}\n</guide>\n\n<request>\n{row['prompt']}\n</request>\n"
    rec = {"id": row["id"], "ok": False}
    with tempfile.TemporaryDirectory(prefix="plan-") as empty:
        try:
            p = subprocess.run([*CLAUDE, "--model", a.model], input=text, cwd=empty, capture_output=True, text=True, timeout=300)
            events = [json.loads(l) for l in p.stdout.splitlines() if l.startswith("{")]
            blind_check(events)
            end = next(e for e in events if e.get("type") == "result")
            rec["cost_usd"], rec["seconds"] = end.get("total_cost_usd"), round(end.get("duration_ms", 0) / 1000, 1)
            rec["draft"] = json.loads(re.search(r"\{.*\}", end["result"], re.S)[0])
            m = subprocess.run([a.mellifera, "plan", "-"], input=json.dumps(rec["draft"]), cwd=empty, capture_output=True, text=True, timeout=60)
            rec["mellifera"] = json.loads(m.stdout) if m.stdout.strip() else {"ok": False, "stderr": m.stderr}
            rec["ok"] = bool(rec["mellifera"].get("ok"))
        except Exception as e:
            rec["error"] = f"{type(e).__name__}: {e}"[:500]
    (out / f"{row['id']}.json").write_text(json.dumps(rec, indent=1))
    print(row["id"], "ok" if rec["ok"] else "FAILED " + str(rec.get("error") or rec["mellifera"])[:200], flush=True)


def draft(a):
    out = HERE / "runs" / a.name
    out.mkdir(parents=True)  # a used name is an error, so no run is overwritten
    rows = [json.loads(l) for l in (HERE / f"data/prompts/{a.set}.jsonl").read_text().splitlines()]
    rows = rows[a.skip : a.skip + a.count]  # sorted by a hash of the prompt, so this is a fair sample
    skill = SKILL.read_text()
    guide = skill[skill.index("## 1. Draft the tasks") : skill.index("## 2. ")]
    version = subprocess.run([a.mellifera, "version"], capture_output=True, text=True, check=True).stdout.strip()
    (out / "run.meta").write_text(json.dumps({"set": a.set, "count": len(rows), "skip": a.skip, "model": a.model, "mellifera": version,
                                              "guide_sha256": hashlib.sha256(guide.encode()).hexdigest()}, indent=1))
    with concurrent.futures.ThreadPoolExecutor(a.jobs) as pool:
        list(pool.map(lambda r: draft_one(r, guide, a, out), rows))


def before(pairs):
    """Every (a, b) where a must come before b, including through other steps."""
    pairs = set(map(tuple, pairs))
    while more := {(a, d) for a, b in pairs for c, d in pairs if b == c} - pairs:
        pairs |= more
    return pairs


def f1(got, want):
    return 1.0 if not got and not want else 2 * len(got & want) / (len(got) + len(want))


def depth(steps, links):
    left, n = set(steps), 0
    while left:
        left -= {t for t in left if not any(b == t and a in left for a, b in links)}
        n += 1
    return n


def score(a):
    out = HERE / "runs" / a.name
    meta = json.loads((out / "run.meta").read_text())
    recs = [json.loads(p.read_text()) for p in sorted(out.glob("*.json"))]
    if len(recs) != meta["count"]:
        sys.exit(f"{len(recs)} of {meta['count']} drafts are saved; finish drafting first")
    want = {r["id"]: r for r in map(json.loads, (HERE / f"data/answers/{meta['set']}.jsonl").read_text().splitlines())}
    named = meta["set"].startswith("taskbench")
    rows = []
    for r in recs:
        w = want[r["id"]]
        if not r["ok"]:
            print(r["id"], "no plan")
            continue
        tasks = r["draft"]["tasks"]
        title = {t["id"]: t["title"].strip() for t in tasks}
        links = [(title[d], title[t["id"]]) for t in tasks for d in t.get("depends_on", [])]
        row = {"tasks": len(tasks), "want tasks": len(w["steps"]), "waves": len(r["mellifera"]["waves"]), "want waves": depth(w["steps"], w["links"])}
        if named:  # WorFBench words its steps freely, so only sizes compare
            row["steps f1"] = f1(set(title.values()), set(w["steps"]))
            row["order f1"] = f1(before(links), before(w["links"]))
        rows.append(row)
        print(r["id"], "  ".join(f"{k} {v:.2f}" if isinstance(v, float) else f"{k} {v}" for k, v in row.items()))
    print(f"\n{len(rows)} of {len(recs)} gave a plan Mellifera accepted; cost ${sum(r.get('cost_usd') or 0 for r in recs):.2f}")
    if rows:
        print("average:", "  ".join(f"{k} {sum(r[k] for r in rows) / len(rows):.2f}" for k in rows[0]))


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = p.add_subparsers(required=True)
    d = sub.add_parser("draft")
    d.add_argument("name")
    d.add_argument("--set", required=True)
    d.add_argument("--count", type=int, default=12)
    d.add_argument("--skip", type=int, default=0)
    d.add_argument("--model", default="sonnet")
    d.add_argument("--jobs", type=int, default=4)
    d.add_argument("--mellifera", default="mellifera")
    d.set_defaults(go=draft)
    s = sub.add_parser("score")
    s.add_argument("name")
    s.set_defaults(go=score)
    a = p.parse_args()
    a.go(a)
