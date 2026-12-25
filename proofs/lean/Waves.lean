/-!
The two functions the program runs: `check` and `schedule`.
Both keep one array, `m`: `m[x]` is 0 if task x has no wave yet, else its wave number plus 1.
-/

/-- Read a mark; anything out of range reads as 0, "not placed". -/
def look (m : Array Nat) (x : Nat) : Nat := m.getD x 0

/-! ## Checker -/

/-- Mark every task of one wave with `k`. Fails on a repeat or an unknown task. -/
def markWave (k : Nat) : List Nat → Array Nat → Option (Array Nat)
  | [], m => some m
  | x :: xs, m =>
    if x < m.size ∧ look m x = 0 then markWave k xs (m.setIfInBounds x k) else none

/-- Mark waves `k`, `k+1`, ... Fails on an empty wave too. -/
def markAll : Nat → List (List Nat) → Array Nat → Option (Array Nat)
  | _, [], m => some m
  | k, w :: ws, m =>
    if w = [] then none else
    match markWave k w m with
    | none => none
    | some m' => markAll (k + 1) ws m'

def check (n : Nat) (E C : List (Nat × Nat)) (W : List (List Nat)) : Bool :=
  match markAll 1 W (Array.replicate n 0) with
  | none => false
  | some m =>
    m.all (· != 0) &&
    E.all (fun p => 0 < look m p.1 && look m p.1 < look m p.2) &&
    C.all (fun p => p.1 == p.2 || look m p.1 != look m p.2 || look m p.1 == 0)

/-! ## Scheduler -/

inductive Result where
  | bad                               -- the input breaks `GoodInput`
  | stuck                             -- nothing left is due
  | waves (W : List (List Nat))

/-- For each task t below n, the list of all a with (a, t) in L. -/
def sources (n : Nat) (L : List (Nat × Nat)) : Array (List Nat) :=
  L.foldl (fun a p => a.modify p.2 (p.1 :: ·)) (Array.replicate n [])

/-- Everything `t` depends on is in a wave before the one marked `cur`. -/
def isDue (deps : Array (List Nat)) (m : Array Nat) (cur t : Nat) : Bool :=
  (deps.getD t []).all fun d => 0 < look m d && look m d < cur

/-- `t` clashes with nothing already in the wave marked `cur`. -/
def isFree (near : Array (List Nat)) (m : Array Nat) (cur t : Nat) : Bool :=
  (near.getD t []).all fun u => u == t || look m u != cur

/-- One wave: go through the tasks left, placing each that is due and free.
Returns the marks, the tasks placed and the tasks left, both lists newest first. -/
def pass (deps near : Array (List Nat)) (cur : Nat) :
    List Nat → Array Nat → List Nat → List Nat → Array Nat × List Nat × List Nat
  | [], m, placed, left => (m, placed, left)
  | t :: ts, m, placed, left =>
    if isDue deps m cur t && isFree near m cur t then
      pass deps near cur ts (m.setIfInBounds t cur) (t :: placed) left
    else
      pass deps near cur ts m placed (t :: left)

theorem pass_length (deps near cur ts m placed left) :
    (pass deps near cur ts m placed left).2.1.length +
      (pass deps near cur ts m placed left).2.2.length =
    ts.length + placed.length + left.length := by
  induction ts generalizing m placed left with
  | nil => simp [pass]
  | cons t ts ih => unfold pass; split <;> rw [ih] <;> simp <;> omega

/-- Wave after wave until nothing is left or nothing can be placed. `rest` stays in the
order of P. `done` holds the finished waves, newest first. -/
def loop (deps near : Array (List Nat)) (cur : Nat) (rest : List Nat) (m : Array Nat)
    (done : List (List Nat)) : Result :=
  if rest = [] then .waves done.reverse else
  match h : pass deps near cur rest m [] [] with
  | (_, [], _) => .stuck
  | (m', t :: placed, left) =>
    loop deps near (cur + 1) left.reverse m' ((t :: placed).reverse :: done)
termination_by rest.length
decreasing_by
  have := pass_length deps near cur rest m [] []
  simp [h] at this ⊢; omega

/-- Does the input meet `GoodInput`? P is tested as a plan of one-task waves. -/
def goodInput (n : Nat) (E C : List (Nat × Nat)) (P : List Nat) : Bool :=
  check n [] [] (P.map ([·])) &&
  E.all (fun p => p.1 < n && p.2 < n) && C.all (fun p => p.1 < n && p.2 < n)

def schedule (n : Nat) (E C : List (Nat × Nat)) (P : List Nat) : Result :=
  if goodInput n E C P then
    loop (sources n E) (sources n (C ++ C.map Prod.swap)) 1 P (Array.replicate n 0) []
  else .bad
