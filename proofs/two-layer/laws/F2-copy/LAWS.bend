# Arm A. C.solve is the Bend copy of one Rust variant.
import Base
import ./SPEC.bend as S
import ./CODE.bend as C

law right:
  for +n: Nat
  for +es: List<&2, S.Pr>
  for h: {S.fits(es, n) == True{} : Bool}
  S.Good(n, es, C.solve(n, es))
