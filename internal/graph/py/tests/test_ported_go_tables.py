"""Go's graph scoring tables, ported to the worker when Go's scoring was
deleted. Each class names the Go test it came from (internal/graph's
compute_test.go and views_test.go), so no behaviour lost its test. The
corpus goldens already cover whole plans; these are the small cases.

Run from the repo root:
    python3 -I -B -m unittest discover -s internal/graph/py/tests -t internal/graph/py
"""

import json
import random
import unittest

import mellifera_graph as mg

from .test_mellifera_graph import pairwise_shared_area


def run(req):
    return mg.handle(json.dumps(req, ensure_ascii=False).encode("utf-8"))


def result(test, req):
    resp = run(req)
    test.assertNotIn("error", resp)
    return resp["result"]


def plan_form(form):
    """Tasks from Go's plan() short form: "ID milestone effort [area,area]
    [< dep,dep]" separated by ";". The area defaults to one of the task's own."""
    tasks = []
    for part in form.split(";"):
        left, has_deps, deps = part.partition("<")
        f = left.split()
        tasks.append({
            "id": f[0], "milestone": f[1], "effort": f[2],
            "area": f[3].split(",") if len(f) > 3 else ["t/%s/" % f[0]],
            "depends_on": deps.strip().split(",") if has_deps else [],
        })
    return tasks


def analyze(test, form):
    return result(test, {"protocol": 1, "operation": "analyze",
                         "milestones": ["M1", "M2"], "tasks": plan_form(form)})


def mk_form(form):
    """Tasks from Go's mk()/mkPlan() short form: "ID:dep,dep@path,path!E"
    separated by ";", all in M1. Area defaults to none, effort to S. Go's
    mkPlan set priorities by hand ("#N"); here the worker ranks, so an effort
    gives the same order instead."""
    tasks = []
    for part in form.split(";"):
        part, _, effort = part.strip().partition("!")
        part, _, area = part.partition("@")
        id_, _, deps = part.partition(":")
        tasks.append({"id": id_, "milestone": "M1", "effort": effort or "S",
                      "area": area.split(",") if area else [],
                      "depends_on": deps.split(",") if deps else []})
    return tasks


def sts(form):
    """Statuses from "A=passed B=failed"; missing tasks are pending."""
    return dict(f.split("=") for f in form.split())


def evaluate(test, form, st):
    return result(test, {"protocol": 1, "operation": "evaluate", "milestones": ["M1"],
                         "tasks": mk_form(form), "statuses": sts(st)})


def join(ids):
    return " ".join(ids)


class TestCompute(unittest.TestCase):
    """Go's TestCompute and TestCriticalPathCountsEveryBlocker."""

    def test_compute(self):
        # name, form, waves (split by " | "), priority, critical, warnings
        cases = [
            ("one task", "A M1 S", "A", "A", "A", []),
            ("chain", "A M1 S; B M1 S < A; C M1 S < B", "A | B | C", "A B C", "A B C", []),
            ("fan", "A M1 S; B M2 S < A; C M2 L < A; D M2 M < A", "A | C D B", "A C D B", "A C", []),
            ("diamond", "A M1 S; B M1 S < A; C M1 M < A; D M1 S < B,C", "A | C B | D", "A C B D", "A C D", []),
            ("written backwards", "C M1 S < B; B M1 S < A; A M1 S", "A | B | C", "A B C", "A B C", []),

            # Priority, one rule at a time.
            ("the thin slice ranks first, however small", "A M2 L; B M1 S; C M2 L < A",
             "B A | C", "B A C", "A C", []),
            ("but never over what it depends on", "A M2 S; B M1 S < A", "A | B", "A B", "A B", []),
            ("what the thin slice needs is part of the thin slice", "A M2 S; X M2 L; B M1 S < A",
             "A X | B", "A B X", "X", []),
            ("then the longest chain by effort", "A M1 S; B M1 M; C M1 S < A; D M1 M < B",
             "B A | D C", "B A D C", "B D", []),
            ("then how many tasks it leads to", "A M1 S; B M1 S; C M1 S < A; D M1 S < B; E M1 S < B",
             "B A | C D E", "B A C D E", "A C", []),
            ("then file order", "B M1 S; A M1 S; C M1 S", "B A C", "B A C", "B", []),

            # The critical path goes by effort, not by the number of tasks.
            ("one large task beats two small ones", "A M1 S; B M1 S < A; C M1 S < B; D M2 L < A",
             "A | B D | C", "A B C D", "A D", []),
            ("M is 2, so two M tie with one L, and file order decides", "A M2 M; B M2 M < A; C M2 L",
             "A C | B", "A C B", "A B", []),

            # Shared areas.
            ("same area", "A M1 S x/; B M1 S x/", "A | B", "A B", "A B",
             ["B: area: moved from wave 1 to wave 2: shares x/ with A"]),
            ("the less important one moves, not the later one", "A M2 S x/; B M1 S x/", "B | A", "B A", "B A",
             ["A: area: moved from wave 1 to wave 2: shares x/ with B"]),
            ("one area inside another", "A M1 S internal/api/v2; B M1 S internal/", "A | B", "A B", "A B",
             ["B: area: moved from wave 1 to wave 2: shares internal/ with A"]),
            ("same folder, different case", "A M1 S Internal/api; B M1 S internal/API/v2", "A | B", "A B", "A B",
             ["B: area: moved from wave 1 to wave 2: shares internal/API/v2 with A"]),
            ("same start, different folder", "A M1 S internal/api; B M1 S internal/apix", "A B", "A B", "A", []),
            ("same path, written differently", "A M1 S ./x//y/; B M1 S x/y", "A | B", "A B", "A B",
             ["B: area: moved from wave 1 to wave 2: shares x/y with A"]),
            ("the whole repo", "A M1 S .; B M1 S x/", "A | B", "A B", "A B",
             ["B: area: moved from wave 1 to wave 2: shares x/ with A"]),
            ("any of several areas", "A M1 S x/,y/; B M1 S z/,y/a.md", "A | B", "A B", "A B",
             ["B: area: moved from wave 1 to wave 2: shares y/a.md with A"]),
            ("a task only moves for one that stays", "A M1 S x/; B M1 S x/,y/; C M1 S y/", "A C | B", "A B C", "A B",
             ["B: area: moved from wave 1 to wave 2: shares x/ with A"]),
            ("moved twice, warned once", "A M1 S x/; B M1 S x/; C M1 S x/", "A | B | C", "A B C", "A B C",
             ["B: area: moved from wave 1 to wave 2: shares x/ with A",
              "C: area: moved from wave 1 to wave 3: shares x/ with A, B"]),
            ("moved for two different areas", "A M1 S x/; B M1 S x/,y/; C M1 S x/,y/", "A | B | C", "A B C", "A B C",
             ["B: area: moved from wave 1 to wave 2: shares x/ with A",
              "C: area: moved from wave 1 to wave 3: shares x/ with A, B"]),
            ("moved for one area, then another", "A M1 S x/; B M1 S x/,y/; C M1 S y/,x/", "A | B | C", "A B C", "A B C",
             ["B: area: moved from wave 1 to wave 2: shares x/ with A",
              "C: area: moved from wave 1 to wave 3: shares x/ with A; y/ with B"]),
            ("what depends on a moved task moves too, without a warning", "A M2 L x/; B M2 S x/; C M2 S < B",
             "A | B | C", "A B C", "A B C",
             ["B: area: moved from wave 1 to wave 2: shares x/ with A"]),
            ("kept out by two tasks in one wave: every blocker counts", "A M1 S x/; B M2 L y/; C M2 S x/,y/",
             "A B | C", "A B C", "B C",
             ["C: area: moved from wave 1 to wave 2: shares x/ with A; y/ with B"]),
            ("sharing across waves is fine", "A M1 S x/; B M1 S x/ < A", "A | B", "A B", "A B", []),

            ("a Go file without its tests",
             "A M1 S internal/work/land.go,internal/work/start.go,internal/work/start_test.go",
             "A", "A", "A",
             ["A: area: lists internal/work/land.go but not internal/work/land_test.go: "
              "changing a file usually changes its tests"]),
            ("a folder covers its tests", "A M1 S internal/work/", "A", "A", "A", []),
            ("a large task in the thin slice", "A M1 L; B M2 L", "A B", "A B", "A",
             ["A: effort: large task in the first milestone (M1): the thin slice should be small"]),
        ]
        for name, form, waves, priority, critical, warnings in cases:
            with self.subTest(name):
                got = analyze(self, form)
                self.assertEqual(" | ".join(join(w) for w in got["waves"]), waves)
                by_priority = sorted(got["tasks"], key=lambda t: t["priority"])
                for i, t in enumerate(by_priority):
                    self.assertEqual(t["priority"], i + 1)
                    self.assertIn(t["id"], got["waves"][t["wave"] - 1])
                    self.assertEqual(t["on_critical_path"], t["id"] in got["critical_path"])
                self.assertEqual(join(t["id"] for t in by_priority), priority)
                self.assertEqual(join(got["critical_path"]), critical)
                self.assertEqual(["%s: %s: %s" % (w["task"], w["field"], w["problem"])
                                  for w in got["warnings"]], warnings)

    def test_critical_path_counts_every_blocker(self):
        got = analyze(self, "A M1 S x/; B M2 L y/; C M2 S x/,y/")
        self.assertEqual(join(got["critical_path"]), "B C")


class TestComputeLinks(unittest.TestCase):
    """Go's TestComputeLinks and TestBlocks: blocks and leads_to, in order."""

    def test_compute_links(self):
        # A diamond with a tail, written out of order.
        got = analyze(self, "E M1 S < D; D M1 S < B,C; C M1 S < A; B M1 S < A; A M1 S")
        want = [("A", "C B", "C B D E"), ("C", "D", "D E"), ("B", "D", "D E"),
                ("D", "E", "E"), ("E", "", "")]
        self.assertEqual([(t["id"], join(t["blocks"]), join(t["leads_to"])) for t in got["tasks"]], want)

    def test_blocks(self):
        got = analyze(self, "A M1 S; B M1 S < A; C M1 S < A; D M1 S < B,C")
        blocks = {t["id"]: join(t["blocks"]) for t in got["tasks"]}
        self.assertEqual(blocks, {"A": "B C", "B": "D", "C": "D", "D": ""})


class TestComputeRefusesABadGraph(unittest.TestCase):
    """Go's TestComputeRefusesABadGraph, and TestOrderOfABadGraph's NotRun on
    a cycle: the worker refuses the graph for both operations."""

    def test_refuses_a_cycle(self):
        for operation in ("analyze", "evaluate"):
            with self.subTest(operation):
                req = {"protocol": 1, "operation": operation, "milestones": ["M1"],
                       "tasks": mk_form("T1:T2; T2:T1")}
                if operation == "evaluate":
                    req["statuses"] = {}
                resp = run(req)
                self.assertNotIn("result", resp)
                self.assertEqual(resp["error"]["code"], "cycle")


class TestComputeAlways(unittest.TestCase):
    """Go's TestComputeAlways: the promises that hold for every plan, on many
    made-up ones."""

    def test_compute_always(self):
        rnd = random.Random(1)
        areas = ["a/", "a/b/", "a/b/c.go", "ab/", "d/", "."]
        for _ in range(300):
            n = 1 + rnd.randrange(12)
            form = []
            for i in range(n):
                task = "T%d M%d %s %s" % (i, 1 + rnd.randrange(2), "SML"[rnd.randrange(3)],
                                          areas[rnd.randrange(len(areas))])
                deps = ["T%d" % d for d in range(i) if rnd.randrange(4) == 0]
                if deps:
                    task += " < " + ",".join(deps)
                form.append(task)
            rnd.shuffle(form)
            text = "; ".join(form)
            got = analyze(self, text)
            self.assertEqual(analyze(self, text), got, text + " gave two different plans")

            by_id = {}
            for t in got["tasks"]:  # in order: dependencies first
                by_id[t["id"]] = t
            area = {t["id"]: t["area"] for t in plan_form(text)}
            deps = {t["id"]: t["depends_on"] for t in plan_form(text)}
            for t in got["tasks"]:
                for d in deps[t["id"]]:
                    self.assertLessEqual(by_id[d]["priority"], t["priority"], text)
                    self.assertLess(by_id[d]["wave"], t["wave"], text)
            placed = 0
            for wave in got["waves"]:
                placed += len(wave)
                for i, a in enumerate(wave):
                    for b in wave[i + 1:]:
                        self.assertIsNone(pairwise_shared_area(area[a], area[b]),
                                          "%s\n%s and %s share an area and a wave" % (text, a, b))
            self.assertEqual(placed, n, text)
            self.assertEqual(len(by_id), n, text)
            self.assertEqual(sorted(t["priority"] for t in got["tasks"]), list(range(1, n + 1)), text)


class TestReady(unittest.TestCase):
    """Go's TestReady and TestReadySharedArea: the run list."""

    def test_ready(self):
        diamond = "A; B:A; C:A; D:B,C"
        cases = [
            ("nothing run: the starting tasks", "B!L; A; C:A", "", "B A"),
            ("most important first", "A; B!L; C!M", "", "B C A"),
            ("chain, first passed", "T1; T2:T1; T3:T2", "T1=passed", "T2"),
            ("running is not ready", "T1; T2:T1", "T1=running", ""),
            ("a running task isn't started again", "T1; T2", "T1=running", "T2"),
            ("diamond, one parent passed", diamond, "A=passed B=passed", "C"),
            ("diamond, both parents passed", diamond, "A=passed B=passed C=passed", "D"),
            ("failed parent: child waits", diamond, "A=passed B=failed C=passed", ""),
            ("failed task isn't started again", "T1; T2:T1", "T1=failed", ""),
            ("all passed", "T1; T2:T1", "T1=passed T2=passed", ""),
        ]
        for name, form, st, want in cases:
            with self.subTest(name):
                self.assertEqual(join(evaluate(self, form, st)["run"]), want)

    def test_ready_shared_area(self):
        cases = [
            ("running task shares the area", "A@pkg/x; B@pkg/x", "A=running", ""),
            ("running task's folder holds the area", "A@pkg; B@pkg/x", "A=running", ""),
            ("running task elsewhere", "A@pkg/x; B@pkg/y", "A=running", "B"),
            ("more important task chosen first", "A@pkg/x; B@pkg/x", "", "A"),
            ("priority decides, not file order", "A@pkg/x; B@pkg/x!M", "", "B"),
            ("the skipped task doesn't block a third", "A@pkg/x; B@pkg/x,pkg/y; C@pkg/y", "", "A C"),
            ("no area overlaps nothing", "A; B", "A=running", "B"),
            ("passed task frees its area", "A@pkg/x; B:A@pkg/x", "A=passed", "B"),
        ]
        for name, form, st, want in cases:
            with self.subTest(name):
                self.assertEqual(join(evaluate(self, form, st)["run"]), want)


class TestSkipWinsOverRun(unittest.TestCase):
    """Go's TestSkipWinsOverRun: a skipped task is never run, even when its
    direct dependencies passed."""

    def test_skip_wins_over_run(self):
        cases = [
            ("render testdata snapshot", "T1; T2:T1; T3:T1; T4:T2,T3; T5:T1",
             "T1=failed T2=passed T3=passed", "", "T4 T5"),
            ("failed middle, downstream task has passed parents", "A; B:A; C; D:B,C",
             "A=passed B=failed C=passed", "", "D"),
            ("independent branch still runs", "A; B:A; X; Y:X", "A=failed X=passed", "Y", "B"),
        ]
        for name, form, st, want_run, want_skip in cases:
            with self.subTest(name):
                got = evaluate(self, form, st)
                self.assertEqual(join(got["run"]), want_run)
                self.assertEqual(join(got["skip"]), want_skip)


class TestDone(unittest.TestCase):
    """Go's TestDone."""

    def test_done(self):
        cases = [
            ("nothing started", "T1; T2:T1", "", False),
            ("one running", "T1; T2", "T1=running T2=passed", False),
            ("all passed", "T1; T2:T1", "T1=passed T2=passed", True),
            ("a failure, the rest skipped", "A; B:A; C:A; D:B,C", "A=passed B=failed C=passed", True),
            ("a failure and everything downstream skipped", "T1; T2:T1", "T1=failed", True),
            ("waiting on a running task's area", "A@pkg/x; B@pkg/x", "A=running", False),
        ]
        for name, form, st, want in cases:
            with self.subTest(name):
                self.assertEqual(evaluate(self, form, st)["done"], want)


class TestNotRun(unittest.TestCase):
    """Go's TestNotRun: the skip list, in order."""

    def test_not_run(self):
        diamond = "A; B:A; C:A; D:B,C"
        cases = [
            ("nothing failed", diamond, "A=passed", ""),
            ("failed middle of a chain", "T1; T2:T1; T3:T2", "T1=passed T2=failed", "T3"),
            ("transitive", "T1; T2:T1; T3:T2; T4:T3", "T1=failed", "T2 T3 T4"),
            ("diamond, one parent failed", diamond, "A=passed B=failed C=passed", "D"),
            ("independent branch unaffected", "A; B:A; X; Y:X", "A=failed X=passed", "B"),
            ("retry passed: clears by itself", "T1; T2:T1; T3:T2", "T1=passed T2=passed", ""),
            ("a failed task isn't skipped itself", "T1; T2:T1", "T1=failed T2=failed", ""),
        ]
        for name, form, st, want in cases:
            with self.subTest(name):
                self.assertEqual(join(evaluate(self, form, st)["skip"]), want)


class TestFailedAbove(unittest.TestCase):
    """Go's TestFailedAbove: why a task is skipped, the first failed task, in
    order, that leads to it ("" when it isn't skipped)."""

    def test_failed_above(self):
        cases = [
            ("a failed parent", "T1; T2:T1", "T1=failed", "T2", "T1"),
            ("a failed task further up", "T1; T2:T1; T3:T2", "T1=failed", "T3", "T1"),
            ("two failed: the first in order", "A; B; C:A,B", "A=failed B=failed", "C", "A"),
            ("nothing failed above", "T1; T2:T1", "T1=passed", "T2", ""),
            ("a failed task elsewhere", "A; B; C:A", "B=failed", "C", ""),
        ]
        for name, form, st, id_, want in cases:
            with self.subTest(name):
                self.assertEqual(evaluate(self, form, st)["failed_above"].get(id_, ""), want)


if __name__ == "__main__":
    unittest.main()
