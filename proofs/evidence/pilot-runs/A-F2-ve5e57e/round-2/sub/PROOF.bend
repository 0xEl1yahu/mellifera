import Base
import ./SPEC.bend as S
import ./CODE.bend as C
import ./LAWS.bend as L

def T(b: Bool) -> Data:
  {b == True{} : Bool}

def F(b: Bool) -> Data:
  {b == False{} : Bool}

def disc(b: Bool) -> Type:
  match b:
    case False{}:
      Unit
    case True{}:
      Empty

def no(e: {False{} == True{} : Bool}) -> Empty:
  %e : disc(_)
  Unit{}

def ex(-b: Bool, e: {False{} == True{} : Bool}) -> T(b):
  Empty.absurd(T(b), no(e))

def exF(-b: Bool, e: {True{} == False{} : Bool}) -> F(b):
  Empty.absurd(F(b), no(Equal.sym(Bool, True{}, False{}, e)))

def contra(-b: Bool, t: T(b), f: F(b)) -> Empty:
  no(Equal.trans(Bool, False{}, b, True{}, Equal.sym(Bool, b, False{}, f), t))

def andl(a: Bool, -b: Bool, e: T(Bool.and(a, b))) -> T(a):
  match a:
    case False{}:
      e
    case True{}:
      {==}

def andr(a: Bool, -b: Bool, e: T(Bool.and(a, b))) -> T(b):
  match a:
    case False{}:
      ex(b, e)
    case True{}:
      e

def andi(-a: Bool, -b: Bool, x: T(a), y: T(b)) -> T(Bool.and(a, b)):
  %Equal.sym(Bool, a, True{}, x) : T(Bool.and(_, b))
  y

def andF(a: Bool, -b: Bool, h: F(Bool.and(a, b)), e: T(a)) -> F(b):
  match a:
    case False{}:
      Empty.absurd(F(b), no(e))
    case True{}:
      h

def orl(-a: Bool, -b: Bool, x: T(a)) -> T(Bool.or(a, b)):
  %Equal.sym(Bool, a, True{}, x) : T(Bool.or(_, b))
  {==}

def orr(a: Bool, -b: Bool, y: T(b)) -> T(Bool.or(a, b)):
  match a:
    case False{}:
      y
    case True{}:
      {==}

def orf(a: Bool, -b: Bool, e: T(Bool.or(a, b)), f: F(a)) -> T(b):
  match a:
    case False{}:
      e
    case True{}:
      ex(b, Equal.sym(Bool, True{}, False{}, f))

def orn(a: Bool, h: T(Bool.or(a, False{}))) -> T(a):
  match a:
    case False{}:
      h
    case True{}:
      {==}

def orE(a: Bool, -b: Bool, -G: Type, e: T(Bool.or(a, b)), f: T(a) -> G, g: T(b) -> G) -> G:
  match a:
    case False{}:
      g(e)
    case True{}:
      f({==})

def byc(b: Bool, -G: Type, f: F(b) -> G, g: T(b) -> G) -> G:
  match b:
    case False{}:
      f({==})
    case True{}:
      g({==})

def pkE(-A: Type, c: Bool, -P: A -> Type, -x: A, -y: A, f: T(c) -> P(x), g: F(c) -> P(y)) -> P(Bool.pick(A, c, x, y)):
  match c:
    case False{}:
      g({==})
    case True{}:
      f({==})

def orFl(a: Bool, -b: Bool, h: F(Bool.or(a, b))) -> F(a):
  match a:
    case False{}:
      {==}
    case True{}:
      h

def orFr(a: Bool, -b: Bool, h: F(Bool.or(a, b))) -> F(b):
  match a:
    case False{}:
      h
    case True{}:
      exF(b, h)

def orFi(-a: Bool, -b: Bool, x: F(a), y: F(b)) -> F(Bool.or(a, b)):
  %Equal.sym(Bool, a, False{}, x) : F(Bool.or(_, b))
  y

def notT(b: Bool, h: T(Bool.not(b))) -> F(b):
  match b:
    case False{}:
      {==}
    case True{}:
      Equal.sym(Bool, False{}, True{}, h)

def notF(-b: Bool, h: F(b)) -> T(Bool.not(b)):
  %Equal.sym(Bool, b, False{}, h) : T(Bool.not(_))
  {==}

def nor(a: Bool, -b: Bool, h: T(Bool.or(Bool.not(a), b)), e: T(a)) -> T(b):
  match a:
    case False{}:
      ex(b, e)
    case True{}:
      h

def norL(a: Bool, -b: Bool, e: F(Bool.or(Bool.not(a), b))) -> T(a):
  match a:
    case False{}:
      Equal.sym(Bool, True{}, False{}, e)
    case True{}:
      {==}

def dm(a: Bool, -b: Bool, h: F(Bool.and(Bool.not(a), b)), e: T(b)) -> T(a):
  match a:
    case False{}:
      Empty.absurd(T(False{}), contra(b, e, h))
    case True{}:
      {==}

def orsw(a: Bool, b: Bool, -c: Bool, h: T(Bool.or(Bool.or(a, b), c))) -> T(Bool.or(b, Bool.or(a, c))):
  match a b:
    case False{} False{}:
      h
    case False{} True{}:
      {==}
    case True{} False{}:
      {==}
    case True{} True{}:
      {==}

# Numbers

def sub(-P: Nat -> Type, -a: Nat, -b: Nat, e: {a == b : Nat}, p: P(a)) -> P(b):
  %e : P(_)
  p

def bus(-P: Nat -> Type, -a: Nat, -b: Nat, e: {a == b : Nat}, p: P(b)) -> P(a):
  %Equal.sym(Nat, a, b, e) : P(_)
  p

def eqN(+a: Nat, +b: Nat, e: T(Nat.is_eq(a, b))) -> {a == b : Nat}:
  match a b:
    case 0n 0n:
      {==}
    case 0n 1n+q:
      Empty.absurd({0n == 1n+q : Nat}, no(e))
    case 1n+p 0n:
      Empty.absurd({1n+p == 0n : Nat}, no(e))
    case 1n+p 1n+q:
      %eqN(p, q, e) : {1n+p == 1n+_ : Nat}
      {==}

def rfl(a: Nat) -> T(Nat.is_eq(a, a)):
  match a:
    case 0n:
      {==}
    case 1n+p:
      rfl(p)

def eqsym(a: Nat, b: Nat) -> {Nat.is_eq(a, b) == Nat.is_eq(b, a) : Bool}:
  match a b:
    case 0n 0n:
      {==}
    case 0n 1n+q:
      {==}
    case 1n+p 0n:
      {==}
    case 1n+p 1n+q:
      eqsym(p, q)

def sm(+a: Nat, +b: Nat, e: T(Nat.is_eq(a, b))) -> T(Nat.is_eq(b, a)):
  %eqsym(a, b) : T(_)
  e

def smF(+a: Nat, +b: Nat, e: F(Nat.is_eq(a, b))) -> F(Nat.is_eq(b, a)):
  %eqsym(a, b) : F(_)
  e

def lt0(c: Nat, e: T(Nat.is_lt(c, 0n))) -> T(False{}):
  match c:
    case 0n:
      e
    case 1n+q:
      e

def lts(d: Nat, p: Nat, e: T(Nat.is_lt(d, 1n+p)), h: F(Nat.is_eq(d, p))) -> T(Nat.is_lt(d, p)):
  match d p:
    case 0n 0n:
      Equal.sym(Bool, True{}, False{}, h)
    case 0n 1n+q:
      {==}
    case 1n+c 0n:
      lt0(c, e)
    case 1n+c 1n+q:
      lts(c, q, e, h)

def le0(n: Nat) -> T(Nat.is_le(0n, n)):
  match n:
    case 0n:
      {==}
    case 1n+p:
      {==}

def nle(m: Nat, e: T(Nat.is_le(1n+m, m))) -> Empty:
  match m:
    case 0n:
      no(e)
    case 1n+p:
      nle(p, e)

def dz(n: Nat) -> Type:
  match n:
    case 0n:
      Unit
    case 1n+p:
      Empty

def nz(-p: Nat, e: {0n == 1n+p : Nat}) -> Empty:
  %e : dz(_)
  Unit{}

def prd(n: Nat) -> Nat:
  match n:
    case 0n:
      0n
    case 1n+p:
      p

def adds(+a: Nat, +b: Nat) -> {Nat.add(a, 1n+b) == 1n+Nat.add(a, b) : Nat}:
  match a:
    case 0n:
      {==}
    case 1n+p:
      Equal.cong(Nat, Nat, (k => 1n+k), Nat.add(p, 1n+b), 1n+Nat.add(p, b), adds(p, b))

def add0(+a: Nat) -> {Nat.add(a, 0n) == a : Nat}:
  match a:
    case 0n:
      {==}
    case 1n+p:
      Equal.cong(Nat, Nat, (k => 1n+k), Nat.add(p, 0n), p, add0(p))

# Lists

def len(xs: List<&2, Nat>) -> Nat:
  List.length(&2, Nat, xs)

def rv(xs: List<&2, Nat>, acc: List<&2, Nat>) -> List<&2, Nat>:
  List.reverse.go(&2, Nat, xs, acc)

def rem_len(xs: List<&2, Nat>, +x: Nat, h: T(S.mem(xs, x))) -> {len(xs) == 1n+len(C.rem(xs, x)) : Nat}:
  match xs:
    case Nil{}:
      Empty.absurd({0n == 1n : Nat}, no(h))
    case Con{+a, +t}:
      pkE(List<&2, Nat>, Nat.is_eq(x, a), (z => {1n+len(t) == 1n+len(z) : Nat}), t, a <> C.rem(t, x),
        (e => {==}),
        (e => Equal.cong(Nat, Nat, (k => 1n+k), len(t), 1n+len(C.rem(t, x)),
          rem_len(t, x, orf(Nat.is_eq(x, a), S.mem(t, x), h, smF(a, x, smF(x, a, e)))))))

def rem_mem(xs: List<&2, Nat>, +x: Nat, +y: Nat, +h: T(S.mem(xs, y)), +n: F(Nat.is_eq(y, x))) -> T(S.mem(C.rem(xs, x), y)):
  match xs:
    case Nil{}:
      h
    case Con{+a, +t}:
      pkE(List<&2, Nat>, Nat.is_eq(x, a), (z => T(S.mem(z, y))), t, a <> C.rem(t, x),
        (e => orf(Nat.is_eq(y, a), S.mem(t, y), h, sub((z => F(Nat.is_eq(y, z))), x, a, eqN(x, a, e), n))),
        (e => orE(Nat.is_eq(y, a), S.mem(t, y), T(S.mem(a <> C.rem(t, x), y)), h,
          (q => orl(Nat.is_eq(y, a), S.mem(C.rem(t, x), y), q)),
          (q => orr(Nat.is_eq(y, a), S.mem(C.rem(t, x), y), rem_mem(t, x, y, q, n))))))

def holds_rem(t: List<&2, Nat>, +b: List<&2, Nat>, +x: Nat, +h: F(S.mem(t, x)), +g: T(S.holds(t, b))) -> T(S.holds(t, C.rem(b, x))):
  match t:
    case Nil{}:
      {==}
    case Con{+y, +r}:
      andi(S.mem(C.rem(b, x), y), S.holds(r, C.rem(b, x)),
        rem_mem(b, x, y, andl(S.mem(b, y), S.holds(r, b), g), smF(x, y, orFl(Nat.is_eq(x, y), S.mem(r, x), h))),
        holds_rem(r, b, x, orFr(Nat.is_eq(x, y), S.mem(r, x), h), andr(S.mem(b, y), S.holds(r, b), g)))

def pigeon(a: List<&2, Nat>, +b: List<&2, Nat>, +h: T(S.distinct(a)), +g: T(S.holds(a, b))) -> T(Nat.is_le(len(a), len(b))):
  match a:
    case Nil{}:
      le0(len(b))
    case Con{+x, +t}:
      bus((z => T(Nat.is_le(1n+len(t), z))), len(b), 1n+len(C.rem(b, x)),
        rem_len(b, x, andl(S.mem(b, x), S.holds(t, b), g)),
        pigeon(t, C.rem(b, x), andr(Bool.not(S.mem(t, x)), S.distinct(t), h),
          holds_rem(t, b, x, notT(S.mem(t, x), andl(Bool.not(S.mem(t, x)), S.distinct(t), h)), andr(S.mem(b, x), S.holds(t, b), g))))

def rlen(+k: Nat, +acc: List<&2, Nat>) -> {len(List.range.go(k, acc)) == Nat.add(k, len(acc)) : Nat}:
  match k:
    case 0n:
      {==}
    case 1n+p:
      Equal.trans(Nat, len(List.range.go(p, p <> acc)), Nat.add(p, 1n+len(acc)), 1n+Nat.add(p, len(acc)),
        rlen(p, p <> acc), adds(p, len(acc)))

def revlen(xs: List<&2, Nat>, +acc: List<&2, Nat>) -> {len(rv(xs, acc)) == Nat.add(len(xs), len(acc)) : Nat}:
  match xs:
    case Nil{}:
      {==}
    case Con{+h, +t}:
      Equal.trans(Nat, len(rv(t, h <> acc)), Nat.add(len(t), 1n+len(acc)), 1n+Nat.add(len(t), len(acc)),
        revlen(t, h <> acc), adds(len(t), len(acc)))

def revmem(xs: List<&2, Nat>, +acc: List<&2, Nat>, +y: Nat, h: T(Bool.or(S.mem(xs, y), S.mem(acc, y)))) -> T(S.mem(rv(xs, acc), y)):
  match xs:
    case Nil{}:
      h
    case Con{+a, +t}:
      revmem(t, a <> acc, y, orsw(Nat.is_eq(y, a), S.mem(t, y), S.mem(acc, y), h))

# Searching for a ready task

def bad(rest: List<&2, Nat>, +es: List<&2, S.Pr>, +seen: List<&2, Nat>) -> Bool:
  match rest:
    case Nil{}:
      True{}
    case Con{h, t}:
      Bool.and(Bool.not(S.ready(es, h, seen)), bad(t, es, seen))

def FO(m: Maybe<&2, Nat>, +rest: List<&2, Nat>, +es: List<&2, S.Pr>, +seen: List<&2, Nat>) -> Data:
  match m:
    case None{}:
      T(bad(rest, es, seen))
    case Some{+x}:
      T(Bool.and(S.mem(rest, x), S.ready(es, x, seen)))

def fostep(m: Maybe<&2, Nat>, +h: Nat, +t: List<&2, Nat>, +es: List<&2, S.Pr>, +seen: List<&2, Nat>, e: F(S.ready(es, h, seen)), +k: FO(m, t, es, seen)) -> FO(m, h <> t, es, seen):
  match m:
    case None{}:
      andi(Bool.not(S.ready(es, h, seen)), bad(t, es, seen), notF(S.ready(es, h, seen), e), k)
    case Some{+x}:
      andi(S.mem(h <> t, x), S.ready(es, x, seen),
        orr(Nat.is_eq(x, h), S.mem(t, x), andl(S.mem(t, x), S.ready(es, x, seen), k)),
        andr(S.mem(t, x), S.ready(es, x, seen), k))

def findok(rest: List<&2, Nat>, +es: List<&2, S.Pr>, +seen: List<&2, Nat>) -> FO(C.find(rest, es, seen), rest, es, seen):
  match rest:
    case Nil{}:
      {==}
    case Con{+h, +t}:
      pkE(Maybe<&2, Nat>, S.ready(es, h, seen), (z => FO(z, h <> t, es, seen)), Some{h}, C.find(t, es, seen),
        (e => andi(S.mem(h <> t, h), S.ready(es, h, seen), orl(Nat.is_eq(h, h), S.mem(t, h), rfl(h)), e)),
        (e => fostep(C.find(t, es, seen), h, t, es, seen, e, findok(t, es, seen))))

def bad_get(rest: List<&2, Nat>, +es: List<&2, S.Pr>, +seen: List<&2, Nat>, +x: Nat, +b: T(bad(rest, es, seen)), m: T(S.mem(rest, x))) -> F(S.ready(es, x, seen)):
  match rest:
    case Nil{}:
      Empty.absurd(F(S.ready(es, x, seen)), no(m))
    case Con{+h, +t}:
      orE(Nat.is_eq(x, h), S.mem(t, x), F(S.ready(es, x, seen)), m,
        (q => bus((z => F(S.ready(es, z, seen))), x, h, eqN(x, h, q),
          notT(S.ready(es, h, seen), andl(Bool.not(S.ready(es, h, seen)), bad(t, es, seen), b)))),
        (q => bad_get(t, es, seen, x, andr(Bool.not(S.ready(es, h, seen)), bad(t, es, seen), b), q)))

# Every task below k is placed or waiting.

def cov(+k: Nat, +seen: List<&2, Nat>, +rest: List<&2, Nat>) -> Bool:
  match k:
    case 0n:
      True{}
    case 1n+p:
      Bool.and(Bool.or(S.mem(seen, p), S.mem(rest, p)), cov(p, seen, rest))

def cs1(+seen: List<&2, Nat>, +rest: List<&2, Nat>, +x: Nat, +y: Nat, h: T(Bool.or(S.mem(seen, y), S.mem(rest, y)))) -> T(Bool.or(S.mem(x <> seen, y), S.mem(C.rem(rest, x), y))):
  orE(S.mem(seen, y), S.mem(rest, y), T(Bool.or(S.mem(x <> seen, y), S.mem(C.rem(rest, x), y))), h,
    (q => orl(S.mem(x <> seen, y), S.mem(C.rem(rest, x), y), orr(Nat.is_eq(y, x), S.mem(seen, y), q))),
    (+q => byc(Nat.is_eq(y, x), T(Bool.or(S.mem(x <> seen, y), S.mem(C.rem(rest, x), y))),
      (f => orr(S.mem(x <> seen, y), S.mem(C.rem(rest, x), y), rem_mem(rest, x, y, q, f))),
      (f => orl(S.mem(x <> seen, y), S.mem(C.rem(rest, x), y), orl(Nat.is_eq(y, x), S.mem(seen, y), f))))))

def cov_step(+k: Nat, +seen: List<&2, Nat>, +rest: List<&2, Nat>, +x: Nat, +h: T(cov(k, seen, rest))) -> T(cov(k, x <> seen, C.rem(rest, x))):
  match k:
    case 0n:
      {==}
    case 1n+p:
      andi(Bool.or(S.mem(x <> seen, p), S.mem(C.rem(rest, x), p)), cov(p, x <> seen, C.rem(rest, x)),
        cs1(seen, rest, x, p, andl(Bool.or(S.mem(seen, p), S.mem(rest, p)), cov(p, seen, rest), h)),
        cov_step(p, seen, rest, x, andr(Bool.or(S.mem(seen, p), S.mem(rest, p)), cov(p, seen, rest), h)))

def cov_get(+k: Nat, +seen: List<&2, Nat>, +rest: List<&2, Nat>, +d: Nat, +h: T(cov(k, seen, rest)), +l: T(Nat.is_lt(d, k))) -> T(Bool.or(S.mem(seen, d), S.mem(rest, d))):
  match k:
    case 0n:
      ex(Bool.or(S.mem(seen, d), S.mem(rest, d)), lt0(d, l))
    case 1n+p:
      byc(Nat.is_eq(d, p), T(Bool.or(S.mem(seen, d), S.mem(rest, d))),
        (f => cov_get(p, seen, rest, d, andr(Bool.or(S.mem(seen, p), S.mem(rest, p)), cov(p, seen, rest), h), lts(d, p, l, f))),
        (f => bus((z => T(Bool.or(S.mem(seen, z), S.mem(rest, z)))), d, p, eqN(d, p, f),
          andl(Bool.or(S.mem(seen, p), S.mem(rest, p)), cov(p, seen, rest), h))))

def rmono(+k: Nat, +acc: List<&2, Nat>, +y: Nat, h: T(S.mem(acc, y))) -> T(S.mem(List.range.go(k, acc), y)):
  match k:
    case 0n:
      h
    case 1n+p:
      rmono(p, p <> acc, y, orr(Nat.is_eq(y, p), S.mem(acc, y), h))

def cov0(+k: Nat, +acc: List<&2, Nat>) -> T(cov(k, Nil{}, List.range.go(k, acc))):
  match k:
    case 0n:
      {==}
    case 1n+p:
      andi(S.mem(List.range.go(p, p <> acc), p), cov(p, Nil{}, List.range.go(p, p <> acc)),
        rmono(p, p <> acc, p, orl(Nat.is_eq(p, p), S.mem(acc, p), rfl(p))),
        cov0(p, p <> acc))

def hr(+k: Nat, +acc: List<&2, Nat>, +seen: List<&2, Nat>, +h: T(cov(k, seen, Nil{})), g: T(S.holds(acc, rv(seen, Nil{})))) -> T(S.holds(List.range.go(k, acc), rv(seen, Nil{}))):
  match k:
    case 0n:
      g
    case 1n+p:
      hr(p, p <> acc, seen,
        andr(Bool.or(S.mem(seen, p), S.mem(Nil{}, p)), cov(p, seen, Nil{}), h),
        andi(S.mem(rv(seen, Nil{}), p), S.holds(acc, rv(seen, Nil{})),
          revmem(seen, Nil{}, p, andl(Bool.or(S.mem(seen, p), S.mem(Nil{}, p)), cov(p, seen, Nil{}), h)), g))

# Links

def fitt(es: List<&2, S.Pr>, +n: Nat, +a: Nat, +b: Nat, +hf: T(S.fits(es, n)), l: T(S.linked(es, a, b))) -> T(Nat.is_lt(a, n)):
  match es:
    case Nil{}:
      ex(Nat.is_lt(a, n), l)
    case Con{S.Pr{+t, +d}, +r}:
      orE(Bool.and(Nat.is_eq(a, t), Nat.is_eq(b, d)), S.linked(r, a, b), T(Nat.is_lt(a, n)), l,
        (q => bus((z => T(Nat.is_lt(z, n))), a, t, eqN(a, t, andl(Nat.is_eq(a, t), Nat.is_eq(b, d), q)),
          andl(Nat.is_lt(t, n), Nat.is_lt(d, n), andl(Bool.and(Nat.is_lt(t, n), Nat.is_lt(d, n)), S.fits(r, n), hf)))),
        (q => fitt(r, n, a, b, andr(Bool.and(Nat.is_lt(t, n), Nat.is_lt(d, n)), S.fits(r, n), hf), q)))

def fitd(es: List<&2, S.Pr>, +n: Nat, +a: Nat, +b: Nat, +hf: T(S.fits(es, n)), l: T(S.linked(es, a, b))) -> T(Nat.is_lt(b, n)):
  match es:
    case Nil{}:
      ex(Nat.is_lt(b, n), l)
    case Con{S.Pr{+t, +d}, +r}:
      orE(Bool.and(Nat.is_eq(a, t), Nat.is_eq(b, d)), S.linked(r, a, b), T(Nat.is_lt(b, n)), l,
        (q => bus((z => T(Nat.is_lt(z, n))), b, d, eqN(b, d, andr(Nat.is_eq(a, t), Nat.is_eq(b, d), q)),
          andr(Nat.is_lt(t, n), Nat.is_lt(d, n), andl(Bool.and(Nat.is_lt(t, n), Nat.is_lt(d, n)), S.fits(r, n), hf)))),
        (q => fitd(r, n, a, b, andr(Bool.and(Nat.is_lt(t, n), Nat.is_lt(d, n)), S.fits(r, n), hf), q)))

def ready_get(es: List<&2, S.Pr>, +h: Nat, +seen: List<&2, Nat>, +d: Nat, +rd: T(S.ready(es, h, seen)), l: T(S.linked(es, h, d))) -> T(S.mem(seen, d)):
  match es:
    case Nil{}:
      ex(S.mem(seen, d), l)
    case Con{S.Pr{+a, +b}, +r}:
      orE(Bool.and(Nat.is_eq(h, a), Nat.is_eq(d, b)), S.linked(r, h, d), T(S.mem(seen, d)), l,
        (+q => bus((z => T(S.mem(seen, z))), d, b, eqN(d, b, andr(Nat.is_eq(h, a), Nat.is_eq(d, b), q)),
          nor(Nat.is_eq(a, h), S.mem(seen, b),
            andl(Bool.or(Bool.not(Nat.is_eq(a, h)), S.mem(seen, b)), S.ready(r, h, seen), rd),
            sm(h, a, andl(Nat.is_eq(h, a), Nat.is_eq(d, b), q))))),
        (q => ready_get(r, h, seen, d, andr(Bool.or(Bool.not(Nat.is_eq(a, h)), S.mem(seen, b)), S.ready(r, h, seen), rd), q)))

# The placed tasks, newest first: each was ready when placed.

def SB(+es: List<&2, S.Pr>, seen: List<&2, Nat>) -> Bool:
  match seen:
    case Nil{}:
      True{}
    case Con{+h, +t}:
      Bool.and(S.ready(es, h, t), SB(es, t))

def sr(xs: List<&2, Nat>, +acc: List<&2, Nat>, +es: List<&2, S.Pr>, +hs: T(SB(es, xs)), g: T(S.sorted(es, acc, xs))) -> T(S.sorted(es, rv(xs, acc), Nil{})):
  match xs:
    case Nil{}:
      g
    case Con{+h, +t}:
      sr(t, h <> acc, es, andr(S.ready(es, h, t), SB(es, t), hs),
        andi(S.ready(es, h, t), S.sorted(es, acc, h <> t), andl(S.ready(es, h, t), SB(es, t), hs), g))

def clo(s: List<&2, Nat>, +es: List<&2, S.Pr>, +y: Nat, +z: Nat, +hs: T(SB(es, s)), m: T(S.mem(s, y)), +l: T(S.linked(es, y, z))) -> T(S.mem(s, z)):
  match s:
    case Nil{}:
      m
    case Con{+h, +r}:
      orE(Nat.is_eq(y, h), S.mem(r, y), T(S.mem(h <> r, z)), m,
        (q => orr(Nat.is_eq(z, h), S.mem(r, z),
          ready_get(es, h, r, z, andl(S.ready(es, h, r), SB(es, r), hs),
            sub((w => T(S.linked(es, w, z))), y, h, eqN(y, h, q), l)))),
        (q => orr(Nat.is_eq(z, h), S.mem(r, z),
          clo(r, es, y, z, andr(S.ready(es, h, r), SB(es, r), hs), q, l))))

def endin(t: List<&2, Nat>, +s: List<&2, Nat>, +es: List<&2, S.Pr>, +y: Nat, +x: Nat, +hs: T(SB(es, s)), m: T(S.mem(s, y)), +c: T(S.chain(es, y <> t)), e: T(S.ends(y <> t, x))) -> T(S.mem(s, x)):
  match t:
    case Nil{}:
      sub((z => T(S.mem(s, z))), y, x, eqN(y, x, e), m)
    case Con{+b, +r}:
      endin(r, s, es, b, x, hs,
        clo(s, es, y, b, hs, m, andl(S.linked(es, y, b), S.chain(es, b <> r), c)),
        andr(S.linked(es, y, b), S.chain(es, b <> r), c), e)

def first(t: List<&2, Nat>, +r: List<&2, Nat>, +es: List<&2, S.Pr>, +x: Nat, +hs: T(SB(es, r)), +rd: T(S.ready(es, x, r)), +c: T(S.chain(es, x <> t)), e: T(S.ends(t, x))) -> T(S.mem(r, x)):
  match t:
    case Nil{}:
      ex(S.mem(r, x), e)
    case Con{+b, +u}:
      endin(u, r, es, b, x, hs,
        ready_get(es, x, r, b, rd, andl(S.linked(es, x, b), S.chain(es, b <> u), c)),
        andr(S.linked(es, x, b), S.chain(es, b <> u), c), e)

def noloop(s: List<&2, Nat>, +es: List<&2, S.Pr>, +x: Nat, +t: List<&2, Nat>, +hs: T(SB(es, s)), m: T(S.mem(s, x)), +c: T(S.chain(es, x <> t)), +e: T(S.ends(t, x))) -> Empty:
  match s:
    case Nil{}:
      no(m)
    case Con{+h, +r}:
      noloop(r, es, x, t, andr(S.ready(es, h, r), SB(es, r), hs),
        orE(Nat.is_eq(x, h), S.mem(r, x), T(S.mem(r, x)), m,
          (q => first(t, r, es, x, andr(S.ready(es, h, r), SB(es, r), hs),
            bus((z => T(S.ready(es, z, r))), x, h, eqN(x, h, q), andl(S.ready(es, h, r), SB(es, r), hs)),
            c, e)),
          (q => q)),
        c, e)

def hin(t: List<&2, Nat>, +h: Nat, +n: Nat, +es: List<&2, S.Pr>, +hf: T(S.fits(es, n)), c: T(S.chain(es, h <> t)), e: T(S.ends(t, h))) -> T(Nat.is_lt(h, n)):
  match t:
    case Nil{}:
      ex(Nat.is_lt(h, n), e)
    case Con{+b, +r}:
      fitt(es, n, h, b, hf, andl(S.linked(es, h, b), S.chain(es, b <> r), c))

def nolo2(+h: Nat, +t: List<&2, Nat>, +n: Nat, +es: List<&2, S.Pr>, +seen: List<&2, Nat>, +hf: T(S.fits(es, n)), +hc: T(cov(n, seen, Nil{})), +hs: T(SB(es, seen)), +e: T(S.ends(t, h)), +c: T(S.chain(es, h <> t))) -> Empty:
  noloop(seen, es, h, t, hs,
    orn(S.mem(seen, h), cov_get(n, seen, Nil{}, h, hc, hin(t, h, n, es, hf, c, e))),
    c, e)

def nolo(p: List<&2, Nat>, +n: Nat, +es: List<&2, S.Pr>, +seen: List<&2, Nat>, +hf: T(S.fits(es, n)), +hc: T(cov(n, seen, Nil{})), +hs: T(SB(es, seen)), +l: T(S.loop(es, p))) -> Empty:
  match p:
    case Nil{}:
      no(l)
    case Con{+h, +t}:
      nolo2(h, t, n, es, seen, hf, hc, hs,
        andl(S.ends(t, h), Bool.and(S.distinct(t), S.chain(es, h <> t)), l),
        andr(S.distinct(t), S.chain(es, h <> t),
          andr(S.ends(t, h), Bool.and(S.distinct(t), S.chain(es, h <> t)), l)))

def ordp(+n: Nat, +es: List<&2, S.Pr>, +seen: List<&2, Nat>, +hc: T(cov(n, seen, Nil{})), +hs: T(SB(es, seen)), ha: {len(seen) == n : Nat}) -> T(S.order(n, es, rv(seen, Nil{}))):
  andi(Nat.is_eq(len(rv(seen, Nil{})), n), Bool.and(S.holds(List.range(n), rv(seen, Nil{})), S.sorted(es, rv(seen, Nil{}), Nil{})),
    bus((z => T(Nat.is_eq(z, n))), len(rv(seen, Nil{})), n,
      Equal.trans(Nat, len(rv(seen, Nil{})), Nat.add(len(seen), 0n), n, revlen(seen, Nil{}),
        Equal.trans(Nat, Nat.add(len(seen), 0n), len(seen), n, add0(len(seen)), ha)),
      rfl(n)),
    andi(S.holds(List.range(n), rv(seen, Nil{})), S.sorted(es, rv(seen, Nil{}), Nil{}),
      hr(n, Nil{}, seen, hc, {==}),
      sr(seen, Nil{}, es, hs, {==})))

def cnil(rest: List<&2, Nat>, +n: Nat, +seen: List<&2, Nat>, hl: {len(rest) == 0n : Nat}, hc: T(cov(n, seen, rest))) -> T(cov(n, seen, Nil{})):
  match rest:
    case Nil{}:
      hc
    case Con{+h, +t}:
      Empty.absurd(T(cov(n, seen, Nil{})), nz(len(t), Equal.sym(Nat, 1n+len(t), 0n, hl)))

# The walk

def wk(a: Bool, b: Bool, -c: Bool, h: T(Bool.and(b, c))) -> T(Bool.and(Bool.or(a, b), c)):
  match a:
    case False{}:
      h
    case True{}:
      andr(b, c, h)

def nxtok(es: List<&2, S.Pr>, +i: Nat, +seen: List<&2, Nat>, +h: F(S.ready(es, i, seen))) -> T(Bool.and(S.linked(es, i, C.nxt(es, i, seen)), Bool.not(S.mem(seen, C.nxt(es, i, seen))))):
  match es:
    case Nil{}:
      Empty.absurd(T(Bool.and(False{}, Bool.not(S.mem(seen, i)))), no(Equal.sym(Bool, True{}, False{}, h)))
    case Con{S.Pr{+a, +b}, +r}:
      pkE(Nat, Bool.or(Bool.not(Nat.is_eq(a, i)), S.mem(seen, b)),
        (z => T(Bool.and(Bool.or(Bool.and(Nat.is_eq(i, a), Nat.is_eq(z, b)), S.linked(r, i, z)), Bool.not(S.mem(seen, z))))),
        C.nxt(r, i, seen), b,
        (e => wk(Bool.and(Nat.is_eq(i, a), Nat.is_eq(C.nxt(r, i, seen), b)), S.linked(r, i, C.nxt(r, i, seen)), Bool.not(S.mem(seen, C.nxt(r, i, seen))),
          nxtok(r, i, seen, andF(Bool.or(Bool.not(Nat.is_eq(a, i)), S.mem(seen, b)), S.ready(r, i, seen), h, e)))),
        (+e => andi(Bool.or(Bool.and(Nat.is_eq(i, a), Nat.is_eq(b, b)), S.linked(r, i, b)), Bool.not(S.mem(seen, b)),
          orl(Bool.and(Nat.is_eq(i, a), Nat.is_eq(b, b)), S.linked(r, i, b),
            andi(Nat.is_eq(i, a), Nat.is_eq(b, b), sm(a, i, norL(Nat.is_eq(a, i), S.mem(seen, b), e)), rfl(b))),
          notF(S.mem(seen, b), orFr(Bool.not(Nat.is_eq(a, i)), S.mem(seen, b), e)))))

def lnk(+i: Nat, +es: List<&2, S.Pr>, +rest: List<&2, Nat>, +seen: List<&2, Nat>, +hb: T(bad(rest, es, seen)), +mi: T(S.mem(rest, i))) -> T(S.linked(es, i, C.nxt(es, i, seen))):
  andl(S.linked(es, i, C.nxt(es, i, seen)), Bool.not(S.mem(seen, C.nxt(es, i, seen))),
    nxtok(es, i, seen, bad_get(rest, es, seen, i, hb, mi)))

def stp(+i: Nat, +n: Nat, +es: List<&2, S.Pr>, +rest: List<&2, Nat>, +seen: List<&2, Nat>, +hf: T(S.fits(es, n)), +hc: T(cov(n, seen, rest)), +hb: T(bad(rest, es, seen)), +mi: T(S.mem(rest, i))) -> T(S.mem(rest, C.nxt(es, i, seen))):
  orf(S.mem(seen, C.nxt(es, i, seen)), S.mem(rest, C.nxt(es, i, seen)),
    cov_get(n, seen, rest, C.nxt(es, i, seen), hc,
      fitd(es, n, i, C.nxt(es, i, seen), hf, lnk(i, es, rest, seen, hb, mi))),
    notT(S.mem(seen, C.nxt(es, i, seen)),
      andr(S.linked(es, i, C.nxt(es, i, seen)), Bool.not(S.mem(seen, C.nxt(es, i, seen))),
        nxtok(es, i, seen, bad_get(rest, es, seen, i, hb, mi)))))

def tc0(k: Nat, +i: Nat, +n: Nat, +es: List<&2, S.Pr>, +rest: List<&2, Nat>, +seen: List<&2, Nat>, +hf: T(S.fits(es, n)), +hc: T(cov(n, seen, rest)), +hb: T(bad(rest, es, seen)), +mi: T(S.mem(rest, i))) -> T(S.chain(es, i <> C.trace(k, C.nxt(es, i, seen), es, seen))):
  match k:
    case 0n:
      {==}
    case 1n+p:
      andi(S.linked(es, i, C.nxt(es, i, seen)),
        S.chain(es, C.nxt(es, i, seen) <> C.trace(p, C.nxt(es, C.nxt(es, i, seen), seen), es, seen)),
        lnk(i, es, rest, seen, hb, mi),
        tc0(p, C.nxt(es, i, seen), n, es, rest, seen, hf, hc, hb, stp(i, n, es, rest, seen, hf, hc, hb, mi)))

def trch(k: Nat, +i: Nat, +n: Nat, +es: List<&2, S.Pr>, +rest: List<&2, Nat>, +seen: List<&2, Nat>, +hf: T(S.fits(es, n)), +hc: T(cov(n, seen, rest)), +hb: T(bad(rest, es, seen)), +mi: T(S.mem(rest, i))) -> T(S.chain(es, C.trace(k, i, es, seen))):
  match k:
    case 0n:
      {==}
    case 1n+p:
      tc0(p, i, n, es, rest, seen, hf, hc, hb, mi)

def trh(k: Nat, +i: Nat, +n: Nat, +es: List<&2, S.Pr>, +rest: List<&2, Nat>, +seen: List<&2, Nat>, +hf: T(S.fits(es, n)), +hc: T(cov(n, seen, rest)), +hb: T(bad(rest, es, seen)), +mi: T(S.mem(rest, i))) -> T(S.holds(C.trace(k, i, es, seen), rest)):
  match k:
    case 0n:
      {==}
    case 1n+p:
      andi(S.mem(rest, i), S.holds(C.trace(p, C.nxt(es, i, seen), es, seen), rest), mi,
        trh(p, C.nxt(es, i, seen), n, es, rest, seen, hf, hc, hb, stp(i, n, es, rest, seen, hf, hc, hb, mi)))

def trlen(+k: Nat, +i: Nat, +es: List<&2, S.Pr>, +seen: List<&2, Nat>) -> {len(C.trace(k, i, es, seen)) == k : Nat}:
  match k:
    case 0n:
      {==}
    case 1n+p:
      Equal.cong(Nat, Nat, (z => 1n+z), len(C.trace(p, C.nxt(es, i, seen), es, seen)), p,
        trlen(p, C.nxt(es, i, seen), es, seen))

def gd(+es: List<&2, S.Pr>, +w: List<&2, Nat>) -> Bool:
  Bool.and(Bool.not(S.distinct(w)), S.chain(es, w))

def growok(f: Nat, +m: Nat, +i: Nat, +n: Nat, +es: List<&2, S.Pr>, +rest: List<&2, Nat>, +seen: List<&2, Nat>, +hf: T(S.fits(es, n)), +hc: T(cov(n, seen, rest)), +hb: T(bad(rest, es, seen)), +mi: T(S.mem(rest, i)), +hl: {len(rest) == m : Nat}) -> T(gd(es, C.grow(f, m, i, es, seen))):
  match f:
    case 0n:
      andi(Bool.not(S.distinct(C.trace(1n+m, i, es, seen))), S.chain(es, C.trace(1n+m, i, es, seen)),
        notF(S.distinct(C.trace(1n+m, i, es, seen)),
          byc(S.distinct(C.trace(1n+m, i, es, seen)), F(S.distinct(C.trace(1n+m, i, es, seen))),
            (e => e),
            (e => Empty.absurd(F(S.distinct(C.trace(1n+m, i, es, seen))),
              nle(m, sub((z => T(Nat.is_le(z, m))), len(C.trace(1n+m, i, es, seen)), 1n+m, trlen(1n+m, i, es, seen),
                sub((z => T(Nat.is_le(len(C.trace(1n+m, i, es, seen)), z))), len(rest), m, hl,
                  pigeon(C.trace(1n+m, i, es, seen), rest, e, trh(1n+m, i, n, es, rest, seen, hf, hc, hb, mi))))))))),
        trch(1n+m, i, n, es, rest, seen, hf, hc, hb, mi))
    case 1n+(+p):
      pkE(List<&2, Nat>, S.distinct(C.trace(Nat.sub(m, p), i, es, seen)), (z => T(gd(es, z))),
        C.grow(p, m, i, es, seen), C.trace(Nat.sub(m, p), i, es, seen),
        (e => growok(p, m, i, n, es, rest, seen, hf, hc, hb, mi, hl)),
        (e => andi(Bool.not(S.distinct(C.trace(Nat.sub(m, p), i, es, seen))), S.chain(es, C.trace(Nat.sub(m, p), i, es, seen)),
          notF(S.distinct(C.trace(Nat.sub(m, p), i, es, seen)), e),
          trch(Nat.sub(m, p), i, n, es, rest, seen, hf, hc, hb, mi))))

# Cutting the loop out of the walk

def chtl(t: List<&2, Nat>, +h: Nat, +es: List<&2, S.Pr>, c: T(S.chain(es, h <> t))) -> T(S.chain(es, t)):
  match t:
    case Nil{}:
      {==}
    case Con{+b, +r}:
      andr(S.linked(es, h, b), S.chain(es, b <> r), c)

def econs(u: List<&2, Nat>, +a: Nat, +h: Nat, q: T(S.ends(u, h))) -> T(S.ends(a <> u, h)):
  match u:
    case Nil{}:
      ex(Nat.is_eq(a, h), q)
    case Con{+b, +v}:
      q

def ue(t: List<&2, Nat>, +h: Nat, +m: T(S.mem(t, h))) -> T(S.ends(C.until(t, h), h)):
  match t:
    case Nil{}:
      m
    case Con{+a, +r}:
      pkE(List<&2, Nat>, Nat.is_eq(a, h), (z => T(S.ends(a <> z, h))), Nil{}, C.until(r, h),
        (e => e),
        (e => econs(C.until(r, h), a, h, ue(r, h, orf(Nat.is_eq(h, a), S.mem(r, h), m, smF(a, h, e))))))

def um(t: List<&2, Nat>, +x: Nat, +y: Nat, +h: F(S.mem(t, y))) -> F(S.mem(C.until(t, x), y)):
  match t:
    case Nil{}:
      h
    case Con{+a, +r}:
      pkE(List<&2, Nat>, Nat.is_eq(a, x), (z => F(S.mem(a <> z, y))), Nil{}, C.until(r, x),
        (e => orFi(Nat.is_eq(y, a), False{}, orFl(Nat.is_eq(y, a), S.mem(r, y), h), {==})),
        (e => orFi(Nat.is_eq(y, a), S.mem(C.until(r, x), y), orFl(Nat.is_eq(y, a), S.mem(r, y), h),
          um(r, x, y, orFr(Nat.is_eq(y, a), S.mem(r, y), h)))))

def ud(t: List<&2, Nat>, +x: Nat, +d: T(S.distinct(t))) -> T(S.distinct(C.until(t, x))):
  match t:
    case Nil{}:
      {==}
    case Con{+a, +r}:
      pkE(List<&2, Nat>, Nat.is_eq(a, x), (z => T(S.distinct(a <> z))), Nil{}, C.until(r, x),
        (e => {==}),
        (e => andi(Bool.not(S.mem(C.until(r, x), a)), S.distinct(C.until(r, x)),
          notF(S.mem(C.until(r, x), a), um(r, x, a, notT(S.mem(r, a), andl(Bool.not(S.mem(r, a)), S.distinct(r), d)))),
          ud(r, x, andr(Bool.not(S.mem(r, a)), S.distinct(r), d)))))

def uc(t: List<&2, Nat>, +a: Nat, +es: List<&2, S.Pr>, +x: Nat, +c: T(S.chain(es, a <> t))) -> T(S.chain(es, a <> C.until(t, x))):
  match t:
    case Nil{}:
      {==}
    case Con{+b, +r}:
      pkE(List<&2, Nat>, Nat.is_eq(b, x), (z => T(S.chain(es, Con{a, Con{b, z}}))), Nil{}, C.until(r, x),
        (e => andi(S.linked(es, a, b), S.chain(es, b <> Nil{}), andl(S.linked(es, a, b), S.chain(es, b <> r), c), {==})),
        (e => andi(S.linked(es, a, b), S.chain(es, b <> C.until(r, x)), andl(S.linked(es, a, b), S.chain(es, b <> r), c),
          uc(r, b, es, x, andr(S.linked(es, a, b), S.chain(es, b <> r), c)))))

def cutok(w: List<&2, Nat>, +es: List<&2, S.Pr>, +g: T(gd(es, w))) -> T(S.loop(es, C.cut(w))):
  match w:
    case Nil{}:
      g
    case Con{+h, +t}:
      pkE(List<&2, Nat>, S.distinct(t), (z => T(S.loop(es, z))), h <> C.until(t, h), C.cut(t),
        (+e => andi(S.ends(C.until(t, h), h), Bool.and(S.distinct(C.until(t, h)), S.chain(es, h <> C.until(t, h))),
          ue(t, h, dm(S.mem(t, h), S.distinct(t),
            notT(S.distinct(h <> t), andl(Bool.not(S.distinct(h <> t)), S.chain(es, h <> t), g)), e)),
          andi(S.distinct(C.until(t, h)), S.chain(es, h <> C.until(t, h)),
            ud(t, h, e),
            uc(t, h, es, h, andr(Bool.not(S.distinct(h <> t)), S.chain(es, h <> t), g))))),
        (e => cutok(t, es, andi(Bool.not(S.distinct(t)), S.chain(es, t), notF(S.distinct(t), e),
          chtl(t, h, es, andr(Bool.not(S.distinct(h <> t)), S.chain(es, h <> t), g))))))

def loopok(rest: List<&2, Nat>, +p: Nat, +n: Nat, +es: List<&2, S.Pr>, +seen: List<&2, Nat>, +hf: T(S.fits(es, n)), +hc: T(cov(n, seen, rest)), +hb: T(bad(rest, es, seen)), +hl: {len(rest) == 1n+p : Nat}) -> S.Good(n, es, C.loopy(rest, 1n+p, es, seen)):
  match rest:
    case Nil{}:
      Empty.absurd(T(False{}), nz(p, hl))
    case Con{+h, +t}:
      cutok(C.grow(1n+p, 1n+p, h, es, seen), es,
        growok(1n+p, 1n+p, h, n, es, h <> t, seen, hf, hc, hb,
          orl(Nat.is_eq(h, h), S.mem(t, h), rfl(h)), hl))

# The main loop

def gook(fuel: Nat, m: Maybe<&2, Nat>, +n: Nat, +es: List<&2, S.Pr>, +rest: List<&2, Nat>, +seen: List<&2, Nat>, +hf: T(S.fits(es, n)), +hc: T(cov(n, seen, rest)), +hs: T(SB(es, seen)), +hl: {len(rest) == fuel : Nat}, +ha: {Nat.add(fuel, len(seen)) == n : Nat}, +fo: FO(m, rest, es, seen)) -> S.Good(n, es, C.go(fuel, m, es, rest, seen)):
  match fuel m:
    case 0n _:
      (ordp(n, es, seen, cnil(rest, n, seen, hl, hc), hs, ha),
        (p => l => nolo(p, n, es, seen, hf, cnil(rest, n, seen, hl, hc), hs, l)))
    case 1n+(+p) None{}:
      loopok(rest, p, n, es, seen, hf, hc, fo, hl)
    case 1n+(+p) Some{+x}:
      gook(p, C.find(C.rem(rest, x), es, x <> seen), n, es, C.rem(rest, x), x <> seen, hf,
        cov_step(n, seen, rest, x, hc),
        andi(S.ready(es, x, seen), SB(es, seen), andr(S.mem(rest, x), S.ready(es, x, seen), fo), hs),
        Equal.cong(Nat, Nat, (k => prd(k)), 1n+len(C.rem(rest, x)), 1n+p,
          Equal.trans(Nat, 1n+len(C.rem(rest, x)), len(rest), 1n+p,
            Equal.sym(Nat, len(rest), 1n+len(C.rem(rest, x)),
              rem_len(rest, x, andl(S.mem(rest, x), S.ready(es, x, seen), fo))),
            hl)),
        Equal.trans(Nat, Nat.add(p, 1n+len(seen)), 1n+Nat.add(p, len(seen)), n, adds(p, len(seen)), ha),
        findok(C.rem(rest, x), es, x <> seen))

def L.right(n, es, h):
  gook(n, C.find(List.range(n), es, Nil{}), n, es, List.range(n), Nil{}, h,
    cov0(n, Nil{}),
    {==},
    Equal.trans(Nat, len(List.range(n)), Nat.add(n, 0n), n, rlen(n, Nil{}), add0(n)),
    add0(n),
    findok(List.range(n), es, Nil{}))
