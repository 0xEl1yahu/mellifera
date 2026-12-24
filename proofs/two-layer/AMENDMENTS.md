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

## 2. 24 December 2026, after Arm A's first runs

**Known at the time:** all of Arms A and B, and half of Kani, but no comparison or score. Labels and held-back inputs
were still sealed.

| Change | Why |
|---|---|
| Arm A's F3 law is now `laws/F3-copy`. It assumes relative paths, and a lowercase table that leaves dots and slashes alone, as Go's does | `rules.md` limits F3 to paths Mellifera accepts. My law didn't, so three runs correctly answered that `/a` and `a` differ from the law. That is a fault in my law, not in the Rust |
| Those three runs get one fresh run each, `-again`. The share is $1.80 each | Chosen because their counterexample starts with `/`, not by label. $13.38 was already spent; the $20 ceiling is unchanged |

The first three runs stay on record as **unknown**: their counterexample breaks no approved rule. Arm B's F3 proof uses
the original, wider law and is not affected.
