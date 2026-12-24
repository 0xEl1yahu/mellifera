# C.clash answers whether two areas conflict. In Arm A it is the copy of one Rust variant.
# In Arm B it is written from the rules, and its answer is compared with the real Rust's.
import Base
import ./SPEC.bend as S
import ./CODE.bend as C

law only:
  for +tb: List<&2, S.Low>
  for +sp: List<&2, Nat>
  for +xs: List<&2, List<&2, Nat>>
  for +ys: List<&2, List<&2, Nat>>
  for h: {C.clash(tb, sp, xs, ys) == True{} : Bool}
  S.Clash(tb, sp, xs, ys)

law always:
  for +tb: List<&2, S.Low>
  for +sp: List<&2, Nat>
  for +xs: List<&2, List<&2, Nat>>
  for +ys: List<&2, List<&2, Nat>>
  for h: S.Clash(tb, sp, xs, ys)
  {C.clash(tb, sp, xs, ys) == True{} : Bool}
