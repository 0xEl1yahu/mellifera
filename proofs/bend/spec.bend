# The definitions the theorems are about. Compare these with the brief.
# Nothing here is run except by the proofs; code.bend shares only the types,
# `mem`, `memp`, `count` and `joined`.
import Base

# A pair of task numbers: (d, t) in E, or (i, j) in C.
type Pr is Data:
  Pr{a: Nat, b: Nat}

# How many times x occurs in xs.
def count(xs: List<&2, Nat>, +x: Nat) -> Nat:
  match xs:
    case Nil{}:
      0n
    case Con{h, t}:
      Nat.add(Bool.pick(Nat, Nat.is_eq(x, h), 1n, 0n), count(t, x))

# Is x in xs?
def mem(xs: List<&2, Nat>, +x: Nat) -> Bool:
  match xs:
    case Nil{}:
      False{}
    case Con{h, t}:
      Bool.or(Nat.is_eq(x, h), mem(t, x))

# Is the pair (a, b), in that order, in ps?
def memp(ps: List<&2, Pr>, +a: Nat, +b: Nat) -> Bool:
  match ps:
    case Nil{}:
      False{}
    case Con{Pr{x, y}, t}:
      Bool.or(Bool.and(Nat.is_eq(a, x), Nat.is_eq(b, y)), memp(t, a, b))

# The waves joined together.
def joined(ws: List<&2, List<&2, Nat>>) -> List<&2, Nat>:
  match ws:
    case Nil{}:
      Nil{}
    case Con{w, t}:
      List.append(&2, Nat, w, joined(t))

# Wave number k; the empty list when there is no wave k.
def nth(ws: List<&2, List<&2, Nat>>, k: Nat) -> List<&2, Nat>:
  match ws k:
    case Nil{} _:
      Nil{}
    case Con{w, t} 0n:
      w
    case Con{w, t} 1n+p:
      nth(t, p)

# The same readings as propositions.
def In(x: Nat, xs: List<&2, Nat>) -> Data:
  {mem(xs, x) == True{} : Bool}

def InP(a: Nat, b: Nat, ps: List<&2, Pr>) -> Data:
  {memp(ps, a, b) == True{} : Bool}

def Lt(a: Nat, b: Nat) -> Data:
  {Nat.is_lt(a, b) == True{} : Bool}

def Clash(i: Nat, j: Nat, cs: List<&2, Pr>) -> Type:
  InP(i, j, cs) | InP(j, i, cs)

# V1 exactly once. "Is a permutation" is said as "every number occurs equally
# often in both lists". List.range(n) is [0, ..., n-1].
def V1(n: Nat, ws: List<&2, List<&2, Nat>>) -> Type:
  @x: Nat -> {count(joined(ws), x) == count(List.range(n), x) : Nat}

# V2 order: for (d, t) in E there are a < b with d in wave a and t in wave b.
def V2(es: List<&2, Pr>, ws: List<&2, List<&2, Nat>>) -> Type:
  @d: Nat -> @t: Nat -> InP(d, t, es) ->
  Exists(Nat, a => Exists(Nat, b =>
    Lt(a, b) & (In(d, nth(ws, a)) & In(t, nth(ws, b)))))

# V3 apart: no wave k holds two different tasks that clash.
def V3(cs: List<&2, Pr>, ws: List<&2, List<&2, Nat>>) -> Type:
  @k: Nat -> @i: Nat -> @j: Nat ->
  In(i, nth(ws, k)) -> In(j, nth(ws, k)) -> {i != j : Nat} ->
  Clash(i, j, cs) -> Empty

# V4 no empty wave, for every k below the number of waves.
def V4(ws: List<&2, List<&2, Nat>>) -> Type:
  @k: Nat -> Lt(k, List.length(&2, List<&2, Nat>, ws)) ->
  {nth(ws, k) != Nil{} : List<&2, Nat>}

def Valid(n: Nat, es: List<&2, Pr>, cs: List<&2, Pr>, ws: List<&2, List<&2, Nat>>) -> Type:
  V1(n, ws) & (V2(es, ws) & (V3(cs, ws) & V4(ws)))

# Stuck: S is not empty, every task in S is below n, and every t in S has some
# (d, t) in E with d in S. A set is a list here; order and repeats don't matter.
def Stuck(n: Nat, es: List<&2, Pr>, s: List<&2, Nat>) -> Type:
  {s != Nil{} : List<&2, Nat>} &
  ((@t: Nat -> In(t, s) -> Lt(t, n)) &
   (@t: Nat -> In(t, s) -> Exists(Nat, d => InP(d, t, es) & In(d, s))))

# For T6. t was due in wave j: everything it depends on is in an earlier wave.
def Due(t: Nat, j: Nat, es: List<&2, Pr>, ws: List<&2, List<&2, Nat>>) -> Type:
  @d: Nat -> InP(d, t, es) -> Exists(Nat, a => Lt(a, j) & In(d, nth(ws, a)))

# u comes before t in ps: ps is some xs, then u, then some ys holding t.
def Ahead(u: Nat, t: Nat, ps: List<&2, Nat>) -> Type:
  Exists(List<&2, Nat>, xs => Exists(List<&2, Nat>, ys =>
    {ps == List.append(&2, Nat, xs, u <> ys) : List<&2, Nat>} & In(t, ys)))

# T6 no pointless waiting: if t is in wave k and was already due in an earlier
# wave j, then t clashes with a task u of wave j that comes before t in P.
def NoWaste(es: List<&2, Pr>, cs: List<&2, Pr>, ps: List<&2, Nat>, ws: List<&2, List<&2, Nat>>) -> Type:
  @t: Nat -> @k: Nat -> @j: Nat -> In(t, nth(ws, k)) -> Lt(j, k) -> Due(t, j, es, ws) ->
  Exists(Nat, u => In(u, nth(ws, j)) & (Clash(t, u, cs) & Ahead(u, t, ps)))
