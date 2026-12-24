# Changes after the freeze

## 1. 24 December 2026, after Arm B's first runs and before Arm A

**Known at the time:** Arm B's first results and some of Kani's. Labels and held-back inputs were still sealed. I made
the variants, so I know their labels; no model does.

| Change | Why |
|---|---|
| `laws/F2-check/LAWS.bend` now assumes that links join tasks that exist | `rules.md` limits F2 to such plans, and the copy law already did. Without it, "no loop exists" also covered links between tasks outside the plan, such as task 5 waiting for itself in an empty plan. The rules Eli approved are unchanged |
| Replies cut off by the length limit are now continued, and the limit is 40,000 tokens, not 28,000 | All six F2 replies were cut off, so Bend never saw one |
| Each unfinished run keeps a $1.55 share, and leftovers go to the others | $4.90 was already spent. The $20 ceiling is unchanged |

F2's checker gets one fresh run, `B-F2-again`. The first run, `B-F2`, stays on record as **unknown, $3.75, no proof
checked**. F3's checker was proved before this change and is not affected.
