#!/usr/bin/env python3
"""Seals labels' hash, makes the larger inputs unseen, and records the hash of everything the pilot relies on."""
import hashlib, json, os, secrets, subprocess
from pathlib import Path
import common, inputs, variants

HERE, KEY, BUILD = common.HERE, common.KEY, common.BUILD
assert not common.MANIFEST.exists(), "already frozen"
seed = secrets.token_hex(16)
(KEY / "seed").write_text(seed)
with open(BUILD / "small.jsonl", "w") as f: f.writelines(json.dumps(c) + "\n" for c in inputs.small())
rows = [json.dumps(c) for c in inputs.large(seed)]
held = [r for r in rows if int(hashlib.sha256(r.encode()).hexdigest(), 16) % 3 == 0]
(KEY / "held.jsonl").write_text("\n".join(held) + "\n")
(BUILD / "large.jsonl").write_text("\n".join(r for r in rows if r not in set(held)) + "\n")
for p in KEY.iterdir(): p.chmod(0o600)
base = BUILD / "base/src"; base.mkdir(parents=True, exist_ok=True)
tar = subprocess.run(["git", "archive", "HEAD", "internal"], cwd=common.ROOT, capture_output=True, check=True).stdout
subprocess.run(["tar", "-xf", "-", "-C", str(base)], input=tar, check=True)
mine = sorted(p for p in HERE.rglob("*") if p.is_file() and "__pycache__" not in p.parts and p.name != ".DS_Store")
files = {str(p.relative_to(HERE)): common.sha(p.read_bytes()) for p in mine}
files |= {f"{p.parent.name}/{p.name}": common.sha(p.read_bytes()) for p in [KEY / "labels.json", KEY / "seed", KEY / "held.jsonl", BUILD / "small.jsonl", BUILD / "large.jsonl", BUILD / "found.json"]}
images = {t: subprocess.run(["docker", "image", "inspect", f"two-layer:{t}", "--format", "{{.Id}}"], capture_output=True, text=True, check=True).stdout.strip() for t in ("gate", "bendc", "rust", "kani")}
sums = subprocess.run(["docker", "run", "--rm", "--network", "none", "--entrypoint", "sha256sum", images["gate"], "/trust/SUMS"], capture_output=True, text=True, check=True).stdout.split()[0]
import shutil
m = {"revision": subprocess.run(["git", "rev-parse", "HEAD"], cwd=common.ROOT, capture_output=True, text=True).stdout.strip(), "files": files, "images": images, "sums": sums,
     "docker_sha256": common.sha(Path(os.path.realpath(shutil.which("docker"))).read_bytes()), "claude": subprocess.run(["claude", "--version"], capture_output=True, text=True).stdout.strip(),
     "sources": {v: common.tree_hash(BUILD / v / "src") for v in [*variants.names(), "base"]}, "workers": {v: common.sha((BUILD / v / "bin/mellifera-graph").read_bytes()) for v in variants.names()},
     "counts": {"small": 32516, "large": len(rows) - len(held), "held": len(held)}}
common.MANIFEST.write_text(json.dumps(m, indent=1) + "\n")
print(len(files), "files frozen;", m["counts"])
