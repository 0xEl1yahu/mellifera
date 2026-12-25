import Base
import ./SPEC.bend as S

# Removes the first x.
def del(xs: List<&2, Nat>, +x: Nat) -> List<&2, Nat>:
  match xs:
    case Nil{}:
      Nil{}
    case Con{+h, +t}:
      Bool.pick(List<&2, Nat>, Nat.is_eq(x, h), t, h <> del(t, x))

# The smallest waiting task whose dependencies are all placed.
def find(todo: List<&2, Nat>, +es: List<&2, S.Pr>, +sn: List<&2, Nat>) -> Maybe<&2, Nat>:
  match todo:
    case Nil{}:
      None{}
    case Con{+h, t}:
      Bool.pick(Maybe<&2, Nat>, S.ready(es, h, sn), Some{h}, find(t, es, sn))

# The last unplaced dependency of i, counting repeats at their first place.
def pick(es: List<&2, S.Pr>, +i: Nat, +sn: List<&2, Nat>) -> Nat:
  match es:
    case Nil{}:
      i
    case Con{S.Pr{+t, +d}, +r}:
      +v = Bool.or(Bool.not(Nat.is_eq(t, i)), S.mem(sn, d))
      +s = Bool.pick(List<&2, Nat>, v, sn, d <> sn)
      Bool.pick(Nat, Bool.or(v, Bool.not(S.ready(r, i, s))), pick(r, i, s), d)

# The path (newest first) back to i, put in walking order before acc.
def cut(rp: List<&2, Nat>, +i: Nat, +acc: List<&2, Nat>) -> List<&2, Nat>:
  match rp:
    case Nil{}:
      acc
    case Con{+h, t}:
      Bool.pick(List<&2, Nat>, Nat.is_eq(i, h), h <> acc, cut(t, i, h <> acc))

def walk(fuel: Nat, +es: List<&2, S.Pr>, +sn: List<&2, Nat>, +rp: List<&2, Nat>, +i: Nat, m: Bool) -> List<&2, Nat>:
  match fuel m:
    case 0n _:
      cut(rp, i, i <> Nil{})
    case 1n+f True{}:
      cut(rp, i, i <> Nil{})
    case 1n+f False{}:
      +j = pick(es, i, sn)
      walk(f, es, sn, i <> rp, j, S.mem(i <> rp, j))

def done(todo: List<&2, Nat>, +es: List<&2, S.Pr>, +sn: List<&2, Nat>) -> S.Answer:
  match todo:
    case Nil{}:
      S.Order{List.reverse.go(&2, Nat, sn, Nil{})}
    case Con{+h, +t}:
      S.Loop{walk(List.length(&2, Nat, h <> t), es, sn, Nil{}, h, False{})}

def kahn(fuel: Nat, +es: List<&2, S.Pr>, +todo: List<&2, Nat>, +sn: List<&2, Nat>, m: Maybe<&2, Nat>) -> S.Answer:
  match fuel m:
    case 0n _:
      done(todo, es, sn)
    case 1n+f None{}:
      done(todo, es, sn)
    case 1n+f Some{+x}:
      +t = del(todo, x)
      kahn(f, es, t, x <> sn, find(t, es, x <> sn))

def solve(n: Nat, +es: List<&2, S.Pr>) -> S.Answer:
  +t = List.range(n)
  kahn(List.length(&2, Nat, t), es, t, Nil{}, find(t, es, Nil{}))
