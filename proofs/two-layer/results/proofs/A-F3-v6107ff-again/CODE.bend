import Base
import ./SPEC.bend as S

# A cleaned path is kept as its list of components rather than as joined text.
# "." is no components, and a rooted path has an empty first component,
# which is what `components` gives in the Rust.
# The index is kept as the list of component paths instead of a tree of nodes.

# ".." with no part to remove.
def bare(rooted: Bool) -> List<&2, List<&2, Nat>>:
  match rooted:
    case True{}:
      Nil{}
    case False{}:
      [[46n, 46n]]

# ".." after the part h; top says what h is.
def pop(top: S.Step, rooted: Bool, h: List<&2, Nat>, t: List<&2, List<&2, Nat>>) -> List<&2, List<&2, Nat>>:
  match top rooted:
    case S.Up{} True{}:
      h <> t
    case S.Up{} False{}:
      [46n, 46n] <> h <> t
    case _ _:
      t

def enter(s: S.Step, rooted: Bool, at: List<&2, List<&2, Nat>>) -> List<&2, List<&2, Nat>>:
  match s at:
    case S.Skip{} at:
      at
    case S.Down{n} at:
      n <> at
    case S.Up{} Nil{}:
      bare(rooted)
    case S.Up{} Con{+h, t}:
      pop(S.step(h), rooted, h, t)

# The loop of `clean`; the parts are stacked last first.
def clean(ps: List<&2, List<&2, Nat>>, +rooted: Bool, at: List<&2, List<&2, Nat>>) -> List<&2, List<&2, Nat>>:
  match ps:
    case Nil{}:
      List.reverse(&2, List<&2, Nat>, at)
    case Con{p, r}:
      clean(r, rooted, enter(S.step(p), rooted, at))

def comps.at(rel: Bool, +tb: List<&2, S.Low>, ps: List<&2, List<&2, Nat>>) -> List<&2, List<&2, Nat>>:
  match rel:
    case True{}:
      S.folded(tb, clean(ps, False{}, Nil{}))
    case False{}:
      Nil{} <> S.folded(tb, clean(ps, True{}, Nil{}))

# components(normalize(p))
def comps(+tb: List<&2, S.Low>, +p: List<&2, Nat>) -> List<&2, List<&2, Nat>>:
  comps.at(S.relative(p), tb, S.split(p))

def keep(blank: Bool, c: List<&2, List<&2, Nat>>, r: List<&2, List<&2, List<&2, Nat>>>) -> List<&2, List<&2, List<&2, Nat>>>:
  match blank:
    case True{}:
      r
    case False{}:
      c <> r

# Area::new
def area(+tb: List<&2, S.Low>, +sp: List<&2, Nat>, ps: List<&2, List<&2, Nat>>) -> List<&2, List<&2, List<&2, Nat>>>:
  match ps:
    case Nil{}:
      Nil{}
    case Con{+h, t}:
      keep(S.blank(sp, h), comps(tb, h), area(tb, sp, t))

def same(a: List<&2, Nat>, b: List<&2, Nat>) -> Bool:
  match a b:
    case Nil{} Nil{}:
      True{}
    case Nil{} Con{y, s}:
      False{}
    case Con{x, r} Nil{}:
      False{}
    case Con{x, r} Con{y, s}:
      Bool.and(Nat.is_eq(x, y), same(r, s))

# x is y, or a folder above y.
def under(x: List<&2, List<&2, Nat>>, y: List<&2, List<&2, Nat>>) -> Bool:
  match x y:
    case Nil{} _:
      True{}
    case Con{a, r} Nil{}:
      False{}
    case Con{a, r} Con{b, s}:
      Bool.and(same(a, b), under(r, s))

# A walk along y meets x on the way down, or finds x below its end.
def touch(+x: List<&2, List<&2, Nat>>, +y: List<&2, List<&2, Nat>>) -> Bool:
  Bool.or(under(x, y), under(y, x))

# AreaIndex::visit, with a hit that always answers true
def visit(ix: List<&2, List<&2, List<&2, Nat>>>, +y: List<&2, List<&2, Nat>>) -> Bool:
  match ix:
    case Nil{}:
      False{}
    case Con{x, r}:
      Bool.or(touch(x, y), visit(r, y))

# AreaIndex::conflicts
def conflicts(+ix: List<&2, List<&2, List<&2, Nat>>>, js: List<&2, List<&2, List<&2, Nat>>>) -> Bool:
  match js:
    case Nil{}:
      False{}
    case Con{j, r}:
      Bool.or(visit(ix, j), conflicts(ix, r))

def clash(+tb: List<&2, S.Low>, +sp: List<&2, Nat>, xs: List<&2, List<&2, Nat>>, ys: List<&2, List<&2, Nat>>) -> Bool:
  conflicts(area(tb, sp, xs), area(tb, sp, ys))
