# Arm B. C.check judges one answer the real Rust gave.
import Base
import ./SPEC.bend as S
import ./CODE.bend as C

law sound:
  for +n: Nat
  for +es: List<&2, S.Pr>
  for +a: S.Answer
  for f: {S.fits(es, n) == True{} : Bool}
  for h: {C.check(n, es, a) == True{} : Bool}
  S.Good(n, es, a)

law complete:
  for +n: Nat
  for +es: List<&2, S.Pr>
  for +a: S.Answer
  for f: {S.fits(es, n) == True{} : Bool}
  for h: S.Good(n, es, a)
  {C.check(n, es, a) == True{} : Bool}
