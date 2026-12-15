# Mellifera

Mellifera is a command-line tool that takes the tasks an AI coding agent has drafted for a plan and works out what order to run them in: which can run side by side, which matter most, and what to skip if one fails.

It runs nothing itself. It calls no model, needs no API key, stores nothing and has no network access. The agent does the thinking and the work; Mellifera only does the ordering, and it gives the same answer every time for the same input.

## How it works

1. You ask your agent for something with several parts, in plain English.
2. The agent drafts the tasks and pipes them to `mellifera plan`. If Mellifera finds problems, the agent fixes them and tries again.
3. The agent shows you a table of the plan, and you approve it once.
4. The agent runs the tasks with its own subagents, asking `mellifera next` what to start as each one finishes. It runs each task's check itself.
5. You get a report: what was built, which checks passed, what changed, and what failed or was skipped and why.

You never read or write the JSON. The instructions that teach the agent all this are in [`skills/mellifera/SKILL.md`](skills/mellifera/SKILL.md).

This is the table you approve:

```
Add rate limiting to the API
5 tasks in 4 waves. Critical path: T1 → T2 → T4 → T5
Waves show what can run side by side. During the run, each task starts as soon
as what it needs has passed, so some may start earlier.

WAVE  TASK  TITLE                    MILESTONE  EFFORT  INTELLIGENCE  NEEDS
1     T1    Token bucket             M1         S       standard      –
2     T2    Limit one endpoint       M1         M       standard      T1
2     T3    Load limits from config  M2         S       low           T1
3     T4    Limit all endpoints      M2         M       high          T2, T3
4     T5    Log refused requests     M2         S       low           T1

Milestones
  M1  Thin slice: one endpoint limited, proven
  M2  All endpoints, configurable

Warnings
  T5  moved from wave 2 to wave 4: shares internal/api/ with T2, T4
```

## Set it up

You need [Go](https://go.dev/dl/) 1.27 or later. Mellifera uses only Go's standard library, so there's nothing else to install.

Install the command:

```bash
go install github.com/0xEl1yahu/mellifera/cmd/mellifera@latest
```

Go puts it in `~/go/bin`. If your terminal can't find `mellifera` afterwards, add that folder to your PATH (for zsh; use `~/.bashrc` for bash), then open a new terminal:

```bash
echo 'export PATH="$HOME/go/bin:$PATH"' >> ~/.zshrc
```

Check it works:

```bash
mellifera version
```

Then give your agent the instructions. For Claude Code, clone the repo and run the install script, which copies them to `~/.claude/skills/mellifera`:

```bash
git clone https://github.com/0xEl1yahu/mellifera.git
```

```bash
mellifera/scripts/install-skill.sh
```

Run the script again after pulling a new version. For other agents, see [Compatibility](#compatibility).

Start a new agent session after installing, so it picks up the command and the instructions.

## Use it

Ask your agent for work with a few parts, for example "add rate limiting to the API, starting with one endpoint". The agent decides to use Mellifera when the work splits into several tasks, and skips it for a single fix.

You can also run the commands yourself:

```
mellifera plan [FILE | -] [--text]
mellifera next [FILE | -] [--passed IDS] [--running IDS] [--failed IDS]
mellifera version
mellifera help
```

- **`plan`** checks the tasks and prints the full plan as JSON, or as the table above with `--text`. `-`, or no file, reads from stdin.
- **`next`** takes the same file plus where the work stands, and says what to start now and what to skip:

  ```bash
  mellifera next tasks.json --passed T1 --failed T2 --running T3
  ```

  ```json
  {
    "ok": true,
    "run": ["T5"],
    "skip": ["T4"],
    "done": false
  }
  ```

Exit codes: `0` valid, `1` the plan has problems (listed on stdout as JSON), `2` the command couldn't run (the reason is on stderr).

### What the agent writes

Each task has a title, instructions, the tasks it depends on, a milestone, a size (`S`, `M` or `L`), a model tier (`low`, `standard` or `high`), the paths it will touch (`area`), what it leaves behind (`creates`) and the commands that prove it worked (`done_when`). The first milestone is the smallest version that works end to end, and its tasks always go first. [`docs/SPEC.md`](docs/SPEC.md) has the full format, every rule and an example.

## What it does today

- **Checks the plan** against every rule at once: missing fields, unknown or misspelled fields, bad values, unknown dependencies, duplicate IDs, and loops (naming one, such as `T1 → T3 → T2 → T1`).
- **Orders the tasks** so each one comes after everything it depends on.
- **Groups them into waves** that can run side by side. Two tasks whose `area` paths overlap never share a wave.
- **Ranks them:** the first milestone first, then the longest chain of work still to come, then how many tasks each one leads to.
- **Finds the critical path:** the chain of tasks, weighted by size, that decides how long the whole plan takes.
- **Lists, for each task,** what it blocks and everything downstream of it, so the agent knows what to skip if it fails.
- **Fingerprints each task and the plan,** so a task keeps its fingerprint unless it or something it depends on changes.
- **Warns** when a task was moved to a later wave because of a shared area, and when the first milestone has a large task.
- **Says what to start next** part-way through a run, and what to skip after a failure.

## Compatibility

- **Agents:** any agent that can run a shell command can call Mellifera, and the output is plain JSON. The instructions name no particular agent and use no agent-only features.
  - **Claude Code:** tested. The install script sets it up.
  - **Codex, Antigravity and others:** expected to work, but not tested yet. Point the agent at `skills/mellifera/SKILL.md` as its instructions, or copy the file to wherever it reads skills from.
- **Systems:** the command is plain Go, so it should build anywhere Go runs. It has only been tested on macOS (Apple silicon). The install script needs bash, so on Windows you'd copy the file by hand.

## Limits

- **It can't judge the plan.** If the agent lists the wrong files in `area` or writes a check that proves nothing, Mellifera will accept it. A good plan still depends on the agent.
- **It doesn't run or enforce anything.** The agent follows the instructions; if it ignores a step, Mellifera can't stop it.
- **It doesn't remember a run.** `next` is told where the work stands each time, so the agent has to keep track. There's no way to resume a run from Mellifera alone.
- **Shared files are only as safe as `area`.** Subagents work in the same folder, so overlap is avoided only if each task lists every path it will change.
- **It isn't cheap to use on small jobs.** Each task gets its own subagent, which costs tokens. A one-part change doesn't need it.
- **Not yet tested in real use:** retries and skipping during a live run, the instructions for `next`, and any agent other than Claude Code.

## Support

Mellifera is a small project with no guaranteed support. To report a bug or ask a question, [open an issue](https://github.com/0xEl1yahu/mellifera/issues) with the command you ran and what it printed. Plans that gave a surprising order are especially useful.

To work on it, read [`AGENTS.md`](AGENTS.md) for the rules and [`docs/SPEC.md`](docs/SPEC.md) for the design. Before a change, run:

```bash
gofmt -l . && go vet ./... && go test -race ./...
```
