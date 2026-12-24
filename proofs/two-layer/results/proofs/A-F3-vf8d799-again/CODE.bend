import Base
import ./SPEC.bend as S

# Is this part ".."?
def dotdot(p: List<&2, Nat>) -> Bool:
  match p:
    case Nil{}:
      False{}
    case Con{a, Nil{}}:
      False{}
    case Con{a, Con{b, Nil{}}}:
      Bool.and(Nat.is_eq(a, 46n), Nat.is_eq(b, 46n))
    case Con{a, Con{b, Con{c, r}}}:
      False{}

# A rooted path never keeps a leading "..".
def strip(ps: List<&2, List<&2, Nat>>) -> List<&2, List<&2, Nat>>:
  match ps:
    case Nil{}:
      Nil{}
    case Con{+h, +t}:
      Bool.pick(List<&2, List<&2, Nat>>, dotdot(h), strip(t), Con{h, t})

# components(normalize(p)). A rooted path starts with an empty component.
def comps(rel: Bool, +tb: List<&2, S.Low>, p: List<&2, Nat>) -> List<&2, List<&2, Nat>>:
  match rel:
    case True{}:
      S.tidy(tb, p)
    case False{}:
      Con{Nil{}, S.folded(tb, strip(S.walk(S.split(p), Nil{})))}

def put(b: Bool, x: List<&2, List<&2, Nat>>, r: List<&2, List<&2, List<&2, Nat>>>) -> List<&2, List<&2, List<&2, Nat>>>:
  match b:
    case True{}:
      r
    case False{}:
      Con{x, r}

# Area::new: drop the blank paths, normalize the others.
def area(+tb: List<&2, S.Low>, +sp: List<&2, Nat>, ps: List<&2, List<&2, Nat>>) -> List<&2, List<&2, List<&2, Nat>>>:
  match ps:
    case Nil{}:
      Nil{}
    case Con{+h, t}:
      put(S.blank(sp, h), comps(S.relative(h), tb, h), area(tb, sp, t))

def same(x: List<&2, Nat>, y: List<&2, Nat>) -> Bool:
  match x y:
    case Nil{} Nil{}:
      True{}
    case Nil{} Con{b, t}:
      False{}
    case Con{a, s} Nil{}:
      False{}
    case Con{a, s} Con{b, t}:
      Bool.and(Nat.is_eq(a, b), same(s, t))

def starts(u: List<&2, List<&2, Nat>>, v: List<&2, List<&2, Nat>>) -> Bool:
  match u v:
    case Nil{} _:
      True{}
    case Con{x, s} Nil{}:
      False{}
    case Con{x, s} Con{y, t}:
      Bool.and(same(x, y), starts(s, t))

# The trie finds a stored path above or below the visited one.
def touch(+u: List<&2, List<&2, Nat>>, +v: List<&2, List<&2, Nat>>) -> Bool:
  Bool.or(starts(u, v), starts(v, u))

def hits(ys: List<&2, List<&2, List<&2, Nat>>>, +c: List<&2, List<&2, Nat>>) -> Bool:
  match ys:
    case Nil{}:
      False{}
    case Con{y, t}:
      Bool.or(touch(c, y), hits(t, c))

def meets(xs: List<&2, List<&2, List<&2, Nat>>>, +zs: List<&2, List<&2, List<&2, Nat>>>) -> Bool:
  match xs:
    case Nil{}:
      False{}
    case Con{x, t}:
      Bool.or(hits(zs, x), meets(t, zs))

def clash(+tb: List<&2, S.Low>, +sp: List<&2, Nat>, xs: List<&2, List<&2, Nat>>, ys: List<&2, List<&2, Nat>>) -> Bool:
  meets(area(tb, sp, xs), area(tb, sp, ys))
