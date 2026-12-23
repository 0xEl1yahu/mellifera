/-!
The statement of what is proved, and nothing else. Compare it with the brief.
Tasks are natural numbers; `E`, `C`, `P` and a plan `W` are plain lists.
`W[k]? = some w` says "wave number k exists and is w" (counting from 0).
-/

/-- Tasks `i` and `j` share an area: (i, j) or (j, i) is in C. -/
def Clash (C : List (Nat × Nat)) (i j : Nat) : Prop := (i, j) ∈ C ∨ (j, i) ∈ C

/-- A correct plan. -/
structure Valid (n : Nat) (E C : List (Nat × Nat)) (W : List (List Nat)) : Prop where
  /-- V1: the waves joined together are a permutation of [0, ..., n-1]. -/
  once : W.flatten.Perm (List.range n)
  /-- V2: for each (d, t) in E, d is in an earlier wave than t. -/
  order : ∀ d t, (d, t) ∈ E →
    ∃ (a b : Nat) (wa wb : List Nat), a < b ∧ W[a]? = some wa ∧ d ∈ wa ∧ W[b]? = some wb ∧ t ∈ wb
  /-- V3: no wave holds two different tasks that clash. -/
  apart : ∀ w ∈ W, ∀ i ∈ w, ∀ j ∈ w, i ≠ j → ¬ Clash C i j
  /-- V4: no wave is empty. -/
  nonempty : ∀ w ∈ W, w ≠ []

/-- What a cycle leaves behind: a non-empty set (the members of `S`) of tasks below n,
each depending on another member. -/
def Stuck (n : Nat) (E : List (Nat × Nat)) (S : List Nat) : Prop :=
  S ≠ [] ∧ ∀ t ∈ S, t < n ∧ ∃ d ∈ S, (d, t) ∈ E

/-- What the scheduler assumes of its input. It checks this and answers `bad` if it fails. -/
def GoodInput (n : Nat) (E C : List (Nat × Nat)) (P : List Nat) : Prop :=
  P.Perm (List.range n) ∧ (∀ p ∈ E, p.1 < n ∧ p.2 < n) ∧ (∀ p ∈ C, p.1 < n ∧ p.2 < n)

/-- `u` comes before `t` in the priority list. -/
def Before (P : List Nat) (u t : Nat) : Prop :=
  ∃ a b : Nat, a < b ∧ P[a]? = some u ∧ P[b]? = some t

/-- `t` is due at wave `j`: everything it depends on is in a wave before `j`. -/
def Due (E : List (Nat × Nat)) (W : List (List Nat)) (j t : Nat) : Prop :=
  ∀ d, (d, t) ∈ E → ∃ i w, i < j ∧ W[i]? = some w ∧ d ∈ w

/-- T6: a task in wave `k` that was already due at an earlier wave `j` clashes with a task
in wave `j` that comes before it in P. -/
def NoPointlessWait (E C : List (Nat × Nat)) (P : List Nat) (W : List (List Nat)) : Prop :=
  ∀ k w t, W[k]? = some w → t ∈ w → ∀ j, j < k → Due E W j t →
    ∃ w' u, W[j]? = some w' ∧ u ∈ w' ∧ Clash C u t ∧ Before P u t
