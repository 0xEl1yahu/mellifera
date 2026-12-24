# Rules for Eli to approve

**Status:** draft. Nothing is frozen and no variant exists until Eli approves this page.

Each rule says where it comes from. **Choice** marks a rule the spec doesn't settle. Laws are in `laws/`; the
independent judge is `judge.py`.

## F2: cycle detection (`Graph::new` and `find_cycle`)

Applies to plans with unique IDs whose dependencies all exist. Other plans are refused earlier, for other reasons.

| | Rule | Source |
|---|---|---|
| **R1** | A plan is refused for a cycle exactly when its dependencies contain a loop. A task that depends on itself is a loop | SPEC, Validation: refuse "a cycle" |
| **R2** | The loop named is real: each task depends on the next, it ends with the task it began with, and no other task repeats | SPEC: "naming one loop, for example `T1 → T3 → T2 → T1`" |
| **R3** | If there are several loops, naming any one of them is right | **Choice.** The spec says "one loop", not which |
| **R4** | An accepted plan comes with an order holding every task once, dependencies first | SPEC, `order` |

Not covered: which valid order is chosen (that is F1), the wording of the message, and speed.

## F3: file-area conflict (`normalize`, `Area` and `AreaIndex`)

Applies to paths Mellifera accepts: relative to the repo, not leaving it, and without patterns.

| | Rule | Source |
|---|---|---|
| **R1** | Two areas conflict exactly when a path in one equals, or is a folder containing, a path in the other. Whole folder names count: `internal/api` doesn't contain `internal/apix` | SPEC, `waves`: "one path equal to, or a prefix of, the other, folder by folder" |
| **R2** | Paths are tidied first: `x/../a`, `./a` and `a/` all mean `a`. `.` means the whole repo | SPEC, Architecture: "Clean slash-separated components before case folding" |
| **R3** | Upper and lower case are the same, letter by letter, using the table Go's tests already check | SPEC: "ignoring case". The table is a **Choice**: `É` equals `é`, but `ß` doesn't equal `SS` |
| **R4** | It doesn't matter which area comes first | Follows from R1 |
| **R5** | Blank paths are ignored | SPEC, Architecture: "ignore blank entries" |
| **R6** | Spaces are part of a name, so ` internal/api` and `internal/api` do **not** conflict | **Choice.** See below |

**About R6.** The spec trims spaces when it checks that a path is relative, but doesn't say whether to trim when
comparing. Go and Rust don't trim. So a plan with a stray leading space passes validation, and that task isn't
kept apart from others using the same folder. I recommend approving R6 as the code behaves today, and treating
the stray space as a separate question for Mellifera itself.

## What was checked

`python3 spec_test.py`, about 25 seconds. Before any variant exists:

| Check | Result |
|---|---|
| F2: Bend definitions and judge agree on every answer tried, for all 4,627 small graphs | 1,009,134 of 1,009,134 |
| F2: they agree on whether each graph has a loop | 4,627 of 4,627 |
| F3: they agree on every pair of 167 small paths | 27,889 of 27,889 |
| Judge rejects a wrong answer for each of the 12 planned defects, and accepts three correct loops | 15 of 15 |
| F3: judge matches Go's existing path answers | 24 of 24 |
| Today's Rust obeys the F2 rules | 4,627 of 4,627 |
| Today's Rust obeys the F3 rules, including 2,000 areas with several paths | 29,889 of 29,889 |

These are tests, not proofs. I wrote both the laws and the judge, so a rule I misread could be wrong in both.
That is why this page needs your approval.
