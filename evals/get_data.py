#!/usr/bin/env python3
"""Downloads the public test sets into evals/data/ and splits prompts from answers.

data/prompts/  what a planner may see: an id and the request, nothing else
data/answers/  the published graphs, and the raw files they came from
data/graphs/   ready-made graphs with no request; these test the ordering only

Standard library only. Each download is pinned to one version.
"""
import hashlib, json, re, shutil, sys, tarfile, urllib.request
from pathlib import Path

HERE = Path(__file__).resolve().parent
DATA = HERE / "data"
HF = "https://huggingface.co/datasets"
TASKBENCH = f"{HF}/microsoft/Taskbench/resolve/d12764a8fa650f49f50507a02c3e707c71c67621"
WORFBENCH = f"{HF}/zjunlp/WorFBench_test/resolve/d8fd8f9adb41d77ecb4f5a306b45daa1c759baa6/gold_traj"
WF_COMMIT = "b7f6dff75de3138072dfb3427aa4e246ac4c17fb"
WF = f"https://codeload.github.com/wfcommons/WfInstances/tar.gz/{WF_COMMIT}"
PSPLIB = "https://www.om-db.wi.tum.de/psplib/download_dataset.php"
PSPLIB_SHA256 = {
    "j30": "acd65524b95108a7ba08c1e512ffc6d028e9ba86a2a898b4462f71953e0f8467",
    "j60": "bdb4e04c7ea3991d95180dda9d8cb2d5498a5770f5b546515d65c9a932594eab",
    "j90": "9aa629891a2bb25db8f860a722e1b710c2005dbe5871aa7e0add8abdaeb6e9ce",
    "j120": "52a42df7146a0a409ede597be8b864d8748a4578a3d94bd477469172a5477b3b",
}
TASKBENCH_SETS = ("huggingface", "multimedia", "dailylifeapis")
WORFBENCH_SETS = ("alfworld", "intercodesql", "lumos", "os", "seal_tools", "toolalpaca", "toolbench", "webshop", "wikihow")


def loops(steps, links):
    """True if the published answer waits on itself. Such an answer can't be right."""
    left = set(steps)
    while left:
        free = {t for t in left if not any(b == t and a in left for a, b in links)}
        if not free:
            return True
        left -= free
    return False


def fetch(url, path, sha256=None):
    if path.exists():
        return path
    path.parent.mkdir(parents=True, exist_ok=True)
    part = path.with_name(path.name + ".part")
    with urllib.request.urlopen(url, timeout=120) as r, open(part, "wb") as f:
        shutil.copyfileobj(r, f)
    if sha256 and hashlib.sha256(part.read_bytes()).hexdigest() != sha256:
        sys.exit(f"{url} has changed since it was pinned; kept as {part}")
    part.rename(path)
    print("downloaded", path.relative_to(HERE))
    return path


def write(name, rows):
    """rows: (prompt, answer). The id is a hash of the prompt, so it says nothing about the answer."""
    prompts, answers = {}, {}
    for prompt, answer in rows:
        i = hashlib.sha256(prompt.encode()).hexdigest()[:12]
        if i not in prompts:
            prompts[i], answers[i] = {"id": i, "prompt": prompt}, {"id": i, **answer}
    for kind, d in (("prompts", prompts), ("answers", answers)):
        p = DATA / kind / f"{name}.jsonl"
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text("".join(json.dumps(d[i]) + "\n" for i in sorted(d)))
    print(f"{name}: {len(prompts)} prompts")


def taskbench():
    raw = DATA / "answers/raw/taskbench"
    for s in TASKBENCH_SETS:
        rows = []
        tools = json.loads(fetch(f"{TASKBENCH}/data_{s}/tool_desc.json", raw / f"{s}.tools.json").read_text())["nodes"]
        menu = "\n".join(f"- {t['id']}: {t['desc']}" for t in tools)
        for line in fetch(f"{TASKBENCH}/data_{s}/data.json", raw / f"{s}.json").read_text().splitlines():
            r = json.loads(line)
            steps = [t["task"] for t in r["task_nodes"]]
            links = [[e["source"], e["target"]] for e in r["task_links"]]
            # One step has no order to get wrong; a repeated name makes the links ambiguous.
            if len(steps) < 2 or len(set(steps)) < len(steps) or not {x for e in links for x in e} <= set(steps) or loops(steps, links):
                continue
            # Only the request and the full tool list go in. The record's type, tool count, sampled
            # nodes and written-out steps all give the answer away.
            rows.append((f"{r['user_request']}\n\nTools you can use:\n{menu}", {"steps": steps, "links": links}))
        write(f"taskbench-{s}", rows)


def worfbench():
    raw = DATA / "answers/raw/worfbench"
    rows = []
    for s in WORFBENCH_SETS:
        for r in json.loads(fetch(f"{WORFBENCH}/{s}/graph_eval.json", raw / f"{s}.json").read_text()):
            _, user, reply = r["conversations"]
            head, _, edges = reply["content"].rpartition("Edge")
            steps = re.findall(r"^\s*(\d+)\s*[:.]", head, re.M)
            links = [list(e) for e in re.findall(r"\(\s*(\w+)\s*,\s*(\w+)\s*\)", edges) if not {"START", "END"} & set(e)]
            if not steps or len(set(steps)) < len(steps) or not {x for e in links for x in e} <= set(steps) or loops(steps, links):
                continue
            rows.append((user["content"], {"steps": steps, "links": links}))
    write("worfbench", rows)


def wfinstances():
    out = DATA / "graphs/wfinstances"
    if out.exists():
        return
    tar = fetch(WF, DATA / "graphs/wfinstances.tar.gz")
    part = DATA / "graphs/wfinstances.part"
    shutil.rmtree(part, ignore_errors=True)
    with tarfile.open(tar) as t:
        for m in t:
            p = Path(m.name)
            if m.isfile() and p.suffix == ".json":
                dst = part / "-".join(p.parts[1:]).replace("..", "")
                dst.parent.mkdir(parents=True, exist_ok=True)
                with t.extractfile(m) as src, open(dst, "wb") as f:
                    shutil.copyfileobj(src, f)
    part.rename(out)
    tar.unlink()
    print("wfinstances:", len(list(out.iterdir())), "graphs")


def psplib():
    for s, sha in PSPLIB_SHA256.items():
        fetch(f"{PSPLIB}?set={s}&mode=sm&format=zip", DATA / f"graphs/psplib/{s}.zip", sha)


SETS = {"taskbench": taskbench, "worfbench": worfbench, "wfinstances": wfinstances, "psplib": psplib}

if __name__ == "__main__":
    want = sys.argv[1:] or list(SETS)
    if not set(want) <= set(SETS):
        sys.exit("usage: get_data.py " + " ".join(f"[{s}]" for s in SETS))
    for s in want:
        SETS[s]()
