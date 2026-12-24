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
