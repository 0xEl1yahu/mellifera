import Spec
import Waves
/-! T1 and T2: the checker says yes exactly when the plan is valid. -/

theorem look_set (m : Array Nat) (t v x : Nat) :
    look (m.setIfInBounds t v) x = if t = x ∧ t < m.size then v else look m x := by
  simp only [look, Array.getD_eq_getD_getElem?, Array.getElem?_setIfInBounds]
  by_cases h : t = x
  · subst h; by_cases h' : t < m.size <;> simp [h']
  · simp [h]

theorem look_replicate (n x : Nat) : look (Array.replicate n 0) x = 0 := by
  simp only [look, Array.getD_eq_getD_getElem?, Array.getElem?_replicate]
  split <;> rfl

theorem all_look (m : Array Nat) :
    m.all (· != 0) = true ↔ ∀ i, i < m.size → look m i ≠ 0 := by
  simp only [Array.all_eq_true, look, Array.getD_eq_getD_getElem?]
  constructor
  · intro h i hi; have := h i hi; simp_all
  · intro h i hi; have := h i hi; simp_all

/-- `f x = k+1` says exactly that x is in wave k. -/
def Marks (f : Nat → Nat) (W : List (List Nat)) : Prop :=
  ∀ x k, f x = k + 1 ↔ ∃ w, W[k]? = some w ∧ x ∈ w

/-- With correct marks, `Valid` turns into tests on the marks. -/
theorem valid_iff {n E C W} {f : Nat → Nat} (hm : Marks f W)
    (hlt : ∀ x ∈ W.flatten, x < n) (hnd : W.flatten.Nodup) :
    Valid n E C W ↔ (∀ w ∈ W, w ≠ []) ∧ (∀ i, i < n → f i ≠ 0) ∧
      (∀ d t, (d, t) ∈ E → 0 < f d ∧ f d < f t) ∧
      (∀ i j, (i, j) ∈ C → i = j ∨ f i ≠ f j ∨ f i = 0) := by
  have pos : ∀ x, x ∈ W.flatten ↔ f x ≠ 0 := by
    intro x
    rw [List.mem_flatten]
    constructor
    · rintro ⟨w, hw, hx⟩
      obtain ⟨k, hk⟩ := List.mem_iff_getElem?.1 hw
      have := (hm x k).2 ⟨w, hk, hx⟩; omega
    · intro h
      obtain ⟨w, hw, hx⟩ := (hm x (f x - 1)).1 (by omega)
      exact ⟨w, List.mem_of_getElem? hw, hx⟩
  constructor
  · intro ⟨h1, h2, h3, h4⟩
    refine ⟨h4, ?_, ?_, ?_⟩
    · intro i hi
      exact (pos i).1 (h1.mem_iff.2 (List.mem_range.2 hi))
    · intro d t he
      obtain ⟨a, b, wa, wb, hab, ha, hd, hb, ht⟩ := h2 d t he
      have := (hm d a).2 ⟨wa, ha, hd⟩
      have := (hm t b).2 ⟨wb, hb, ht⟩
      omega
    · intro i j hc
      by_cases hij : i = j
      · exact .inl hij
      by_cases h0 : f i = 0
      · exact .inr (.inr h0)
      refine .inr (.inl fun he => ?_)
      obtain ⟨w, hw, hi⟩ := (hm i (f i - 1)).1 (by omega)
      obtain ⟨w', hw', hj⟩ := (hm j (f i - 1)).1 (by omega)
      rw [hw] at hw'; cases hw'
      exact h3 w (List.mem_of_getElem? hw) i hi j hj hij (.inl hc)
  · intro ⟨h4, h1, h2, h3⟩
    refine ⟨?_, ?_, ?_, h4⟩
    · rw [List.perm_ext_iff_of_nodup hnd List.nodup_range]
      intro x; rw [List.mem_range]
      exact ⟨hlt x, fun h => (pos x).2 (h1 x h)⟩
    · intro d t he
      have := h2 d t he
      obtain ⟨wa, ha, hd⟩ := (hm d (f d - 1)).1 (by omega)
      obtain ⟨wb, hb, ht⟩ := (hm t (f t - 1)).1 (by omega)
      exact ⟨_, _, wa, wb, by omega, ha, hd, hb, ht⟩
    · intro w hw i hi j hj hij hc
      obtain ⟨k, hk⟩ := List.mem_iff_getElem?.1 hw
      have := (hm i k).2 ⟨w, hk, hi⟩
      have := (hm j k).2 ⟨w, hk, hj⟩
      rcases hc with hc | hc <;> have := h3 _ _ hc <;> omega

theorem markWave_spec (k : Nat) (hk : k ≠ 0) (xs : List Nat) (m : Array Nat) :
    match markWave k xs m with
    | some m' => (xs.Nodup ∧ ∀ x ∈ xs, x < m.size ∧ look m x = 0) ∧ m'.size = m.size ∧
        ∀ x, look m' x = if x ∈ xs then k else look m x
    | none => ¬ (xs.Nodup ∧ ∀ x ∈ xs, x < m.size ∧ look m x = 0) := by
  induction xs generalizing m with
  | nil => simp [markWave]
  | cons a xs ih =>
    unfold markWave
    by_cases h : a < m.size ∧ look m a = 0
    · rw [ite_eq_left h]
      have := ih (m.setIfInBounds a k)
      cases e : markWave k xs (m.setIfInBounds a k) <;> simp only [e] at this ⊢
      case some m' =>
        obtain ⟨⟨h1, h2⟩, h3, h4⟩ := this
        simp only [look_set, Array.size_setIfInBounds] at h2 h3 h4
        have ha : a ∉ xs := fun hx => by have := h2 a hx; simp [h.1] at this; omega
        refine ⟨⟨List.nodup_cons.2 ⟨ha, h1⟩, ?_⟩, h3, ?_⟩
        · intro x hx
          rcases List.mem_cons.1 hx with rfl | hx
          · exact h
          · have := h2 x hx
            have hne : a ≠ x := fun e => ha (e ▸ hx)
            simpa [hne] using this
        · intro x; rw [h4 x]
          by_cases hx : x ∈ xs <;> by_cases hax : a = x <;> simp_all [eq_comm]
      case none =>
        rintro ⟨h1, h2⟩
        rw [List.nodup_cons] at h1
        refine this ⟨h1.2, fun x hx => ?_⟩
        have hne : a ≠ x := fun e => h1.1 (e ▸ hx)
        have := h2 x (List.mem_cons_of_mem _ hx)
        simpa [look_set, hne] using this
    · rw [ite_eq_right h]
      rintro ⟨-, h2⟩
      exact h (h2 a List.mem_cons_self)

theorem markAll_spec (W : List (List Nat)) (k : Nat) (hk : k ≠ 0) (m : Array Nat) :
    match markAll k W m with
    | some m' => ((∀ w ∈ W, w ≠ []) ∧ W.flatten.Nodup ∧
          ∀ x ∈ W.flatten, x < m.size ∧ look m x = 0) ∧ m'.size = m.size ∧
        (∀ (i : Nat) w x, W[i]? = some w → x ∈ w → look m' x = k + i) ∧
        (∀ x, x ∉ W.flatten → look m' x = look m x)
    | none => ¬ ((∀ w ∈ W, w ≠ []) ∧ W.flatten.Nodup ∧
          ∀ x ∈ W.flatten, x < m.size ∧ look m x = 0) := by
  induction W generalizing k m with
  | nil => simp [markAll]
  | cons a W ih =>
    unfold markAll
    by_cases hne : a = []
    · simp [hne]
    rw [ite_eq_right hne]
    have h1 := markWave_spec k hk a m
    cases e1 : markWave k a m <;> simp only [e1] at h1 ⊢
    case some m1 =>
      obtain ⟨⟨hn, ha⟩, hs, hl⟩ := h1
      have h2 := ih (k + 1) (by omega) m1
      cases e2 : markAll (k + 1) W m1 <;> simp only [e2] at h2 ⊢
      case some m2 =>
        obtain ⟨⟨g1, g2, g3⟩, g4, g5, g6⟩ := h2
        have disj : ∀ x ∈ a, x ∉ W.flatten := by
          intro x hx hx'
          have := (g3 x hx').2
          rw [hl x, ite_eq_left hx] at this; omega
        refine ⟨⟨?_, ?_, ?_⟩, by omega, ?_, ?_⟩
        · simpa [hne] using g1
        · rw [List.flatten_cons, List.nodup_append]
          exact ⟨hn, g2, fun x hx y hy e => disj x hx (e ▸ hy)⟩
        · intro x hx
          rw [List.flatten_cons, List.mem_append] at hx
          rcases hx with hx | hx
          · exact ha x hx
          · have := g3 x hx
            have hxa : x ∉ a := fun h => disj x h hx
            rw [hl x, ite_eq_right hxa, hs] at this; exact this
        · intro i w x hw hx
          cases i with
          | zero =>
            simp at hw; subst hw
            rw [g6 x (disj x hx), hl x, ite_eq_left hx]; rfl
          | succ i =>
            simp at hw; rw [g5 i w x hw hx]; omega
        · intro x hx
          rw [List.flatten_cons, List.mem_append, not_or] at hx
          rw [g6 x hx.2, hl x, ite_eq_right hx.1]
      case none =>
        rintro ⟨g1, g2, g3⟩
        rw [List.flatten_cons, List.nodup_append] at g2
        refine h2 ⟨fun w hw => g1 w (List.mem_cons_of_mem _ hw), g2.2.1, fun x hx => ?_⟩
        have hxa : x ∉ a := fun h => g2.2.2 x h x hx rfl
        rw [hl x, ite_eq_right hxa, hs]
        exact g3 x (by simp only [List.flatten_cons, List.mem_append]; exact .inr hx)
    case none =>
      rintro ⟨-, g2, g3⟩
      rw [List.flatten_cons, List.nodup_append] at g2
      exact h1 ⟨g2.1, fun x hx => g3 x (by
        simp only [List.flatten_cons, List.mem_append]; exact .inl hx)⟩

theorem check_iff (n : Nat) (E C : List (Nat × Nat)) (W : List (List Nat)) :
    check n E C W = true ↔ Valid n E C W := by
  have h := markAll_spec W 1 (by omega) (Array.replicate n 0)
  unfold check
  split at h <;> rename_i m e <;> simp only [e]
  · obtain ⟨⟨h1, h2, h3⟩, h4, h5, h6⟩ := h
    simp only [Array.size_replicate, look_replicate] at h3 h4 h6
    have hm : Marks (look m) W := by
      intro x k
      constructor
      · intro hx
        by_cases hf : x ∈ W.flatten
        · obtain ⟨w, hw, hxw⟩ := List.mem_flatten.1 hf
          obtain ⟨i, hi⟩ := List.mem_iff_getElem?.1 hw
          have := h5 i w x hi hxw
          obtain rfl : i = k := by omega
          exact ⟨w, hi, hxw⟩
        · rw [h6 x hf] at hx; omega
      · rintro ⟨w, hw, hx⟩
        rw [h5 k w x hw hx]; omega
    rw [valid_iff hm (fun x hx => (h3 x hx).1) h2, Bool.and_eq_true, Bool.and_eq_true,
      all_look, h4]
    simp only [List.all_eq_true, Prod.forall, Bool.and_eq_true, Bool.or_eq_true,
      decide_eq_true_eq, beq_iff_eq, bne_iff_ne, or_assoc, and_assoc]
    exact ⟨fun h => ⟨h1, h⟩, fun h => h.2⟩
  · constructor
    · intro h; cases h
    · intro v
      refine absurd ⟨v.nonempty, v.once.nodup_iff.2 List.nodup_range, fun x hx => ?_⟩ h
      have := List.mem_range.1 (v.once.mem_iff.1 hx)
      simpa [look_replicate] using this

/-- T1: a yes means the plan is valid. -/
theorem T1_check_sound {n E C W} : check n E C W = true → Valid n E C W :=
  (check_iff n E C W).1

/-- T2: every valid plan gets a yes. -/
theorem T2_check_complete {n E C W} : Valid n E C W → check n E C W = true :=
  (check_iff n E C W).2
