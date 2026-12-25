import CheckProof
/-! T3 to T6: the scheduler. -/

/-! ## The lookup tables hold what E and C say -/

theorem sources_spec (n : Nat) (L : List (Nat × Nat)) (t : Nat) (ht : t < n) (a : Nat) :
    a ∈ (sources n L).getD t [] ↔ (a, t) ∈ L := by
  have gen : ∀ (L : List (Nat × Nat)) (arr : Array (List Nat)), t < arr.size →
      (a ∈ (L.foldl (fun a p => a.modify p.2 (p.1 :: ·)) arr).getD t [] ↔
        (a, t) ∈ L ∨ a ∈ arr.getD t []) := by
    intro L
    induction L with
    | nil => simp
    | cons p L ih =>
      intro arr h
      rw [List.foldl_cons, ih _ (by simpa using h)]
      obtain ⟨d, s⟩ := p
      simp only [Array.getD_eq_getD_getElem?, Array.getElem?_modify, List.mem_cons,
        Prod.mk.injEq]
      by_cases e : s = t
      · subst e; simp [h, or_assoc, or_left_comm]
      · simp [e, Ne.symm e]
  unfold sources
  rw [gen L _ (by simpa using ht)]
  simp [Array.getD_eq_getD_getElem?, ht]

theorem near_spec (n : Nat) (C : List (Nat × Nat)) (t : Nat) (ht : t < n) (u : Nat) :
    u ∈ (sources n (C ++ C.map Prod.swap)).getD t [] ↔ Clash C u t := by
  rw [sources_spec n _ t ht, List.mem_append, List.mem_map]
  exact or_congr_right ⟨fun ⟨_, h, e⟩ => by cases e; exact h, fun h => ⟨_, h, rfl⟩⟩

/-! ## One wave -/

section
variable {n : Nat} {E C : List (Nat × Nat)} {deps near : Array (List Nat)}

/-- What holds part-way through a wave. `T` is what was left when the wave began, `f` the marks
at that moment, `ts` the tasks still to look at. -/
structure PassInv (n : Nat) (E C : List (Nat × Nat)) (T : List Nat) (f : Nat → Nat) (cur : Nat)
    (ts : List Nat) (m : Array Nat) (placed left : List Nat) : Prop where
  size : m.size = n
  marks : ∀ x, look m x = if x ∈ placed then cur else f x
  nodup : placed.Nodup
  ok : ∀ x ∈ placed, x < n ∧ f x = 0 ∧ ∀ d, (d, x) ∈ E → 0 < f d ∧ f d < cur
  apart : ∀ x ∈ placed, ∀ y ∈ placed, x ≠ y → ¬ Clash C x y
  disj : ∀ x ∈ left, x ∉ placed
  waits : ∀ x ∈ left, (¬ ∀ d, (d, x) ∈ E → 0 < f d ∧ f d < cur) ∨
    ∃ u ∈ placed, Clash C u x ∧ [u, x].Sublist T
  subPlaced : (placed.reverse ++ ts).Sublist T
  subLeft : (left.reverse ++ ts).Sublist T
  mem : ∀ x ∈ T, x ∈ placed ∨ x ∈ left ∨ x ∈ ts

theorem pass_inv {T : List Nat} {f : Nat → Nat} {cur : Nat}
    (hd : ∀ t, t < n → ∀ a, a ∈ deps.getD t [] ↔ (a, t) ∈ E)
    (hc : ∀ t, t < n → ∀ u, u ∈ near.getD t [] ↔ Clash C u t)
    (hT : ∀ x ∈ T, x < n ∧ f x = 0) (hnd : T.Nodup) (hf : ∀ x, f x < cur)
    (ts : List Nat) (m : Array Nat) (placed left : List Nat)
    (I : PassInv n E C T f cur ts m placed left) :
    PassInv n E C T f cur [] (pass deps near cur ts m placed left).1
      (pass deps near cur ts m placed left).2.1 (pass deps near cur ts m placed left).2.2 := by
  induction ts generalizing m placed left with
  | nil => exact I
  | cons t ts ih =>
    have htT : t ∈ T := I.subPlaced.subset (by simp)
    obtain ⟨htn, hft⟩ := hT t htT
    have htp : t ∉ placed := by
      intro h
      have := (List.nodup_append.1 (hnd.sublist I.subPlaced)).2.2 t (by simpa using h) t (by simp)
      exact this rfl
    have hcur : 0 < cur := by have := hf t; omega
    have due : isDue deps m cur t = true ↔ ∀ d, (d, t) ∈ E → 0 < f d ∧ f d < cur := by
      simp only [isDue, List.all_eq_true, hd t htn, Bool.and_eq_true, decide_eq_true_eq]
      constructor <;> intro h d hdE <;> have h := h d hdE <;> have := I.marks d <;>
        by_cases hp : d ∈ placed <;> simp only [hp, ite_true, ite_false] at this
      · omega
      · omega
      · have := (I.ok d hp).2.1; omega
      · omega
    have free : isFree near m cur t = true ↔ ∀ u ∈ placed, ¬ Clash C u t := by
      simp only [isFree, List.all_eq_true, hc t htn, Bool.or_eq_true, beq_iff_eq, bne_iff_ne]
      constructor
      · intro h u hu hcl
        rcases h u hcl with rfl | h
        · exact htp hu
        · exact h (by rw [I.marks, ite_eq_left hu])
      · intro h u hcl
        refine .inr fun e => ?_
        by_cases hu : u ∈ placed
        · exact h u hu hcl
        · rw [I.marks, ite_eq_right hu] at e; have := hf u; omega
    unfold pass
    by_cases hgo : (isDue deps m cur t && isFree near m cur t) = true
    · rw [ite_eq_left hgo]
      rw [Bool.and_eq_true, due, free] at hgo
      apply ih
      exact {
        size := by simpa using I.size
        marks := by
          intro x
          rw [look_set, I.marks, I.size]
          by_cases e : t = x
          · subst e; simp [htn]
          · simp [e, Ne.symm e]
        nodup := List.nodup_cons.2 ⟨htp, I.nodup⟩
        ok := by
          intro x hx
          rcases List.mem_cons.1 hx with rfl | hx
          · exact ⟨htn, hft, hgo.1⟩
          · exact I.ok x hx
        apart := by
          intro x hx y hy hxy
          rcases List.mem_cons.1 hx with rfl | hx' <;> rcases List.mem_cons.1 hy with rfl | hy'
          · exact absurd rfl hxy
          · exact fun h => hgo.2 y hy' h.symm
          · exact hgo.2 x hx'
          · exact I.apart x hx' y hy' hxy
        disj := by
          intro x hx h
          rcases List.mem_cons.1 h with rfl | h
          · exact (List.nodup_append.1 (hnd.sublist I.subLeft)).2.2 x (by simpa using hx) x
              (by simp) rfl
          · exact I.disj x hx h
        waits := by
          intro x hx
          rcases I.waits x hx with h | ⟨u, hu, h⟩
          · exact .inl h
          · exact .inr ⟨u, List.mem_cons_of_mem _ hu, h⟩
        subPlaced := by simpa using I.subPlaced
        subLeft := ((List.sublist_cons_self t ts).append_left _).trans I.subLeft
        mem := by
          intro x hx
          have := I.mem x hx
          simp only [List.mem_cons] at this ⊢
          rcases this with h | h | h | h <;> simp [h] }
    · rw [ite_eq_right hgo]
      rw [Bool.and_eq_true, due, free, Classical.not_and_iff_not_or_not] at hgo
      apply ih
      exact {
        size := I.size, marks := I.marks, nodup := I.nodup, ok := I.ok, apart := I.apart
        disj := by
          intro x hx
          rcases List.mem_cons.1 hx with rfl | hx
          · exact htp
          · exact I.disj x hx
        waits := by
          intro x hx
          rcases List.mem_cons.1 hx with rfl | hx
          · rcases hgo with h | h
            · exact .inl h
            · obtain ⟨u, h⟩ := Classical.not_forall.1 h
              obtain ⟨hu, h⟩ := Classical.not_imp.1 h
              refine .inr ⟨u, hu, Classical.not_not.1 h, .trans ?_ I.subPlaced⟩
              have h1 : [u].Sublist placed.reverse := by simpa using hu
              have h2 : [x].Sublist (x :: ts) := by simp
              exact h1.append h2
          · exact I.waits x hx
        subPlaced := ((List.sublist_cons_self t ts).append_left _).trans I.subPlaced
        subLeft := by simpa using I.subLeft
        mem := by
          intro x hx
          have := I.mem x hx
          simp only [List.mem_cons] at this ⊢
          rcases this with h | h | h | h <;> simp [h] }

/-! ## All waves -/

/-- What holds between waves. `W` is the waves finished so far. -/
structure LoopInv (n : Nat) (E C : List (Nat × Nat)) (P : List Nat)
    (W : List (List Nat)) (rest : List Nat) (m : Array Nat) : Prop where
  size : m.size = n
  marks : Marks (look m) W
  nodup : W.flatten.Nodup
  lt : ∀ x ∈ W.flatten, x < n
  nonempty : ∀ w ∈ W, w ≠ []
  left : ∀ x, x ∈ rest ↔ x < n ∧ look m x = 0
  sub : rest.Sublist P
  order : ∀ d t, (d, t) ∈ E → look m t ≠ 0 → 0 < look m d ∧ look m d < look m t
  apart : ∀ i j, (i, j) ∈ C → i = j ∨ look m i ≠ look m j ∨ look m i = 0
  waits : ∀ t j, t < n → j < W.length → (look m t = 0 ∨ j + 1 < look m t) →
    (∀ d, (d, t) ∈ E → 0 < look m d ∧ look m d < j + 1) →
    ∃ u, look m u = j + 1 ∧ Clash C u t ∧ [u, t].Sublist P

theorem LoopInv.bound {P W rest m} (I : LoopInv n E C P W rest m) (x : Nat) :
    look m x < W.length + 1 := by
  by_cases h : look m x = 0
  · omega
  · obtain ⟨w, hw, -⟩ := (I.marks x (look m x - 1)).1 (by omega)
    have := (List.getElem?_eq_some_iff.1 hw).1; omega

theorem LoopInv.start {P : List Nat} (hP : P.Perm (List.range n)) :
    LoopInv n E C P [] P (Array.replicate n 0) where
  size := by simp
  marks := by intro x k; simp [look_replicate]
  nodup := by simp
  lt := by simp
  nonempty := by simp
  left := by intro x; rw [hP.mem_iff]; simp [look_replicate]
  sub := .refl _
  order := by simp [look_replicate]
  apart := by simp [look_replicate]
  waits := by simp

theorem LoopInv.passStart {P W rest m} (I : LoopInv n E C P W rest m) :
    PassInv n E C rest (look m) (W.length + 1) rest m [] [] where
  size := I.size
  marks := by simp
  nodup := by simp
  ok := by simp
  apart := by simp
  disj := by simp
  waits := by simp
  subPlaced := by simp
  subLeft := by simp
  mem := by simp

/-- Adding a finished wave keeps the invariant. -/
theorem LoopInv.next {P W rest m m' placed left} (I : LoopInv n E C P W rest m)
    (Q : PassInv n E C rest (look m) (W.length + 1) [] m' placed left) (hne : placed ≠ []) :
    LoopInv n E C P (W ++ [placed.reverse]) left.reverse m' where
  size := Q.size
  marks := by
    intro x k
    rw [Q.marks]
    by_cases hx : x ∈ placed
    · rw [ite_eq_left hx]
      constructor
      · intro h
        obtain rfl : W.length = k := by omega
        exact ⟨placed.reverse, by simp, by simpa using hx⟩
      · rintro ⟨w, hw, hxw⟩
        rw [List.getElem?_append] at hw
        split at hw
        · have := (I.marks x k).2 ⟨w, hw, hxw⟩
          have := (Q.ok x hx).2.1; omega
        · have := (List.getElem?_eq_some_iff.1 hw).1
          simp at this; omega
    · rw [ite_eq_right hx, I.marks]
      constructor
      · rintro ⟨w, hw, hxw⟩
        have := (List.getElem?_eq_some_iff.1 hw).1
        exact ⟨w, by rw [List.getElem?_append_left this]; exact hw, hxw⟩
      · rintro ⟨w, hw, hxw⟩
        rw [List.getElem?_append] at hw
        split at hw
        · exact ⟨w, hw, hxw⟩
        · have := List.mem_of_getElem? hw
          simp at this; subst this; simp [hx] at hxw
  nodup := by
    rw [List.flatten_append, List.nodup_append]
    refine ⟨I.nodup, by simpa [List.Nodup, List.pairwise_reverse, ne_comm] using Q.nodup, ?_⟩
    rintro x hx y hy rfl
    have h0 := (Q.ok x (by simpa using hy)).2.1
    obtain ⟨w, hw, hxw⟩ := List.mem_flatten.1 hx
    obtain ⟨k, hk⟩ := List.mem_iff_getElem?.1 hw
    have := (I.marks x k).2 ⟨w, hk, hxw⟩; omega
  lt := by
    intro x hx
    rw [List.flatten_append, List.mem_append] at hx
    rcases hx with hx | hx
    · exact I.lt x hx
    · exact (Q.ok x (by simpa using hx)).1
  nonempty := by
    intro w hw
    rcases List.mem_append.1 hw with hw | hw
    · exact I.nonempty w hw
    · simp at hw; subst hw; simpa using hne
  left := by
    intro x
    rw [List.mem_reverse, Q.marks]
    constructor
    · intro h
      rw [ite_eq_right (Q.disj x h)]
      exact (I.left x).1 (Q.subLeft.subset (by simpa using h))
    · intro ⟨hx, h⟩
      by_cases hp : x ∈ placed
      · rw [ite_eq_left hp] at h; omega
      rw [ite_eq_right hp] at h
      rcases Q.mem x ((I.left x).2 ⟨hx, h⟩) with h' | h' | h'
      · exact absurd h' hp
      · exact h'
      · cases h'
  sub := (by simpa using Q.subLeft : left.reverse.Sublist rest).trans I.sub
  order := by
    intro d t he
    have hb := I.bound d
    have ho := I.order d t he
    rw [Q.marks, Q.marks]
    by_cases ht : t ∈ placed
    · have h1 := (Q.ok t ht).2.2 d he
      have hdp : d ∉ placed := fun h => by have := (Q.ok d h).2.1; omega
      simpa [ht, hdp] using h1
    · intro h
      rw [ite_eq_right ht] at h ⊢
      have h1 := ho h
      have hdp : d ∉ placed := fun h => by have := (Q.ok d h).2.1; omega
      simpa [hdp] using h1
  apart := by
    intro i j hij
    have := I.apart i j hij
    have hi := I.bound i
    have hj := I.bound j
    rw [Q.marks, Q.marks]
    by_cases e : i = j
    · exact .inl e
    by_cases h1 : i ∈ placed <;> by_cases h2 : j ∈ placed <;> simp only [h1, h2, ite_true, ite_false]
    · exact absurd (.inl hij) (Q.apart i h1 j h2 e)
    · omega
    · omega
    · exact this
  waits := by
    intro t j htn hj ht hdue
    have marks := Q.marks
    rw [List.length_append, List.length_singleton] at hj
    have hdue' : ∀ d, (d, t) ∈ E → 0 < look m d ∧ look m d < j + 1 := by
      intro d he
      have := hdue d he
      rw [marks] at this
      by_cases h : d ∈ placed <;> simp only [h, ite_true, ite_false] at this
      · omega
      · exact this
    by_cases hjl : j < W.length
    · have h0 : look m t = 0 ∨ j + 1 < look m t := by
        rw [marks] at ht
        by_cases h : t ∈ placed
        · exact .inl (Q.ok t h).2.1
        · rwa [ite_eq_right h] at ht
      obtain ⟨u, hu, h⟩ := I.waits t j htn hjl h0 hdue'
      refine ⟨u, ?_, h⟩
      have hup : u ∉ placed := fun h => by have := (Q.ok u h).2.1; omega
      rw [marks, ite_eq_right hup, hu]
    · obtain rfl : j = W.length := by omega
      have hb := I.bound t
      rw [marks] at ht
      by_cases h : t ∈ placed
      · rw [ite_eq_left h] at ht; omega
      rw [ite_eq_right h] at ht
      have htr := (I.left t).2 ⟨htn, by omega⟩
      have : t ∈ left := by
        rcases Q.mem t htr with h' | h' | h'
        · exact absurd h' h
        · exact h'
        · cases h'
      rcases Q.waits t this with h' | ⟨u, hu, hcl, hs⟩
      · exact absurd hdue' h'
      · exact ⟨u, by rw [marks, ite_eq_left hu], hcl, hs.trans I.sub⟩

theorem before_of_sublist {P : List Nat} {u t : Nat} (h : [u, t].Sublist P) : Before P u t := by
  induction P with
  | nil => cases h
  | cons p P ih =>
    cases h with
    | cons _ h =>
      obtain ⟨a, b, hab, ha, hb⟩ := ih h
      exact ⟨a + 1, b + 1, by omega, by simpa using ha, by simpa using hb⟩
    | cons_cons _ h =>
      obtain ⟨b, hb⟩ := List.mem_iff_getElem?.1 (h.subset (List.mem_singleton.2 rfl))
      exact ⟨0, b + 1, by omega, rfl, by simpa using hb⟩

/-- Nothing left: the waves are a plan, with no pointless waiting. -/
theorem LoopInv.finish {P W m} (I : LoopInv n E C P W [] m)
    (hE : ∀ p ∈ E, p.1 < n ∧ p.2 < n) :
    Valid n E C W ∧ NoPointlessWait E C P W := by
  have all : ∀ i, i < n → look m i ≠ 0 := fun i hi h => by
    simpa using (I.left i).2 ⟨hi, h⟩
  have lt : ∀ x k w, W[k]? = some w → x ∈ w → x < n := fun x k w hw hx =>
    I.lt x (List.mem_flatten.2 ⟨w, List.mem_of_getElem? hw, hx⟩)
  constructor
  · rw [valid_iff I.marks I.lt I.nodup]
    refine ⟨I.nonempty, all, fun d t he => I.order d t he (all t (hE _ he).2), I.apart⟩
  · intro k w t hw ht j hj hdue
    have hk := (I.marks t k).2 ⟨w, hw, ht⟩
    have hkl := (List.getElem?_eq_some_iff.1 hw).1
    obtain ⟨u, hu, hcl, hs⟩ := I.waits t j (lt t k w hw ht) (by omega) (by omega) (by
      intro d he
      obtain ⟨i, w', hi, hw', hd⟩ := hdue d he
      have := (I.marks d i).2 ⟨w', hw', hd⟩; omega)
    obtain ⟨w', hw', hu'⟩ := (I.marks u j).1 hu
    exact ⟨w', u, hw', hu', hcl, before_of_sublist hs⟩

/-- Tasks left but none placed: the tasks left are a stuck set. -/
theorem LoopInv.stuck {P W rest m m' left} (I : LoopInv n E C P W rest m)
    (hE : ∀ p ∈ E, p.1 < n ∧ p.2 < n) (hne : rest ≠ [])
    (Q : PassInv n E C rest (look m) (W.length + 1) [] m' [] left) : Stuck n E rest := by
  refine ⟨hne, fun t ht => ⟨((I.left t).1 ht).1, ?_⟩⟩
  have htl : t ∈ left := by simpa using Q.mem t ht
  rcases Q.waits t htl with h | ⟨u, hu, -⟩
  · obtain ⟨d, h⟩ := Classical.not_forall.1 h
    obtain ⟨he, h⟩ := Classical.not_imp.1 h
    have := I.bound d
    exact ⟨d, (I.left d).2 ⟨(hE _ he).1, by omega⟩, he⟩
  · cases hu

/-- What each answer of the scheduler promises. -/
def Promise (n : Nat) (E C : List (Nat × Nat)) (P : List Nat) : Result → Prop
  | .bad => False
  | .stuck => ∃ S, Stuck n E S
  | .waves W => Valid n E C W ∧ NoPointlessWait E C P W

theorem loop_promise {P : List Nat} (hP : P.Nodup) (hE : ∀ p ∈ E, p.1 < n ∧ p.2 < n)
    (hd : ∀ t, t < n → ∀ a, a ∈ deps.getD t [] ↔ (a, t) ∈ E)
    (hc : ∀ t, t < n → ∀ u, u ∈ near.getD t [] ↔ Clash C u t)
    (cur : Nat) (rest : List Nat) (m : Array Nat) (done : List (List Nat))
    (I : LoopInv n E C P done.reverse rest m) (hcur : cur = done.reverse.length + 1) :
    Promise n E C P (loop deps near cur rest m done) := by
  have Q := pass_inv hd hc (fun x hx => (I.left x).1 hx) (hP.sublist I.sub) I.bound
    rest m [] [] I.passStart
  rw [← hcur] at Q
  unfold loop
  split
  · rename_i h; subst h; exact I.finish hE
  rename_i hne
  split <;> rename_i h <;> rw [h] at Q
  · exact ⟨rest, I.stuck hE hne (hcur ▸ Q)⟩
  · rename_i m' t placed left
    have : left.length < rest.length := by
      have := pass_length deps near cur rest m [] []
      simp [h] at this; omega
    refine loop_promise hP hE hd hc (cur + 1) left.reverse m' _ ?_ (by simp [hcur])
    rw [List.reverse_cons]
    exact I.next (hcur ▸ Q) (by simp)
termination_by rest.length
decreasing_by simpa using this

end

/-! ## The scheduler as a whole -/

theorem goodInput_iff (n E C P) : goodInput n E C P = true ↔ GoodInput n E C P := by
  have flat : (P.map ([·])).flatten = P := by induction P <;> simp_all
  have hv : Valid n [] [] (P.map ([·])) ↔ P.Perm (List.range n) := by
    constructor
    · intro v; simpa only [flat] using v.once
    · intro h
      exact ⟨by rwa [flat], by simp, by simp [Clash], by simp⟩
  simp only [goodInput, GoodInput, Bool.and_eq_true, check_iff, hv, List.all_eq_true,
    decide_eq_true_eq, and_assoc]

theorem schedule_promise {n E C P} (h : GoodInput n E C P) :
    Promise n E C P (schedule n E C P) := by
  rw [schedule, ite_eq_left ((goodInput_iff n E C P).2 h)]
  exact loop_promise (h.1.nodup_iff.2 List.nodup_range) h.2.1 (sources_spec n E) (near_spec n C)
    1 P _ [] (.start h.1) rfl

/-- `bad` is said only of inputs that break the assumptions, and of all of them. -/
theorem schedule_bad_iff {n E C P} : schedule n E C P = .bad ↔ ¬ GoodInput n E C P := by
  constructor
  · intro h g
    have := schedule_promise g
    rw [h] at this; exact this
  · intro h
    rw [schedule, ite_eq_right (fun g => h ((goodInput_iff n E C P).1 g))]

theorem schedule_good {n E C P r} (h : schedule n E C P = r) (hr : r ≠ .bad) :
    Promise n E C P r := by
  subst h
  exact schedule_promise (Classical.not_not.1 fun g => hr (schedule_bad_iff.2 g))

/-- `loop` with a limit on the number of waves; `none` means the limit was hit. -/
def loopLimited (deps near : Array (List Nat)) : Nat → Nat → List Nat → Array Nat →
    List (List Nat) → Option Result
  | 0, _, _, _, _ => none
  | k + 1, cur, rest, m, done =>
    if rest = [] then some (.waves done.reverse) else
    match pass deps near cur rest m [] [] with
    | (_, [], _) => some .stuck
    | (m', t :: placed, left) =>
      loopLimited deps near k (cur + 1) left.reverse m' ((t :: placed).reverse :: done)

/-- T3: from any state at all, the loop ends within one step per task left, plus one: a copy
limited to that many steps never hits the limit and gives the same answer. (Lean also refuses
to define `loop`, `pass` and `schedule` unless they terminate on every input.) -/
theorem T3_terminates (deps near : Array (List Nat)) (k cur : Nat) (rest : List Nat)
    (m : Array Nat) (done : List (List Nat)) (hk : rest.length < k) :
    loopLimited deps near k cur rest m done = some (loop deps near cur rest m done) := by
  induction k generalizing cur rest m done with
  | zero => omega
  | succ k ih =>
    unfold loopLimited loop
    split
    · rfl
    · have hl := pass_length deps near cur rest m [] []
      split <;> rename_i h <;> split <;> rename_i h' <;> rw [h] at h' hl <;> cases h'
      apply ih
      simp at hl ⊢; omega

/-- T4: any waves returned are a valid plan. -/
theorem T4_schedule_right {n E C P W} (h : schedule n E C P = .waves W) : Valid n E C W :=
  (schedule_good h (by simp)).1

/-- T5: "stuck" is only said when there is a stuck set. -/
theorem T5_stuck_honest {n E C P} (h : schedule n E C P = .stuck) : ∃ S, Stuck n E S :=
  schedule_good h (by simp)

/-- T6: no pointless waiting. -/
theorem T6_no_pointless_wait {n E C P W} (h : schedule n E C P = .waves W) :
    NoPointlessWait E C P W :=
  (schedule_good h (by simp)).2
