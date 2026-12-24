# What the F2 rules in rules.md mean. Tasks are numbered from 0 by their place in the file.
import Base

# Pr{t, d}: task t depends on task d.
type Pr is Data:
  Pr{t: Nat, d: Nat}

# Accepted, with an order; or refused, naming a loop.
type Answer is Data:
  Order{xs: List<&2, Nat>}
  Loop{xs: List<&2, Nat>}

def mem(xs: List<&2, Nat>, +x: Nat) -> Bool:
  match xs:
    case Nil{}:
      False{}
    case Con{h, t}:
      Bool.or(Nat.is_eq(x, h), mem(t, x))

def linked(es: List<&2, Pr>, +t: Nat, +d: Nat) -> Bool:
  match es:
    case Nil{}:
      False{}
    case Con{Pr{a, b}, r}:
      Bool.or(Bool.and(Nat.is_eq(t, a), Nat.is_eq(d, b)), linked(r, t, d))

# Each task in xs depends on the one after it.
def chain(+es: List<&2, Pr>, xs: List<&2, Nat>) -> Bool:
  match xs:
    case Con{+a, Con{+b, r}}:
      Bool.and(linked(es, a, b), chain(es, b <> r))
    case _:
      True{}

def distinct(xs: List<&2, Nat>) -> Bool:
  match xs:
    case Nil{}:
      True{}
    case Con{h, +t}:
      Bool.and(Bool.not(mem(t, h)), distinct(t))

def ends(xs: List<&2, Nat>, +x: Nat) -> Bool:
  match xs:
    case Nil{}:
      False{}
    case Con{h, Nil{}}:
      Nat.is_eq(h, x)
    case Con{_, Con{b, r}}:
      ends(b <> r, x)

# R2: a real loop. It has a link, ends where it began, and repeats nothing else.
def loop(+es: List<&2, Pr>, xs: List<&2, Nat>) -> Bool:
  match xs:
    case Nil{}:
      False{}
    case Con{+h, +t}:
      Bool.and(ends(t, h), Bool.and(distinct(t), chain(es, h <> t)))

# Every number in ns is in xs.
def holds(ns: List<&2, Nat>, +xs: List<&2, Nat>) -> Bool:
  match ns:
    case Nil{}:
      True{}
    case Con{h, t}:
      Bool.and(mem(xs, h), holds(t, xs))

# Everything h depends on is in seen.
def ready(es: List<&2, Pr>, +h: Nat, +seen: List<&2, Nat>) -> Bool:
  match es:
    case Nil{}:
      True{}
    case Con{Pr{t, d}, r}:
      Bool.and(Bool.or(Bool.not(Nat.is_eq(t, h)), mem(seen, d)), ready(r, h, seen))

def sorted(+es: List<&2, Pr>, xs: List<&2, Nat>, +seen: List<&2, Nat>) -> Bool:
  match xs:
    case Nil{}:
      True{}
    case Con{+h, t}:
      Bool.and(ready(es, h, seen), sorted(es, t, h <> seen))

# R4: n entries holding all of 0..n-1, so each exactly once; dependencies first.
def order(+n: Nat, +es: List<&2, Pr>, +xs: List<&2, Nat>) -> Bool:
  Bool.and(Nat.is_eq(List.length(&2, Nat, xs), n), Bool.and(holds(List.range(n), xs), sorted(es, xs, Nil{})))

# R1 to R4 together.
def Good(n: Nat, +es: List<&2, Pr>, a: Answer) -> Type:
  match a:
    case Order{xs}:
      {order(n, es, xs) == True{} : Bool} & (@p: List<&2, Nat> -> {loop(es, p) == True{} : Bool} -> Empty)
    case Loop{xs}:
      {loop(es, xs) == True{} : Bool}

# Links join tasks that exist.
def fits(es: List<&2, Pr>, +n: Nat) -> Bool:
  match es:
    case Nil{}:
      True{}
    case Con{Pr{t, d}, r}:
      Bool.and(Bool.and(Nat.is_lt(t, n), Nat.is_lt(d, n)), fits(r, n))
