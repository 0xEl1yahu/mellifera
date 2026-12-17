"""Mellifera's graph worker: the task DAG's structure and scores, in Python.

Go runs this file as `python3 -I -B -S -c <source>`, once per call. It reads
one JSON request from stdin and writes one JSON response to stdout, nothing
else; diagnostics go to stderr. It exits 0 whenever it wrote a response, an
error response included, and nonzero only on a crash. On a Python older than
3.13 the response is the error "python-version", with operation null.

Request:
    {"protocol": 1, "operation": "analyze" | "evaluate",
     "milestones": [id, ...],                       # in declared order
     "tasks": [{"id", "depends_on", "milestone", "effort", "area"}, ...],
     "statuses": {id: "running" | "passed" | "failed"}}  # evaluate only

Response: {"protocol": 1, "operation": <echo>, "result": {...}}, or
{"protocol": 1, "operation": <echo>, "error": {"code", "message"}}.
Analyze returns the full plan. Evaluate returns ranked IDs, run, skip,
done and failed_above.

Go's internal/graph is the reference: every list order, tie-break and piece
of text here matches it. Standard library only, no recursion on the plan's
shape, and nothing iterates a set or a dict whose order isn't an insertion
order we chose.

Each run starts a fresh interpreter, so startup counts: the worker imports
only C modules (sys, _heapq, _json), not json or re, which pull in a dozen
more. docs/superpowers/perf/budget.py holds it to its time budget.
"""

import sys

if __name__ == "__main__" and sys.version_info < (3, 13):
    # Before anything else, in syntax old Pythons still parse.
    _v = "Python %d.%d" % tuple(sys.version_info[:2])
    sys.stderr.write("mellifera_graph: python-version: %s is too old\n" % _v)
    sys.stdout.write('{"protocol":1,"operation":null,"error":{"code":"python-version",'
                     '"message":"%s is too old: the graph worker needs 3.13 or later"}}\n' % _v)
    sys.stdout.flush()
    sys.exit(0)

from _heapq import heappop, heappush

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

# Go's unicode.ToLower, where it changes a rune, as runs "first last step
# delta" (hex, hex, decimal, decimal) or "rune delta": every step-th rune from
# first to last lowers to itself plus delta. A string rather than a tuple of
# tuples, which costs a fresh interpreter time to compile; it's read only
# when a path isn't ASCII.
_LOWER_RUNS = (
    "41 5A 1 32, C0 D6 1 32, D8 DE 1 32, 100 12E 2 1, 130 -199, 132 136 2 1, "
    "139 147 2 1, 14A 176 2 1, 178 -121, 179 17D 2 1, 181 210, 182 184 2 1, "
    "186 206, 187 1, 189 18A 1 205, 18B 1, 18E 79, 18F 202, 190 203, 191 1, "
    "193 205, 194 207, 196 211, 197 209, 198 1, 19C 211, 19D 213, 19F 214, "
    "1A0 1A4 2 1, 1A6 218, 1A7 1, 1A9 218, 1AC 1, 1AE 218, 1AF 1, "
    "1B1 1B2 1 217, 1B3 1B5 2 1, 1B7 219, 1B8 1, 1BC 1, 1C4 2, 1C5 1, 1C7 2, "
    "1C8 1, 1CA 2, 1CB 1DB 2 1, 1DE 1EE 2 1, 1F1 2, 1F2 1F4 2 1, 1F6 -97, "
    "1F7 -56, 1F8 21E 2 1, 220 -130, 222 232 2 1, 23A 10795, 23B 1, 23D -163, "
    "23E 10792, 241 1, 243 -195, 244 69, 245 71, 246 24E 2 1, 370 372 2 1, "
    "376 1, 37F 116, 386 38, 388 38A 1 37, 38C 64, 38E 38F 1 63, "
    "391 3A1 1 32, 3A3 3AB 1 32, 3CF 8, 3D8 3EE 2 1, 3F4 -60, 3F7 1, 3F9 -7, "
    "3FA 1, 3FD 3FF 1 -130, 400 40F 1 80, 410 42F 1 32, 460 480 2 1, "
    "48A 4BE 2 1, 4C0 15, 4C1 4CD 2 1, 4D0 52E 2 1, 531 556 1 48, "
    "10A0 10C5 1 7264, 10C7 7264, 10CD 7264, 13A0 13EF 1 38864, "
    "13F0 13F5 1 8, 1C89 1, 1C90 1CBA 1 -3008, 1CBD 1CBF 1 -3008, "
    "1E00 1E94 2 1, 1E9E -7615, 1EA0 1EFE 2 1, 1F08 1F0F 1 -8, "
    "1F18 1F1D 1 -8, 1F28 1F2F 1 -8, 1F38 1F3F 1 -8, 1F48 1F4D 1 -8, "
    "1F59 1F5F 2 -8, 1F68 1F6F 1 -8, 1F88 1F8F 1 -8, 1F98 1F9F 1 -8, "
    "1FA8 1FAF 1 -8, 1FB8 1FB9 1 -8, 1FBA 1FBB 1 -74, 1FBC -9, "
    "1FC8 1FCB 1 -86, 1FCC -9, 1FD8 1FD9 1 -8, 1FDA 1FDB 1 -100, "
    "1FE8 1FE9 1 -8, 1FEA 1FEB 1 -112, 1FEC -7, 1FF8 1FF9 1 -128, "
    "1FFA 1FFB 1 -126, 1FFC -9, 2126 -7517, 212A -8383, 212B -8262, 2132 28, "
    "2160 216F 1 16, 2183 1, 24B6 24CF 1 26, 2C00 2C2F 1 48, 2C60 1, "
    "2C62 -10743, 2C63 -3814, 2C64 -10727, 2C67 2C6B 2 1, 2C6D -10780, "
    "2C6E -10749, 2C6F -10783, 2C70 -10782, 2C72 1, 2C75 1, "
    "2C7E 2C7F 1 -10815, 2C80 2CE2 2 1, 2CEB 2CED 2 1, 2CF2 1, A640 A66C 2 1, "
    "A680 A69A 2 1, A722 A72E 2 1, A732 A76E 2 1, A779 A77B 2 1, A77D -35332, "
    "A77E A786 2 1, A78B 1, A78D -42280, A790 A792 2 1, A796 A7A8 2 1, "
    "A7AA -42308, A7AB -42319, A7AC -42315, A7AD -42305, A7AE -42308, "
    "A7B0 -42258, A7B1 -42282, A7B2 -42261, A7B3 928, A7B4 A7C2 2 1, "
    "A7C4 -48, A7C5 -42307, A7C6 -35384, A7C7 A7C9 2 1, A7CB -42343, "
    "A7CC A7DA 2 1, A7DC -42561, A7F5 1, FF21 FF3A 1 32, 10400 10427 1 40, "
    "104B0 104D3 1 40, 10570 1057A 1 39, 1057C 1058A 1 39, 1058C 10592 1 39, "
    "10594 10595 1 39, 10C80 10CB2 1 64, 10D50 10D65 1 32, 118A0 118BF 1 32, "
    "16E40 16E5F 1 32, 16EA0 16EB8 1 27, 1E900 1E921 1 34"
)

# Go's unicode.IsSpace.
_GO_SPACE = ("\t\n\x0b\x0c\r \x85\xa0\u1680\u2000\u2001\u2002\u2003\u2004\u2005"
             "\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000")

_LOWER = None  # {rune: lowered}, built on first use


def _lower_table():
    table = {}
    for run in _LOWER_RUNS.split(", "):
        f = run.split()
        if len(f) == 2:
            first = last = int(f[0], 16)
            step, delta = 1, int(f[1])
        else:
            first, last, step, delta = int(f[0], 16), int(f[1], 16), int(f[2]), int(f[3])
        for r in range(first, last + 1, step):
            table[chr(r)] = chr(r + delta)
    return table


def go_lower(s):
    """Go's strings.ToLower: each rune by itself, by Go's table."""
    global _LOWER
    if s.isascii():
        return s.lower()  # A-Z only, as in Go
    if _LOWER is None:
        _LOWER = _lower_table()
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


def normal_area(area):
    """Original paths and their normalised components, in area order."""
    out = []
    for a in area:
        if not blank(a):
            n = go_lower(go_clean(a))
            # "." covers any path. "/" covers only absolute paths.
            parts = () if n == "." else tuple(n.removesuffix("/").split("/"))
            out.append((a, parts))
    return tuple(out)


class Areas:
    """Normalise each distinct input area once, keyed by its kind number."""

    def __init__(self, tasks):
        kinds = {}
        self.normal = []
        self.kind = {}
        for t in tasks:
            key = tuple(t.area)
            k = kinds.get(key)
            if k is None:
                k = kinds[key] = len(self.normal)
                self.normal.append(normal_area(t.area))
            self.kind[t.id] = k


class AreaIndex:
    """Placed tasks indexed by whole path components.

    Each node maps components to children. Its None entry, when present,
    lists the positions of tasks whose path ends at that node.
    """

    def __init__(self):
        self.root = {}
        self.tasks = []

    def add(self, task, area):
        position = len(self.tasks)
        self.tasks.append(task)
        for _, parts in area:
            node = self.root
            for part in parts:
                node = node.setdefault(part, {})
            node.setdefault(None, []).append(position)

    def conflicts(self, area):
        """Whether any path overlaps, without collecting witnesses."""
        for _, parts in area:
            node = self.root
            for part in parts:
                if None in node:  # an ancestor
                    return True
                node = node.get(part)
                if node is None:
                    break
            else:
                if node:  # a matching path or descendant
                    return True
        return False

    def _positions(self, parts):
        node = self.root
        for part in parts:
            yield from node.get(None, ())
            node = node.get(part)
            if node is None:
                return
        todo = [node]
        while todo:
            for part, value in todo.pop().items():
                if part is None:
                    yield from value
                else:
                    todo.append(value)

    def blockers(self, area):
        """(original path, task) for each conflict in placement order."""
        found = {}
        for path, parts in area:
            for position in self._positions(parts):
                found.setdefault(position, path)
        return tuple((found[i], self.tasks[i]) for i in sorted(found))


# ---------------------------------------------------------------------------
# The request. Anything missing, extra or of the wrong type is a bad request:
# Go admitted the plan already, so a surprise here is a bug in the caller.

_ID_CHARS = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789._-"  # Go's idRE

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
        obj = json_loads(text)
    except ValueError as e:  # json.JSONDecodeError is one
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
    if not v.isascii():
        try:
            v.encode("utf-8")
        except UnicodeEncodeError:
            raise bad_request("%s: not valid Unicode" % where) from None
    return v


def _strings(v, where):
    if not isinstance(v, list):
        raise bad_request("%s: want a list of strings" % where)
    for i, s in enumerate(v):
        if type(s) is not str or not s.isascii():  # the common case, checked cheaply
            _string(s, "%s[%d]" % (where, i))
    return v


def _id(v, where):
    _string(v, where)
    if v == "" or v.strip(_ID_CHARS) != "":  # all of v is ID characters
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
        if len(set(deps)) != len(deps):
            d = next(d for j, d in enumerate(deps) if d in deps[:j])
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
    return json_string(s)


# ---------------------------------------------------------------------------
# JSON, by _json, the C half of the json package, called as json.loads and
# json.dumps call it. Importing json itself imports re, enum, functools and
# collections: about 5 ms of a fresh interpreter's time, a fifth of the
# worker's budget. Where _json isn't there, or takes different arguments,
# the json package does the job.

try:
    from _json import encode_basestring as json_string
except ImportError:  # not CPython
    from json.encoder import py_encode_basestring as json_string

_JSON_SPACE = " \t\n\r"


class _ScanContext:
    """What _json.make_scanner reads off a json.JSONDecoder: json.loads with
    object_pairs_hook=_no_duplicate_keys and parse_constant=_no_constant."""

    def __init__(self):
        self.strict = True
        self.object_hook = None
        self.object_pairs_hook = _no_duplicate_keys
        self.array_hook = None  # read by Python 3.15 on
        self.parse_float = float
        self.parse_int = int
        self.parse_constant = _no_constant
        self.memo = {}


def json_loads(text):
    """json.loads(text), refusing duplicate keys, NaN and Infinity. Raises
    ValueError for text that isn't one JSON value."""
    try:
        from _json import make_scanner
        scan = make_scanner(_ScanContext())
    except (ImportError, AttributeError, TypeError):
        return json_loads_slow(text)
    start = len(text) - len(text.lstrip(_JSON_SPACE))
    try:
        obj, end = scan(text, start)
    except StopIteration as e:
        raise ValueError("expecting a value at %d" % e.value) from None
    if text[end:].strip(_JSON_SPACE):
        raise ValueError("extra data at %d" % end)
    return obj


def json_loads_slow(text):
    """json_loads by the json package."""
    import json
    return json.loads(text, object_pairs_hook=_no_duplicate_keys, parse_constant=_no_constant)


def json_dumps(v):
    """json.dumps(v, ensure_ascii=False, separators=(",", ":")), by the C
    encoder json.dumps itself uses."""
    try:
        from _json import make_encoder
        encode = make_encoder({}, _not_json, json_string, None, ":", ",", False, False, True)
    except (ImportError, TypeError):
        return json_dumps_slow(v)
    return "".join(encode(v, 0))


def json_dumps_slow(v):
    """json_dumps by the json package."""
    import json
    return json.dumps(v, ensure_ascii=False, separators=(",", ":"))


def _not_json(v):
    raise TypeError("can't write %s as JSON" % type(v).__name__)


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
        self.areas = Areas(tasks)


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
            heappush(ready, i)
    for t in tasks:
        for d in t.depends_on:
            dependants[d].append(t.id)
    placed = []
    while ready:
        id_ = tasks[heappop(ready)].id
        placed.append(id_)
        for d in dependants[id_]:
            waiting[d] -= 1
            if waiting[d] == 0:
                heappush(ready, index[d])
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
        downstream = set(blocks_[id_])
        for b in blocks_[id_]:
            downstream.update(out[b])
        # Sorted by place in order, which is unique, so the set's own order
        # doesn't matter.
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


def rank(s, milestones, counts):
    """Every task ID, most important first: by milestone (the earliest among
    the task and everything it leads to), then the longest chain, then how
    many tasks it leads to, then file order."""
    index = {m: i for i, m in enumerate(milestones)}
    milestone = {t.id: index[t.milestone] for t in s.tasks}
    for id_ in reversed(s.order):  # each dependant already includes its own descendants
        for b in s.blocks[id_]:
            milestone[id_] = min(milestone[id_], milestone[b])
    chain = chains(s)
    # sorted is stable, so file order breaks the last tie.
    return sorted((t.id for t in s.tasks),
                  key=lambda id_: (milestone[id_], -chain[id_], -counts[id_]))


def waves(s, ranked):
    """(waves, wave, moved, waited): each wave's task IDs most important
    first, each task's wave, a message for every task a shared area moved to
    a later wave, and for each such task the tasks that kept it out.

    One wave at a time: a task is due once all its dependencies are in
    earlier waves; due tasks go in most important first, and one that shares
    an area with any task already in the wave waits for the next."""
    out = []
    wave = {}
    waited = {}     # task → list of immutable blocker tuples, one per missed wave
    due = {}        # the wave each task was first due in
    normal, kind = s.areas.normal, s.areas.kind
    rank_of = {id_: i for i, id_ in enumerate(ranked)}
    waiting = {id_: len(s.by_id[id_].depends_on) for id_ in ranked}  # deps not yet in a wave
    left = [id_ for id_ in ranked if not waiting[id_]]  # due and unplaced, most important first
    while left:
        n = len(out) + 1
        placed = []
        still = []
        index = AreaIndex()
        # Tasks of the same kind see the same blockers until placed grows.
        clashes = {}
        for id_ in left:
            due.setdefault(id_, n)
            k = kind[id_]
            version = len(placed)
            cached = clashes.get(k)
            if cached is None or cached[0] != version:
                cached = clashes[k] = (version, index.blockers(normal[k]))
            blockers = cached[1]
            if not blockers:
                wave[id_] = n
                placed.append(id_)
                index.add(id_, normal[k])
                continue
            waited.setdefault(id_, []).append(blockers)
            still.append(id_)
        if not placed:  # can't happen for a valid graph; never loop forever
            raise RuntimeError("no task fits wave %d" % n)
        out.append(placed)
        # A task is due once its last dependency is in an earlier wave.
        new = []
        for id_ in placed:
            for b in s.blocks[id_]:
                waiting[b] -= 1
                if not waiting[b]:
                    new.append(b)
        if new:
            still += new
            still.sort(key=rank_of.__getitem__)
        left = still
    if len(wave) != len(ranked):  # can't happen for a valid graph
        raise RuntimeError("not every task is in a wave")
    moved = {
        id_: "moved from wave %d to wave %d: shares %s" % (due[id_], wave[id_], wait_reason(blockers))
        for id_, blockers in waited.items()
    }
    return out, wave, moved, waited


def wait_reason(waves):
    parts = []
    last = None
    for blockers in waves:
        for area, other in blockers:
            if last is None:
                parts += (area, " with ", other)
            elif area == last:
                parts += (", ", other)
            else:
                parts += ("; ", area, " with ", other)
            last = area
    return "".join(parts)


def critical_path(s, waves_, waited):
    """The longest chain of effort from its start to its end. A link is a
    dependency, or a wait for a shared area. Ties go to the task first in the
    file."""
    # Every predecessor is in an earlier wave. Send it this task's chain
    # score as soon as it is known, without building reverse wait lists.
    best = {}
    start = (0,)
    for w in reversed(waves_):
        for id_ in w:
            score = (WEIGHT[s.by_id[id_].effort] + best.get(id_, (0,))[0], -s.file[id_], id_)
            start = max(start, score)
            for before in s.by_id[id_].depends_on:
                if score > best.get(before, (0,)):
                    best[before] = score
            for blockers in waited.get(id_, ()):
                for _, before in blockers:
                    if score > best.get(before, (0,)):
                        best[before] = score
    out = []
    while start[0]:
        id_ = start[2]
        out.append(id_)
        start = best.get(id_, (0,))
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

def analyze(req):
    s = Structure(req.tasks)
    downstream = leads_to(s.order, s.pos, s.blocks)
    ranked = rank(s, req.milestones, {id_: len(ids) for id_, ids in downstream.items()})
    priority = {id_: i + 1 for i, id_ in enumerate(ranked)}
    waves_, wave, moved, waited = waves(s, ranked)
    path = critical_path(s, waves_, waited)
    on_path = set(path)
    return {
        "order": s.order,
        "tasks": [{
            "id": id_,
            "blocks": s.blocks[id_],
            "leads_to": downstream[id_],
            "priority": priority[id_],
            "wave": wave[id_],
            "on_critical_path": id_ in on_path,
        } for id_ in s.order],
        "waves": waves_,
        "critical_path": path,
        "warnings": warnings(s, req.milestones, moved),
    }


# ---------------------------------------------------------------------------
# A run: what to start, what to skip, whether it is done. Go's Ready, NotRun,
# Done and FailedAbove.

def downstream_counts(s):
    """Count unique descendants using one bit per position in the order."""
    descendants = {}
    counts = {}
    for id_ in reversed(s.order):
        bits = 0
        for b in s.blocks[id_]:
            bits |= (1 << s.pos[b]) | descendants[b]
        descendants[id_] = bits
        counts[id_] = bits.bit_count()
    return counts


def failed_ancestors(s, statuses):
    """For each task, its first reachable failure in order, including itself."""
    failed = {}
    for id_ in s.order:  # each dependency has already traced its ancestors
        first = min((failed[d] for d in s.by_id[id_].depends_on if d in failed),
                    key=s.pos.__getitem__, default=None)
        if first is not None:
            failed[id_] = first
        elif statuses.get(id_) == "failed":
            failed[id_] = id_
    return failed


def ready(s, ranked, statuses, downstream):
    """The pending tasks whose dependencies have all passed, most important
    first (Go's Ready). A downstream task is never listed: skip wins over run.
    A task is left out if its area overlaps a running task or one listed."""
    normal, kind = s.areas.normal, s.areas.kind
    busy = AreaIndex()
    for id_ in s.order:
        if statuses.get(id_) == "running":
            busy.add(id_, normal[kind[id_]])
    out = []
    for id_ in ranked:
        t = s.by_id[id_]
        if id_ in statuses or id_ in downstream:
            continue
        if any(statuses.get(d) != "passed" for d in t.depends_on):
            continue
        area = normal[kind[id_]]
        if busy.conflicts(area):
            continue
        out.append(id_)
        busy.add(id_, area)
    return out


def evaluate(req):
    s = Structure(req.tasks)
    ranked = rank(s, req.milestones, downstream_counts(s))
    statuses = req.statuses
    failed = failed_ancestors(s, statuses)
    run_ = ready(s, ranked, statuses, failed)
    skip = [id_ for id_ in s.order if id_ in failed and id_ not in statuses]
    running = any(v == "running" for v in statuses.values())
    return {"ranked": ranked, "run": run_, "skip": skip, "done": not running and not run_,
            "failed_above": {id_: failed[id_] for id_ in skip}}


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
    return (json_dumps(resp) + "\n").encode("utf-8")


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
