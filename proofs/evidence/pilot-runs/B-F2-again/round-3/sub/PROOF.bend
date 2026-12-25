import Base
import ./SPEC.bend as S
import ./CODE.bend as C
import ./LAWS.bend as L

# Booleans

def disc(b: Bool) -> Type:
  match b:
    case False{}:
      Unit
    case True{}:
      Empty

def no(e: {False{} == True{} : Bool}) -> Empty:
  %e : disc(_)
  Unit{}

# Both halves of a conjunction, handed to k
def split(
  a: Bool, -b: Bool, -R: Type,
  e: {Bool.and(a, b) == True{} : Bool},
  k: {a == True{} : Bool} -> {b == True{} : Bool} -> R
) -> R:
  match a:
    case False{}:
      Empty.absurd(R, no(e))
    case True{}:
      k({==}, e)

# The same fact twice, handed to k
def dup(
  a: Bool, -R: Type,
  e: {a == True{} : Bool},
  k: {a == True{} : Bool} -> {a == True{} : Bool} -> R
) -> R:
  match a:
    case False{}:
      Empty.absurd(R, no(e))
    case True{}:
      k({==}, {==})

def or_l(a: Bool, -b: Bool, e: {a == True{} : Bool}) -> {Bool.or(a, b) == True{} : Bool}:
  match a:
    case False{}:
      Empty.absurd({b == True{} : Bool}, no(e))
    case True{}:
      {==}

def or_r(a: Bool, -b: Bool, e: {b == True{} : Bool}) -> {Bool.or(a, b) == True{} : Bool}:
  match a:
    case False{}:
      e
    case True{}:
      {==}

def or_false(a: Bool, e: {Bool.or(a, False{}) == True{} : Bool}) -> {a == True{} : Bool}:
  match a:
    case False{}:
      e
    case True{}:
      {==}

def weak(p: Bool, q: Bool, -r: Bool, m: {Bool.or(p, r) == True{} : Bool}) -> {Bool.or(p, Bool.or(q, r)) == True{} : Bool}:
  match p:
    case False{}:
      or_r(q, r, m)
    case True{}:
      {==}

def merge(p: Bool, -q: Bool, m: {Bool.or(p, Bool.or(p, q)) == True{} : Bool}) -> {Bool.or(p, q) == True{} : Bool}:
  match p:
    case False{}:
      m
    case True{}:
      {==}

def shuf(p: Bool, q: Bool, -s: Bool, m: {Bool.or(Bool.or(p, q), s) == True{} : Bool}) -> {Bool.or(q, Bool.or(p, s)) == True{} : Bool}:
  match p:
    case False{}:
      m
    case True{}:
      or_r(q, True{}, {==})

def imp(b: Bool, -m: Bool, e: {b == True{} : Bool}, p: {Bool.or(Bool.not(b), m) == True{} : Bool}) -> {m == True{} : Bool}:
  match b:
    case False{}:
      Empty.absurd({m == True{} : Bool}, no(e))
    case True{}:
      p

# Numbers

def nat_eq(+a: Nat, +b: Nat, e: {Nat.is_eq(a, b) == True{} : Bool}) -> {a == b : Nat}:
  match a b:
    case 0n 0n:
      {==}
    case 0n 1n+q:
      Empty.absurd({0n == 1n+q : Nat}, no(e))
    case 1n+p 0n:
      Empty.absurd({1n+p == 0n : Nat}, no(e))
    case 1n+p 1n+q:
      %nat_eq(p, q, e) : {1n+p == 1n+_ : Nat}
      {==}

def nat_refl(a: Nat) -> {Nat.is_eq(a, a) == True{} : Bool}:
  match a:
    case 0n:
      {==}
    case 1n+p:
      nat_refl(p)

def eq_sym(a: Nat, b: Nat, e: {Nat.is_eq(b, a) == True{} : Bool}) -> {Nat.is_eq(a, b) == True{} : Bool}:
  match a b:
    case 0n 0n:
      {==}
    case 0n 1n+q:
      e
    case 1n+p 0n:
      e
    case 1n+p 1n+q:
      eq_sym(p, q, e)

def lt_zero(x: Nat, -s: Bool, e: {Bool.or(Nat.is_lt(x, 0n), s) == True{} : Bool}) -> {s == True{} : Bool}:
  match x:
    case 0n:
      e
    case 1n+p:
      e

def lt_succ(x: Nat, p: Nat, -s: Bool, e: {Bool.or(Nat.is_lt(x, 1n+p), s) == True{} : Bool}) -> {Bool.or(Nat.is_lt(x, p), Bool.or(Nat.is_eq(x, p), s)) == True{} : Bool}:
  match x p:
    case 0n 0n:
      {==}
    case 0n 1n+q:
      {==}
    case 1n+y 0n:
      lt_zero(y, s, e)
    case 1n+y 1n+q:
      lt_succ(y, q, s, e)

# Moving facts along an equality

def link_to(-es: List<&2, S.Pr>, -x: Nat, -a: Nat, -b: Nat, e: {x == a : Nat}, l: {S.linked(es, a, b) == True{} : Bool}) -> {S.linked(es, x, b) == True{} : Bool}:
  %Equal.sym(Nat, x, a, e) : {S.linked(es, _, b) == True{} : Bool}
  l

def ready_to(-es: List<&2, S.Pr>, -x: Nat, -a: Nat, -seen: List<&2, Nat>, e: {x == a : Nat}, l: {S.ready(es, a, seen) == True{} : Bool}) -> {S.ready(es, x, seen) == True{} : Bool}:
  %Equal.sym(Nat, x, a, e) : {S.ready(es, _, seen) == True{} : Bool}
  l

def mem_to(-xs: List<&2, Nat>, -x: Nat, -a: Nat, e: {x == a : Nat}, l: {S.mem(xs, a) == True{} : Bool}) -> {S.mem(xs, x) == True{} : Bool}:
  %Equal.sym(Nat, x, a, e) : {S.mem(xs, _) == True{} : Bool}
  l

def lt_to(-n: Nat, -x: Nat, -a: Nat, e: {x == a : Nat}, l: {Nat.is_lt(a, n) == True{} : Bool}) -> {Nat.is_lt(x, n) == True{} : Bool}:
  %Equal.sym(Nat, x, a, e) : {Nat.is_lt(_, n) == True{} : Bool}
  l

# The order holds every number below n

def holds_pick(
  +x: Nat, +a: Nat, -xs: List<&2, Nat>, -rest: Bool, c: Bool,
  e: {Nat.is_eq(x, a) == c : Bool},
  h: {S.mem(xs, a) == True{} : Bool},
  m: {Bool.or(c, rest) == True{} : Bool},
  rec: {rest == True{} : Bool} -> {S.mem(xs, x) == True{} : Bool}
) -> {S.mem(xs, x) == True{} : Bool}:
  match c:
    case False{}:
      rec(m)
    case True{}:
      mem_to(xs, x, a, nat_eq(x, a, e), h)

def holds_mem(
  ns: List<&2, Nat>, +xs: List<&2, Nat>, +x: Nat,
  ho: {S.holds(ns, xs) == True{} : Bool},
  m: {S.mem(ns, x) == True{} : Bool}
) -> {S.mem(xs, x) == True{} : Bool}:
  match ns:
    case Nil{}:
      Empty.absurd({S.mem(xs, x) == True{} : Bool}, no(m))
    case Con{+a, +r}:
      split(S.mem(xs, a), S.holds(r, xs), {S.mem(xs, x) == True{} : Bool}, ho,
        h1 => h2 =>
          holds_pick(x, a, xs, S.mem(r, x), Nat.is_eq(x, a), {==}, h1, m,
            j => holds_mem(r, xs, x, h2, j)))

def in_range(
  +n: Nat, +acc: List<&2, Nat>, +xs: List<&2, Nat>, +x: Nat,
  ho: {S.holds(List.range.go(n, acc), xs) == True{} : Bool},
  m: {Bool.or(Nat.is_lt(x, n), S.mem(acc, x)) == True{} : Bool}
) -> {S.mem(xs, x) == True{} : Bool}:
  match n:
    case 0n:
      holds_mem(acc, xs, x, ho, lt_zero(x, S.mem(acc, x), m))
    case 1n+p:
      in_range(p, p <> acc, xs, x, ho, lt_succ(x, p, S.mem(acc, x), m))

# A linked task is below n

def fit_pick(
  +x: Nat, +z: Nat, +a: Nat, +d: Nat, -n: Nat, -rest: Bool, c: Bool,
  e: {Bool.and(Nat.is_eq(x, a), Nat.is_eq(z, d)) == c : Bool},
  l: {Bool.or(c, rest) == True{} : Bool},
  u: {Nat.is_lt(a, n) == True{} : Bool},
  rec: {rest == True{} : Bool} -> {Nat.is_lt(x, n) == True{} : Bool}
) -> {Nat.is_lt(x, n) == True{} : Bool}:
  match c:
    case False{}:
      rec(l)
    case True{}:
      split(Nat.is_eq(x, a), Nat.is_eq(z, d), {Nat.is_lt(x, n) == True{} : Bool}, e,
        e1 => e2 => lt_to(n, x, a, nat_eq(x, a, e1), u))

def fit(
  es: List<&2, S.Pr>, +n: Nat, +x: Nat, +z: Nat,
  l: {S.linked(es, x, z) == True{} : Bool},
  f: {S.fits(es, n) == True{} : Bool}
) -> {Nat.is_lt(x, n) == True{} : Bool}:
  match es:
    case Nil{}:
      Empty.absurd({Nat.is_lt(x, n) == True{} : Bool}, no(l))
    case Con{S.Pr{+a, +d}, +r}:
      split(Bool.and(Nat.is_lt(a, n), Nat.is_lt(d, n)), S.fits(r, n), {Nat.is_lt(x, n) == True{} : Bool}, f,
        u => v =>
          split(Nat.is_lt(a, n), Nat.is_lt(d, n), {Nat.is_lt(x, n) == True{} : Bool}, u,
            u1 => u2 =>
              fit_pick(x, z, a, d, n, S.linked(r, x, z), Bool.and(Nat.is_eq(x, a), Nat.is_eq(z, d)), {==}, l, u1,
                m => fit(r, n, x, z, m, v))))

# What a ready task depends on has been seen

def ready_pick(
  +x: Nat, +z: Nat, +a: Nat, +d: Nat, -seen: List<&2, Nat>, -rest: Bool, c: Bool,
  e: {Bool.and(Nat.is_eq(x, a), Nat.is_eq(z, d)) == c : Bool},
  l: {Bool.or(c, rest) == True{} : Bool},
  p: {Bool.or(Bool.not(Nat.is_eq(a, x)), S.mem(seen, d)) == True{} : Bool},
  rec: {rest == True{} : Bool} -> {S.mem(seen, z) == True{} : Bool}
) -> {S.mem(seen, z) == True{} : Bool}:
  match c:
    case False{}:
      rec(l)
    case True{}:
      split(Nat.is_eq(x, a), Nat.is_eq(z, d), {S.mem(seen, z) == True{} : Bool}, e,
        e1 => e2 =>
          mem_to(seen, z, d, nat_eq(z, d, e2),
            imp(Nat.is_eq(a, x), S.mem(seen, d), eq_sym(a, x, e1), p)))

def ready_use(
  es: List<&2, S.Pr>, +x: Nat, +z: Nat, +seen: List<&2, Nat>,
  l: {S.linked(es, x, z) == True{} : Bool},
  rd: {S.ready(es, x, seen) == True{} : Bool}
) -> {S.mem(seen, z) == True{} : Bool}:
  match es:
    case Nil{}:
      Empty.absurd({S.mem(seen, z) == True{} : Bool}, no(l))
    case Con{S.Pr{+a, +d}, +r}:
      split(Bool.or(Bool.not(Nat.is_eq(a, x)), S.mem(seen, d)), S.ready(r, x, seen), {S.mem(seen, z) == True{} : Bool}, rd,
        p => q =>
          ready_pick(x, z, a, d, seen, S.linked(r, x, z), Bool.and(Nat.is_eq(x, a), Nat.is_eq(z, d)), {==}, l, p,
            m => ready_use(r, x, z, seen, m, q)))

# Every task on a loop depends on another task on the loop

def Kont(-es: List<&2, S.Pr>, -x: Nat, -u: List<&2, Nat>) -> Type:
  @z: Nat -> {S.linked(es, x, z) == True{} : Bool} -> {S.mem(u, z) == True{} : Bool} -> Empty

def last(
  +es: List<&2, S.Pr>, +h: Nat, +b: Nat, +x: Nat, +a: Nat,
  lk: {S.linked(es, h, b) == True{} : Bool},
  en: {Nat.is_eq(a, h) == True{} : Bool},
  mx: {Bool.or(Nat.is_eq(x, a), False{}) == True{} : Bool},
  k: Kont(es, x, Con{b, Con{a, Nil{}}})
) -> Empty:
  k(b,
    link_to(es, x, h, b,
      Equal.trans(Nat, x, a, h, nat_eq(x, a, or_false(Nat.is_eq(x, a), mx)), nat_eq(a, h, en)),
      lk),
    or_l(Nat.is_eq(b, b), S.mem(Con{a, Nil{}}, b), nat_refl(b)))

def hop(
  +es: List<&2, S.Pr>, +b: Nat, +x: Nat, +a: Nat, +c: Nat, +r: List<&2, Nat>, q: Bool,
  e: {Nat.is_eq(x, a) == q : Bool},
  l2: {S.linked(es, a, c) == True{} : Bool},
  mx: {Bool.or(q, S.mem(Con{c, r}, x)) == True{} : Bool},
  k: Kont(es, x, Con{b, Con{a, Con{c, r}}}),
  rec: {S.mem(Con{c, r}, x) == True{} : Bool} -> Kont(es, x, Con{b, Con{c, r}}) -> Empty
) -> Empty:
  match q:
    case False{}:
      rec(mx, +z => l => m =>
        k(z, l, weak(Nat.is_eq(z, b), Nat.is_eq(z, a), S.mem(Con{c, r}, z), m)))
    case True{}:
      k(c,
        link_to(es, x, a, c, nat_eq(x, a, e), l2),
        or_r(Nat.is_eq(c, b), S.mem(Con{a, Con{c, r}}, c),
          or_r(Nat.is_eq(c, a), S.mem(Con{c, r}, c),
            or_l(Nat.is_eq(c, c), S.mem(r, c), nat_refl(c)))))

def walk(
  u: List<&2, Nat>, +es: List<&2, S.Pr>, +h: Nat, +b: Nat, +x: Nat,
  lk: {S.linked(es, h, b) == True{} : Bool},
  ch: {S.chain(es, u) == True{} : Bool},
  en: {S.ends(u, h) == True{} : Bool},
  mx: {S.mem(u, x) == True{} : Bool},
  k: Kont(es, x, Con{b, u})
) -> Empty:
  match u:
    case Nil{}:
      no(en)
    case Con{+a, Nil{}}:
      last(es, h, b, x, a, lk, en, mx, k)
    case Con{+a, Con{+c, +r}}:
      split(S.linked(es, a, c), S.chain(es, Con{c, r}), Empty, ch,
        l2 => c2 =>
          hop(es, b, x, a, c, r, Nat.is_eq(x, a), {==}, l2, mx, k,
            m => j => walk(Con{c, r}, es, h, b, x, lk, c2, en, m, j)))

def next(
  t: List<&2, Nat>, +es: List<&2, S.Pr>, +h: Nat, +x: Nat,
  lp: {S.loop(es, Con{h, t}) == True{} : Bool},
  mx: {S.mem(t, x) == True{} : Bool},
  k: Kont(es, x, t)
) -> Empty:
  match t:
    case Nil{}:
      no(mx)
    case Con{+b, +r}:
      split(S.ends(Con{b, r}, h), Bool.and(S.distinct(Con{b, r}), S.chain(es, Con{h, Con{b, r}})), Empty, lp,
        en => d =>
          split(S.distinct(Con{b, r}), S.chain(es, Con{h, Con{b, r}}), Empty, d,
            dd => c =>
              split(S.linked(es, h, b), S.chain(es, Con{b, r}), Empty, c,
                lk => c2 =>
                  walk(Con{b, r}, es, h, b, x, lk, c2, en, mx,
                    +z => l => m => k(z, l, merge(Nat.is_eq(z, b), S.mem(r, z), m))))))

# No task on the loop is ever seen

def Inv(-t: List<&2, Nat>, -seen: List<&2, Nat>) -> Type:
  @y: Nat -> {S.mem(t, y) == True{} : Bool} -> {S.mem(seen, y) == True{} : Bool} -> Empty

def step(
  +es: List<&2, S.Pr>, +seen: List<&2, Nat>, +h: Nat, +t: List<&2, Nat>, +x: Nat, +y: Nat, b: Bool,
  q: {Nat.is_eq(y, x) == b : Bool},
  lp: {S.loop(es, Con{h, t}) == True{} : Bool},
  rd: {S.ready(es, x, seen) == True{} : Bool},
  inv: Inv(t, seen),
  my: {S.mem(t, y) == True{} : Bool},
  s: {Bool.or(b, S.mem(seen, y)) == True{} : Bool}
) -> Empty:
  match b:
    case False{}:
      inv(y, my, s)
    case True{}:
      next(t, es, h, y, lp, my,
        +z => l => m =>
          inv(z, m, ready_use(es, y, z, seen, l, ready_to(es, y, x, seen, nat_eq(y, x, q), rd))))

def run(
  xs: List<&2, Nat>, +es: List<&2, S.Pr>, +seen: List<&2, Nat>, +h: Nat, +t: List<&2, Nat>, +y: Nat,
  lp: {S.loop(es, Con{h, t}) == True{} : Bool},
  sr: {S.sorted(es, xs, seen) == True{} : Bool},
  inv: Inv(t, seen),
  my: {S.mem(t, y) == True{} : Bool},
  mx: {Bool.or(S.mem(xs, y), S.mem(seen, y)) == True{} : Bool}
) -> Empty:
  match xs:
    case Nil{}:
      inv(y, my, mx)
    case Con{+x, +r}:
      split(S.ready(es, x, seen), S.sorted(es, r, Con{x, seen}), Empty, sr,
        rd => s2 =>
          dup(S.loop(es, Con{h, t}), Empty, lp,
            lp1 => lp2 =>
              run(r, es, Con{x, seen}, h, t, y, lp1, s2,
                +w => m => s => step(es, seen, h, t, x, w, Nat.is_eq(w, x), {==}, lp2, rd, inv, m, s),
                my,
                shuf(Nat.is_eq(y, x), S.mem(r, y), S.mem(seen, y), mx))))

def ends_mem(u: List<&2, Nat>, +h: Nat, en: {S.ends(u, h) == True{} : Bool}) -> {S.mem(u, h) == True{} : Bool}:
  match u:
    case Nil{}:
      en
    case Con{+a, Nil{}}:
      or_l(Nat.is_eq(h, a), False{}, eq_sym(h, a, en))
    case Con{+a, Con{+c, +r}}:
      or_r(Nat.is_eq(h, a), S.mem(Con{c, r}, h), ends_mem(Con{c, r}, h, en))

# The first link of the loop puts h below n, so h is in the order
def start(
  +n: Nat, +es: List<&2, S.Pr>, +xs: List<&2, Nat>, +h: Nat, +b: Nat, +r: List<&2, Nat>,
  f: {S.fits(es, n) == True{} : Bool},
  lp: {S.loop(es, Con{h, Con{b, r}}) == True{} : Bool},
  en: {S.ends(Con{b, r}, h) == True{} : Bool},
  lk: {S.linked(es, h, b) == True{} : Bool},
  ho: {S.holds(List.range.go(n, Nil{}), xs) == True{} : Bool},
  sr: {S.sorted(es, xs, Nil{}) == True{} : Bool}
) -> Empty:
  run(xs, es, Nil{}, h, Con{b, r}, h, lp, sr,
    w => m => s => no(s),
    ends_mem(Con{b, r}, h, en),
    or_l(S.mem(xs, h), False{},
      in_range(n, Nil{}, xs, h, ho,
        or_l(Nat.is_lt(h, n), False{}, fit(es, n, h, b, lk, f)))))

def noloop(
  p: List<&2, Nat>, +n: Nat, +es: List<&2, S.Pr>, +xs: List<&2, Nat>,
  f: {S.fits(es, n) == True{} : Bool},
  o: {S.order(n, es, xs) == True{} : Bool},
  lp: {S.loop(es, p) == True{} : Bool}
) -> Empty:
  match p:
    case Nil{}:
      no(lp)
    case Con{+h, Nil{}}:
      no(lp)
    case Con{+h, Con{+b, +r}}:
      dup(S.loop(es, Con{h, Con{b, r}}), Empty, lp,
        lp1 => lp2 =>
          split(S.ends(Con{b, r}, h), Bool.and(S.distinct(Con{b, r}), S.chain(es, Con{h, Con{b, r}})), Empty, lp1,
            en => d =>
              split(S.distinct(Con{b, r}), S.chain(es, Con{h, Con{b, r}}), Empty, d,
                dd => c =>
                  split(S.linked(es, h, b), S.chain(es, Con{b, r}), Empty, c,
                    lk => c2 =>
                      split(Nat.is_eq(List.length(&2, Nat, xs), n), Bool.and(S.holds(List.range(n), xs), S.sorted(es, xs, Nil{})), Empty, o,
                        ln => o2 =>
                          split(S.holds(List.range(n), xs), S.sorted(es, xs, Nil{}), Empty, o2,
                            ho => sr =>
                              start(n, es, xs, h, b, r, f, lp2, en, lk, ho, sr)))))))

# The laws

def L.sound(n, es, a, f, h):
  match a:
    case S.Order{+xs}:
      dup(S.order(n, es, xs),
        {S.order(n, es, xs) == True{} : Bool} & (@p: List<&2, Nat> -> {S.loop(es, p) == True{} : Bool} -> Empty),
        h,
        h1 => h2 => (h1, p => l => noloop(p, n, es, xs, f, h2, l)))
    case S.Loop{+xs}:
      h

def L.complete(n, es, a, f, h):
  match a:
    case S.Order{+xs}:
      (o, g) = h
      o
    case S.Loop{+xs}:
      h
