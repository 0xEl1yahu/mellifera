#!/usr/bin/env python3
"""The independent judge: rules.md in Python, written without looking at the Bend laws' method.

f2 and f3 return None if an answer obeys the rules, or the rule it breaks. Numbers match rules.md.
"""
import json, posixpath
from pathlib import Path

TABLE = json.loads((Path(__file__).resolve().parents[2] / "internal/graph/testdata/arearule.json").read_text())
LOWER, SPACE = {c: l for c, l in TABLE["lower"]}, set(TABLE["space"])


def has_loop(n, links):
    """Strip tasks with nothing left to wait for, whatever the order. A loop exists exactly if some remain."""
    left = set(range(n))
    while free := {t for t in left if not any(a == t and b in left for a, b in links)}:
        left -= free
    return bool(left)


def f2(n, links, answer):
    """links: (t, d), t depends on d. answer: ("order", [...]) or ("loop", [...])."""
    kind, xs = answer
    if kind == "order":
        if has_loop(n, links): return "R1: accepted a plan with a loop"
        place = {t: i for i, t in enumerate(xs)}
        if sorted(xs) != list(range(n)): return "R4: not every task exactly once"
        if any(place[d] >= place[t] for t, d in links): return "R4: a task before its dependency"
        return None
    if not has_loop(n, links): return "R1: refused a plan with no loop"
    if len(xs) < 2 or xs[0] != xs[-1]: return "R2: doesn't end where it began"
    if len(set(xs)) != len(xs) - 1: return "R2: repeats a task inside the loop"
    if any(pair not in set(links) for pair in zip(xs, xs[1:])): return "R2: a step that isn't a dependency"
    return None


def tidy(path):
    return "".join(LOWER.get(ord(c), c) for c in posixpath.normpath(path))


def conflict(xs, ys):
    real = [[tidy(p) for p in ps if not all(ord(c) in SPACE for c in p)] for ps in (xs, ys)]
    return any(a == "." or b == "." or (a + "/").startswith(b + "/") or (b + "/").startswith(a + "/") for a in real[0] for b in real[1])


def f3(xs, ys, answer):
    want = conflict(xs, ys)
    return None if answer == want else f"R1: {'missed a' if want else 'invented a'} conflict"
