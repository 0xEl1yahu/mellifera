# Lean and Bend: sandboxed trial

**Status:** proposed, 23 December 2026. Waiting for Eli's go-ahead. No step below has started.

**Goal:** choose between Lean and Bend for proving Mellifera's wave ordering, by testing both in a
sandbox on the same data.

**Out of scope:** Rattle (measured already, not a finalist), the critical-path mismatch between the spec
and the code (needs Eli's ruling), and any change to Mellifera itself.

## What is being proved

| | Theorem |
|---|---|
| T1 | If the checker says yes, the plan is valid |
| T2 | If the plan is valid, the checker says yes |
| T3 | The scheduler always finishes |
| T4 | Any waves it returns are a valid plan |
| T5 | If it says "stuck", there really is a set of tasks waiting on each other |
| T6 | No task waits without a reason |

A plan is valid when every task appears exactly once, each task comes after everything it depends on, no
wave holds two tasks that share an area, and no wave is empty.

## Where things stand

- Both tools have proved T1 to T6, rejected four planted bugs and matched the Rust worker on every plan
  tried so far.
- **They were built and first tested without a sandbox**, in separate worktrees with instructions not to
  look elsewhere. Their logs show no command that touched the held-back cases, the other builds or the
  network.
- A sandbox now exists: `.worktrees/shared/sandbox.sh`, using macOS's built-in `sandbox-exec`. In early
  tests it blocked every break-in attempt.
- **Known fault:** Lean's full check stops partway in the sandbox, because a temp file its script needs is
  blocked. Bend's full check passes.

### What the sandbox allows

| | Checking proofs | Running the built program |
|---|---|---|
| **Reads** | Its own project and toolchain; Bend also reads its cache in `~/.bend` | Only the program itself |
| **Writes** | Its build folder and temp files | Nothing |
| **Network** | None | None |
| **Test cases** | Not readable | One at a time, piped in |

System folders outside the home folder stay readable. Apple marks `sandbox-exec` as deprecated; it works
on this Mac today.

## Data

| Set | Have | Different plans | Largest | Left out |
|---|---|---|---|---|
| TaskBench | 3 main data files and tool lists | 1,428 | 8 tasks | other formats, quality-check lists, tool graphs that hint at answers |
| WorFBench | all 9 test files | 139 | 14 tasks | separate training set (18,679 rows) |
| WfInstances | all 368 records | 340 | 9,805 tasks | nothing |
| PSPLIB | all 2,040 standard plans | 2,040 | 122 tasks | plans whose tasks have several options, published solutions |
| **Total** | | **3,947** | | |

The 799 held-back generated cases are used too. 711 of them are different cases that the builders were
not given.

Prompts and answers are stored apart, in `.worktrees/evals/evals/data/`. Git ignores that folder.

## Steps

Stop at the first step that fails, and report it.

- [ ] **1. Finish the sandbox.** Fix Lean's temp file. Delete `.worktrees/datasets/`, my duplicate copy
  (929 MB), which mixes prompts with answers, and point the test script at the separated copy.
  *Pass:* Lean's and Bend's full checks both succeed in the sandbox.
- [ ] **2. Try to break out.** Probe the datasets, answers, held-back cases, home folder, the other tool
  and the network, in both modes. Run the same probes without the sandbox, to show they work.
  *Pass:* everything is blocked.
- [ ] **3. Recheck the proofs.** From scratch, in the sandbox, plus the four planted bugs and one harmless
  change. *Pass:* 6 of 6 proved, 4 of 4 bugs rejected, the harmless change accepted.
- [ ] **4. Run all the data.** The 3,947 plans and the 799 held-back cases.
  *Pass:* no mismatch with the Rust worker or the expected answers.
- [ ] **5. Blind plans.** 100 new TaskBench prompts. The planner sees one prompt and has no tools,
  Mellifera orders the draft, then Lean and Bend each check the waves. Answers are opened last.
  *Pass:* both accept every valid plan. The planner's score is reported separately, because it says
  nothing about Lean or Bend.
- [ ] **6. Speed and memory.** One tool at a time, on plans up to 9,805 tasks: checking time, peak memory,
  running time and launching from Go. *Measured, no pass mark.*
- [ ] **7. Report.** Results, a recommendation and what was not checked.

## How to choose

A failure in steps 2 to 4 rules a tool out until it is fixed. After that, in this order:

1. How much has to be trusted without proof
2. Speed on large plans
3. Length of the proofs, since someone has to maintain them
4. Checking time

Going in, Lean leads on 1, 2 and 3, and Bend leads on 4:

| Measured before the sandbox | Lean | Bend |
|---|---|---|
| Recheck from scratch | 4.0 s | 0.45 s |
| Peak memory, checking | 1.3 GB | 0.15 GB |
| Launch from Go, 10 tasks | 3.5 ms | 2.5 ms |
| Launch from Go, 1,200 tasks | 4.8 ms | 88 ms |
| Proof lines (Lean's count includes blanks and comments, Bend's doesn't) | 712 | about 1,700 |

## Cost

About $3 of Claude usage for step 5, going by the pilot (18 prompts, $0.54). Everything else runs locally.

## What this won't show

- That the Rust worker is correct. It only shows that it agrees with proved programs on these plans.
- That the code around the proofs is correct. Converting plans, reading input and printing are tested, not
  proved.
- How well Mellifera plans coding work. TaskBench's requests are not coding tasks, some of its published
  answers are wrong, and models may have seen it in training.

## Needs Eli's yes

1. Go ahead with steps 1 to 7.
2. Delete the duplicate dataset copy.
3. Spend about $3 on the 100 blind prompts.
