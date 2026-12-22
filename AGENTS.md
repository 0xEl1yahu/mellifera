# Mellifera: rules for agents working in this repo

Mellifera is a small Go tool. A harness (Claude Code, Codex, Antigravity) pipes
it a plan's tasks, and it hands back a task DAG: order, waves, priority,
blocks, leads-to, the critical path and a fingerprint for every task. It runs
nothing itself. The rules are numbered so any one of them can be pointed at
and changed.

## Where decisions live

**R1 · The spec is the source of truth.** `docs/SPEC.md`, and the Notion pages
"Mellifera — spec (task DAG for any harness)" and "Build order — v3 (thin
slice)". Don't re-decide them. If code and spec disagree, or the spec looks
wrong, stop and say so. Don't quietly pick one.

**R2 · The name is `mellifera`:** the module, the command, and the fingerprint
prefixes `pl_` and `tk_`.

## How work happens

**R3 · Agents write the code, surgically.** Make the smallest change that moves
the current slice forward, and touch only the files it needs. No drive-by
refactors, renames or reformatting.

**R4 · Thin slice first, one slice at a time, in build order.** Mellifera's
own thin slice is built and has been tried once (`docs/SPEC.md`, "Where it
stands"); each new feature starts with its own thin slice. Don't build
ahead. No field, flag or option without code that reads it and a test. If a
slice won't fit in one PR Eli can review in one sitting, stop and ask.

**R5 · Done means proven.** Before calling anything done, run
`scripts/check.sh` and show the output. It runs `gofmt -l .`, `go vet ./...`,
Rust formatting, Clippy, locked debug and release tests, a release worker
build and `go test -race -cover ./...` with that worker. Coverage is reported, not
required: there's no minimum, so no test is written just to hit a number.

## Go conventions

**R6 · Plain Go, standard library only.** Adding any dependency needs Eli's
yes. The Rust graph worker uses the standard library plus serde and serde_json
with a checked-in Cargo.lock. Go errors are typed and checked with `errors.Is` / `errors.As`, never by
matching strings. Tests are table-driven.

**R7 · Pure where it can be.** No network and no model calls, ever. `plan` and
`next` write nothing: given a FILE, the same input always gives the same
output; with `--run` they also read the run's records. Commands that change
the repo keep its state in git references, except the one file the spec
allows: the draft plan `run new` writes to `.mellifera/<run>/plan.json`.
Nothing decides anything by the clock (`log --text` reads it only to show
how long ago an attempt started).

**R8 · Four packages:** `cmd/mellifera` (thin), `internal/graph` (the core),
`internal/render` (output), `internal/work` (git, worktrees and checks: the
only package that runs commands). `internal/graph/rust/` holds the separate
Rust worker executable and its tests. Ask before adding another.

## Git

**R9 · One branch and one PR per slice; small commits, each passing R5.**
Never commit straight to `main`, never force-push. Merging is Eli's call.
Small slices that build on one another may go up as one GitHub stack
(`gh stack`, Eli, 20 Dec): one branch and PR per layer, each passing R5 with
the layers below it. Stack tooling (`gh stack push`, `rebase`, `sync`) may
force-push the stack's own branches with a lease; nothing else is
force-pushed, and never `main`. Merging the stack (`gh stack merge`) is
Eli's call.

## Talking to Eli

**R10 · Short, plain and honest.** Lead with the answer. When a choice is
Eli's, ask it as one clear question, with a recommendation. Say what you did
not check.

## Anti-goals (stop if work drifts towards any of these)

- Nobody has to write the plan by hand: the agent drafts it, and editing the
  draft is Eli's option.
- Infrastructure grows that real use hasn't asked for.
- The output only works with one harness.
- Mellifera judges the work itself, beyond running a task's own `done_when`.
