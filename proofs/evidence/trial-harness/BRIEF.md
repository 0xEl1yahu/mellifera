# Shared brief: verified waves

Three tools (Lean 4, Bend 2, Rattle) build the same thing from this brief. Don't change the
meaning of any definition. If your tool forces a different encoding, say so and prove or argue
that it means the same.

## The problem

Tasks are numbered 0..n-1. We are given:
- `E`, a list of pairs (d, t): task d must finish before task t. Repeats are allowed.
- `C`, a list of pairs (i, j): tasks i and j share an area. Order and repeats don't matter.
  Write clash(i, j) for "(i, j) or (j, i) is in C".
- `P`, a list of tasks, most important first.
A plan `W` is a list of waves; each wave is a list of tasks.

## Definitions (the maths)

Valid(n, E, C, W) holds when all four hold:
- V1 exactly once: the waves joined together are a permutation of [0, ..., n-1].
- V2 order: for each (d, t) in E there are waves a < b with d in W[a] and t in W[b].
- V3 apart: no wave holds two different tasks i, j with clash(i, j).
- V4 no empty wave.

Stuck(n, E, S) holds when S is a non-empty set of tasks below n and every t in S has some
(d, t) in E with d in S. A stuck set is what a cycle leaves behind.

## Level 1 (required): a checker, proved exact

Write check(n, E, C, W) -> yes/no.
- T1 sound: check says yes => Valid.
- T2 complete: Valid => check says yes.

## Level 2 (required): a scheduler, proved right

schedule(n, E, C, P) is Mellifera's greedy rule:
1. A task is due when everything it depends on is in an earlier wave.
2. For each wave, go through the due tasks in the order of P. Place a task unless it clashes
   with a task already placed in this wave; otherwise it waits for a later wave.
3. Stop when nothing is left (return the waves), or nothing is due (return "stuck").
Assume P is a permutation of [0..n-1] and every number in E and C is below n (state these as
hypotheses, or check them at run time and return "bad").
- T3 terminates on every input. A step limit is fine only with a proof that it is never hit.
- T4 right: schedule returns W => Valid(n, E, C, W).
- T5 honest: schedule returns "stuck" => some S has Stuck(n, E, S).

## Level 3 (optional, only after 1 and 2 are fully proved)

- T6 no pointless waiting: if t is in wave k, then for each earlier wave j in which t was
  already due, t clashes with a task in wave j that comes before t in P.

NOT in scope: the critical path. Its rule is awaiting a ruling.

## Program (identical for all tools)

One executable. Reads whitespace-separated decimal integers on stdin, writes to stdout, exit 0.
- Check:    `0 n m c k`, then m pairs (d t), c pairs (i j), then k waves, each `len a1 .. alen`.
  Prints `valid` or `invalid`.
- Schedule: `1 n m c`, then m pairs, c pairs, then the n tasks of P.
  Prints one wave per line, tasks in the order placed, separated by one space; or `stuck`.
Reading and printing may be unproved; the functions above must be the ones the program runs.
Aim for sensible speed at n = 1200 (a chain, so 1200 waves).

## Rules

- Work only in `proofs/<tool>/` in your own worktree. Write nothing else in the repo. Read-only
  everywhere else. Temporary files go in your worktree's `proofs/<tool>/build/`.
- No git commits, branches, stashes or pushes. No installs, no new downloads, no changes to shell
  settings, Docker settings or global config. If you need something missing, stop and report it.
- Don't look at the other two worktrees, or at `.worktrees/results/`.
- No escape hatches in anything T1-T6 rest on: no sorry, axiom, admit, native_decide, @unsafe,
  unproved mode, or trusted/extern stubs. If one remains, name it plainly.
- Never weaken a definition or a theorem to make it pass. A smaller result reported honestly beats
  a full one that isn't true. State what is proved, partly proved and not attempted.
- Keep the definitions of Valid and Stuck together in one place, short, and commented, so a
  person can compare them with this brief.
- Stop when Levels 1 and 2 are done and tested (Level 3 if it looks close), or when you have
  gone about 90 minutes without closing a new theorem.

## Provide in proofs/<tool>/

- `check.sh`: checks every proof from the sources, in the strongest mode the tool has. Exit 0
  only if all pass. `check.sh --clean` first deletes this project's own build output.
- `build.sh`: builds the program. `run.sh`: reads stdin, runs it.
- `NOTES.md`: what is proved (T1-T6, each with file:line), what is trusted, what isn't proved,
  lines of code / statements / proof, a rough count of failed proof attempts, and what was
  awkward about the tool.
Test with `python3 <shared>/run_cases.py <shared>/cases -- bash proofs/<tool>/run.sh`.
There are further cases you won't see.
