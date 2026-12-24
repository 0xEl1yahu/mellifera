#!/usr/bin/env python3
"""Every small input. Larger and held-back inputs are added before the freeze."""
import itertools, posixpath


def graphs():
    """Every graph of up to 3 tasks with self-links, and of 4 without: 4,627."""
    for n in range(5):
        pairs = [(t, d) for t in range(n) for d in range(n) if n < 4 or t != d]
        for bits in range(1 << len(pairs)):
            yield n, [p for i, p in enumerate(pairs) if bits >> i & 1]


def paths():
    """Every path of up to 3 parts from these six that Mellifera accepts: relative, and inside the repo."""
    out = {"/".join(ps) for k in (1, 2, 3) for ps in itertools.product(["a", "A", "ab", ".", "..", ""], repeat=k)}
    ok = lambda p: p and not p.startswith("/") and posixpath.normpath(p).split("/")[0] != ".."
    return sorted(filter(ok, out)) + [" ", " a", "a ", "É", "é/a", "İ", "i"]


def small():
    yield from ({"f": "F2", "n": n, "links": links} for n, links in graphs())
    ps = paths()
    yield from ({"f": "F3", "a": [a], "b": [b]} for a in ps for b in ps)


def large(seed):
    """Bigger plans and areas from a secret seed. A third, chosen by hash, is held back until scoring."""
    import random
    r = random.Random(seed)
    for k in range(400):
        n = r.randint(5, 40)
        rank = r.sample(range(n), n)
        links = {(t, d) for t in range(n) for d in range(n) if rank[d] < rank[t] and r.random() < r.choice([0.03, 0.1, 0.3])}
        for _ in range(r.choice([0, 0, 1, 2])): links.add((r.randrange(n), r.randrange(n)))
        links = list(links); r.shuffle(links)
        yield {"f": "F2", "n": n, "links": links}
    for k in range(12):  # long loops, some with a free task beside them
        n = r.randint(65, 200); names = r.sample(range(n + k % 2), n)
        yield {"f": "F2", "n": n + k % 2, "links": [(a, b) for a, b in zip(names, names[1:] + names[:1])]}
    for k in range(6):  # one task waiting for more than 255
        n = r.randint(257, 300)
        yield {"f": "F2", "n": n, "links": [(0, d) for d in range(1, n)]}
    parts = ["a", "A", "ab", "docs", "Docs", "É", "é", "ΟΔΟΣ", "οδοσ", "οδος", "Straße", "STRASSE", "İ", "i", ".", "..", "", " ", "x.go", "Я", "я"]
    ok = lambda p: not p.startswith("/") and posixpath.normpath(p).split("/")[0] != ".."
    def path():
        while not ok(p := "/".join(r.choices(parts, k=r.randint(1, 7)))): pass
        return p
    for _ in range(3000):
        a, b = ([path() for _ in range(r.randint(1, 5))] for _ in range(2))
        if r.random() < 0.4: b[0] = r.choice(a).swapcase() + r.choice(["", "/x", "/x/.."])
        if ok(b[0]): yield {"f": "F3", "a": a, "b": b}


if __name__ == "__main__":
    import json
    for case in small(): print(json.dumps(case))
