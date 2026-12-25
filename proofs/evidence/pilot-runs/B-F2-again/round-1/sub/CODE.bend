import Base
import ./SPEC.bend as S

def check(+n: Nat, +es: List<&2, S.Pr>, a: S.Answer) -> Bool:
  match a:
    case Order{+xs}:
      S.order(n, es, xs)
    case Loop{+xs}:
      S.loop(es, xs)
