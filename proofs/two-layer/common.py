"""Shared by the pilot's scripts: where things live, the freeze check, the gate and Bend programs."""
import hashlib, itertools, json, os, shutil, subprocess, sys, tempfile
from pathlib import Path
import judge, variants

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
KEY, RUNS, BUILD = ROOT.parent / "fv-key", ROOT.parent / "fv-runs", variants.BUILD
MANIFEST = HERE / "manifest.json"
LAWS = {"A-F2": "F2-copy", "A-F3": "F3-copy", "B-F2": "F2-check", "B-F3": "F3"}
sha = lambda b: hashlib.sha256(b).hexdigest()


def frozen():
    """The manifest, after checking that nothing it names has changed."""
    m = json.loads(MANIFEST.read_text())
    for name, want in m["files"].items():
        p = (ROOT.parent / name) if name.startswith("fv-") else HERE / name
        if sha(p.read_bytes()) != want: sys.exit(f"changed since the freeze: {name}")
    for tag, want in m["images"].items():
        got = subprocess.run(["docker", "image", "inspect", f"two-layer:{tag}", "--format", "{{.Id}}"], capture_output=True, text=True).stdout.strip()
        if got != want: sys.exit(f"image changed since the freeze: {tag}")
    return m


def tree_hash(d):
    names = sorted(("./" + str(p.relative_to(d)) for p in d.rglob("*") if p.is_file()), key=str.encode)
    return sha("".join(f"{sha((d / n).read_bytes())}  {n}\n" for n in names).encode())


def gate(m, target, sub, source, seconds=60):
    """Runs gate.sh with a policy made from the manifest. Returns its JSON line and Bend's message."""
    laws = HERE / "laws" / LAWS[target]
    docker = os.path.realpath(shutil.which("docker"))
    policy = {"image": m["images"]["gate"], "sums": m["sums"], "docker": docker, "docker_sha256": m["docker_sha256"], "docker_host": f"unix://{Path.home()}/.docker/run/docker.sock",
              "seconds": seconds, "revision": m["revision"], "source": m["sources"][source], "SPEC.bend": m["files"][f"laws/{LAWS[target]}/SPEC.bend"], "LAWS.bend": m["files"][f"laws/{LAWS[target]}/LAWS.bend"]}
    text = "".join(f"{k} {v}\n" for k, v in policy.items())
    with tempfile.TemporaryDirectory() as d:
        (Path(d) / "policy").write_text(text)
        p = subprocess.run(["/bin/bash", "-p", str(HERE / "gate.sh"), f"{d}/policy", sha(text.encode()), str(laws), str(sub), str(BUILD / source / "src")], capture_output=True, text=True)
    got = json.loads(p.stdout)
    assert got["exit"] == p.returncode
    return got, p.stderr


def run_bend(which, sub, numbers, seconds=300):
    """Compiles submitted CODE.bend with its comparison program and runs it. Answers in input order, or an error."""
    with tempfile.TemporaryDirectory(dir=Path.home() / ".cache") as d:
        shutil.copy(HERE / "laws" / {"f2-copy": "F2-copy", "f2-check": "F2-check", "f3": "F3-copy"}[which] / "SPEC.bend", d)
        shutil.copy(Path(sub) / "CODE.bend", d); shutil.copy(HERE / f"drive/{which}.bend", f"{d}/main.bend"); Path(d).chmod(0o755)
        for f in Path(d).iterdir(): f.chmod(0o644)
        cmd = f"cp /w/* /tmp && cd /tmp && HOME=/tmp BEND_NO_TELEMETRY=1 /trust/bend/bin/bend main.bend -o m >&2 && /usr/bin/timeout {seconds} ./m +RTS --threads 1 --gpu off"
        p = subprocess.run(["docker", "run", "--rm", "-i", "--network", "none", "--cpus", "2", "--memory", "4g", "--tmpfs", "/tmp:exec,size=1g", "-v", f"{d}:/w:ro", "--entrypoint", "sh", "two-layer:bendc", "-c", cmd],
                           input=" ".join(map(str, numbers)), capture_output=True, text=True)
    return (p.stdout.splitlines()[::-1], None) if p.returncode == 0 else ([], f"exit {p.returncode}: {p.stderr[:300]}")


def ask_copy(sub, cases):
    nums = [len(cases)]
    for c in cases: nums += [c["n"], len(c["links"]), *itertools.chain(*c["links"])]
    out, err = run_bend("f2-copy", sub, nums)
    return [[(w := l.split())[0], [int(x) for x in w[1:]]] for l in out], err


def ask_check(sub, cases, answers):
    nums = [len(cases)]
    for c, a in zip(cases, answers): nums += [c["n"], len(c["links"]), *itertools.chain(*c["links"]), int(a[0] == "loop"), len(a[1]), *a[1]]
    out, err = run_bend("f2-check", sub, nums)
    return [l == "1" for l in out], err


def ask_clash(sub, cases):
    nums = [len(cases), len(judge.LOWER), *itertools.chain(*((c, ord(l)) for c, l in judge.LOWER.items())), len(judge.SPACE), *sorted(judge.SPACE)]
    for c in cases:
        for area in (c["a"], c["b"]):
            nums.append(len(area))
            for p in area: nums += [len(p), *map(ord, p)]
    out, err = run_bend("f3", sub, nums)
    return [l == "1" for l in out], err
