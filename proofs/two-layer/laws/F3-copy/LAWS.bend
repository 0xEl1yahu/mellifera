# Arm A. C.clash is the Bend copy of one Rust variant.
import Base
import ./SPEC.bend as S
import ./CODE.bend as C

law only:
  for +tb: List<&2, S.Low>
  for +sp: List<&2, Nat>
  for +xs: List<&2, List<&2, Nat>>
  for +ys: List<&2, List<&2, Nat>>
  for t: {S.plain(tb) == True{} : Bool}
  for a: {S.relatives(xs) == True{} : Bool}
  for b: {S.relatives(ys) == True{} : Bool}
  for h: {C.clash(tb, sp, xs, ys) == True{} : Bool}
  S.Clash(tb, sp, xs, ys)

law always:
  for +tb: List<&2, S.Low>
  for +sp: List<&2, Nat>
  for +xs: List<&2, List<&2, Nat>>
  for +ys: List<&2, List<&2, Nat>>
  for t: {S.plain(tb) == True{} : Bool}
  for a: {S.relatives(xs) == True{} : Bool}
  for b: {S.relatives(ys) == True{} : Bool}
  for h: S.Clash(tb, sp, xs, ys)
  {C.clash(tb, sp, xs, ys) == True{} : Bool}
