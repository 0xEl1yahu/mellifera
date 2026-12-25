import Base
import ./SPEC.bend as S

# First task of rest whose dependencies are all placed.
def find(rest: List<&2, Nat>, +es: List<&2, S.Pr>, +seen: List<&2, Nat>) -> Maybe<&2, Nat>:
  match rest:
    case Nil{}:
      None{}
    case Con{+h, t}:
      Bool.pick(Maybe<&2, Nat>, S.ready(es, h, seen), Some{h}, find(t, es, seen))

def rem(xs: List<&2, Nat>, +x: Nat) -> List<&2, Nat>:
  match xs:
    case Nil{}:
      Nil{}
    case Con{+h, +t}:
      Bool.pick(List<&2, Nat>, Nat.is_eq(x, h), t, h <> rem(t, x))

# First unplaced dependency of i.
def nxt(es: List<&2, S.Pr>, +i: Nat, +seen: List<&2, Nat>) -> Nat:
  match es:
    case Nil{}:
      i
    case Con{S.Pr{+a, +b}, r}:
      Bool.pick(Nat, Bool.or(Bool.not(Nat.is_eq(a, i)), S.mem(seen, b)), nxt(r, i, seen), b)

# The first k tasks of the walk from i.
def trace(k: Nat, +i: Nat, +es: List<&2, S.Pr>, +seen: List<&2, Nat>) -> List<&2, Nat>:
  match k:
    case 0n:
      Nil{}
    case 1n+p:
      i <> trace(p, nxt(es, i, seen), es, seen)

def until(xs: List<&2, Nat>, +x: Nat) -> List<&2, Nat>:
  match xs:
    case Nil{}:
      Nil{}
    case Con{+h, t}:
      h <> Bool.pick(List<&2, Nat>, Nat.is_eq(h, x), Nil{}, until(t, x))

# Drops the part of the walk before the loop.
def cut(xs: List<&2, Nat>) -> List<&2, Nat>:
  match xs:
    case Nil{}:
      Nil{}
    case Con{+h, +t}:
      Bool.pick(List<&2, Nat>, S.distinct(t), h <> until(t, h), cut(t))

# The shortest walk that repeats a task.
def grow(+f: Nat, +m: Nat, +i: Nat, +es: List<&2, S.Pr>, +seen: List<&2, Nat>) -> List<&2, Nat>:
  match f:
    case 0n:
      trace(1n+m, i, es, seen)
    case 1n+p:
      Bool.pick(List<&2, Nat>, S.distinct(trace(Nat.sub(m, p), i, es, seen)), grow(p, m, i, es, seen), trace(Nat.sub(m, p), i, es, seen))

def loopy(rest: List<&2, Nat>, +k: Nat, +es: List<&2, S.Pr>, +seen: List<&2, Nat>) -> S.Answer:
  match rest:
    case Nil{}:
      S.Loop{Nil{}}
    case Con{h, t}:
      S.Loop{cut(grow(k, k, h, es, seen))}

def go(fuel: Nat, m: Maybe<&2, Nat>, +es: List<&2, S.Pr>, +rest: List<&2, Nat>, +seen: List<&2, Nat>) -> S.Answer:
  match fuel m:
    case 0n _:
      S.Order{List.reverse.go(&2, Nat, seen, Nil{})}
    case 1n+p None{}:
      loopy(rest, 1n+p, es, seen)
    case 1n+p Some{+x}:
      go(p, find(rem(rest, x), es, x <> seen), es, rem(rest, x), x <> seen)

def solve(+n: Nat, +es: List<&2, S.Pr>) -> S.Answer:
  go(n, find(List.range(n), es, Nil{}), es, List.range(n), Nil{})
