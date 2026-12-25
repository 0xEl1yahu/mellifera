cd /Users/elibelilty/Projects/go-harnesstool/.worktrees; m(){ bash results/mutate.sh "$@"; }
m lean-control lean Waves.lean '/-! ## Checker -/' '/-! ## Checker (control) -/' &
m bend-control bend code.bend '# Checker' '# Checker (control)' &
m lean-noclash lean Waves.lean 'isDue deps m cur t && isFree near m cur t' 'isDue deps m cur t' &
m lean-nodep lean Waves.lean 'isDue deps m cur t && isFree near m cur t' 'isFree near m cur t' &
m lean-check-emptywave lean Waves.lean 'if w = [] then none else' 'if w = [] then markAll (k + 1) ws m else' &
m lean-spec-false lean Spec.lean 'W[a]? = some wa ∧ d ∈ wa' 'W[b]? = some wa ∧ d ∈ wa' &
wait
m bend-noclash bend code.bend 'Bool.not(meets(w, fs))' 'True{}' &
m bend-nodep bend code.bend 'keep(Bool.not(S.mem(w, d)), d, drop(r, w))' 'keep(False{}, d, drop(r, w))' &
m bend-check-emptywave bend code.bend 'Bool.and(aparts(ws, cs), fulls(ws))))' 'aparts(ws, cs)))' &
m bend-spec-false bend spec.bend 'Lt(a, b) & (In(d, nth(ws, a))' 'Lt(a, b) & (In(d, nth(ws, b))' &
wait
