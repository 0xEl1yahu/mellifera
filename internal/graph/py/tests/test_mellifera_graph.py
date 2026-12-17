"""Tests for mellifera_graph.py. The corpus goldens, frozen from Go's
scoring before it was deleted, are the reference.

Run from the repo root:
    python3 -I -B -m unittest discover -s internal/graph/py/tests -t internal/graph/py
"""

import json
import os
import subprocess
import sys
import time
import unittest

import mellifera_graph as mg

HERE = os.path.dirname(os.path.abspath(__file__))
PY = os.path.dirname(HERE)  # internal/graph/py, where the worker lives
ROOT = os.path.normpath(os.path.join(PY, "..", "..", ".."))
WORKER = os.path.join(PY, "mellifera_graph.py")
AREA_RULE = os.path.join(ROOT, "internal", "graph", "testdata", "arearule.json")
CORPUS = os.path.join(ROOT, "internal", "graph", "testdata", "corpus")
RENDERED = os.path.join(ROOT, "internal", "render", "testdata", "corpus")

# Valid corpus plans with no rendered golden: chain-1200's output is 12 MB,
# so it's checked by itself below.
NO_GOLDEN = ("chain-1200",)


def pairwise_shared_area(mine, theirs):
    """Reference overlap check using the Go-compatible path predicate."""
    for m in mine:
        if not mg.blank(m) and any(not mg.blank(t) and (mg.inside(m, t) or mg.inside(t, m)) for t in theirs):
            return m
    return None


def read_json(path):
    with open(path, encoding="utf-8") as f:
        return json.load(f)


def request(plan, operation="analyze", statuses=None):
    """The worker request for a corpus plan, as Go would send it."""
    req = {
        "protocol": 1,
        "operation": operation,
        "milestones": [m["id"] for m in plan["milestones"]],
        "tasks": [{
            "id": t["id"],
            "depends_on": t["depends_on"] or [],
            "milestone": t["milestone"],
            "effort": t["effort"],
            "area": t["area"] or [],
        } for t in plan["tasks"]],
    }
    if operation == "evaluate":
        req["statuses"] = statuses or {}
    return req


def run(req):
    """handle() on a request given as a dict."""
    return mg.handle(json.dumps(req, ensure_ascii=False).encode("utf-8"))


def corpus_names():
    return sorted(f[:-len(".json")] for f in os.listdir(CORPUS) if f.endswith(".json"))


def small(**overrides):
    req = {
        "protocol": 1,
        "operation": "analyze",
        "milestones": ["M1"],
        "tasks": [
            {"id": "A", "depends_on": [], "milestone": "M1", "effort": "S", "area": ["a/"]},
            {"id": "B", "depends_on": ["A"], "milestone": "M1", "effort": "M", "area": ["Übung/"]},
        ],
    }
    req.update(overrides)
    return req


def with_task(i, **fields):
    """small() with fields of task i replaced; a value of None removes it."""
    req = small()
    for k, v in fields.items():
        if v is None:
            del req["tasks"][i][k]
        else:
            req["tasks"][i][k] = v
    return req


class AreaRuleTest(unittest.TestCase):

    def test_area_rule_golden(self):
        golden = read_json(AREA_RULE)
        self.assertEqual(golden["unicode_version"], mg.UNICODE_VERSION)

        lower = {r: l for r, l in golden["lower"]}
        space = set(golden["space"])
        wrong_lower, wrong_space = [], []
        for r in range(0x110000):
            if 0xD800 <= r <= 0xDFFF:
                continue
            c = chr(r)
            if mg.go_lower(c) != lower.get(r, c):
                wrong_lower.append(r)
            if mg.go_is_space(c) != (r in space):
                wrong_space.append(r)
        self.assertEqual(wrong_lower, [], "runes that lower unlike Go")
        self.assertEqual(wrong_space, [], "runes that are space unlike Go")

        cases = [("clean", e) for e in golden["clean"]] + \
            [("inside", e) for e in golden["inside"]] + \
            [("blank", e) for e in golden["blank"]]
        for kind, e in cases:
            with self.subTest(kind=kind, entry=e):
                if kind == "clean":
                    p, clean, lowered = e
                    self.assertEqual(mg.go_clean(p), clean)
                    self.assertEqual(mg.go_lower(mg.go_clean(p)), lowered)
                elif kind == "inside":
                    a, b, want = e
                    self.assertEqual(mg.inside(a, b), want)
                else:
                    s, want = e
                    self.assertEqual(mg.blank(s), want)

    def test_shared_area(self):
        cases = [
            # mine, theirs, want
            (["x/a", "y/"], ["y/b"], "y/"),
            (["pkg/api"], ["pkg/apix"], None),
            (["Src/"], ["src/main.go"], "Src/"),
            (["", " "], ["."], None),
            (["."], ["a/"], "."),
            (["a/", "b/"], ["b/", "a/"], "a/"),
            ([], ["a/"], None),
        ]
        for mine, theirs, want in cases:
            with self.subTest(mine=mine, theirs=theirs):
                index = mg.AreaIndex()
                index.add("task", mg.normal_area(theirs))
                self.assertEqual(index.blockers(mg.normal_area(mine)), () if want is None else ((want, "task"),))

    def test_area_index_witnesses(self):
        areas = [
            ("A", ["src/main", "DOCS/API/", "Docs/API/A"]),
            ("B", ["pkg/api", "Src/Other/"]),
            ("C", ["//tmp/"]),
            ("D", [" ", ""]),
        ]
        index = mg.AreaIndex()
        for task, area in areas:
            index.add(task, mg.normal_area(area))
        for mine, want in [
            (["src/./other/file", "docs/api/a/b", "SRC/"], (("docs/api/a/b", "A"), ("src/./other/file", "B"))),
            (["pkg/apix"], ()),
            (["docs/api/a"], (("docs/api/a", "A"),)),
            (["."], ((".", "A"), (".", "B"), (".", "C"))),
            (["/"], (("/", "C"),)),
            ([" "], ()),
        ]:
            with self.subTest(mine=mine):
                self.assertEqual(index.blockers(mg.normal_area(mine)), want)
                self.assertEqual(index.conflicts(mg.normal_area(mine)), bool(want))
                self.assertEqual(tuple((path, task) for task, area in areas
                                       if (path := pairwise_shared_area(mine, area)) is not None), want)


class StructureTest(unittest.TestCase):

    def test_structure_matches_corpus(self):
        checked = 0
        for name in corpus_names():
            if name.startswith("invalid-") or name in NO_GOLDEN:
                continue
            with self.subTest(plan=name):
                plan = read_json(os.path.join(CORPUS, name + ".json"))
                golden_path = os.path.join(RENDERED, name + ".json")
                self.assertTrue(os.path.exists(golden_path), "no rendered golden for " + name)
                golden = read_json(golden_path)
                resp = run(request(plan))
                self.assertNotIn("error", resp)
                got = resp["result"]
                self.assertEqual(got["order"], [t["id"] for t in golden["tasks"]])
                self.assertEqual([t["id"] for t in got["tasks"]], got["order"])
                for g, w in zip(got["tasks"], golden["tasks"]):
                    self.assertEqual(g["blocks"], w["blocks"], "blocks of " + w["id"])
                    self.assertEqual(g["leads_to"], w["leads_to"], "leads_to of " + w["id"])
                checked += 1
        self.assertGreater(checked, 10)

    def test_chain_1200(self):
        plan = read_json(os.path.join(CORPUS, "chain-1200.json"))
        start = time.monotonic()
        resp = run(request(plan))
        elapsed = time.monotonic() - start
        self.assertLess(elapsed, 5.0, "chain-1200 took %.2fs" % elapsed)
        self.assertNotIn("error", resp)
        got = resp["result"]
        ids = ["T%d" % i for i in range(1, 1201)]
        self.assertEqual(got["order"], ids)
        self.assertEqual(got["tasks"][0]["leads_to"], ids[1:])
        self.assertEqual(got["tasks"][0]["blocks"], ["T2"])
        self.assertEqual(got["tasks"][-1]["leads_to"], [])
        self.assertEqual(got["waves"], [[i] for i in ids])
        self.assertEqual(got["critical_path"], ids)
        self.assertEqual([t["priority"] for t in got["tasks"]], list(range(1, 1201)))
        self.assertEqual([t["wave"] for t in got["tasks"]], list(range(1, 1201)))
        self.assertTrue(all(t["on_critical_path"] for t in got["tasks"]))

    def test_order_ties(self):
        # A newly ready task earlier in the file goes before one already queued.
        cases = [
            # tasks as (id, deps), want order
            ([("E", ["R"]), ("Q", []), ("R", []), ("S", [])], ["Q", "R", "E", "S"]),
            ([("C", ["A", "B"]), ("B", []), ("A", [])], ["B", "A", "C"]),
            ([("A", [])], ["A"]),
            ([], []),
        ]
        for tasks, want in cases:
            with self.subTest(tasks=tasks):
                req = small(tasks=[{"id": i, "depends_on": d, "milestone": "M1",
                                    "effort": "S", "area": ["x/"]} for i, d in tasks])
                self.assertEqual(run(req)["result"]["order"], want)


class AnalyzeTest(unittest.TestCase):

    def test_analyze_matches_corpus(self):
        checked = 0
        for name in corpus_names():
            if name.startswith("invalid-") or name in NO_GOLDEN:
                continue
            with self.subTest(plan=name):
                plan = read_json(os.path.join(CORPUS, name + ".json"))
                golden_path = os.path.join(RENDERED, name + ".json")
                self.assertTrue(os.path.exists(golden_path), "no rendered golden for " + name)
                golden = read_json(golden_path)
                resp = run(request(plan))
                self.assertNotIn("error", resp)
                got = resp["result"]
                self.assertEqual(got["order"], [t["id"] for t in golden["tasks"]])
                fields = ("id", "blocks", "leads_to", "priority", "wave", "on_critical_path")
                self.assertEqual(got["tasks"],
                                 [{f: t[f] for f in fields} for t in golden["tasks"]])
                self.assertEqual(got["waves"], golden["waves"])
                self.assertEqual(got["critical_path"], golden["critical_path"])
                self.assertEqual(got["warnings"], golden["warnings"])
                checked += 1
        self.assertGreater(checked, 10)

    def test_waves_and_warnings(self):
        def task(id_, deps=(), area=("x/",), effort="S", milestone="M1"):
            return {"id": id_, "depends_on": list(deps), "milestone": milestone,
                    "effort": effort, "area": list(area)}
        cases = [
            # name, milestones, tasks, want waves, want critical path, want warnings
            ("same area joins with a comma", ["M1"],
             [task("A", area=["x/a"]), task("B", area=["x/b"]), task("C", area=["x/"])],
             [["A", "B"], ["C"]], ["A", "C"],
             [{"task": "C", "field": "area",
               "problem": "moved from wave 1 to wave 2: shares x/ with A, B"}]),
            ("kept out twice", ["M1"],
             [task("A", effort="M", area=["a/"]), task("B", deps=["A"], area=["b/"]),
              task("C", area=["a/", "b/"])],
             [["A"], ["B"], ["C"]], ["A", "B", "C"],
             [{"task": "C", "field": "area",
               "problem": "moved from wave 1 to wave 3: shares a/ with A; b/ with B"}]),
            ("untested and large first", ["M1", "M2"],
             [task("A", effort="L", area=["p/x.go", "p/y.go", "p/y_test.go", "q/"]),
              task("B", effort="L", milestone="M2", area=["r/"])],
             [["A", "B"]], ["A"],
             [{"task": "A", "field": "area",
               "problem": "lists p/x.go but not p/x_test.go: changing a file usually changes its tests"},
              {"task": "A", "field": "effort",
               "problem": "large task in the first milestone (M1): the thin slice should be small"}]),
            ("folder covers its tests", ["M1"],
             [task("A", area=["p/", "p/x.go"])], [["A"]], ["A"], []),
        ]
        for name, milestones, tasks, want_waves, want_path, want_warnings in cases:
            with self.subTest(name):
                got = run(small(milestones=milestones, tasks=tasks))["result"]
                self.assertEqual(got["waves"], want_waves)
                self.assertEqual(got["critical_path"], want_path)
                self.assertEqual(got["warnings"], want_warnings)

    def test_dependency_free_area_shapes(self):
        ids = ["T%03d" % i for i in range(128)]
        for shared in (False, True):
            with self.subTest(shared=shared):
                tasks = [
                    {"id": id_, "depends_on": [], "milestone": "M1", "effort": "S",
                     "area": ["pkg/shared" if shared else "pkg/" + id_]}
                    for id_ in ids
                ]
                req = small(tasks=tasks)
                response = run(req)["result"]
                self.assertEqual(response["waves"], [[id_] for id_ in ids] if shared else [ids])
                self.assertEqual(response["critical_path"], ids if shared else ids[:1])
                self.assertEqual(len(response["warnings"]), len(ids) - 1 if shared else 0)
                got = run(dict(req, operation="evaluate", statuses={}))["result"]
                self.assertEqual(got["run"], ids[:1] if shared else ids)
                if shared:
                    want = "moved from wave 1 to wave %d: shares pkg/shared with %s" % (
                        len(ids), ", ".join(ids[:-1]))
                    self.assertEqual(response["warnings"][-1]["problem"], want)
                    structure = mg.Structure(mg.parse_request(req).tasks)
                    _, _, _, waited = mg.waves(structure, ids)
                    self.assertIs(waited[ids[1]][0], waited[ids[-1]][0])


class EvaluateTest(unittest.TestCase):

    def test_evaluate_matches_corpus(self):
        checked = 0
        for name in corpus_names():
            if name.startswith("invalid-") or name in NO_GOLDEN:
                continue
            with self.subTest(plan=name):
                plan = read_json(os.path.join(CORPUS, name + ".json"))
                golden = read_json(os.path.join(RENDERED, name + ".next.json"))
                first = mg.Structure(mg.parse_request(request(plan)).tasks).order[0]
                resp = run(request(plan, "evaluate", {first: "passed"}))
                self.assertNotIn("error", resp)
                got = resp["result"]
                self.assertEqual(got["run"], golden["run"])
                self.assertEqual(got["skip"], golden["skip"])
                self.assertEqual(got["done"], golden["done"])
                checked += 1
        self.assertGreater(checked, 10)

    def test_skip_wins(self):
        plan = read_json(os.path.join(ROOT, "internal", "render", "testdata", "input.json"))
        statuses = {"T1": "failed", "T2": "passed", "T3": "passed"}
        got = run(request(plan, "evaluate", statuses))["result"]
        self.assertEqual(got["run"], [])
        self.assertEqual(got["skip"], ["T4", "T5"])
        self.assertEqual(got["failed_above"], {"T4": "T1", "T5": "T1"})
        self.assertTrue(got["done"])

    def test_evaluate_table(self):
        def task(id_, deps=(), area=("x/",), effort="S"):
            return {"id": id_, "depends_on": list(deps), "milestone": "M1",
                    "effort": effort, "area": list(area)}

        cases = [
            ("nothing started", [task("A"), task("B", ["A"])], {},
             ["A"], [], False, {}),
            ("running area excludes", [task("A", area=("x/",)), task("B", area=("x/y.go",)),
                                       task("C", area=("z/",))],
             {"A": "running"}, ["C"], [], False, {}),
            ("running keeps run open", [task("A")], {"A": "running"}, [], [], False, {}),
            ("more important task wins an area", [task("A", area=("x/",), effort="S"),
                                                  task("B", area=("x/",), effort="L")],
             {}, ["B"], [], False, {}),
            ("transitive skips", [task("A"), task("B", ["A"], area=("b/",)),
                                  task("C", ["B"], area=("c/",)),
                                  task("D", area=("d/",))],
             {"A": "failed"}, ["D"], ["B", "C"], False, {"B": "A", "C": "A"}),
            ("skipped task already running is not listed", [task("A"), task("B", ["A"])],
             {"A": "failed", "B": "running"}, [], [], False, {}),
            ("all passed", [task("A"), task("B", ["A"])],
             {"A": "passed", "B": "passed"}, [], [], True, {}),
        ]
        for name, tasks, statuses, want_run, want_skip, want_done, want_above in cases:
            with self.subTest(case=name):
                req = small(operation="evaluate", tasks=tasks, statuses=statuses)
                got = run(req)["result"]
                self.assertEqual(got["run"], want_run)
                self.assertEqual(got["skip"], want_skip)
                self.assertEqual(got["done"], want_done)
                self.assertEqual(got["failed_above"], want_above)

    def test_rank_counts_shared_descendants_once(self):
        def task(id_, deps=()):
            return {"id": id_, "depends_on": list(deps), "milestone": "M1",
                    "effort": "S", "area": ["shared/"]}

        # Linear reaches only two tasks. Diamond reaches three distinct ones.
        # Fork also reaches three and beats Diamond by file order.
        # Counting End twice would wrongly rank Diamond before Fork.
        tasks = [
            task("Linear"), task("L1", ["Linear"]), task("L2", ["L1"]),
            task("Fork"), task("F1", ["Fork"]), task("F2", ["F1"]), task("F3", ["Fork"]),
            task("Diamond"), task("Left", ["Diamond"]), task("Right", ["Diamond"]),
            task("End", ["Left", "Right"]),
        ]
        got = run(small(operation="evaluate", tasks=tasks, statuses={}))["result"]
        self.assertEqual(got["ranked"][:3], ["Fork", "Diamond", "Linear"])
        self.assertEqual(got["run"], ["Fork"])

    def test_first_failed_ancestor_in_dependency_order(self):
        def task(id_, deps=()):
            return {"id": id_, "depends_on": list(deps), "milestone": "M1",
                    "effort": "S", "area": [id_]}

        tasks = [
            task("B", ["Z"]), task("Join", ["B", "A"]), task("A"),
            task("Z"), task("AfterB", ["B"]),
        ]
        statuses = {"A": "failed", "Z": "failed", "B": "failed"}
        got = run(small(operation="evaluate", tasks=tasks, statuses=statuses))["result"]
        self.assertEqual(got["skip"], ["Join", "AfterB"])
        self.assertEqual(got["failed_above"], {"Join": "A", "AfterB": "Z"})

    def test_evaluate_chain_1200(self):
        plan = read_json(os.path.join(CORPUS, "chain-1200.json"))
        ids = [t["id"] for t in plan["tasks"]]
        req = request(plan, "evaluate", {ids[0]: "failed"})
        resp = run(req)
        got = resp["result"]
        self.assertEqual(got["ranked"], ids)
        self.assertEqual(got["run"], [])
        self.assertEqual(got["skip"], ids[1:])
        self.assertEqual(got["failed_above"], dict.fromkeys(ids[1:], ids[0]))
        # Each task uses a few short IDs in the response, even when skipped.
        # An accidental full-plan response would include a quadratic closure.
        self.assertLess(len(mg.encode_response(resp)), 40 * len(ids))


class ErrorTest(unittest.TestCase):

    def test_graph_errors(self):
        def plan(name):
            return request(read_json(os.path.join(CORPUS, name + ".json")))
        cases = [
            ("cycle of 3", plan("invalid-cycle-of-3"), "cycle",
             "cycle: A → C → B → A (each depends on the next)"),
            ("two cycles", plan("invalid-two-cycles"), "cycle",
             "cycle: A → B → A (each depends on the next)"),
            ("cycle after a chain", small(tasks=[
                {"id": "X", "depends_on": [], "milestone": "M1", "effort": "S", "area": ["x/"]},
                {"id": "Y", "depends_on": ["X", "Z"], "milestone": "M1", "effort": "S", "area": ["y/"]},
                {"id": "Z", "depends_on": ["Y"], "milestone": "M1", "effort": "S", "area": ["z/"]},
            ]), "cycle", "cycle: Y → Z → Y (each depends on the next)"),
            ("self", with_task(0, depends_on=["A"]), "cycle",
             "cycle: A → A (each depends on the next)"),
            ("unknown", plan("invalid-unknown-dependency"), "unknown-dependency",
             'task "A": unknown dependency "Z"'),
            ("duplicate", with_task(1, id="A", depends_on=[]), "duplicate-id",
             'task "A": duplicate id'),
        ]
        for name, req, code, message in cases:
            with self.subTest(name):
                resp = run(req)
                self.assertNotIn("result", resp)
                self.assertEqual(resp["error"], {"code": code, "message": message})
                self.assertEqual(resp["operation"], "analyze")

    def test_bad_requests(self):
        def raw(b):
            return b
        no_tasks = small()
        del no_tasks["tasks"]
        cases = [
            ("not JSON", raw(b"{"), None),
            ("not UTF-8", raw(b'{"protocol":1,"operation":"analyze","x":"\xff"}'), None),
            ("not an object", raw(b"[]"), None),
            ("NaN", raw(b'{"protocol":NaN}'), None),
            ("duplicate key", raw(b'{"protocol":1,"protocol":1}'), None),
            ("lone surrogate", small(milestones=["\ud800"]), "analyze"),
            ("missing tasks", no_tasks, "analyze"),
            ("extra field", small(policy="legacy"), "analyze"),
            ("statuses on analyze", small(statuses={}), "analyze"),
            ("evaluate without statuses", small(operation="evaluate"), "evaluate"),
            ("unknown operation", small(operation="score"), "score"),
            ("protocol 2", small(protocol=2), "analyze"),
            ("protocol true", small(protocol=True), "analyze"),
            ("protocol 1.0", small(protocol=1.0), "analyze"),
            ("no milestones", small(milestones=[]), "analyze"),
            ("repeated milestone", small(milestones=["M1", "M1"]), "analyze"),
            ("tasks not a list", small(tasks={}), "analyze"),
            ("task not an object", small(tasks=["A"]), "analyze"),
            ("task missing area", with_task(0, area=None), "analyze"),
            ("task extra field", with_task(0, title="x"), "analyze"),
            ("bad id", with_task(0, id="a b"), "analyze"),
            ("id not a string", with_task(0, id=1), "analyze"),
            ("depends_on missing", with_task(0, depends_on=None), "analyze"),
            ("depends_on null", raw(json.dumps(small()).replace('"depends_on": []', '"depends_on": null').encode()), "analyze"),
            ("depends_on not strings", with_task(1, depends_on=[1]), "analyze"),
            ("repeated dependency", with_task(1, depends_on=["A", "A"]), "analyze"),
            ("undeclared milestone", with_task(0, milestone="M9"), "analyze"),
            ("bad effort", with_task(0, effort="XL"), "analyze"),
            ("effort a list", with_task(0, effort=["S"]), "analyze"),
            ("area a string", with_task(0, area="a/"), "analyze"),
            ("unknown status", small(operation="evaluate", statuses={"A": "done"}), "evaluate"),
            ("status of no task", small(operation="evaluate", statuses={"Z": "passed"}), "evaluate"),
        ]
        for name, req, operation in cases:
            with self.subTest(name):
                body = req if isinstance(req, bytes) else json.dumps(req).encode("utf-8")
                resp = mg.handle(body)
                self.assertNotIn("result", resp)
                self.assertEqual(resp["error"]["code"], "bad-request")
                self.assertEqual(resp["protocol"], 1)
                self.assertEqual(resp["operation"], operation)

    def test_evaluate_shape(self):
        resp = run(small(operation="evaluate", statuses={"A": "passed"}))
        self.assertEqual(resp["operation"], "evaluate")
        self.assertEqual(sorted(resp["result"]),
                         ["done", "failed_above", "ranked", "run", "skip"])


class JSONTest(unittest.TestCase):
    """The worker's JSON, by _json, is the json package's to the byte."""

    def test_same_as_json(self):
        checked = 0
        for name in corpus_names():
            with self.subTest(plan=name):
                plan = read_json(os.path.join(CORPUS, name + ".json"))
                for req in (request(plan), request(plan, "evaluate", {})):
                    text = json.dumps(req, ensure_ascii=False)
                    self.assertEqual(mg.json_loads(text), mg.json_loads_slow(text))
                    resp = mg.handle(text.encode("utf-8"))
                    self.assertEqual(mg.json_dumps(resp), mg.json_dumps_slow(resp))
                    self.assertEqual(mg.json_dumps(resp),
                                     json.dumps(resp, ensure_ascii=False, separators=(",", ":")))
                checked += 1
        self.assertGreater(checked, 10)

    def test_refused_by_both(self):
        cases = ["", " ", "{", "[1,]", '{"a":1} x', "\ufeff{}", '"\x01"', "nan",
                 "[NaN]", "[-Infinity]", '{"a":1,"a":2}', "[1] [2]"]
        for text in cases:
            with self.subTest(text=text):
                for loads in (mg.json_loads, mg.json_loads_slow):
                    with self.assertRaises((ValueError, mg.WorkerError)):
                        loads(text)

    def test_accepted_by_both(self):
        cases = [" {} ", "[]", '"\u00e9\ud83d\ude00"', '{"a":[1,-2.5e3,true,null]}\n', "1e999"]
        for text in cases:
            with self.subTest(text=text):
                self.assertEqual(mg.json_loads(text), mg.json_loads_slow(text))


class SubprocessTest(unittest.TestCase):

    def run_worker(self, body, env=None, before=None):
        """The worker run as Go runs it. With before, that code runs first and
        then the worker, under its own name, __main__."""
        with open(WORKER, encoding="utf-8") as f:
            source = f.read()
        args = ["-c", source]
        if before is not None:
            args = ["-c", before + "\nexec(sys.argv[1])", source]
        return subprocess.run(
            ["python3", "-I", "-B", "-S"] + args, input=body,
            capture_output=True, env=env, timeout=60, check=False)

    def test_worker_subprocess(self):
        # A non-UTF-8 locale: the worker must read and write UTF-8 itself.
        env = {"PATH": os.environ.get("PATH", ""), "LC_ALL": "C", "LANG": "C"}
        body = json.dumps(small(), ensure_ascii=False).encode("utf-8")
        proc = self.run_worker(body, env)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(proc.stderr, b"")
        self.assertTrue(proc.stdout.endswith(b"\n"))
        resp = json.loads(proc.stdout.decode("utf-8"))
        self.assertEqual(resp, {
            "protocol": 1, "operation": "analyze",
            "result": {
                "order": ["A", "B"],
                "tasks": [
                    {"id": "A", "blocks": ["B"], "leads_to": ["B"], "priority": 1,
                     "wave": 1, "on_critical_path": True},
                    {"id": "B", "blocks": [], "leads_to": [], "priority": 2,
                     "wave": 2, "on_critical_path": True},
                ],
                "waves": [["A"], ["B"]], "critical_path": ["A", "B"], "warnings": [],
            },
        })

    def test_worker_python_version(self):
        # Too old: an error response naming the version, before the request
        # is read, and exit 0.
        proc = self.run_worker(b"not read", before="import sys; sys.version_info = (3, 12, 9)")
        self.assertEqual(proc.returncode, 0, proc.stderr)
        resp = json.loads(proc.stdout.decode("utf-8"))
        self.assertEqual(resp, {"protocol": 1, "operation": None, "error": {
            "code": "python-version",
            "message": "Python 3.12 is too old: the graph worker needs 3.13 or later"}})
        self.assertIn(b"python-version", proc.stderr)

    def test_worker_imports(self):
        # json and re would cost a fresh interpreter ~5 ms on every call.
        report = ("import atexit, sys; atexit.register(lambda: sys.stderr.write("
                  "'modules: %s\\n' % sorted(m for m in ('json', 're') if m in sys.modules)))")
        for req in (small(), small(operation="evaluate", statuses={"A": "passed"})):
            with self.subTest(operation=req["operation"]):
                proc = self.run_worker(json.dumps(req).encode("utf-8"), before=report)
                self.assertEqual(proc.returncode, 0, proc.stderr)
                self.assertIn(b'"result"', proc.stdout)
                self.assertIn(b"modules: []", proc.stderr)

    def test_worker_subprocess_error(self):
        proc = self.run_worker(json.dumps(with_task(0, depends_on=["B"])).encode("utf-8"))
        self.assertEqual(proc.returncode, 0, proc.stderr)
        resp = json.loads(proc.stdout.decode("utf-8"))
        self.assertEqual(resp["error"]["code"], "cycle")
        self.assertIn(b"cycle", proc.stderr)


if __name__ == "__main__":
    unittest.main()
