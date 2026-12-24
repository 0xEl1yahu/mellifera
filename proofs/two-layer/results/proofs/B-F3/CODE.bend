import Base
import ./SPEC.bend as S

# A path made ready: whether it counts, and the folders it names.
type Item is Data:
  Item{ok: Bool, at: List<&2, List<&2, Nat>>}

def eqn(a: Nat, b: Nat) -> Bool:
  match a b:
    case 0n 0n:
      True{}
    case 0n 1n+q:
      False{}
    case 1n+p 0n:
      False{}
    case 1n+p 1n+q:
      eqn(p, q)

def eql(a: List<&2, Nat>, b: List<&2, Nat>) -> Bool:
  match a b:
    case Nil{} Nil{}:
      True{}
    case Nil{} Con{i, u}:
      False{}
    case Con{x, t} Nil{}:
      False{}
    case Con{x, t} Con{i, u}:
      Bool.and(eqn(x, i), eql(t, u))

# The first list of folders begins the second.
def pre(x: List<&2, List<&2, Nat>>, y: List<&2, List<&2, Nat>>) -> Bool:
  match x y:
    case Nil{} _:
      True{}
    case Con{p, t} Nil{}:
      False{}
    case Con{p, t} Con{q, u}:
      Bool.and(eql(p, q), pre(t, u))

def touch(+a: List<&2, List<&2, Nat>>, +b: List<&2, List<&2, Nat>>) -> Bool:
  Bool.or(pre(a, b), pre(b, a))

def item(+tb: List<&2, S.Low>, +sp: List<&2, Nat>, +x: List<&2, Nat>) -> Item:
  Item{Bool.not(S.blank(sp, x)), S.tidy(tb, x)}

def items(+tb: List<&2, S.Low>, +sp: List<&2, Nat>, xs: List<&2, List<&2, Nat>>) -> List<&2, Item>:
  match xs:
    case Nil{}:
      Nil{}
    case Con{x, t}:
      Con{item(tb, sp, x), items(tb, sp, t)}

def hit(a: Item, b: Item) -> Bool:
  match a b:
    case Item{o, +u} Item{q, +v}:
      Bool.and(o, Bool.and(q, touch(u, v)))

def one(+a: Item, bs: List<&2, Item>) -> Bool:
  match bs:
    case Nil{}:
      False{}
    case Con{b, t}:
      Bool.or(hit(a, b), one(a, t))

def many(as: List<&2, Item>, +bs: List<&2, Item>) -> Bool:
  match as:
    case Nil{}:
      False{}
    case Con{a, t}:
      Bool.or(one(a, bs), many(t, bs))

def clash(+tb: List<&2, S.Low>, +sp: List<&2, Nat>, xs: List<&2, List<&2, Nat>>, ys: List<&2, List<&2, Nat>>) -> Bool:
  many(items(tb, sp, xs), items(tb, sp, ys))
