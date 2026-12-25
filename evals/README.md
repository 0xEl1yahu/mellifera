# Blind tests on public data

How good are Mellifera's plans when the planner sees only the request? These scripts download public
test sets, keep the answers apart, draft plans blind and score them afterwards.

## Run it

Needs Python 3.9 or newer, the `claude` command (logged in) and `mellifera`. Drafting uses your Claude
account, about one model call per prompt.

```
python3 evals/get_data.py                                             # all four sets; or name some
python3 evals/run_blind.py draft first --set taskbench-multimedia --count 12
python3 evals/run_blind.py score first
```

Everything downloaded or produced goes in `evals/data/` and `evals/runs/`. Git ignores both.

## What is downloaded

| Set | What it is | Used for | Licence |
|---|---|---|---|
| [TaskBench](https://huggingface.co/datasets/microsoft/Taskbench) | requests, each with a graph of tool calls | blind plans, scored | MIT |
| [WorFBench](https://huggingface.co/datasets/zjunlp/WorFBench_test) | requests, each with a graph of steps | blind plans, sizes only | Apache 2.0 |
| [WfInstances](https://github.com/wfcommons/WfInstances) | 368 records of real workflow runs, up to 9,805 tasks | ordering only: no requests | LGPL 3.0 |
| [PSPLIB](https://www.om-db.wi.tum.de/psplib/) | 2,040 project plans with limited resources | ordering only: no requests | none stated |

Left out of the first two: answers with one step, repeated step names, links to steps that don't exist, or
loops.

## How the answer stays hidden

1. `get_data.py` writes the request to `data/prompts/` and the answer to `data/answers/`. Fields that
   give the answer away, such as TaskBench's tool count, graph type and written-out steps, stay with the
   answers. Ids are hashes of the prompt.
2. `draft` gives the planner the skill's "Draft the tasks" section and one request. It runs in an empty
   folder with no tools, project files, memory or saved session, so it can't open anything. The session
   reports what it was given, and the draft is thrown out if that is not nothing.
3. Mellifera gets the draft on standard input, also in an empty folder.
4. `score` is the only code that opens the answers, and it refuses to start until every draft is saved.

What this can't rule out: the sets have been public for years, so a model may have seen them in training.

## Reading the score

- **steps f1**: did it pick the same tools? 1 is a perfect match.
- **order f1**: does the same step come before the same other step, directly or through others?
- **tasks** and **waves** against **want**: size, and how much can run side by side.

The published answers were largely written by models and are sometimes odd or wrong. Read a low score as
"look at this one", not "this plan is bad".
