"""Mellifera's graph worker: the task DAG's structure and scores, in Python.

Go runs this file as `python3 -I -B -c <source>`. It reads one JSON request
from stdin and writes one JSON response to stdout, nothing else; diagnostics
go to stderr. It exits 0 whenever it wrote a response, an error response
included, and nonzero only on a crash.

Request:
    {"protocol": 1, "operation": "analyze" | "evaluate",
     "milestones": [id, ...],                       # in declared order
     "tasks": [{"id", "depends_on", "milestone", "effort", "area"}, ...],
     "statuses": {id: "running" | "passed" | "failed"}}  # evaluate only

Response: {"protocol": 1, "operation": <echo>, "result": {...}}, or
{"protocol": 1, "operation": <echo>, "error": {"code", "message"}}.

Go's internal/graph is the reference: every list order, tie-break and piece
of text here matches it. Standard library only, no recursion, and nothing
iterates a set or a dict whose order isn't an insertion order we chose.
"""

import heapq
import json
import re
import sys

PROTOCOL = 1
OPERATIONS = ("analyze", "evaluate")
EFFORTS = ("S", "M", "L")
STATUSES = ("running", "passed", "failed")


class WorkerError(Exception):
    """A request the worker answers with an error response, not a result."""

    def __init__(self, code, message):
        super().__init__(message)
        self.code = code
        self.message = message


def bad_request(message):
    return WorkerError("bad-request", message)


# ---------------------------------------------------------------------------
# The area rule, exactly as Go has it.
#
# Python's str.lower(), str.strip() and posixpath.normpath() all differ from
# Go's strings.ToLower, strings.TrimSpace and path.Clean on some inputs (İ
# lowers to two runes in Python, U+001C is space to Python, a leading // is
# kept by normpath). So the tables below are Go's, carried here rather than
# taken from Python's own Unicode data, which may be a different version.
# They come from internal/graph/testdata/arearule.json, which Go generates;
# test_area_rule_golden checks them against every entry of it.

UNICODE_VERSION = "17.0.0"

# Go's unicode.ToLower, where it changes a rune: (first, last, step, delta).
# Every step-th rune from first to last lowers to itself plus delta.
_LOWER_RUNS = (
    (0x41, 0x5A, 1, 32), (0xC0, 0xD6, 1, 32), (0xD8, 0xDE, 1, 32),
    (0x100, 0x12E, 2, 1), (0x130, 0x130, 1, -199), (0x132, 0x136, 2, 1),
    (0x139, 0x147, 2, 1), (0x14A, 0x176, 2, 1), (0x178, 0x178, 1, -121),
    (0x179, 0x17D, 2, 1), (0x181, 0x181, 1, 210), (0x182, 0x184, 2, 1),
    (0x186, 0x186, 1, 206), (0x187, 0x187, 1, 1), (0x189, 0x18A, 1, 205),
    (0x18B, 0x18B, 1, 1), (0x18E, 0x18E, 1, 79), (0x18F, 0x18F, 1, 202),
    (0x190, 0x190, 1, 203), (0x191, 0x191, 1, 1), (0x193, 0x193, 1, 205),
    (0x194, 0x194, 1, 207), (0x196, 0x196, 1, 211), (0x197, 0x197, 1, 209),
    (0x198, 0x198, 1, 1), (0x19C, 0x19C, 1, 211), (0x19D, 0x19D, 1, 213),
    (0x19F, 0x19F, 1, 214), (0x1A0, 0x1A4, 2, 1), (0x1A6, 0x1A6, 1, 218),
    (0x1A7, 0x1A7, 1, 1), (0x1A9, 0x1A9, 1, 218), (0x1AC, 0x1AC, 1, 1),
    (0x1AE, 0x1AE, 1, 218), (0x1AF, 0x1AF, 1, 1), (0x1B1, 0x1B2, 1, 217),
    (0x1B3, 0x1B5, 2, 1), (0x1B7, 0x1B7, 1, 219), (0x1B8, 0x1B8, 1, 1),
    (0x1BC, 0x1BC, 1, 1), (0x1C4, 0x1C4, 1, 2), (0x1C5, 0x1C5, 1, 1),
    (0x1C7, 0x1C7, 1, 2), (0x1C8, 0x1C8, 1, 1), (0x1CA, 0x1CA, 1, 2),
    (0x1CB, 0x1DB, 2, 1), (0x1DE, 0x1EE, 2, 1), (0x1F1, 0x1F1, 1, 2),
    (0x1F2, 0x1F4, 2, 1), (0x1F6, 0x1F6, 1, -97), (0x1F7, 0x1F7, 1, -56),
    (0x1F8, 0x21E, 2, 1), (0x220, 0x220, 1, -130), (0x222, 0x232, 2, 1),
    (0x23A, 0x23A, 1, 10795), (0x23B, 0x23B, 1, 1), (0x23D, 0x23D, 1, -163),
    (0x23E, 0x23E, 1, 10792), (0x241, 0x241, 1, 1), (0x243, 0x243, 1, -195),
    (0x244, 0x244, 1, 69), (0x245, 0x245, 1, 71), (0x246, 0x24E, 2, 1),
    (0x370, 0x372, 2, 1), (0x376, 0x376, 1, 1), (0x37F, 0x37F, 1, 116),
    (0x386, 0x386, 1, 38), (0x388, 0x38A, 1, 37), (0x38C, 0x38C, 1, 64),
    (0x38E, 0x38F, 1, 63), (0x391, 0x3A1, 1, 32), (0x3A3, 0x3AB, 1, 32),
    (0x3CF, 0x3CF, 1, 8), (0x3D8, 0x3EE, 2, 1), (0x3F4, 0x3F4, 1, -60),
    (0x3F7, 0x3F7, 1, 1), (0x3F9, 0x3F9, 1, -7), (0x3FA, 0x3FA, 1, 1),
    (0x3FD, 0x3FF, 1, -130), (0x400, 0x40F, 1, 80), (0x410, 0x42F, 1, 32),
    (0x460, 0x480, 2, 1), (0x48A, 0x4BE, 2, 1), (0x4C0, 0x4C0, 1, 15),
    (0x4C1, 0x4CD, 2, 1), (0x4D0, 0x52E, 2, 1), (0x531, 0x556, 1, 48),
    (0x10A0, 0x10C5, 1, 7264), (0x10C7, 0x10C7, 1, 7264),
    (0x10CD, 0x10CD, 1, 7264), (0x13A0, 0x13EF, 1, 38864),
    (0x13F0, 0x13F5, 1, 8), (0x1C89, 0x1C89, 1, 1),
    (0x1C90, 0x1CBA, 1, -3008), (0x1CBD, 0x1CBF, 1, -3008),
    (0x1E00, 0x1E94, 2, 1), (0x1E9E, 0x1E9E, 1, -7615),
    (0x1EA0, 0x1EFE, 2, 1), (0x1F08, 0x1F0F, 1, -8), (0x1F18, 0x1F1D, 1, -8),
    (0x1F28, 0x1F2F, 1, -8), (0x1F38, 0x1F3F, 1, -8), (0x1F48, 0x1F4D, 1, -8),
    (0x1F59, 0x1F5F, 2, -8), (0x1F68, 0x1F6F, 1, -8), (0x1F88, 0x1F8F, 1, -8),
    (0x1F98, 0x1F9F, 1, -8), (0x1FA8, 0x1FAF, 1, -8), (0x1FB8, 0x1FB9, 1, -8),
    (0x1FBA, 0x1FBB, 1, -74), (0x1FBC, 0x1FBC, 1, -9),
    (0x1FC8, 0x1FCB, 1, -86), (0x1FCC, 0x1FCC, 1, -9),
    (0x1FD8, 0x1FD9, 1, -8), (0x1FDA, 0x1FDB, 1, -100),
    (0x1FE8, 0x1FE9, 1, -8), (0x1FEA, 0x1FEB, 1, -112),
    (0x1FEC, 0x1FEC, 1, -7), (0x1FF8, 0x1FF9, 1, -128),
    (0x1FFA, 0x1FFB, 1, -126), (0x1FFC, 0x1FFC, 1, -9),
    (0x2126, 0x2126, 1, -7517), (0x212A, 0x212A, 1, -8383),
    (0x212B, 0x212B, 1, -8262), (0x2132, 0x2132, 1, 28),
    (0x2160, 0x216F, 1, 16), (0x2183, 0x2183, 1, 1), (0x24B6, 0x24CF, 1, 26),
    (0x2C00, 0x2C2F, 1, 48), (0x2C60, 0x2C60, 1, 1),
    (0x2C62, 0x2C62, 1, -10743), (0x2C63, 0x2C63, 1, -3814),
    (0x2C64, 0x2C64, 1, -10727), (0x2C67, 0x2C6B, 2, 1),
    (0x2C6D, 0x2C6D, 1, -10780), (0x2C6E, 0x2C6E, 1, -10749),
    (0x2C6F, 0x2C6F, 1, -10783), (0x2C70, 0x2C70, 1, -10782),
    (0x2C72, 0x2C72, 1, 1), (0x2C75, 0x2C75, 1, 1),
    (0x2C7E, 0x2C7F, 1, -10815), (0x2C80, 0x2CE2, 2, 1),
    (0x2CEB, 0x2CED, 2, 1), (0x2CF2, 0x2CF2, 1, 1), (0xA640, 0xA66C, 2, 1),
    (0xA680, 0xA69A, 2, 1), (0xA722, 0xA72E, 2, 1), (0xA732, 0xA76E, 2, 1),
    (0xA779, 0xA77B, 2, 1), (0xA77D, 0xA77D, 1, -35332),
    (0xA77E, 0xA786, 2, 1), (0xA78B, 0xA78B, 1, 1),
    (0xA78D, 0xA78D, 1, -42280), (0xA790, 0xA792, 2, 1),
    (0xA796, 0xA7A8, 2, 1), (0xA7AA, 0xA7AA, 1, -42308),
    (0xA7AB, 0xA7AB, 1, -42319), (0xA7AC, 0xA7AC, 1, -42315),
    (0xA7AD, 0xA7AD, 1, -42305), (0xA7AE, 0xA7AE, 1, -42308),
    (0xA7B0, 0xA7B0, 1, -42258), (0xA7B1, 0xA7B1, 1, -42282),
    (0xA7B2, 0xA7B2, 1, -42261), (0xA7B3, 0xA7B3, 1, 928),
    (0xA7B4, 0xA7C2, 2, 1), (0xA7C4, 0xA7C4, 1, -48),
    (0xA7C5, 0xA7C5, 1, -42307), (0xA7C6, 0xA7C6, 1, -35384),
    (0xA7C7, 0xA7C9, 2, 1), (0xA7CB, 0xA7CB, 1, -42343),
    (0xA7CC, 0xA7DA, 2, 1), (0xA7DC, 0xA7DC, 1, -42561),
    (0xA7F5, 0xA7F5, 1, 1), (0xFF21, 0xFF3A, 1, 32),
    (0x10400, 0x10427, 1, 40), (0x104B0, 0x104D3, 1, 40),
    (0x10570, 0x1057A, 1, 39), (0x1057C, 0x1058A, 1, 39),
    (0x1058C, 0x10592, 1, 39), (0x10594, 0x10595, 1, 39),
    (0x10C80, 0x10CB2, 1, 64), (0x10D50, 0x10D65, 1, 32),
    (0x118A0, 0x118BF, 1, 32), (0x16E40, 0x16E5F, 1, 32),
    (0x16EA0, 0x16EB8, 1, 27), (0x1E900, 0x1E921, 1, 34),
)

# Go's unicode.IsSpace.
_GO_SPACE = "".join(chr(r) for r in (
    0x09, 0x0A, 0x0B, 0x0C, 0x0D, 0x20, 0x85, 0xA0, 0x1680,
    0x2000, 0x2001, 0x2002, 0x2003, 0x2004, 0x2005, 0x2006, 0x2007, 0x2008,
    0x2009, 0x200A, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000,
))


def _lower_table():
    table = {}
    for first, last, step, delta in _LOWER_RUNS:
        for r in range(first, last + 1, step):
            table[chr(r)] = chr(r + delta)
    return table


_LOWER = _lower_table()


def go_lower(s):
    """Go's strings.ToLower: each rune by itself, by Go's table."""
    if s.isascii():
        return s.lower()  # A-Z only, as in Go
    return "".join([_LOWER.get(c, c) for c in s])


def go_is_space(c):
    """Go's unicode.IsSpace, for one character."""
    return c in _GO_SPACE


def go_trim_space(s):
    """Go's strings.TrimSpace."""
    return s.strip(_GO_SPACE)


def blank(s):
    return go_trim_space(s) == ""


def go_clean(p):
    """Go's path.Clean, step for step: the shortest equivalent path."""
    if p == "":
        return "."
    rooted = p[0] == "/"
    n = len(p)
    out = []
    r = dotdot = 0
    if rooted:
        out.append("/")
        r = dotdot = 1
    while r < n:
        if p[r] == "/":
            r += 1
        elif p[r] == "." and (r + 1 == n or p[r + 1] == "/"):
            r += 1
        elif p[r] == "." and p[r + 1] == "." and (r + 2 == n or p[r + 2] == "/"):
            r += 2
            if len(out) > dotdot:
                out.pop()
                while len(out) > dotdot and out[-1] != "/":
                    out.pop()
            elif not rooted:
                if out:
                    out.append("/")
                out.extend("..")
                dotdot = len(out)
        else:
            if (rooted and len(out) != 1) or (not rooted and out):
                out.append("/")
            start = r
            while r < n and p[r] != "/":
                r += 1
            out.extend(p[start:r])
    if not out:
        return "."
    return "".join(out)


def inside(a, b):
    """Whether path a is b or under it, ignoring case, by whole folder names."""
    a, b = go_lower(go_clean(a)), go_lower(go_clean(b))
    return a == b or b == "." or a.startswith(b.removesuffix("/") + "/")


def shared_area(mine, theirs):
    """The first of mine that overlaps one of theirs, or None."""
    for m in mine:
        for t in theirs:
            if not blank(m) and not blank(t) and (inside(m, t) or inside(t, m)):
                return m
    return None


# ---------------------------------------------------------------------------
# The request. Anything missing, extra or of the wrong type is a bad request:
# Go admitted the plan already, so a surprise here is a bug in the caller.

_ID_RE = re.compile(r"[A-Za-z0-9._-]+")  # Go's idRE, matched in full

_TOP_FIELDS = ("protocol", "operation", "milestones", "tasks")
_TASK_FIELDS = ("id", "depends_on", "milestone", "effort", "area")


class Task:
    __slots__ = ("id", "depends_on", "milestone", "effort", "area")

    def __init__(self, id, depends_on, milestone, effort, area):
        self.id = id
        self.depends_on = depends_on
        self.milestone = milestone
        self.effort = effort
        self.area = area


class Request:
    __slots__ = ("operation", "milestones", "tasks", "statuses")

    def __init__(self, operation, milestones, tasks, statuses):
        self.operation = operation
        self.milestones = milestones  # [id], in declared order
        self.tasks = tasks            # [Task], in file order
        self.statuses = statuses      # {id: status} for evaluate, else None


def _no_duplicate_keys(pairs):
    out = {}
    for key, value in pairs:
        if key in out:
            raise bad_request("duplicate key %s" % _quote(key))
        out[key] = value
    return out


def _no_constant(name):
    raise bad_request("not valid JSON: %s" % name)


def decode_request(raw):
    """The JSON object in raw, UTF-8 bytes. Strict: no duplicate keys, no
    NaN or Infinity, no unpaired surrogates."""
    try:
        text = raw.decode("utf-8")
    except UnicodeDecodeError as e:
        raise bad_request("not valid UTF-8: %s" % e) from None
    try:
        obj = json.loads(text, object_pairs_hook=_no_duplicate_keys,
                         parse_constant=_no_constant)
    except json.JSONDecodeError as e:
        raise bad_request("not valid JSON: %s" % e) from None
    except RecursionError:
        raise bad_request("not valid JSON: nested too deeply") from None
    if not isinstance(obj, dict):
        raise bad_request("the request must be a JSON object")
    return obj


def _fields(obj, where, want):
    if not isinstance(obj, dict):
        raise bad_request("%s: want an object" % where)
    for name in obj:
        if name not in want:
            raise bad_request("%s: unknown field %s" % (where, _quote(name)))
    for name in want:
        if name not in obj:
            raise bad_request("%s: missing field %s" % (where, name))


def _string(v, where):
    if not isinstance(v, str):
        raise bad_request("%s: want a string" % where)
    try:
        v.encode("utf-8")
    except UnicodeEncodeError:
        raise bad_request("%s: not valid Unicode" % where) from None
    return v


def _strings(v, where):
    if not isinstance(v, list):
        raise bad_request("%s: want a list of strings" % where)
    return [_string(s, "%s[%d]" % (where, i)) for i, s in enumerate(v)]


def _id(v, where):
    _string(v, where)
    if not _ID_RE.fullmatch(v):
        raise bad_request("%s: bad id %s" % (where, _quote(v)))
    return v


def parse_request(obj):
    """A Request from the decoded JSON object, or a bad-request error."""
    operation = obj.get("operation")
    want = _TOP_FIELDS + (("statuses",) if operation == "evaluate" else ())
    _fields(obj, "request", want)
    protocol = obj["protocol"]
    if type(protocol) is not int:  # bool is an int to Python, not to us
        raise bad_request("protocol: want a whole number")
    if protocol != PROTOCOL:
        raise bad_request("protocol: unsupported %d: must be %d" % (protocol, PROTOCOL))
    if operation not in OPERATIONS:
        raise bad_request("operation: want analyze or evaluate")

    milestones = _strings(obj["milestones"], "milestones")
    if not milestones:
        raise bad_request("milestones: want at least one")
    for i, m in enumerate(milestones):
        if m == "" or m in milestones[:i]:
            raise bad_request("milestones[%d]: empty or repeated" % i)

    if not isinstance(obj["tasks"], list):
        raise bad_request("tasks: want a list")
    tasks = []
    for i, t in enumerate(obj["tasks"]):
        where = "tasks[%d]" % i
        _fields(t, where, _TASK_FIELDS)
        id_ = _id(t["id"], where + ".id")
        deps = _strings(t["depends_on"], where + ".depends_on")
        for j, d in enumerate(deps):
            if d in deps[:j]:
                raise bad_request("%s.depends_on: duplicate dependency %s" % (where, _quote(d)))
        milestone = _string(t["milestone"], where + ".milestone")
        if milestone not in milestones:
            raise bad_request("%s.milestone: undeclared milestone %s" % (where, _quote(milestone)))
        effort = t["effort"]
        if not isinstance(effort, str) or effort not in EFFORTS:
            raise bad_request("%s.effort: want S, M or L" % where)
        area = _strings(t["area"], where + ".area")
        tasks.append(Task(id_, deps, milestone, effort, area))

    statuses = None
    if operation == "evaluate":
        raw = obj["statuses"]
        if not isinstance(raw, dict):
            raise bad_request("statuses: want an object")
        ids = {t.id for t in tasks}
        statuses = {}
        for id_, status in raw.items():
            _string(id_, "statuses")
            if id_ not in ids:
                raise bad_request("statuses: unknown task %s" % _quote(id_))
            if not isinstance(status, str) or status not in STATUSES:
                raise bad_request("statuses[%s]: want running, passed or failed" % _quote(id_))
            statuses[id_] = status
    return Request(operation, milestones, tasks, statuses)


def _quote(s):
    """A string quoted for a message, close to Go's %q."""
    return json.dumps(s, ensure_ascii=False)


# ---------------------------------------------------------------------------
# Structure: order, blocks and leads_to. Go's graph.Order, sortTasks,
# findCycle and the first half of Compute.

class Structure:
    """What follows from depends_on alone."""

    def __init__(self, tasks):
        self.tasks = tasks                       # [Task], in file order
        self.by_id = {t.id: t for t in tasks}
        self.file = {t.id: i for i, t in enumerate(tasks)}  # place in the file
        self.order = order(tasks)                # [id], dependencies first
        self.pos = {id_: i for i, id_ in enumerate(self.order)}  # place in order
        self.blocks = blocks(tasks)              # {id: [id]}, in file order
        self.leads_to = leads_to(self.order, self.pos, self.blocks)  # in order


def order(tasks):
    """Every task, dependencies first (Go's Graph.Order). Raises WorkerError
    for a duplicate ID, an unknown dependency or a cycle, in that order."""
    ids = set()
    for t in tasks:
        if t.id in ids:
            raise WorkerError("duplicate-id", "task %s: duplicate id" % _quote(t.id))
        ids.add(t.id)
    for t in tasks:
        for d in t.depends_on:
            if d not in ids:
                raise WorkerError("unknown-dependency",
                                  "task %s: unknown dependency %s" % (_quote(t.id), _quote(d)))
    placed, cycle = sort_tasks(tasks)
    if cycle is not None:
        raise WorkerError("cycle", "cycle: %s (each depends on the next)" % " → ".join(cycle))
    return placed


def sort_tasks(tasks):
    """Kahn's algorithm with a heap on file position: of the tasks ready at
    the same time, the earliest in the file always goes next. Returns
    (order, None), or (None, a cycle with its first task repeated at the end).
    Assumes unique IDs and known dependencies."""
    waiting = {}      # unplaced dependencies left
    dependants = {}   # depends_on read backwards, in file order
    index = {}
    ready = []
    for i, t in enumerate(tasks):
        index[t.id] = i
        waiting[t.id] = len(t.depends_on)
        dependants.setdefault(t.id, [])
        if not t.depends_on:
            heapq.heappush(ready, i)
    for t in tasks:
        for d in t.depends_on:
            dependants[d].append(t.id)
    placed = []
    while ready:
        id_ = tasks[heapq.heappop(ready)].id
        placed.append(id_)
        for d in dependants[id_]:
            waiting[d] -= 1
            if waiting[d] == 0:
                heapq.heappush(ready, index[d])
    if len(placed) == len(tasks):
        return placed, None
    return None, find_cycle(tasks, waiting)


def find_cycle(tasks, waiting):
    """Walk from the first unplaced task along its first unplaced dependency
    until a task repeats; the loop back to it is a cycle."""
    deps = {t.id: t.depends_on for t in tasks}
    start = next(t.id for t in tasks if waiting[t.id] > 0)
    at = {}  # place of each task on the path
    path = []
    id_ = start
    while id_ not in at:
        at[id_] = len(path)
        path.append(id_)
        id_ = next(d for d in deps[id_] if waiting[d] > 0)
    return path[at[id_]:] + [id_]


def blocks(tasks):
    """For each task, the tasks waiting directly on it, in file order."""
    out = {t.id: [] for t in tasks}
    for t in tasks:
        for d in t.depends_on:
            out[d].append(t.id)
    return out


def leads_to(placed, pos, blocks_):
    """For each task, everything downstream of it, in order. Built from the
    last task back, so each task's dependants are done before it."""
    out = {}
    for id_ in reversed(placed):
        downstream = {}
        for b in blocks_[id_]:
            downstream[b] = True
            for d in out[b]:
                downstream[d] = True
        out[id_] = sorted(downstream, key=pos.__getitem__)
    return {id_: out[id_] for id_ in placed}


# ---------------------------------------------------------------------------
# Scores: priority, waves, the critical path and warnings. The second half of
# Go's Compute, with chain, rank, waves, criticalPath and untested.

WEIGHT = {"S": 1, "M": 2, "L": 4}  # how much each effort counts for in a chain


def in_area(path, area):
    """Go's InArea: path is one of the area's paths or under one of them."""
    for a in area:
        if not blank(a) and inside(path, a):
            return True
    return False


def chains(s):
    """Each task's effort plus the longest chain of effort after it, along
    dependencies only. Built from the last task in order back."""
    out = {}
    for id_ in reversed(s.order):
        longest = 0
        for b in s.blocks[id_]:
            longest = max(longest, out[b])
        out[id_] = WEIGHT[s.by_id[id_].effort] + longest
    return out


def rank(s, milestones, chain):
    """Every task ID, most important first: by milestone (the earliest among
    the task and everything it leads to), then the longest chain, then how
    many tasks it leads to, then file order."""
    index = {m: i for i, m in enumerate(milestones)}
    milestone = {}
    for t in s.tasks:
        m = index[t.milestone]
        for id_ in s.leads_to[t.id]:
            m = min(m, index[s.by_id[id_].milestone])
        milestone[t.id] = m
    # sorted is stable, so file order breaks the last tie.
    return sorted((t.id for t in s.tasks),
                  key=lambda id_: (milestone[id_], -chain[id_], -len(s.leads_to[id_])))


def waves(s, ranked):
    """(waves, wave, moved, waited): each wave's task IDs most important
    first, each task's wave, a message for every task a shared area moved to
    a later wave, and for each such task the tasks that kept it out.

    One wave at a time: a task is due once all its dependencies are in
    earlier waves; due tasks go in most important first, and one that shares
    an area with any task already in the wave waits for the next."""
    out = []
    wave = {id_: 0 for id_ in ranked}
    waited = {}
    due = {}        # the wave each task was first due in
    why = {}        # what kept a task out, like "x/ with A, B; y/ with C"
    last_area = {}  # the last area named in why
    left = list(ranked)  # unplaced, most important first
    while left:
        n = len(out) + 1
        placed = []
        still = []
        for id_ in left:
            t = s.by_id[id_]
            if any(wave[d] == 0 or wave[d] == n for d in t.depends_on):
                still.append(id_)
                continue
            if id_ not in due:
                due[id_] = n
            kept = False
            for other in placed:
                area = shared_area(t.area, s.by_id[other].area)
                if area is None:
                    continue
                if id_ not in why:
                    why[id_] = area + " with " + other
                elif area == last_area[id_]:
                    why[id_] += ", " + other
                else:
                    why[id_] += "; " + area + " with " + other
                last_area[id_] = area
                waited.setdefault(id_, []).append(other)
                kept = True
            if kept:
                still.append(id_)
                continue
            wave[id_] = n
            placed.append(id_)
        if not placed:  # can't happen for a valid graph; never loop forever
            raise RuntimeError("no task fits wave %d" % n)
        out.append(placed)
        left = still
    moved = {id_: "moved from wave %d to wave %d: shares %s" % (due[id_], wave[id_], text)
             for id_, text in why.items()}
    return out, wave, moved, waited


def critical_path(s, waves_, waited):
    """The longest chain of effort from its start to its end. A link is a
    dependency, or a wait for a shared area. Ties go to the task first in the
    file."""
    after = {t.id: [] for t in s.tasks}  # what waited for each task
    for t in s.tasks:
        for before in waited.get(t.id, ()):
            after[before].append(t.id)
    for t in s.tasks:
        nxt = list(s.blocks[t.id])
        seen = set(nxt)
        for id_ in after[t.id]:
            if id_ not in seen:
                seen.add(id_)
                nxt.append(id_)
        nxt.sort(key=s.file.__getitem__)
        after[t.id] = nxt
    # Every link goes to a later wave, so the last wave first works.
    chain = {}
    for w in reversed(waves_):
        for id_ in w:
            longest = 0
            for n in after[id_]:
                longest = max(longest, chain[n])
            chain[id_] = WEIGHT[s.by_id[id_].effort] + longest
    out = []
    nxt = [t.id for t in s.tasks]
    while nxt:
        longest = nxt[0]
        for id_ in nxt[1:]:
            if chain[id_] > chain[longest]:
                longest = id_
        out.append(longest)
        nxt = after[longest]
    return out


def untested(area):
    """The Go files in an area whose test file isn't in it, by name only."""
    out = []
    for a in area:
        if not a.endswith(".go") or a.endswith("_test.go"):
            continue
        if not in_area(a.removesuffix(".go") + "_test.go", area):
            out.append(a)
    return out


def warnings(s, milestones, moved):
    """Per task in order: moved, then untested Go files, then a large task in
    the first milestone. Go's text exactly."""
    out = []
    for id_ in s.order:
        t = s.by_id[id_]
        if id_ in moved:
            out.append({"task": id_, "field": "area", "problem": moved[id_]})
        for f in untested(t.area):
            out.append({"task": id_, "field": "area", "problem":
                        "lists %s but not %s: changing a file usually changes its tests"
                        % (f, f.removesuffix(".go") + "_test.go")})
        if t.effort == "L" and t.milestone == milestones[0]:
            out.append({"task": id_, "field": "effort", "problem":
                        "large task in the first milestone (%s): the thin slice should be small"
                        % t.milestone})
    return out


# ---------------------------------------------------------------------------
# Operations.

def analyze(req, want_ranked=False):
    s = Structure(req.tasks)
    ranked = rank(s, req.milestones, chains(s))
    priority = {id_: i + 1 for i, id_ in enumerate(ranked)}
    waves_, wave, moved, waited = waves(s, ranked)
    path = critical_path(s, waves_, waited)
    on_path = set(path)
    result = {
        "order": s.order,
        "tasks": [{
            "id": id_,
            "blocks": s.blocks[id_],
            "leads_to": s.leads_to[id_],
            "priority": priority[id_],
            "wave": wave[id_],
            "on_critical_path": id_ in on_path,
        } for id_ in s.order],
        "waves": waves_,
        "critical_path": path,
        "warnings": warnings(s, req.milestones, moved),
    }
    if want_ranked:
        return result, s, ranked
    return result


# ---------------------------------------------------------------------------
# A run: what to start, what to skip, whether it is done. Go's Ready, NotRun,
# Done and FailedAbove.

def skipped(s, statuses):
    """The tasks downstream of a failed one, in order (Go's downstreamOfFailed
    and NotRun, before the pending test): an ID, or anything on the way to
    it, has failed."""
    failed_above = set()  # failed, or downstream of a failure
    out = []
    for id_ in s.order:  # dependencies are seen first
        blocked = any(d in failed_above for d in s.by_id[id_].depends_on)
        if blocked:
            out.append(id_)
        if blocked or statuses.get(id_) == "failed":
            failed_above.add(id_)
    return out


def ready(s, ranked, statuses, downstream):
    """The pending tasks whose dependencies have all passed, most important
    first (Go's Ready). A downstream task is never listed: skip wins over run.
    A task is left out if its area overlaps a running task or one listed."""
    busy = [s.by_id[id_].area for id_ in s.order if statuses.get(id_) == "running"]
    out = []
    for id_ in ranked:
        t = s.by_id[id_]
        if id_ in statuses or id_ in downstream:
            continue
        if any(statuses.get(d) != "passed" for d in t.depends_on):
            continue
        if any(shared_area(t.area, a) is not None for a in busy):
            continue
        out.append(id_)
        busy.append(t.area)
    return out


def evaluate(req):
    result, s, ranked = analyze(req, want_ranked=True)
    statuses = req.statuses
    skip_all = skipped(s, statuses)
    downstream = set(skip_all)
    run_ = ready(s, ranked, statuses, downstream)
    skip = [id_ for id_ in skip_all if id_ not in statuses]  # pending ones only
    failed_above = {}
    for id_ in skip:
        for f in s.order:
            if statuses.get(f) == "failed" and id_ in s.leads_to[f]:
                failed_above[id_] = f
                break
    running = any(v == "running" for v in statuses.values())
    result.update({"run": run_, "skip": skip, "done": not running and not run_,
                   "failed_above": failed_above})
    return result


def handle(raw):
    """The response, as a dict, to one request given as UTF-8 bytes."""
    operation = None
    try:
        obj = decode_request(raw)
        if isinstance(obj.get("operation"), str):
            operation = obj["operation"]
        req = parse_request(obj)
        result = analyze(req) if req.operation == "analyze" else evaluate(req)
    except WorkerError as e:
        return {"protocol": PROTOCOL, "operation": operation,
                "error": {"code": e.code, "message": e.message}}
    return {"protocol": PROTOCOL, "operation": operation, "result": result}


def encode_response(resp):
    return (json.dumps(resp, ensure_ascii=False, separators=(",", ":")) + "\n").encode("utf-8")


def main():
    # Bytes in and out: under -I, PYTHONUTF8 is ignored and the locale may
    # not be UTF-8.
    resp = handle(sys.stdin.buffer.read())
    if "error" in resp:
        print("mellifera_graph: %s: %s" % (resp["error"]["code"], resp["error"]["message"]),
              file=sys.stderr)
    sys.stdout.buffer.write(encode_response(resp))
    sys.stdout.buffer.flush()
    return 0


if __name__ == "__main__":
    sys.exit(main())
