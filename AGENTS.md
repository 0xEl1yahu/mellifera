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
`gofmt -l .`, `go vet ./...` and `go test -race ./...`, and show the output.
A claim without output isn't done.

## Go conventions

**R6 · Plain Go, standard library only.** Adding any dependency needs Eli's
yes. Errors are typed and checked with `errors.Is` / `errors.As`, never by
matching strings. Tests are table-driven.

**R7 · Pure.** No network, no model calls, no files written, no state between
calls. The same input always gives the same output.

**R8 · Three packages:** `cmd/mellifera` (thin), `internal/graph` (the core),
`internal/render` (output). Ask before adding another.

## Git

**R9 · One branch and one PR per slice; small commits, each passing R5.**
Never commit straight to `main`, never force-push. Merging is Eli's call.

## Talking to Eli

**R10 · Short, plain and honest.** Lead with the answer. When a choice is
Eli's, ask it as one clear question, with a recommendation. Say what you did
not check.

## Anti-goals (stop if work drifts towards any of these)

- Anyone writes graph JSON by hand.
- Infrastructure grows that real use hasn't asked for.
- The output only works with one harness.
- Mellifera starts deciding when work is done.
