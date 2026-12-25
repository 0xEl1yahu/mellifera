import Base
import ./SPEC.bend as S
import ./CODE.bend as C
import ./LAWS.bend as L

def T(b: Bool) -> Type:
  {b == True{} : Bool}

def F(b: Bool) -> Type:
  {b == False{} : Bool}

def SelT(-A: Type, b: Bool) -> Type:
  match b:
    case False{}:
      Unit
    case True{}:
      A

def SelF(-A: Type, b: Bool) -> Type:
  match b:
    case False{}:
      A
    case True{}:
      Unit

def SelN(-A: Type, n: Nat) -> Type:
  match n:
    case 0n:
      Unit
    case 1n+p:
      A

def SelM(-A: Type, m: Maybe<&2, Nat>) -> Type:
  match m:
    case None{}:
      A
    case Some{x}:
      Unit

def bad(-A: Type, e: {False{} == True{} : Bool}) -> A:
  %e : SelT(A, _)
  Unit{}

def bad2(-A: Type, e: {True{} == False{} : Bool}) -> A:
  %e : SelF(A, _)
  Unit{}

def badn(-A: Type, -k: Nat, e: {0n == 1n+k : Nat}) -> A:
  %e : SelN(A, _)
  Unit{}

def badm(-A: Type, -x: Nat, e: {Some{x} == None{} : Maybe<&2, Nat>}) -> A:
  %e : SelM(A, _)
  Unit{}

# Opens a pair.
def un(-A: Type, -B: Type, -G: Type, p: A & B, k: A -> B -> G) -> G:
  (a, b) = p
  k(a, b)

def dp(-A: Type, -a: A, -b: A, e: {a == b : A}) -> {a == b : A} & {a == b : A}:
  %e : {a == _ : A} & {a == _ : A}
  ({==}, {==})

def dup(-A: Type, -a: A, -b: A, -G: Type, e: {a == b : A}, k: {a == b : A} -> {a == b : A} -> G) -> G:
  un({a == b : A}, {a == b : A}, G, dp(A, a, b, e), k)

def dt(-b: Bool, -G: Type, e: T(b), k: T(b) -> T(b) -> G) -> G:
  dup(Bool, b, True{}, G, e, k)

def df(-b: Bool, -G: Type, e: F(b), k: F(b) -> F(b) -> G) -> G:
  dup(Bool, b, False{}, G, e, k)

# Booleans
def sp(a: Bool, -b: Bool, -G: Type, e: T(Bool.and(a, b)), k: T(a) -> T(b) -> G) -> G:
  match a:
    case False{}:
      bad(G, e)
    case True{}:
      k({==}, e)

def both(a: Bool, -b: Bool, p: T(a), q: T(b)) -> T(Bool.and(a, b)):
  match a:
    case False{}:
      p
    case True{}:
      q

def orl(a: Bool, -b: Bool, e: T(a)) -> T(Bool.or(a, b)):
  match a:
    case False{}:
      bad(T(b), e)
    case True{}:
      {==}

def orr(a: Bool, -b: Bool, e: T(b)) -> T(Bool.or(a, b)):
  match a:
    case False{}:
      e
    case True{}:
      {==}

def orf(a: Bool, e: T(Bool.or(a, False{}))) -> T(a):
  match a:
    case False{}:
      e
    case True{}:
      {==}

def orn(a: Bool, -b: Bool, q: F(a), e: T(Bool.or(a, b))) -> T(b):
  match a:
    case False{}:
      e
    case True{}:
      bad2(T(b), q)

def ore(a: Bool, -b: Bool, -G: Type, e: T(Bool.or(a, b)), k: T(a) -> G, l: T(b) -> G) -> G:
  match a:
    case False{}:
      l(e)
    case True{}:
      k({==})

def nor(a: Bool, -b: Bool, -G: Type, e: F(Bool.or(a, b)), k: F(a) -> F(b) -> G) -> G:
  match a:
    case False{}:
      k({==}, e)
    case True{}:
      bad2(G, e)

def notf(b: Bool, e: T(Bool.not(b))) -> F(b):
  match b:
    case False{}:
      {==}
    case True{}:
      bad(F(True{}), e)

def fnot(b: Bool, e: F(b)) -> T(Bool.not(b)):
  match b:
    case False{}:
      {==}
    case True{}:
      bad2(T(False{}), e)

def nn(c: Bool, -m: Bool, e: T(c), r: T(Bool.or(Bool.not(c), m))) -> T(m):
  match c:
    case False{}:
      bad(T(m), e)
    case True{}:
      r

def inv(p: Bool, q: Bool, -u: Bool, -G: Type, l: T(Bool.or(Bool.and(p, q), u)), k: T(p) -> T(q) -> G, j: T(u) -> G) -> G:
  match p q:
    case False{} False{}:
      j(l)
    case False{} True{}:
      j(l)
    case True{} False{}:
      j(l)
    case True{} True{}:
      k({==}, {==})

def or3(a: Bool, b: Bool, -m: Bool, e: T(Bool.or(a, b))) -> T(Bool.or(b, Bool.or(a, m))):
  match a b:
    case False{} False{}:
      bad(T(m), e)
    case False{} True{}:
      {==}
    case True{} False{}:
      {==}
    case True{} True{}:
      {==}

def sh(a: Bool, b: Bool, -c: Bool, e: T(Bool.or(Bool.or(a, b), c))) -> T(Bool.or(b, Bool.or(a, c))):
  match a b:
    case False{} False{}:
      e
    case False{} True{}:
      {==}
    case True{} False{}:
      {==}
    case True{} True{}:
      {==}

# Numbers
def eqr(a: Nat) -> T(Nat.is_eq(a, a)):
  match a:
    case 0n:
      {==}
    case 1n+p:
      eqr(p)

def eqt(+a: Nat, +b: Nat, e: T(Nat.is_eq(a, b))) -> {a == b : Nat}:
  match a b:
    case 0n 0n:
      {==}
    case 0n 1n+q:
      bad({0n == 1n+q : Nat}, e)
    case 1n+p 0n:
      bad({1n+p == 0n : Nat}, e)
    case 1n+p 1n+q:
      %eqt(p, q, e) : {1n+p == 1n+_ : Nat}
      {==}

def eqs(a: Nat, b: Nat, e: F(Nat.is_eq(a, b))) -> F(Nat.is_eq(b, a)):
  match a b:
    case 0n 0n:
      e
    case 0n 1n+q:
      {==}
    case 1n+p 0n:
      {==}
    case 1n+p 1n+q:
      eqs(p, q, e)

def teq(+a: Nat, -b: Nat, e: {a == b : Nat}) -> T(Nat.is_eq(a, b)):
  %e : T(Nat.is_eq(a, _))
  eqr(a)

def tr(-P: Nat -> Type, +a: Nat, +b: Nat, e: T(Nat.is_eq(a, b)), p: P(b)) -> P(a):
  %Equal.sym(Nat, a, b, eqt(a, b, e)) : P(_)
  p

def trs(-P: Nat -> Type, +a: Nat, +b: Nat, e: T(Nat.is_eq(a, b)), p: P(a)) -> P(b):
  %eqt(a, b, e) : P(_)
  p

def pred(n: Nat) -> Nat:
  match n:
    case 0n:
      0n
    case 1n+p:
      p

def prd(-a: Nat, -b: Nat, -c: Nat, p: {a == 1n+b : Nat}, q: {a == 1n+c : Nat}) -> {b == c : Nat}:
  Equal.cong(Nat, Nat, z => pred(z), 1n+b, 1n+c, Equal.trans(Nat, 1n+b, a, 1n+c, Equal.sym(Nat, a, 1n+b, p), q))

def lt0(y: Nat, e: T(Nat.is_lt(y, 0n))) -> T(False{}):
  match y:
    case 0n:
      e
    case 1n+p:
      e

def lts(x: Nat, p: Nat, e: T(Nat.is_lt(x, 1n+p))) -> T(Bool.or(Nat.is_eq(x, p), Nat.is_lt(x, p))):
  match x p:
    case 0n 0n:
      {==}
    case 0n 1n+q:
      {==}
    case 1n+y 0n:
      lt0(y, e)
    case 1n+y 1n+q:
      lts(y, q, e)

def az(n: Nat) -> {Nat.add(n, 0n) == n : Nat}:
  match n:
    case 0n:
      {==}
    case 1n+p:
      %az(p) : {1n+Nat.add(p, 0n) == 1n+_ : Nat}
      {==}

def ads(p: Nat, +k: Nat) -> {Nat.add(p, 1n+k) == 1n+Nat.add(p, k) : Nat}:
  match p:
    case 0n:
      {==}
    case 1n+q:
      %ads(q, k) : {1n+Nat.add(q, 1n+k) == 1n+_ : Nat}
      {==}

# Ranges
def len(xs: List<&2, Nat>) -> Nat:
  List.length(&2, Nat, xs)

def rl(+n: Nat, +acc: List<&2, Nat>) -> {len(List.range.go(n, acc)) == Nat.add(n, len(acc)) : Nat}:
  match n:
    case 0n:
      {==}
    case 1n+p:
      Equal.trans(Nat, len(List.range.go(p, p <> acc)), Nat.add(p, 1n+len(acc)), 1n+Nat.add(p, len(acc)), rl(p, p <> acc), ads(p, len(acc)))

def rng0(x: Nat, -b: Bool, e: T(Bool.or(Nat.is_lt(x, 0n), b))) -> T(b):
  match x:
    case 0n:
      e
    case 1n+p:
      e

def rng(+n: Nat, +acc: List<&2, Nat>, +x: Nat, e: T(Bool.or(Nat.is_lt(x, n), S.mem(acc, x)))) -> T(S.mem(List.range.go(n, acc), x)):
  match n:
    case 0n:
      rng0(x, S.mem(acc, x), e)
    case 1n+p:
      rng(p, p <> acc, x, ore(Nat.is_lt(x, 1n+p), S.mem(acc, x), T(Bool.or(Nat.is_lt(x, p), Bool.or(Nat.is_eq(x, p), S.mem(acc, x)))), e, z => or3(Nat.is_eq(x, p), Nat.is_lt(x, p), S.mem(acc, x), lts(x, p, z)), z => orr(Nat.is_lt(x, p), Bool.or(Nat.is_eq(x, p), S.mem(acc, x)), orr(Nat.is_eq(x, p), S.mem(acc, x), z))))

def inr(+n: Nat, +x: Nat, e: T(Nat.is_lt(x, n))) -> T(S.mem(List.range(n), x)):
  rng(n, Nil{}, x, orl(Nat.is_lt(x, n), False{}, e))

# Removal
def dl(b: Bool, +h: Nat, +t: List<&2, Nat>, +x: Nat, m: T(Bool.or(b, S.mem(t, x))), ih: T(S.mem(t, x)) -> {len(t) == 1n+len(C.del(t, x)) : Nat}) -> {1n+len(t) == 1n+len(Bool.pick(List<&2, Nat>, b, t, h <> C.del(t, x))) : Nat}:
  match b:
    case False{}:
      %ih(m) : {1n+len(t) == 1n+_ : Nat}
      {==}
    case True{}:
      {==}

def del_len(+xs: List<&2, Nat>, +x: Nat, m: T(S.mem(xs, x))) -> {len(xs) == 1n+len(C.del(xs, x)) : Nat}:
  match xs:
    case Nil{}:
      bad({0n == 1n : Nat}, m)
    case Con{h, t}:
      dl(Nat.is_eq(x, h), h, t, x, m, z => del_len(t, x, z))

def orsw(a: Bool, c: Bool, -u: Bool, -r: Bool, m: T(Bool.or(c, u)), ih: T(u) -> T(Bool.or(a, r))) -> T(Bool.or(a, Bool.or(c, r))):
  match a c:
    case False{} False{}:
      ih(m)
    case False{} True{}:
      {==}
    case True{} False{}:
      {==}
    case True{} True{}:
      {==}

def dm(b: Bool, +h: Nat, +t: List<&2, Nat>, +x: Nat, +y: Nat, eb: {Nat.is_eq(x, h) == b : Bool}, m: T(Bool.or(Nat.is_eq(y, h), S.mem(t, y))), ih: T(S.mem(t, y)) -> T(Bool.or(Nat.is_eq(y, x), S.mem(C.del(t, x), y)))) -> T(Bool.or(Nat.is_eq(y, x), S.mem(Bool.pick(List<&2, Nat>, b, t, h <> C.del(t, x)), y))):
  match b:
    case False{}:
      orsw(Nat.is_eq(y, x), Nat.is_eq(y, h), S.mem(t, y), S.mem(C.del(t, x), y), m, ih)
    case True{}:
      tr(z => T(Bool.or(Nat.is_eq(y, z), S.mem(t, y))), x, h, eb, m)

def del_mem(+xs: List<&2, Nat>, +x: Nat, +y: Nat, m: T(S.mem(xs, y))) -> T(Bool.or(Nat.is_eq(y, x), S.mem(C.del(xs, x), y))):
  match xs:
    case Nil{}:
      bad(T(Bool.or(Nat.is_eq(y, x), False{})), m)
    case Con{h, t}:
      dm(Nat.is_eq(x, h), h, t, x, y, {==}, m, z => del_mem(t, x, y, z))

# Coverage: every number in ns is in s or in t.
def at(+s: List<&2, Nat>, +t: List<&2, Nat>, +h: Nat) -> Bool:
  Bool.or(S.mem(s, h), S.mem(t, h))

def cov(ns: List<&2, Nat>, +s: List<&2, Nat>, +t: List<&2, Nat>) -> Bool:
  match ns:
    case Nil{}:
      True{}
    case Con{+h, r}:
      Bool.and(at(s, t, h), cov(r, s, t))

def pt(a: Bool, c: Bool, -u: Bool, -r: Bool, e: T(Bool.or(a, u)), k: T(u) -> T(Bool.or(c, r))) -> T(Bool.or(Bool.or(c, a), r)):
  match a c:
    case False{} False{}:
      k(e)
    case False{} True{}:
      {==}
    case True{} False{}:
      {==}
    case True{} True{}:
      {==}

def cstep(+ns: List<&2, Nat>, +s: List<&2, Nat>, +t: List<&2, Nat>, +x: Nat, e: T(cov(ns, s, t))) -> T(cov(ns, x <> s, C.del(t, x))):
  match ns:
    case Nil{}:
      {==}
    case Con{h, r}:
      sp(at(s, t, h), cov(r, s, t), T(cov(h <> r, x <> s, C.del(t, x))), e, e1 => e2 => both(at(x <> s, C.del(t, x), h), cov(r, x <> s, C.del(t, x)), pt(S.mem(s, h), Nat.is_eq(h, x), S.mem(t, h), S.mem(C.del(t, x), h), e1, z => del_mem(t, x, h, z)), cstep(r, s, t, x, e2)))

def cweak(+ns: List<&2, Nat>, +t: List<&2, Nat>, +h: Nat, e: T(cov(ns, Nil{}, t))) -> T(cov(ns, Nil{}, h <> t)):
  match ns:
    case Nil{}:
      {==}
    case Con{a, r}:
      sp(S.mem(t, a), cov(r, Nil{}, t), T(cov(a <> r, Nil{}, h <> t)), e, e1 => e2 => both(S.mem(h <> t, a), cov(r, Nil{}, h <> t), orr(Nat.is_eq(a, h), S.mem(t, a), e1), cweak(r, t, h, e2)))

def cself(+xs: List<&2, Nat>) -> T(cov(xs, Nil{}, xs)):
  match xs:
    case Nil{}:
      {==}
    case Con{h, t}:
      both(S.mem(h <> t, h), cov(t, Nil{}, h <> t), orl(Nat.is_eq(h, h), S.mem(t, h), eqr(h)), cweak(t, t, h, cself(t)))

def look(+ns: List<&2, Nat>, +s: List<&2, Nat>, +t: List<&2, Nat>, +x: Nat, e: T(cov(ns, s, t)), m: T(S.mem(ns, x))) -> T(at(s, t, x)):
  match ns:
    case Nil{}:
      bad(T(at(s, t, x)), m)
    case Con{h, r}:
      sp(at(s, t, h), cov(r, s, t), T(at(s, t, x)), e, e1 => e2 => ore(Nat.is_eq(x, h), S.mem(r, x), T(at(s, t, x)), m, z => tr(y => T(at(s, t, y)), x, h, z, e1), z => look(r, s, t, x, e2, z)))

# Links
def In(+n: Nat, +a: Nat, +b: Nat) -> Type:
  T(Nat.is_lt(a, n)) & T(Nat.is_lt(b, n))

def fl(+es: List<&2, S.Pr>, +n: Nat, +a: Nat, +b: Nat, hf: T(S.fits(es, n)), l: T(S.linked(es, a, b))) -> In(n, a, b):
  match es:
    case Nil{}:
      bad(In(n, a, b), l)
    case Con{S.Pr{t, d}, r}:
      sp(Bool.and(Nat.is_lt(t, n), Nat.is_lt(d, n)), S.fits(r, n), In(n, a, b), hf, h => hr => sp(Nat.is_lt(t, n), Nat.is_lt(d, n), In(n, a, b), h, h1 => h2 => inv(Nat.is_eq(a, t), Nat.is_eq(b, d), S.linked(r, a, b), In(n, a, b), l, p => q => (tr(z => T(Nat.is_lt(z, n)), a, t, p, h1), tr(z => T(Nat.is_lt(z, n)), b, d, q, h2)), z => fl(r, n, a, b, hr, z))))

def rdy(+es: List<&2, S.Pr>, +h: Nat, +b: Nat, +s: List<&2, Nat>, e: T(S.ready(es, h, s)), l: T(S.linked(es, h, b))) -> T(S.mem(s, b)):
  match es:
    case Nil{}:
      bad(T(S.mem(s, b)), l)
    case Con{S.Pr{t, d}, r}:
      sp(Bool.or(Bool.not(Nat.is_eq(t, h)), S.mem(s, d)), S.ready(r, h, s), T(S.mem(s, b)), e, e1 => e2 => inv(Nat.is_eq(h, t), Nat.is_eq(b, d), S.linked(r, h, b), T(S.mem(s, b)), l, p => q => tr(z => T(S.mem(s, z)), b, d, q, nn(Nat.is_eq(h, h), S.mem(s, d), eqr(h), tr(z => T(Bool.or(Bool.not(Nat.is_eq(z, h)), S.mem(s, d))), h, t, p, e1))), z => rdy(r, h, b, s, e2, z)))

# Placed tasks, newest first: each is ready given those after it.
def rs(+es: List<&2, S.Pr>, s: List<&2, Nat>) -> Bool:
  match s:
    case Nil{}:
      True{}
    case Con{+h, +t}:
      Bool.and(S.ready(es, h, t), rs(es, t))

def tally(s: List<&2, Nat>, k: Nat) -> Nat:
  match s:
    case Nil{}:
      k
    case Con{h, t}:
      tally(t, 1n+k)

def rev(s: List<&2, Nat>, acc: List<&2, Nat>) -> List<&2, Nat>:
  List.reverse.go(&2, Nat, s, acc)

def rev_s(+s: List<&2, Nat>, +es: List<&2, S.Pr>, +acc: List<&2, Nat>, r: T(rs(es, s)), a: T(S.sorted(es, acc, s))) -> T(S.sorted(es, rev(s, acc), Nil{})):
  match s:
    case Nil{}:
      a
    case Con{h, t}:
      sp(S.ready(es, h, t), rs(es, t), T(S.sorted(es, rev(h <> t, acc), Nil{})), r, r1 => r2 => rev_s(t, es, h <> acc, r2, both(S.ready(es, h, t), S.sorted(es, acc, h <> t), r1, a)))

def rev_l(+s: List<&2, Nat>, +acc: List<&2, Nat>) -> {len(rev(s, acc)) == tally(s, len(acc)) : Nat}:
  match s:
    case Nil{}:
      {==}
    case Con{h, t}:
      rev_l(t, h <> acc)

def rev_m(+s: List<&2, Nat>, +acc: List<&2, Nat>, +x: Nat, e: T(at(s, acc, x))) -> T(S.mem(rev(s, acc), x)):
  match s:
    case Nil{}:
      e
    case Con{h, t}:
      rev_m(t, h <> acc, x, sh(Nat.is_eq(x, h), S.mem(t, x), S.mem(acc, x), e))

def rev_h(+ns: List<&2, Nat>, +s: List<&2, Nat>, e: T(cov(ns, s, Nil{}))) -> T(S.holds(ns, rev(s, Nil{}))):
  match ns:
    case Nil{}:
      {==}
    case Con{h, r}:
      sp(at(s, Nil{}, h), cov(r, s, Nil{}), T(S.holds(h <> r, rev(s, Nil{}))), e, e1 => e2 => both(S.mem(rev(s, Nil{}), h), S.holds(r, rev(s, Nil{})), rev_m(s, Nil{}, h, e1), rev_h(r, s, e2)))

# A placed order leaves no loop.
def tl(s: List<&2, Nat>) -> List<&2, Nat>:
  List.tail(&2, Nat, s)

def tlm(+s: List<&2, Nat>, +b: Nat, e: T(S.mem(tl(s), b))) -> T(S.mem(s, b)):
  match s:
    case Nil{}:
      e
    case Con{h, t}:
      orr(Nat.is_eq(b, h), S.mem(t, b), e)

def dep(+s: List<&2, Nat>, +es: List<&2, S.Pr>, +a: Nat, +b: Nat, r: T(rs(es, s)), m: T(S.mem(s, a)), l: T(S.linked(es, a, b))) -> T(S.mem(tl(s), b)):
  match s:
    case Nil{}:
      m
    case Con{h, t}:
      sp(S.ready(es, h, t), rs(es, t), T(S.mem(t, b)), r, r1 => r2 => dt(S.linked(es, a, b), T(S.mem(t, b)), l, l1 => l2 => ore(Nat.is_eq(a, h), S.mem(t, a), T(S.mem(t, b)), m, z => rdy(es, a, b, t, tr(y => T(S.ready(es, y, t)), a, h, z, r1), l1), z => tlm(t, b, dep(t, es, a, b, r2, z, l2)))))

def run(+r: List<&2, Nat>, +es: List<&2, S.Pr>, +s: List<&2, Nat>, +a: Nat, +z: Nat, q: T(rs(es, s)), c: T(S.chain(es, a <> r)), m: T(S.mem(s, a)), e: T(S.ends(r, z))) -> T(S.mem(tl(s), z)):
  match r:
    case Nil{}:
      bad(T(S.mem(tl(s), z)), e)
    case Con{b, Nil{}}:
      sp(S.linked(es, a, b), True{}, T(S.mem(tl(s), z)), c, l => c2 => trs(y => T(S.mem(tl(s), y)), b, z, e, dep(s, es, a, b, q, m, l)))
    case Con{b, Con{d, w}}:
      sp(S.linked(es, a, b), S.chain(es, b <> d <> w), T(S.mem(tl(s), z)), c, l => c2 => dt(rs(es, s), T(S.mem(tl(s), z)), q, q1 => q2 => run(d <> w, es, s, b, z, q1, c2, tlm(s, b, dep(s, es, a, b, q2, m, l)), e)))

def noloop(+s: List<&2, Nat>, +es: List<&2, S.Pr>, +a: Nat, +r: List<&2, Nat>, q: T(rs(es, s)), c: T(S.chain(es, a <> r)), m: T(S.mem(s, a)), e: T(S.ends(r, a))) -> Empty:
  match s:
    case Nil{}:
      bad(Empty, m)
    case Con{h, t}:
      dt(rs(es, h <> t), Empty, q, q1 => q2 => dt(S.chain(es, a <> r), Empty, c, c1 => c2 => dt(S.ends(r, a), Empty, e, e1 => e2 => sp(S.ready(es, h, t), rs(es, t), Empty, q2, q3 => q4 => noloop(t, es, a, r, q4, c2, run(r, es, h <> t, a, a, q1, c1, m, e1), e2)))))

def acyc(+p: List<&2, Nat>, +n: Nat, +es: List<&2, S.Pr>, +sn: List<&2, Nat>, hf: T(S.fits(es, n)), hc: T(cov(List.range(n), sn, Nil{})), hs: T(rs(es, sn)), l: T(S.loop(es, p))) -> Empty:
  match p:
    case Nil{}:
      bad(Empty, l)
    case Con{a, Nil{}}:
      bad(Empty, l)
    case Con{a, Con{b, r}}:
      sp(S.ends(b <> r, a), Bool.and(S.distinct(b <> r), S.chain(es, a <> b <> r)), Empty, l, e => dc => sp(S.distinct(b <> r), S.chain(es, a <> b <> r), Empty, dc, d => c => dt(S.chain(es, a <> b <> r), Empty, c, c1 => c2 => sp(S.linked(es, a, b), S.chain(es, b <> r), Empty, c1, l1 => l2 => un(T(Nat.is_lt(a, n)), T(Nat.is_lt(b, n)), Empty, fl(es, n, a, b, hf, l1), x => y => noloop(sn, es, a, b <> r, hs, c2, orf(S.mem(sn, a), look(List.range(n), sn, Nil{}, a, hc, inr(n, a, x))), e))))))

# Finding a ready task
def fn(b: Bool, +h: Nat, +t: List<&2, Nat>, +es: List<&2, S.Pr>, +sn: List<&2, Nat>, +x: Nat, eb: {S.ready(es, h, sn) == b : Bool}, e: {Bool.pick(Maybe<&2, Nat>, b, Some{h}, C.find(t, es, sn)) == None{} : Maybe<&2, Nat>}, m: T(Bool.or(Nat.is_eq(x, h), S.mem(t, x))), k: {C.find(t, es, sn) == None{} : Maybe<&2, Nat>} -> T(S.mem(t, x)) -> F(S.ready(es, x, sn))) -> F(S.ready(es, x, sn)):
  match b:
    case False{}:
      ore(Nat.is_eq(x, h), S.mem(t, x), F(S.ready(es, x, sn)), m, z => tr(y => F(S.ready(es, y, sn)), x, h, z, eb), z => k(e, z))
    case True{}:
      badm(F(S.ready(es, x, sn)), h, e)

def fnone(+todo: List<&2, Nat>, +es: List<&2, S.Pr>, +sn: List<&2, Nat>, +x: Nat, e: {C.find(todo, es, sn) == None{} : Maybe<&2, Nat>}, m: T(S.mem(todo, x))) -> F(S.ready(es, x, sn)):
  match todo:
    case Nil{}:
      bad(F(S.ready(es, x, sn)), m)
    case Con{h, t}:
      fn(S.ready(es, h, sn), h, t, es, sn, x, {==}, e, m, y => z => fnone(t, es, sn, x, y, z))

def Fnd(+t: List<&2, Nat>, +es: List<&2, S.Pr>, +sn: List<&2, Nat>, +x: Nat) -> Type:
  T(S.mem(t, x)) & T(S.ready(es, x, sn))

def fs(b: Bool, +h: Nat, +t: List<&2, Nat>, +es: List<&2, S.Pr>, +sn: List<&2, Nat>, +x: Nat, eb: {S.ready(es, h, sn) == b : Bool}, e: {Bool.pick(Maybe<&2, Nat>, b, Some{h}, C.find(t, es, sn)) == Some{x} : Maybe<&2, Nat>}, k: {C.find(t, es, sn) == Some{x} : Maybe<&2, Nat>} -> Fnd(t, es, sn, x)) -> Fnd(h <> t, es, sn, x):
  match b:
    case False{}:
      un(T(S.mem(t, x)), T(S.ready(es, x, sn)), Fnd(h <> t, es, sn, x), k(e), p => q => (orr(Nat.is_eq(x, h), S.mem(t, x), p), q))
    case True{}:
      %Equal.cong(Maybe<&2, Nat>, Nat, z => Maybe.default(&2, Nat, z, 0n), Some{h}, Some{x}, e) : Fnd(h <> t, es, sn, _)
      (orl(Nat.is_eq(h, h), S.mem(t, h), eqr(h)), eb)

def fsome(+todo: List<&2, Nat>, +es: List<&2, S.Pr>, +sn: List<&2, Nat>, +x: Nat, e: {C.find(todo, es, sn) == Some{x} : Maybe<&2, Nat>}) -> Fnd(todo, es, sn, x):
  match todo:
    case Nil{}:
      badm(Fnd(Nil{}, es, sn, x), x, Equal.sym(Maybe<&2, Nat>, None{}, Some{x}, e))
    case Con{h, t}:
      fs(S.ready(es, h, sn), h, t, es, sn, x, {==}, e, z => fsome(t, es, sn, x, z))

# Picking the next task of the walk
def Hop(+es: List<&2, S.Pr>, +i: Nat, +sn: List<&2, Nat>, +x: Nat) -> Type:
  T(S.linked(es, i, x)) & F(S.mem(sn, x))

def nx(v: Bool, +d: Nat, +sn: List<&2, Nat>) -> List<&2, Nat>:
  Bool.pick(List<&2, Nat>, v, sn, d <> sn)

def vl(+t: Nat, +d: Nat, +i: Nat, +sn: List<&2, Nat>) -> Bool:
  Bool.or(Bool.not(Nat.is_eq(t, i)), S.mem(sn, d))

def flip(t: Nat, i: Nat, a: F(Bool.not(Nat.is_eq(t, i)))) -> T(Nat.is_eq(i, t)):
  match t i:
    case 0n 0n:
      {==}
    case 0n 1n+q:
      bad2(T(False{}), a)
    case 1n+p 0n:
      bad2(T(False{}), a)
    case 1n+p 1n+q:
      flip(p, q, a)

def pg(v: Bool, w: Bool, +t: Nat, +d: Nat, +r: List<&2, S.Pr>, +i: Nat, +sn: List<&2, Nat>, ev: {vl(t, d, i, sn) == v : Bool}, ew: {S.ready(r, i, nx(v, d, sn)) == w : Bool}, e: F(Bool.and(v, S.ready(r, i, sn))), ih: F(S.ready(r, i, nx(v, d, sn))) -> Hop(r, i, nx(v, d, sn), C.pick(r, i, nx(v, d, sn)))) -> Hop(S.Pr{t, d} <> r, i, sn, Bool.pick(Nat, Bool.or(v, Bool.not(w)), C.pick(r, i, nx(v, d, sn)), d)):
  match v w:
    case True{} _:
      un(T(S.linked(r, i, C.pick(r, i, sn))), F(S.mem(sn, C.pick(r, i, sn))), Hop(S.Pr{t, d} <> r, i, sn, C.pick(r, i, sn)), ih(e), l => m => (orr(Bool.and(Nat.is_eq(i, t), Nat.is_eq(C.pick(r, i, sn), d)), S.linked(r, i, C.pick(r, i, sn)), l), m))
    case False{} False{}:
      un(T(S.linked(r, i, C.pick(r, i, d <> sn))), F(S.mem(d <> sn, C.pick(r, i, d <> sn))), Hop(S.Pr{t, d} <> r, i, sn, C.pick(r, i, d <> sn)), ih(ew), l => m => nor(Nat.is_eq(C.pick(r, i, d <> sn), d), S.mem(sn, C.pick(r, i, d <> sn)), Hop(S.Pr{t, d} <> r, i, sn, C.pick(r, i, d <> sn)), m, m1 => m2 => (orr(Bool.and(Nat.is_eq(i, t), Nat.is_eq(C.pick(r, i, d <> sn), d)), S.linked(r, i, C.pick(r, i, d <> sn)), l), m2)))
    case False{} True{}:
      nor(Bool.not(Nat.is_eq(t, i)), S.mem(sn, d), Hop(S.Pr{t, d} <> r, i, sn, d), ev, a => m => (orl(Bool.and(Nat.is_eq(i, t), Nat.is_eq(d, d)), S.linked(r, i, d), both(Nat.is_eq(i, t), Nat.is_eq(d, d), flip(t, i, a), eqr(d))), m))

def pick_ok(+es: List<&2, S.Pr>, +i: Nat, +sn: List<&2, Nat>, e: F(S.ready(es, i, sn))) -> Hop(es, i, sn, C.pick(es, i, sn)):
  match es:
    case Nil{}:
      bad2(Hop(Nil{}, i, sn, i), e)
    case Con{S.Pr{t, d}, r}:
      pg(vl(t, d, i, sn), S.ready(r, i, nx(vl(t, d, i, sn), d, sn)), t, d, r, i, sn, {==}, {==}, e, z => pick_ok(r, i, nx(vl(t, d, i, sn), d, sn), z))

# Cutting the loop out of the path
def rch(+es: List<&2, S.Pr>, rp: List<&2, Nat>, +x: Nat) -> Bool:
  match rp:
    case Nil{}:
      True{}
    case Con{+h, t}:
      Bool.and(S.linked(es, h, x), rch(es, t, h))

def sep(rp: List<&2, Nat>, +acc: List<&2, Nat>, +i: Nat) -> Bool:
  match rp:
    case Nil{}:
      True{}
    case Con{+h, t}:
      Bool.and(Bool.or(Nat.is_eq(i, h), Bool.not(S.mem(acc, h))), sep(t, acc, i))

def el(a: Bool, c: Bool, -u: Bool, e: T(Bool.or(a, Bool.not(u))), f: F(c)) -> T(Bool.or(a, Bool.not(Bool.or(c, u)))):
  match a c:
    case False{} False{}:
      e
    case False{} True{}:
      bad2(T(False{}), f)
    case True{} False{}:
      {==}
    case True{} True{}:
      {==}

def sepp(+t: List<&2, Nat>, +h: Nat, +acc: List<&2, Nat>, +i: Nat, n: T(Bool.not(S.mem(t, h))), e: T(sep(t, acc, i))) -> T(sep(t, h <> acc, i)):
  match t:
    case Nil{}:
      {==}
    case Con{y, r}:
      nor(Nat.is_eq(h, y), S.mem(r, h), T(sep(y <> r, h <> acc, i)), notf(Bool.or(Nat.is_eq(h, y), S.mem(r, h)), n), a => b => sp(Bool.or(Nat.is_eq(i, y), Bool.not(S.mem(acc, y))), sep(r, acc, i), T(sep(y <> r, h <> acc, i)), e, e1 => e2 => both(Bool.or(Nat.is_eq(i, y), Bool.not(S.mem(h <> acc, y))), sep(r, h <> acc, i), el(Nat.is_eq(i, y), Nat.is_eq(y, h), S.mem(acc, y), e1, eqs(h, y, a)), sepp(r, h, acc, i, fnot(S.mem(r, h), b), e2))))

def s0(a: Bool, c: Bool, k: F(a) -> F(c)) -> T(Bool.or(a, Bool.not(Bool.or(c, False{})))):
  match a c:
    case False{} False{}:
      {==}
    case False{} True{}:
      bad2(T(False{}), k({==}))
    case True{} False{}:
      {==}
    case True{} True{}:
      {==}

def sep0(+rp: List<&2, Nat>, +i: Nat) -> T(sep(rp, i <> Nil{}, i)):
  match rp:
    case Nil{}:
      {==}
    case Con{h, t}:
      both(Bool.or(Nat.is_eq(i, h), Bool.not(S.mem(i <> Nil{}, h))), sep(t, i <> Nil{}, i), s0(Nat.is_eq(i, h), Nat.is_eq(h, i), z => eqs(i, h, z)), sep0(t, i))

def ch(b: Bool, +h: Nat, +t: List<&2, Nat>, +es: List<&2, S.Pr>, +i: Nat, +c: Nat, +r: List<&2, Nat>, eb: {Nat.is_eq(i, h) == b : Bool}, m: T(Bool.or(b, S.mem(t, i))), k: T(S.linked(es, h, c)), s: T(Bool.or(b, Bool.not(S.mem(c <> r, h)))), e: T(S.ends(c <> r, i)), q: T(S.distinct(c <> r)), w: T(S.chain(es, c <> r)), ih: T(S.mem(t, i)) -> T(S.distinct(h <> c <> r)) -> T(S.chain(es, h <> c <> r)) -> T(S.ends(c <> r, i)) -> T(S.loop(es, C.cut(t, i, h <> c <> r)))) -> T(S.loop(es, Bool.pick(List<&2, Nat>, b, h <> c <> r, C.cut(t, i, h <> c <> r)))):
  match b:
    case False{}:
      ih(m, both(Bool.not(S.mem(c <> r, h)), S.distinct(c <> r), s, q), both(S.linked(es, h, c), S.chain(es, c <> r), k, w), e)
    case True{}:
      both(S.ends(c <> r, h), Bool.and(S.distinct(c <> r), S.chain(es, h <> c <> r)), trs(y => T(S.ends(c <> r, y)), i, h, eb, e), both(S.distinct(c <> r), S.chain(es, h <> c <> r), q, both(S.linked(es, h, c), S.chain(es, c <> r), k, w)))

def ct(+rp: List<&2, Nat>, +es: List<&2, S.Pr>, +i: Nat, +c: Nat, +r: List<&2, Nat>, m: T(S.mem(rp, i)), d: T(S.distinct(rp)), k: T(rch(es, rp, c)), s: T(sep(rp, c <> r, i)), e: T(S.ends(c <> r, i)), q: T(S.distinct(c <> r)), w: T(S.chain(es, c <> r))) -> T(S.loop(es, C.cut(rp, i, c <> r))):
  match rp:
    case Nil{}:
      bad(T(S.loop(es, c <> r)), m)
    case Con{h, t}:
      sp(Bool.not(S.mem(t, h)), S.distinct(t), T(S.loop(es, C.cut(h <> t, i, c <> r))), d, d1 => d2 => sp(S.linked(es, h, c), rch(es, t, h), T(S.loop(es, C.cut(h <> t, i, c <> r))), k, k1 => k2 => sp(Bool.or(Nat.is_eq(i, h), Bool.not(S.mem(c <> r, h))), sep(t, c <> r, i), T(S.loop(es, C.cut(h <> t, i, c <> r))), s, s1 => s2 => ch(Nat.is_eq(i, h), h, t, es, i, c, r, {==}, m, k1, s1, e, q, w, a => b => g => f => ct(t, es, i, h, c <> r, a, d2, k2, sepp(t, h, c <> r, i, d1, s2), f, b, g)))))

def ct0(+rp: List<&2, Nat>, +es: List<&2, S.Pr>, +i: Nat, m: T(S.mem(rp, i)), d: T(S.distinct(rp)), k: T(rch(es, rp, i))) -> T(S.loop(es, C.cut(rp, i, i <> Nil{}))):
  ct(rp, es, i, i, Nil{}, m, d, k, sep0(rp, i), eqr(i), {==}, {==})

# The walk
def app(xs: List<&2, Nat>, ys: List<&2, Nat>) -> List<&2, Nat>:
  List.append(&2, Nat, xs, ys)

def jf(a: Bool, -b: Bool, p: F(a), q: F(b)) -> F(Bool.or(a, b)):
  match a:
    case False{}:
      q
    case True{}:
      p

def apm(+rp: List<&2, Nat>, +sn: List<&2, Nat>, +i: Nat, p: F(S.mem(rp, i)), q: F(S.mem(sn, i))) -> F(S.mem(app(rp, sn), i)):
  match rp:
    case Nil{}:
      q
    case Con{h, t}:
      nor(Nat.is_eq(i, h), S.mem(t, i), F(S.mem(app(h <> t, sn), i)), p, a => b => jf(Nat.is_eq(i, h), S.mem(app(t, sn), i), a, apm(t, sn, i, b, q)))

def inrem(+n: Nat, +s: List<&2, Nat>, +rem: List<&2, Nat>, +i: Nat, u: F(S.mem(s, i)), li: T(Nat.is_lt(i, n)), hc: T(cov(List.range(n), s, rem))) -> T(S.mem(rem, i)):
  orn(S.mem(s, i), S.mem(rem, i), u, look(List.range(n), s, rem, i, hc, inr(n, i, li)))

def W(f: Nat, +es: List<&2, S.Pr>, +sn: List<&2, Nat>, +rp: List<&2, Nat>, +i: Nat) -> Type:
  T(S.loop(es, C.walk(1n+f, es, sn, rp, i, False{})))

def wk(fuel: Nat, +es: List<&2, S.Pr>, +n: Nat, +todo: List<&2, Nat>, +sn: List<&2, Nat>, +rem: List<&2, Nat>, +rp: List<&2, Nat>, +i: Nat, m: Bool, em: {S.mem(rp, i) == m : Bool}, hf: T(S.fits(es, n)), he: {C.find(todo, es, sn) == None{} : Maybe<&2, Nat>}, h0: T(cov(List.range(n), sn, todo)), ui: F(S.mem(sn, i)), li: T(Nat.is_lt(i, n)), d: T(S.distinct(rp)), c: T(rch(es, rp, i)), hc: T(cov(List.range(n), app(rp, sn), rem)), hl: {len(rem) == fuel : Nat}) -> T(S.loop(es, C.walk(fuel, es, sn, rp, i, m))):
  match fuel m:
    case 0n True{}:
      ct0(rp, es, i, em, d, c)
    case 0n False{}:
      badn(T(S.loop(es, C.walk(0n, es, sn, rp, i, False{}))), len(C.del(rem, i)), Equal.trans(Nat, 0n, len(rem), 1n+len(C.del(rem, i)), Equal.sym(Nat, len(rem), 0n, hl), del_len(rem, i, inrem(n, app(rp, sn), rem, i, apm(rp, sn, i, em, ui), li, hc))))
    case 1n+f True{}:
      ct0(rp, es, i, em, d, c)
    case 1n+f False{}:
      dup(Maybe<&2, Nat>, C.find(todo, es, sn), None{}, W(f, es, sn, rp, i), he, he1 => he2 => dt(cov(List.range(n), sn, todo), W(f, es, sn, rp, i), h0, h1 => h2 => dt(Nat.is_lt(i, n), W(f, es, sn, rp, i), li, li1 => lix => dt(Nat.is_lt(i, n), W(f, es, sn, rp, i), lix, li2 => li3 => df(S.mem(sn, i), W(f, es, sn, rp, i), ui, ui1 => ui2 => df(S.mem(rp, i), W(f, es, sn, rp, i), em, em1 => em2 => dt(cov(List.range(n), app(rp, sn), rem), W(f, es, sn, rp, i), hc, hc1 => hc2 => dt(S.fits(es, n), W(f, es, sn, rp, i), hf, hf1 => hf2 => un(T(S.linked(es, i, C.pick(es, i, sn))), F(S.mem(sn, C.pick(es, i, sn))), W(f, es, sn, rp, i), pick_ok(es, i, sn, fnone(todo, es, sn, i, he1, inrem(n, sn, todo, i, ui1, li1, h1))), lk => uj => dt(S.linked(es, i, C.pick(es, i, sn)), W(f, es, sn, rp, i), lk, lk1 => lk2 => un(T(Nat.is_lt(i, n)), T(Nat.is_lt(C.pick(es, i, sn), n)), W(f, es, sn, rp, i), fl(es, n, i, C.pick(es, i, sn), hf1, lk1), la => lj => wk(f, es, n, todo, sn, C.del(rem, i), i <> rp, C.pick(es, i, sn), S.mem(i <> rp, C.pick(es, i, sn)), {==}, hf2, he2, h2, uj, lj, both(Bool.not(S.mem(rp, i)), S.distinct(rp), fnot(S.mem(rp, i), em1), d), both(S.linked(es, i, C.pick(es, i, sn)), rch(es, rp, i), lk2, c), cstep(List.range(n), app(rp, sn), rem, i, hc1), prd(len(rem), len(C.del(rem, i)), f, del_len(rem, i, inrem(n, app(rp, sn), rem, i, apm(rp, sn, i, em2, ui2), li2, hc2)), hl)))))))))))))

# Waiting tasks exist, are unplaced, and do not repeat.
def ok(xs: List<&2, Nat>, +n: Nat, +sn: List<&2, Nat>) -> Bool:
  match xs:
    case Nil{}:
      True{}
    case Con{+h, +t}:
      Bool.and(Nat.is_lt(h, n), Bool.and(Bool.not(S.mem(sn, h)), Bool.and(Bool.not(S.mem(t, h)), ok(t, n, sn))))

def nj(a: Bool, -b: Bool, p: F(a), q: T(Bool.not(b))) -> T(Bool.not(Bool.or(a, b))):
  match a:
    case False{}:
      q
    case True{}:
      bad2(T(False{}), p)

def okj(+h: Nat, +t: List<&2, Nat>, +n: Nat, +sn: List<&2, Nat>, a: T(Nat.is_lt(h, n)), b: T(Bool.not(S.mem(sn, h))), c: T(Bool.not(S.mem(t, h))), d: T(ok(t, n, sn))) -> T(ok(h <> t, n, sn)):
  both(Nat.is_lt(h, n), Bool.and(Bool.not(S.mem(sn, h)), Bool.and(Bool.not(S.mem(t, h)), ok(t, n, sn))), a, both(Bool.not(S.mem(sn, h)), Bool.and(Bool.not(S.mem(t, h)), ok(t, n, sn)), b, both(Bool.not(S.mem(t, h)), ok(t, n, sn), c, d)))

def okx(+h: Nat, +t: List<&2, Nat>, +n: Nat, +sn: List<&2, Nat>, -G: Type, o: T(ok(h <> t, n, sn)), k: T(Nat.is_lt(h, n)) -> T(Bool.not(S.mem(sn, h))) -> T(Bool.not(S.mem(t, h))) -> T(ok(t, n, sn)) -> G) -> G:
  sp(Nat.is_lt(h, n), Bool.and(Bool.not(S.mem(sn, h)), Bool.and(Bool.not(S.mem(t, h)), ok(t, n, sn))), G, o, a => p => sp(Bool.not(S.mem(sn, h)), Bool.and(Bool.not(S.mem(t, h)), ok(t, n, sn)), G, p, b => q => sp(Bool.not(S.mem(t, h)), ok(t, n, sn), G, q, c => d => k(a, b, c, d))))

def okw(+t: List<&2, Nat>, +n: Nat, +sn: List<&2, Nat>, +x: Nat, nm: T(Bool.not(S.mem(t, x))), o: T(ok(t, n, sn))) -> T(ok(t, n, x <> sn)):
  match t:
    case Nil{}:
      {==}
    case Con{h, r}:
      nor(Nat.is_eq(x, h), S.mem(r, x), T(ok(h <> r, n, x <> sn)), notf(Bool.or(Nat.is_eq(x, h), S.mem(r, x)), nm), a => b => okx(h, r, n, sn, T(ok(h <> r, n, x <> sn)), o, o1 => o2 => o3 => o4 => okj(h, r, n, x <> sn, o1, nj(Nat.is_eq(h, x), S.mem(sn, h), eqs(x, h, a), o2), o3, okw(r, n, sn, x, fnot(S.mem(r, x), b), o4))))

def ndh(b: Bool, +a: Nat, +r: List<&2, Nat>, +x: Nat, +h: Nat, p: F(Nat.is_eq(h, a)), q: T(Bool.not(S.mem(r, h))), ih: T(Bool.not(S.mem(r, h))) -> T(Bool.not(S.mem(C.del(r, x), h)))) -> T(Bool.not(S.mem(Bool.pick(List<&2, Nat>, b, r, a <> C.del(r, x)), h))):
  match b:
    case False{}:
      nj(Nat.is_eq(h, a), S.mem(C.del(r, x), h), p, ih(q))
    case True{}:
      q

def nd(+t: List<&2, Nat>, +x: Nat, +h: Nat, e: T(Bool.not(S.mem(t, h)))) -> T(Bool.not(S.mem(C.del(t, x), h))):
  match t:
    case Nil{}:
      {==}
    case Con{a, r}:
      nor(Nat.is_eq(h, a), S.mem(r, h), T(Bool.not(S.mem(C.del(a <> r, x), h))), notf(Bool.or(Nat.is_eq(h, a), S.mem(r, h)), e), p => q => ndh(Nat.is_eq(x, a), a, r, x, h, p, fnot(S.mem(r, h), q), z => nd(r, x, h, z)))

def okh(b: Bool, +h: Nat, +t: List<&2, Nat>, +x: Nat, +n: Nat, +sn: List<&2, Nat>, eb: {Nat.is_eq(x, h) == b : Bool}, o1: T(Nat.is_lt(h, n)), o2: T(Bool.not(S.mem(sn, h))), o3: T(Bool.not(S.mem(t, h))), o4: T(ok(t, n, sn)), ih: T(ok(t, n, sn)) -> T(ok(C.del(t, x), n, x <> sn))) -> T(ok(Bool.pick(List<&2, Nat>, b, t, h <> C.del(t, x)), n, x <> sn)):
  match b:
    case False{}:
      okj(h, C.del(t, x), n, x <> sn, o1, nj(Nat.is_eq(h, x), S.mem(sn, h), eqs(x, h, eb), o2), nd(t, x, h, o3), ih(o4))
    case True{}:
      okw(t, n, sn, x, tr(z => T(Bool.not(S.mem(t, z))), x, h, eb, o3), o4)

def okd(+xs: List<&2, Nat>, +x: Nat, +n: Nat, +sn: List<&2, Nat>, o: T(ok(xs, n, sn))) -> T(ok(C.del(xs, x), n, x <> sn)):
  match xs:
    case Nil{}:
      {==}
    case Con{h, t}:
      okx(h, t, n, sn, T(ok(C.del(h <> t, x), n, x <> sn)), o, o1 => o2 => o3 => o4 => okh(Nat.is_eq(x, h), h, t, x, n, sn, {==}, o1, o2, o3, o4, z => okd(t, x, n, sn, z)))

# The first waiting list is fine.
def ltp(y: Nat, p: Nat, e: T(Bool.not(Nat.is_lt(y, 1n+p)))) -> F(Nat.is_eq(p, y)) & T(Bool.not(Nat.is_lt(y, p))):
  match y p:
    case 0n 0n:
      bad(F(Nat.is_eq(0n, 0n)) & T(Bool.not(Nat.is_lt(0n, 0n))), e)
    case 0n 1n+q:
      bad(F(Nat.is_eq(1n+q, 0n)) & T(Bool.not(Nat.is_lt(0n, 1n+q))), e)
    case 1n+z 0n:
      ({==}, {==})
    case 1n+z 1n+q:
      ltp(z, q, e)

def lep(p: Nat, n: Nat, e: T(Nat.is_le(1n+p, n))) -> T(Nat.is_lt(p, n)) & T(Nat.is_le(p, n)):
  match p n:
    case 0n 0n:
      bad(T(Nat.is_lt(0n, 0n)) & T(Nat.is_le(0n, 0n)), e)
    case 0n 1n+m:
      ({==}, {==})
    case 1n+q 0n:
      bad(T(Nat.is_lt(1n+q, 0n)) & T(Nat.is_le(1n+q, 0n)), e)
    case 1n+q 1n+m:
      lep(q, m, e)

def ler(n: Nat) -> T(Nat.is_le(n, n)):
  match n:
    case 0n:
      {==}
    case 1n+p:
      ler(p)

def irr(n: Nat) -> T(Bool.not(Nat.is_lt(n, n))):
  match n:
    case 0n:
      {==}
    case 1n+p:
      irr(p)

def abv(xs: List<&2, Nat>, +k: Nat) -> Bool:
  match xs:
    case Nil{}:
      True{}
    case Con{h, t}:
      Bool.and(Bool.not(Nat.is_lt(h, k)), abv(t, k))

def Ab(+xs: List<&2, Nat>, +p: Nat) -> Type:
  T(Bool.not(S.mem(xs, p))) & T(abv(xs, p))

def abm(+xs: List<&2, Nat>, +p: Nat, e: T(abv(xs, 1n+p))) -> Ab(xs, p):
  match xs:
    case Nil{}:
      ({==}, {==})
    case Con{h, r}:
      sp(Bool.not(Nat.is_lt(h, 1n+p)), abv(r, 1n+p), Ab(h <> r, p), e, e1 => e2 => un(F(Nat.is_eq(p, h)), T(Bool.not(Nat.is_lt(h, p))), Ab(h <> r, p), ltp(h, p, e1), a => b => un(T(Bool.not(S.mem(r, p))), T(abv(r, p)), Ab(h <> r, p), abm(r, p, e2), c => d => (nj(Nat.is_eq(p, h), S.mem(r, p), a, c), both(Bool.not(Nat.is_lt(h, p)), abv(r, p), b, d)))))

def okr(+k: Nat, +acc: List<&2, Nat>, +n: Nat, le: T(Nat.is_le(k, n)), ab: T(abv(acc, k)), o: T(ok(acc, n, Nil{}))) -> T(ok(List.range.go(k, acc), n, Nil{})):
  match k:
    case 0n:
      o
    case 1n+p:
      un(T(Nat.is_lt(p, n)), T(Nat.is_le(p, n)), T(ok(List.range.go(p, p <> acc), n, Nil{})), lep(p, n, le), a => b => un(T(Bool.not(S.mem(acc, p))), T(abv(acc, p)), T(ok(List.range.go(p, p <> acc), n, Nil{})), abm(acc, p, ab), c => d => okr(p, p <> acc, n, b, both(Bool.not(Nat.is_lt(p, p)), abv(acc, p), irr(p), d), okj(p, acc, n, Nil{}, a, {==}, c, o))))

# The answer when nothing more is ready
def dn(+todo: List<&2, Nat>, +n: Nat, +es: List<&2, S.Pr>, +sn: List<&2, Nat>, hf: T(S.fits(es, n)), hc: T(cov(List.range(n), sn, todo)), hs: T(rs(es, sn)), ho: T(ok(todo, n, sn)), hl: {tally(sn, len(todo)) == n : Nat}, he: {C.find(todo, es, sn) == None{} : Maybe<&2, Nat>}) -> S.Good(n, es, C.done(todo, es, sn)):
  match todo:
    case Nil{}:
      dt(cov(List.range(n), sn, Nil{}), S.Good(n, es, C.done(Nil{}, es, sn)), hc, hc1 => hc2 => dt(rs(es, sn), S.Good(n, es, C.done(Nil{}, es, sn)), hs, hs1 => hs2 => (both(Nat.is_eq(len(rev(sn, Nil{})), n), Bool.and(S.holds(List.range(n), rev(sn, Nil{})), S.sorted(es, rev(sn, Nil{}), Nil{})), teq(len(rev(sn, Nil{})), n, Equal.trans(Nat, len(rev(sn, Nil{})), tally(sn, 0n), n, rev_l(sn, Nil{}), hl)), both(S.holds(List.range(n), rev(sn, Nil{})), S.sorted(es, rev(sn, Nil{}), Nil{}), rev_h(List.range(n), sn, hc1), rev_s(sn, es, Nil{}, hs1, {==}))), p => l => acyc(p, n, es, sn, hf, hc2, hs2, l))))
    case Con{h, t}:
      dt(cov(List.range(n), sn, h <> t), S.Good(n, es, C.done(h <> t, es, sn)), hc, hc1 => hc2 => okx(h, t, n, sn, S.Good(n, es, C.done(h <> t, es, sn)), ho, o1 => o2 => o3 => o4 => wk(len(h <> t), es, n, h <> t, sn, h <> t, Nil{}, h, False{}, {==}, hf, he, hc1, notf(S.mem(sn, h), o2), o1, {==}, {==}, hc2, {==})))

def kh(fuel: Nat, +es: List<&2, S.Pr>, +todo: List<&2, Nat>, +sn: List<&2, Nat>, m: Maybe<&2, Nat>, +n: Nat, em: {C.find(todo, es, sn) == m : Maybe<&2, Nat>}, hf: T(S.fits(es, n)), hc: T(cov(List.range(n), sn, todo)), hs: T(rs(es, sn)), ho: T(ok(todo, n, sn)), hl: {tally(sn, len(todo)) == n : Nat}, hz: {len(todo) == fuel : Nat}) -> S.Good(n, es, C.kahn(fuel, es, todo, sn, m)):
  match fuel m:
    case 0n None{}:
      dn(todo, n, es, sn, hf, hc, hs, ho, hl, em)
    case 0n Some{+x}:
      un(T(S.mem(todo, x)), T(S.ready(es, x, sn)), S.Good(n, es, C.kahn(0n, es, todo, sn, Some{x})), fsome(todo, es, sn, x, em), mx => rx => badn(S.Good(n, es, C.kahn(0n, es, todo, sn, Some{x})), len(C.del(todo, x)), Equal.trans(Nat, 0n, len(todo), 1n+len(C.del(todo, x)), Equal.sym(Nat, len(todo), 0n, hz), del_len(todo, x, mx))))
    case 1n+f None{}:
      dn(todo, n, es, sn, hf, hc, hs, ho, hl, em)
    case 1n+f Some{+x}:
      un(T(S.mem(todo, x)), T(S.ready(es, x, sn)), S.Good(n, es, C.kahn(1n+f, es, todo, sn, Some{x})), fsome(todo, es, sn, x, em), mx => rx => dt(S.mem(todo, x), S.Good(n, es, C.kahn(1n+f, es, todo, sn, Some{x})), mx, m1 => m2 => kh(f, es, C.del(todo, x), x <> sn, C.find(C.del(todo, x), es, x <> sn), n, {==}, hf, cstep(List.range(n), sn, todo, x, hc), both(S.ready(es, x, sn), rs(es, sn), rx, hs), okd(todo, x, n, sn, ho), Equal.trans(Nat, tally(sn, 1n+len(C.del(todo, x))), tally(sn, len(todo)), n, Equal.sym(Nat, tally(sn, len(todo)), tally(sn, 1n+len(C.del(todo, x))), Equal.cong(Nat, Nat, z => tally(sn, z), len(todo), 1n+len(C.del(todo, x)), del_len(todo, x, m1))), hl), prd(len(todo), len(C.del(todo, x)), f, del_len(todo, x, m2), hz))))

def L.right(n, es, h):
  kh(len(List.range(n)), es, List.range(n), Nil{}, C.find(List.range(n), es, Nil{}), n, {==}, h, cself(List.range(n)), {==}, okr(n, Nil{}, n, ler(n), {==}, {==}), Equal.trans(Nat, len(List.range(n)), Nat.add(n, 0n), n, rl(n, Nil{}), az(n)), {==})
