# What the F3 rules in rules.md mean. A path is its list of character codes.
import Base

# In the lowercase table, Low{c, l}: c becomes l.
type Low is Data:
  Low{c: Nat, l: Nat}

def lower(tb: List<&2, Low>, +c: Nat) -> Nat:
  match tb:
    case Nil{}:
      c
    case Con{Low{a, l}, r}:
      Bool.pick(Nat, Nat.is_eq(a, c), l, lower(r, c))

def fold(+tb: List<&2, Low>, p: List<&2, Nat>) -> List<&2, Nat>:
  match p:
    case Nil{}:
      Nil{}
    case Con{h, t}:
      lower(tb, h) <> fold(tb, t)

def add(slash: Bool, c: Nat, got: List<&2, List<&2, Nat>>) -> List<&2, List<&2, Nat>>:
  match slash got:
    case True{} got:
      Nil{} <> got
    case False{} Nil{}:
      [[c]]
    case False{} Con{h, t}:
      (c <> h) <> t

# The parts between slashes (47).
def split(p: List<&2, Nat>) -> List<&2, List<&2, Nat>>:
  match p:
    case Nil{}:
      [[]]
    case Con{+h, t}:
      add(Nat.is_eq(h, 47n), h, split(t))

# What a part asks for: 46 is a dot.
type Step is Data:
  Skip{}
  Up{}
  Down{name: List<&2, Nat>}

def step.two(dots: Bool, p: List<&2, Nat>) -> Step:
  match dots:
    case True{}:
      Up{}
    case False{}:
      Down{p}

def step.one(dot: Bool, p: List<&2, Nat>) -> Step:
  match dot:
    case True{}:
      Skip{}
    case False{}:
      Down{p}

def step(p: List<&2, Nat>) -> Step:
  match p:
    case Nil{}:
      Skip{}
    case Con{+a, Nil{}}:
      step.one(Nat.is_eq(a, 46n), [a])
    case Con{+a, Con{+b, Nil{}}}:
      step.two(Bool.and(Nat.is_eq(a, 46n), Nat.is_eq(b, 46n)), [a, b])
    case Con{a, Con{b, Con{c, r}}}:
      Down{a <> b <> c <> r}

def up(top: Step, h: List<&2, Nat>, t: List<&2, List<&2, Nat>>) -> List<&2, List<&2, Nat>>:
  match top:
    case Up{}:
      [46n, 46n] <> h <> t
    case _:
      t

def next(s: Step, at: List<&2, List<&2, Nat>>) -> List<&2, List<&2, Nat>>:
  match s at:
    case Skip{} at:
      at
    case Down{n} at:
      n <> at
    case Up{} Nil{}:
      [[46n, 46n]]
    case Up{} Con{+h, t}:
      up(step(h), h, t)

# Follow the parts in order, keeping the folders entered so far, innermost first.
def walk(ps: List<&2, List<&2, Nat>>, at: List<&2, List<&2, Nat>>) -> List<&2, List<&2, Nat>>:
  match ps:
    case Nil{}:
      List.reverse(&2, List<&2, Nat>, at)
    case Con{p, r}:
      walk(r, next(step(p), at))

def folded(+tb: List<&2, Low>, ps: List<&2, List<&2, Nat>>) -> List<&2, List<&2, Nat>>:
  match ps:
    case Nil{}:
      Nil{}
    case Con{h, t}:
      fold(tb, h) <> folded(tb, t)

# R2 and R3: the folders a path names, tidied and in lower case. "." names none.
def tidy(+tb: List<&2, Low>, p: List<&2, Nat>) -> List<&2, List<&2, Nat>>:
  folded(tb, walk(split(p), Nil{}))

def isin(xs: List<&2, Nat>, +x: Nat) -> Bool:
  match xs:
    case Nil{}:
      False{}
    case Con{h, t}:
      Bool.or(Nat.is_eq(x, h), isin(t, x))

# R5: only spaces, or nothing at all.
def blank(+sp: List<&2, Nat>, p: List<&2, Nat>) -> Bool:
  match p:
    case Nil{}:
      True{}
    case Con{h, t}:
      Bool.and(isin(sp, h), blank(sp, t))

# R1, one way round: x is y, or a folder holding y.
def Covers(x: List<&2, List<&2, Nat>>, y: List<&2, List<&2, Nat>>) -> Type:
  Exists(List<&2, List<&2, Nat>>, r => {y == List.append(&2, List<&2, Nat>, x, r) : List<&2, List<&2, Nat>>})

def In(p: List<&2, Nat>, ps: List<&2, List<&2, Nat>>) -> Type:
  Exists(List<&2, List<&2, Nat>>, a => Exists(List<&2, List<&2, Nat>>, b =>
    {ps == List.append(&2, List<&2, Nat>, a, p <> b) : List<&2, List<&2, Nat>>}))

def Real(p: List<&2, Nat>, ps: List<&2, List<&2, Nat>>, sp: List<&2, Nat>) -> Type:
  In(p, ps) & {blank(sp, p) == False{} : Bool}

# R1 to R6 together: some path of one area covers some path of the other.
def Clash(tb: List<&2, Low>, sp: List<&2, Nat>, xs: List<&2, List<&2, Nat>>, ys: List<&2, List<&2, Nat>>) -> Type:
  Exists(List<&2, Nat>, x => Exists(List<&2, Nat>, y =>
    Real(x, xs, sp) & (Real(y, ys, sp) & (Covers(tidy(tb, x), tidy(tb, y)) | Covers(tidy(tb, y), tidy(tb, x))))))

# rules.md covers relative paths only: none may start with a slash (47).
def relative(p: List<&2, Nat>) -> Bool:
  match p:
    case Nil{}:
      True{}
    case Con{h, t}:
      Bool.not(Nat.is_eq(h, 47n))

def relatives(ps: List<&2, List<&2, Nat>>) -> Bool:
  match ps:
    case Nil{}:
      True{}
    case Con{h, t}:
      Bool.and(relative(h), relatives(t))

def mark(+c: Nat) -> Bool:
  Bool.or(Nat.is_eq(c, 46n), Nat.is_eq(c, 47n))

# Like Go's table, this one changes no dot or slash, and makes none.
def plain(tb: List<&2, Low>) -> Bool:
  match tb:
    case Nil{}:
      True{}
    case Con{Low{c, l}, r}:
      Bool.and(Bool.not(Bool.or(mark(c), mark(l))), plain(r))
