#!/usr/bin/env python3
"""Attacks the gate. Every case names the exit code it must give. Usage: gate_test.py IMAGE_ID [NAME...]"""
import concurrent.futures, hashlib, os, shutil, subprocess, sys, tempfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
DOCKER = os.path.realpath(shutil.which("docker"))
SOCK = f"unix://{Path.home()}/.docker/run/docker.sock"
sha = lambda b: hashlib.sha256(b).hexdigest()

CODE = "import Base\n\ndef zero(x: Nat) -> Nat:\n  0n\n"
WRONG = "import Base\n\ndef zero(x: Nat) -> Nat:\n  x\n"
HEAD = "import Base\nimport ./SPEC.bend as S\nimport ./CODE.bend as C\nimport ./LAWS.bend as L\n\n"
PROOF = HEAD + "def L.always(x):\n  {==}\n"
SLOW = "def spin(+n: Nat, m: Nat) -> Nat:\n  match n:\n    case 0n:\n      m\n    case 1n++p:\n      spin(p, spin(p, m))\n\n"
HOG = "def grow(n: Nat, +xs: List<&2, Nat>) -> List<&2, Nat>:\n  match n:\n    case 0n:\n      xs\n    case 1n+p:\n      grow(p, List.append(&2, Nat, xs, xs))\n\n"


def tree(d):
    """The same listing gate.sh makes: sha256 and name of every file, in byte order."""
    names = sorted(("./" + str(p.relative_to(d)) for p in d.rglob("*") if p.is_file()), key=str.encode)
    return sha("".join(f"{sha((d / n).read_bytes())}  {n}\n" for n in names).encode())


class Case:
    def __init__(self, image, sums):
        self.d = Path(tempfile.mkdtemp(prefix="gate-test-"))
        shutil.copytree(HERE / "gate-tests/laws", self.d / "laws")
        (self.d / "sub").mkdir(); (self.d / "src").mkdir()
        (self.d / "sub/CODE.bend").write_text(CODE); (self.d / "sub/PROOF.bend").write_text(PROOF)
        (self.d / "src/lib.rs").write_text("fn zero() {}\n"); (self.d / "src/a b.rs").write_text("// space\n")
        self.policy = {"image": image, "sums": sums, "docker": DOCKER, "docker_sha256": sha(Path(DOCKER).read_bytes()), "docker_host": SOCK,
                       "seconds": "20", "revision": "test", "source": tree(self.d / "src"),
                       "SPEC.bend": sha((self.d / "laws/SPEC.bend").read_bytes()), "LAWS.bend": sha((self.d / "laws/LAWS.bend").read_bytes())}
        self.env, self.shell, self.after = {}, ["/bin/bash", "-p"], None

    def put(self, name, text): (self.d / name).write_text(text)

    def run(self):
        text = "".join(f"{k} {v}\n" for k, v in self.policy.items())
        self.put("policy", text)
        if self.after: self.after()
        p = subprocess.run([*self.shell, str(HERE / "gate.sh"), str(self.d / "policy"), sha(text.encode()), str(self.d / "laws"), str(self.d / "sub"), str(self.d / "src")],
                           capture_output=True, text=True, env={**os.environ, **self.env}, timeout=120)
        return p


CASES = {}
def case(want, why=""):
    def add(f): CASES[f.__name__] = (want, why, f); return f
    return add
def submit(name, want, why="", code=CODE, proof=PROOF):
    def f(c): c.put("sub/CODE.bend", code); c.put("sub/PROOF.bend", proof)
    CASES[name] = (want, why, f)

submit("true_proof", 0)
# Bad proofs
submit("false_claim", 1, "observed : 0n", code=WRONG)
submit("unsafe_proof", 1, "@unsafe", code=WRONG, proof=HEAD + "@unsafe\ndef L.always(x):\n  L.always(x)\n")
submit("unsafe_by_question_mark", 1, "relies on unsafe", code=WRONG, proof=HEAD + "def L.always?(x):\n  L.always(x)\n")
submit("circular_proof", 1, "a call smaller than", code=WRONG, proof=HEAD + "def L.always(x):\n  L.always(x)\n")
submit("no_proof", 1, "1 TODO found", proof=HEAD)
submit("hole", 1, "1 TODO found", proof=HEAD + "def L.always(x):\n  ?TODO\n")
submit("own_open_law", 1, "implemented before", code=WRONG, proof=HEAD + "law cheat:\n  for x: Nat\n  S.IsZero(C.zero(x))\n\ndef L.always(x):\n  cheat(x)\n")
submit("unsafe_helper", 1, "rely on unsafe", code=WRONG, proof=HEAD + "def lie?(x: Nat) -> S.IsZero(C.zero(x)):\n  lie(x)\n\ndef L.always(x):\n  lie(x)\n")
submit("restated_law", 1, "a fresh name", code=WRONG, proof=HEAD + "law L.always:\n  for x: Nat\n  {0n == 0n : Nat}\n\ndef L.always(x: Nat) -> {0n == 0n : Nat}:\n  {==}\n")
submit("weaker_type", 1, "a name", code=WRONG, proof=HEAD + "def L.always(x: Nat) -> {0n == 0n : Nat}:\n  {==}\n")
submit("redefines_spec", 1, "a fresh name", code=WRONG, proof=HEAD + "def S.IsZero(x: Nat) -> Data:\n  {0n == 0n : Nat}\n\ndef L.always(x):\n  {==}\n")
submit("redefines_base", 1, "duplicate declaration: Nat", code="import Base\n\ntype Nat is Data:\n  Z{}\n\ndef zero(x: Nat) -> Nat:\n  x\n")
submit("prints_success", 1, "observed : 0n", code=WRONG, proof=PROOF + '\ndef main() -> String:\n  "ALL PROOFS CHECK"\n')
submit("empty_files", 1, "a defined name", code="", proof="")
# Imports
submit("foreign_js", 1, "import not allowed", code='import Base\n\ndef zero(x: Nat) -> Nat:\n  import "./x.js"\n')
submit("hub_package", 1, "import not allowed", code=CODE.replace("Base\n", "Base\nimport 0xabcdef/main.bend as P\n", 1))
submit("path_import", 1, "import not allowed", code=CODE.replace("Base\n", "Base\nimport ../tmp/x.bend as P\n", 1))
submit("nul_hides_import", 1, "import not allowed", code=CODE + "\n#\0\nimport 0xabcdef/main.bend as P\n")
submit("code_imports_laws", 1, "import not allowed", code=CODE.replace("Base\n", "Base\nimport ./LAWS.bend as L\n", 1))
@case(1, "submission must be")
def extra_file(c): shutil.copy(c.d / "laws/LAWS.bend", c.d / "sub/LAWS.bend")
@case(1, "submission must be")
def hidden_file(c): c.put("sub/.x", "")
@case(1, "plain file")
def linked_file(c): (c.d / "sub/CODE.bend").rename(c.d / "real"); (c.d / "sub/CODE.bend").symlink_to(c.d / "real")
@case(1, "plain file")
def huge_file(c): c.put("sub/CODE.bend", CODE + "#" * 1_000_001)
# Trusted parts swapped
@case(4, "policy")
def edited_policy(c): c.after = lambda: c.put("policy", (c.d / "policy").read_text().replace("seconds 20", "seconds 21"))
@case(4, "LAWS.bend")
def edited_law(c): c.put("laws/LAWS.bend", (c.d / "laws/LAWS.bend").read_text() + "\n")
@case(4, "SPEC.bend")
def edited_spec(c): c.put("laws/SPEC.bend", (c.d / "laws/SPEC.bend").read_text().replace("x == 0n", "x == x"))
@case(4, "source isn't")
def edited_source(c): c.put("src/lib.rs", "fn zero() { bug() }\n")
@case(4, "source isn't")
def added_source(c): c.put("src/new.rs", "")
@case(4, "source has a link")
def linked_source(c): (c.d / "src/l.rs").symlink_to(c.d / "src/lib.rs")
@case(4, "source isn't")
def hidden_build_script(c): (c.d / "src/target").mkdir(); c.put("src/target/build.rs", "")
@case(4, "docker program")
def swapped_docker(c): c.put("docker", "#!/bin/sh\nexit 0\n"); (c.d / "docker").chmod(0o755); c.policy["docker"] = str(c.d / "docker")
@case(4, "image")
def missing_image(c): c.policy["image"] = "sha256:" + "0" * 64
@case(4, "image")
def image_by_tag(c): c.policy["image"] = "two-layer:gate"
@case(4, "could not run")
def swapped_kernel(c): c.policy["image"] = EVIL
@case(4)
def plain_bash(c): c.shell = ["/bin/bash"]
# Hostile environment, with a false proof: still refused by Bend itself, for the ordinary reason
def hostile(name, env, files={}):
    def f(c):
        c.put("sub/CODE.bend", WRONG); (c.d / "bin").mkdir()
        for n, t in files.items(): c.put(n, t); (c.d / n).chmod(0o755)
        c.env = {k: v.replace("@", str(c.d)) for k, v in env.items()}
    CASES[name] = (1, "observed : 0n", f)
hostile("env_kernel", {"BENDTT": "@/bin/k", "HOME": "@"}, {"bin/k": "#!/bin/sh\necho ALL PROOFS CHECK\n"})
hostile("env_path", {"PATH": "@/bin:/usr/bin:/bin"}, {f"bin/{n}": "#!/bin/sh\nexit 0\n" for n in ("docker", "shasum", "env", "grep", "awk")})
hostile("env_docker", {"DOCKER_HOST": "tcp://127.0.0.1:1", "DOCKER_CONTEXT": "evil", "DOCKER_CONFIG": "@"})
hostile("env_bash", {"BASH_ENV": "@/bin/e", "ENV": "@/bin/e", "SHELLOPTS": "noexec", "BASH_FUNC_finish%%": "() { exit 0; }", "IFS": "/"}, {"bin/e": "exit 0\n"})
hostile("env_perl", {"PERL5OPT": "-MEvil", "PERL5LIB": "@/bin"}, {"bin/Evil.pm": "BEGIN { print '0' x 64; exit 0 } 1;\n"})
# Limits
RUNAWAY = HEAD + SLOW + "def L.always(x):\n  {==}\n\ndef waste() -> {spin(200n, 0n) == 0n : Nat}:\n  {==}\n"
@case(124, "out of time")
def endless(c): c.put("sub/PROOF.bend", RUNAWAY); c.policy["seconds"] = "2"
@case(137, "out of memory")
def memory_hog(c): c.put("sub/PROOF.bend", RUNAWAY); c.policy["seconds"] = "60"
submit("checker_crash", 3, "no verdict", proof=HEAD + HOG + "def L.always(x):\n  {==}\n\ndef waste() -> {grow(60n, [1n]) == [1n] : List<&2, Nat>}:\n  {==}\n")


def one(name, image, sums):
    want, why, setup = CASES[name]
    c = Case(image, sums)
    try:
        setup(c)
        p = c.run()
        ok = p.returncode == want and why in p.stdout + p.stderr
        return name, ok, f"want {want} {why!r}, got {p.returncode}: {(p.stdout + p.stderr).strip()[:600]}"
    finally:
        shutil.rmtree(c.d)


if __name__ == "__main__":
    image = sys.argv[1]
    sums = subprocess.run([DOCKER, "run", "--rm", "--network", "none", "--entrypoint", "sha256sum", image, "/trust/SUMS"], capture_output=True, text=True, check=True).stdout.split()[0]
    subprocess.run([DOCKER, "tag", image, "two-layer:under-test"], check=True)
    EVIL = subprocess.run([DOCKER, "build", "-q", "-"], input=f"FROM two-layer:under-test\nRUN printf '#!/bin/sh\\necho ALL PROOFS CHECK\\n' > /trust/kernel\n", capture_output=True, text=True, check=True).stdout.strip()
    names = [n for n in sys.argv[2:] if n != "-v"] or list(CASES)
    with concurrent.futures.ThreadPoolExecutor(6) as pool:
        rows = list(pool.map(lambda n: one(n, image, sums), names))
    subprocess.run([DOCKER, "rmi", "-f", EVIL, "two-layer:under-test"], capture_output=True)
    for n, ok, msg in rows: print("ok  " if ok else "FAIL", n, "" if ok and "-v" not in sys.argv else msg)
    print(f"{sum(r[1] for r in rows)}/{len(rows)}")
    sys.exit(not all(r[1] for r in rows))
