#!/usr/bin/env python3
"""Makes each variant's source tree and builds it in the Rust container.  variants.py build"""
import concurrent.futures, shutil, subprocess, sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
BUILD = ROOT.parent / "fv-build"
names = lambda: sorted(p.name.split(".")[0] for p in (HERE / "variants").glob("*.patch"))
patch = lambda name: next((HERE / "variants").glob(f"{name}.*.patch"))
function = lambda name: patch(name).name.split(".")[1]


def tree(name):
    """The variant's own copy of internal/, from the committed worker plus its patch."""
    d = BUILD / name
    if d.exists(): shutil.rmtree(d)
    (d / "src").mkdir(parents=True); (d / "bin").mkdir(mode=0o777); (d / "bin").chmod(0o777)
    tar = subprocess.run(["git", "archive", "HEAD", "internal"], cwd=ROOT, capture_output=True, check=True).stdout
    subprocess.run(["tar", "-xf", "-", "-C", str(d / "src")], input=tar, check=True)
    if patch(name).stat().st_size: subprocess.run(["patch", "-s", "-p1", "-i", str(patch(name))], cwd=d / "src", check=True)
    return d


def build(name):
    d = tree(name)
    cmd = ("cp -r /cargo /tmp/c && cp -r /src/internal /tmp/internal && cd /tmp/internal/graph/rust && export CARGO_HOME=/tmp/c && cargo build --release --locked --offline 2>&1 | grep -E '^(warning|error)' ; "
           "cp target/release/mellifera-graph /out/ && cargo test --release --locked --offline 2>&1 | grep -E '^test .*FAILED|^error' | sort -u")
    p = subprocess.run(["docker", "run", "--rm", "--network", "none", "--cpus", "4", "--memory", "4g", "--tmpfs", "/tmp:exec,size=2g", "-v", f"{d}/src:/src:ro", "-v", f"{d}/bin:/out", "two-layer:rust", "sh", "-c", cmd], capture_output=True, text=True)
    return name, (d / "bin/mellifera-graph").exists(), p.stdout + p.stderr


if __name__ == "__main__":
    with concurrent.futures.ThreadPoolExecutor(4) as pool:
        for name, ok, out in pool.map(build, names()):
            print(name, function(name), "built" if ok else "NOT BUILT", "| worker's own tests:", out.strip().replace("\n", "; ") or "all pass")
