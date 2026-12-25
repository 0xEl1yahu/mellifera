# Proofs of T1-T6 about code.bend, stated with spec.bend. The theorems are the
# `law`s; everything else is a lemma. Read spec.bend to judge what they say.
import Base
import ./spec.bend as S
import ./code.bend as K

# Booleans
# --------

def T(b: Bool) -> Data:
  {b == True{} : Bool}

def F(b: Bool) -> Data:
  {b == False{} : Bool}

def IsT(b: Bool) -> Type:
  match b:
    case True{}:
      Unit
    case False{}:
      Empty

def tf(+b: Bool, +h: T(b), +g: F(b)) -> Empty:
  %Equal.trans(Bool, True{}, b, False{}, Equal.sym(Bool, b, True{}, h), g) : IsT(_)
  Unit{}

def and_l(+a: Bool, +b: Bool, +h: T(Bool.and(a, b))) -> T(a):
  match a:
    case True{}:
      {==}
    case False{}:
      h

def and_r(+a: Bool, +b: Bool, +h: T(Bool.and(a, b))) -> T(b):
  match a:
    case True{}:
      h
    case False{}:
      match b:
        case True{}:
          {==}
        case False{}:
          h

def and_i(+a: Bool, +b: Bool, +h: T(a), +g: T(b)) -> T(Bool.and(a, b)):
  match a:
    case True{}:
      g
    case False{}:
      h

def or_l(+a: Bool, +b: Bool, +h: T(a)) -> T(Bool.or(a, b)):
  match a:
    case True{}:
      {==}
    case False{}:
      Empty.absurd(T(b), tf(False{}, h, {==}))

def or_r(+a: Bool, +b: Bool, +h: T(b)) -> T(Bool.or(a, b)):
  match a:
    case True{}:
      {==}
    case False{}:
      h

def or_e(+a: Bool, +b: Bool, +h: T(Bool.or(a, b))) -> T(a) | T(b):
  match a:
    case True{}:
      Inl{{==}}
    case False{}:
      Inr{h}

def or_assoc(+a: Bool, +b: Bool, +c: Bool) -> {Bool.or(a, Bool.or(b, c)) == Bool.or(Bool.or(a, b), c) : Bool}:
  match a:
    case True{}:
      {==}
    case False{}:
      {==}

# Either way round for a Bool: the case split every proof below uses.
def split(+b: Bool) -> T(b) | F(b):
  match b:
    case True{}:
      Inl{{==}}
    case False{}:
      Inr{{==}}

# Numbers
# -------

def eq_refl(+a: Nat) -> T(Nat.is_eq(a, a)):
  match a:
    case 0n:
      {==}
    case 1n+p:
      eq_refl(p)

def eq_of(+a: Nat, +b: Nat, +h: T(Nat.is_eq(a, b))) -> {a == b : Nat}:
  match a b:
    case 0n 0n:
      {==}
    case 0n 1n+q:
      Empty.absurd({0n == 1n+q : Nat}, tf(False{}, h, {==}))
    case 1n+p 0n:
      Empty.absurd({1n+p == 0n : Nat}, tf(False{}, h, {==}))
    case 1n+p 1n+q:
      Equal.cong(Nat, Nat, x => 1n+x, p, q, eq_of(p, q, h))

def of_eq(+a: Nat, +b: Nat, +h: {a == b : Nat}) -> T(Nat.is_eq(a, b)):
  %h : T(Nat.is_eq(a, _))
  eq_refl(a)

def add_0(+a: Nat) -> {Nat.add(a, 0n) == a : Nat}:
  match a:
    case 0n:
      {==}
    case 1n+p:
      Equal.cong(Nat, Nat, x => 1n+x, Nat.add(p, 0n), p, add_0(p))

def add_s(+a: Nat, +b: Nat) -> {Nat.add(a, 1n+b) == 1n+Nat.add(a, b) : Nat}:
  match a:
    case 0n:
      {==}
    case 1n+p:
      Equal.cong(Nat, Nat, x => 1n+x, Nat.add(p, 1n+b), 1n+Nat.add(p, b), add_s(p, b))

def add_assoc(+a: Nat, +b: Nat, +c: Nat) -> {Nat.add(Nat.add(a, b), c) == Nat.add(a, Nat.add(b, c)) : Nat}:
  match a:
    case 0n:
      {==}
    case 1n+p:
      Equal.cong(Nat, Nat, x => 1n+x, Nat.add(Nat.add(p, b), c), Nat.add(p, Nat.add(b, c)), add_assoc(p, b, c))

def add_comm(+a: Nat, +b: Nat) -> {Nat.add(a, b) == Nat.add(b, a) : Nat}:
  match a:
    case 0n:
      Equal.sym(Nat, Nat.add(b, 0n), b, add_0(b))
    case 1n+p:
      %Equal.sym(Nat, Nat.add(b, 1n+p), 1n+Nat.add(b, p), add_s(b, p)) : {1n+Nat.add(p, b) == _ : Nat}
      Equal.cong(Nat, Nat, x => 1n+x, Nat.add(p, b), Nat.add(b, p), add_comm(p, b))

# a + (b + c) = b + (a + c)
def add_swap(+a: Nat, +b: Nat, +c: Nat) -> {Nat.add(a, Nat.add(b, c)) == Nat.add(b, Nat.add(a, c)) : Nat}:
  %add_assoc(a, b, c) : {_ == Nat.add(b, Nat.add(a, c)) : Nat}
  %add_assoc(b, a, c) : {Nat.add(Nat.add(a, b), c) == _ : Nat}
  Equal.cong(Nat, Nat, x => Nat.add(x, c), Nat.add(a, b), Nat.add(b, a), add_comm(a, b))

# Lists
# -----

def app(xs: List<&2, Nat>, ys: List<&2, Nat>) -> List<&2, Nat>:
  List.append(&2, Nat, xs, ys)

def pos(n: Nat) -> Bool:
  match n:
    case 0n:
      False{}
    case 1n+_:
      True{}

def one(b: Bool) -> Nat:
  Bool.pick(Nat, b, 1n, 0n)

def pos_one(+b: Bool, +n: Nat) -> {Bool.or(b, pos(n)) == pos(Nat.add(one(b), n)) : Bool}:
  match b:
    case True{}:
      {==}
    case False{}:
      {==}

# Being in a list is occurring at least once, so equal counts move membership.
def mem_pos(+xs: List<&2, Nat>, +x: Nat) -> {S.mem(xs, x) == pos(S.count(xs, x)) : Bool}:
  match xs:
    case Nil{}:
      {==}
    case Con{h, t}:
      %Equal.sym(Bool, S.mem(t, x), pos(S.count(t, x)), mem_pos(t, x)) : {Bool.or(Nat.is_eq(x, h), _) == pos(S.count(h <> t, x)) : Bool}
      pos_one(Nat.is_eq(x, h), S.count(t, x))

def count_app(+xs: List<&2, Nat>, +ys: List<&2, Nat>, +x: Nat) -> {S.count(app(xs, ys), x) == Nat.add(S.count(xs, x), S.count(ys, x)) : Nat}:
  match xs:
    case Nil{}:
      {==}
    case Con{h, t}:
      %Equal.sym(Nat, S.count(app(t, ys), x), Nat.add(S.count(t, x), S.count(ys, x)), count_app(t, ys, x)) : {Nat.add(one(Nat.is_eq(x, h)), _) == Nat.add(Nat.add(one(Nat.is_eq(x, h)), S.count(t, x)), S.count(ys, x)) : Nat}
      Equal.sym(Nat, Nat.add(Nat.add(one(Nat.is_eq(x, h)), S.count(t, x)), S.count(ys, x)), Nat.add(one(Nat.is_eq(x, h)), Nat.add(S.count(t, x), S.count(ys, x))), add_assoc(one(Nat.is_eq(x, h)), S.count(t, x), S.count(ys, x)))

def mem_app(+xs: List<&2, Nat>, +ys: List<&2, Nat>, +x: Nat) -> {S.mem(app(xs, ys), x) == Bool.or(S.mem(xs, x), S.mem(ys, x)) : Bool}:
  match xs:
    case Nil{}:
      {==}
    case Con{h, t}:
      %Equal.sym(Bool, S.mem(app(t, ys), x), Bool.or(S.mem(t, x), S.mem(ys, x)), mem_app(t, ys, x)) : {Bool.or(Nat.is_eq(x, h), _) == Bool.or(Bool.or(Nat.is_eq(x, h), S.mem(t, x)), S.mem(ys, x)) : Bool}
      or_assoc(Nat.is_eq(x, h), S.mem(t, x), S.mem(ys, x))

# Case analysis on a computed value, which `match` refuses.
def either(-A: Type, -B: Type, -C: Type, e: A | B, f: A -> C, g: B -> C) -> C:
  match e:
    case Inl{a}:
      f(a)
    case Inr{b}:
      g(b)

def exelim(-A: Type, -B: @-x: A -> Type, -C: Type, e: Exists(A, B), f: @x: A -> B(x) -> C) -> C:
  (x, p) = e
  f(x, p)

def not_f(+b: Bool, +h: T(Bool.not(b))) -> F(b):
  match b:
    case True{}:
      Empty.absurd(F(True{}), tf(False{}, h, {==}))
    case False{}:
      {==}

def not_t(+b: Bool, +h: F(b)) -> T(Bool.not(b)):
  match b:
    case True{}:
      Empty.absurd(T(False{}), tf(True{}, {==}, h))
    case False{}:
      {==}

def or_fl(+a: Bool, +b: Bool, +h: F(Bool.or(a, b))) -> F(a):
  match a:
    case True{}:
      h
    case False{}:
      {==}

def or_fr(+a: Bool, +b: Bool, +h: F(Bool.or(a, b))) -> F(b):
  match a:
    case True{}:
      Empty.absurd(F(b), tf(True{}, {==}, h))
    case False{}:
      h

def and_ft(+b: Bool, +h: F(Bool.not(b))) -> T(b):
  match b:
    case True{}:
      {==}
    case False{}:
      Empty.absurd(T(False{}), tf(True{}, {==}, h))

# V1, the permutation test
# ------------------------

def zero_of(+n: Nat, +h: F(pos(n))) -> {n == 0n : Nat}:
  match n:
    case 0n:
      {==}
    case 1n+p:
      Empty.absurd({1n+p == 0n : Nat}, tf(True{}, {==}, h))

def count_0(+xs: List<&2, Nat>, +x: Nat, +h: F(S.mem(xs, x))) -> {S.count(xs, x) == 0n : Nat}:
  zero_of(S.count(xs, x), Equal.trans(Bool, pos(S.count(xs, x)), S.mem(xs, x), False{}, Equal.sym(Bool, S.mem(xs, x), pos(S.count(xs, x)), mem_pos(xs, x)), h))

def SameAt(x: Nat, xs: List<&2, Nat>, ys: List<&2, Nat>) -> Data:
  {S.count(xs, x) == S.count(ys, x) : Nat}

# x occurs in ys when it occurs in xs, if the counts agree.
def mem_same(+xs: List<&2, Nat>, +ys: List<&2, Nat>, +x: Nat, +e: SameAt(x, xs, ys), +h: S.In(x, xs)) -> S.In(x, ys):
  %Equal.sym(Bool, S.mem(ys, x), pos(S.count(ys, x)), mem_pos(ys, x)) : T(_)
  %e : T(pos(_))
  %mem_pos(xs, x) : T(_)
  h

def same_use(+zs: List<&2, Nat>, +xs: List<&2, Nat>, +ys: List<&2, Nat>, +x: Nat, +h: T(K.same(zs, xs, ys)), +m: S.In(x, zs)) -> SameAt(x, xs, ys):
  match zs:
    case Nil{}:
      Empty.absurd(SameAt(x, xs, ys), tf(False{}, m, {==}))
    case Con{z, r}:
      either(T(Nat.is_eq(x, z)), S.In(x, r), SameAt(x, xs, ys), or_e(Nat.is_eq(x, z), S.mem(r, x), m),
        e => (
          %Equal.sym(Nat, x, z, eq_of(x, z, e)) : SameAt(_, xs, ys)
          eq_of(S.count(xs, z), S.count(ys, z), and_l(Nat.is_eq(S.count(xs, z), S.count(ys, z)), K.same(r, xs, ys), h))),
        i => same_use(r, xs, ys, x, and_r(Nat.is_eq(S.count(xs, z), S.count(ys, z)), K.same(r, xs, ys), h), i))

def permb_use(+xs: List<&2, Nat>, +ys: List<&2, Nat>, +x: Nat, +h: T(K.permb(xs, ys))) -> SameAt(x, xs, ys):
  either(S.In(x, xs), F(S.mem(xs, x)), SameAt(x, xs, ys), split(S.mem(xs, x)),
    m => same_use(xs, xs, ys, x, and_l(K.same(xs, xs, ys), K.same(ys, xs, ys), h), m),
    +a => either(S.In(x, ys), F(S.mem(ys, x)), SameAt(x, xs, ys), split(S.mem(ys, x)),
      m => same_use(ys, xs, ys, x, and_r(K.same(xs, xs, ys), K.same(ys, xs, ys), h), m),
      b => Equal.trans(Nat, S.count(xs, x), 0n, S.count(ys, x), count_0(xs, x, a), Equal.sym(Nat, S.count(ys, x), 0n, count_0(ys, x, b)))))

def AllSame(xs: List<&2, Nat>, ys: List<&2, Nat>) -> Type:
  @x: Nat -> SameAt(x, xs, ys)

# A function hypothesis may be used once, so the uses sit in separate cases:
# each result is a function that still waits for it.
def same_ok(+zs: List<&2, Nat>, +xs: List<&2, Nat>, +ys: List<&2, Nat>, f: AllSame(xs, ys)) -> T(K.same(zs, xs, ys)):
  match zs:
    case Nil{}:
      {==}
    case Con{z, r}:
      either(T(Nat.is_eq(S.count(xs, z), S.count(ys, z))), F(Nat.is_eq(S.count(xs, z), S.count(ys, z))),
        AllSame(xs, ys) -> T(K.same(z <> r, xs, ys)),
        split(Nat.is_eq(S.count(xs, z), S.count(ys, z))),
        e => g => and_i(Nat.is_eq(S.count(xs, z), S.count(ys, z)), K.same(r, xs, ys), e, same_ok(r, xs, ys, g)),
        e => g => Empty.absurd(T(K.same(z <> r, xs, ys)),
          tf(Nat.is_eq(S.count(xs, z), S.count(ys, z)), of_eq(S.count(xs, z), S.count(ys, z), g(z)), e)))(f)

def pairelim(-A: Type, -B: Type, -C: Type, p: A & B, f: A -> B -> C) -> C:
  (a, b) = p
  f(a, b)

# Prove both halves of an `and` from one single-use hypothesis: if the first
# half is false, the hypothesis is spent on the contradiction instead.
def and_by(-A: Type, +a: Bool, +b: Bool, f: A -> T(a), g: A -> T(b), x: A) -> T(Bool.and(a, b)):
  either(T(a), F(a), A -> T(Bool.and(a, b)), split(a),
    e => y => and_i(a, b, e, g(y)),
    e => y => Empty.absurd(T(Bool.and(a, b)), tf(a, f(y), e)))(x)

def permb_ok(+xs: List<&2, Nat>, +ys: List<&2, Nat>, f: AllSame(xs, ys)) -> T(K.permb(xs, ys)):
  and_by(AllSame(xs, ys), K.same(xs, xs, ys), K.same(ys, xs, ys),
    g => same_ok(xs, xs, ys, g), g => same_ok(ys, xs, ys, g), f)

# V2, order
# ---------

# t is in wave b, for some b.
def Later(ws: List<&2, List<&2, Nat>>, t: Nat) -> Type:
  Exists(Nat, b => S.In(t, S.nth(ws, b)))

# d is in wave a and t in wave b, for some a < b.
def Order(ws: List<&2, List<&2, Nat>>, d: Nat, t: Nat) -> Type:
  Exists(Nat, a => Exists(Nat, b =>
    S.Lt(a, b) & (S.In(d, S.nth(ws, a)) & S.In(t, S.nth(ws, b)))))

def later_s(+w: List<&2, Nat>, +ws: List<&2, List<&2, Nat>>, +t: Nat, e: Later(ws, t)) -> Later(w <> ws, t):
  (b, h) = e
  (1n+b, h)

def order_s(+w: List<&2, Nat>, +ws: List<&2, List<&2, Nat>>, +d: Nat, +t: Nat, e: Order(ws, d, t)) -> Order(w <> ws, d, t):
  (a, r) = e
  (b, h) = r
  (1n+a, (1n+b, h))

def order_0(+w: List<&2, Nat>, +ws: List<&2, List<&2, Nat>>, +d: Nat, +t: Nat, +m: S.In(d, w), e: Later(ws, t)) -> Order(w <> ws, d, t):
  (b, h) = e
  (0n, (1n+b, ({==}, (m, h))))

def before_use(+ws: List<&2, List<&2, Nat>>, +d: Nat, +t: Nat, +s: Bool, +h: T(K.before(ws, d, t, s))) -> (T(s) & Later(ws, t)) | Order(ws, d, t):
  match ws:
    case Nil{}:
      Empty.absurd((T(s) & Later(Nil{}, t)) | Order(Nil{}, d, t), tf(False{}, h, {==}))
    case Con{w, r}:
      either(T(Bool.and(s, S.mem(w, t))), T(K.before(r, d, t, Bool.or(s, S.mem(w, d)))), (T(s) & Later(w <> r, t)) | Order(w <> r, d, t),
        or_e(Bool.and(s, S.mem(w, t)), K.before(r, d, t, Bool.or(s, S.mem(w, d))), h),
        +e => Inl{(and_l(s, S.mem(w, t), e), (0n, and_r(s, S.mem(w, t), e)))},
        e => either(T(Bool.or(s, S.mem(w, d))) & Later(r, t), Order(r, d, t), (T(s) & Later(w <> r, t)) | Order(w <> r, d, t),
          before_use(r, d, t, Bool.or(s, S.mem(w, d)), e),
          p => pairelim(T(Bool.or(s, S.mem(w, d))), Later(r, t), (T(s) & Later(w <> r, t)) | Order(w <> r, d, t), p,
            o => either(T(s), S.In(d, w), Later(r, t) -> ((T(s) & Later(w <> r, t)) | Order(w <> r, d, t)),
              or_e(s, S.mem(w, d), o),
              q => k => Inl{(q, later_s(w, r, t, k))},
              q => k => Inr{order_0(w, r, d, t, q, k)})),
          o => Inr{order_s(w, r, d, t, o)}))

def before_order(+ws: List<&2, List<&2, Nat>>, +d: Nat, +t: Nat, +h: T(K.before(ws, d, t, False{}))) -> Order(ws, d, t):
  either(T(False{}) & Later(ws, t), Order(ws, d, t), Order(ws, d, t), before_use(ws, d, t, False{}, h),
    p => Empty.absurd(Order(ws, d, t), tf(False{}, Pair.fst(T(False{}), Later(ws, t), p), {==})),
    o => o)

def ordered_use(+es: List<&2, S.Pr>, +ws: List<&2, List<&2, Nat>>, +d: Nat, +t: Nat, +h: T(K.ordered(es, ws)), +m: S.InP(d, t, es)) -> T(K.before(ws, d, t, False{})):
  match es:
    case Nil{}:
      Empty.absurd(T(K.before(ws, d, t, False{})), tf(False{}, m, {==}))
    case Con{S.Pr{x, y}, r}:
      either(T(Bool.and(Nat.is_eq(d, x), Nat.is_eq(t, y))), S.InP(d, t, r), T(K.before(ws, d, t, False{})),
        or_e(Bool.and(Nat.is_eq(d, x), Nat.is_eq(t, y)), S.memp(r, d, t), m),
        +e => (
          %Equal.sym(Nat, d, x, eq_of(d, x, and_l(Nat.is_eq(d, x), Nat.is_eq(t, y), e))) : T(K.before(ws, _, t, False{}))
          %Equal.sym(Nat, t, y, eq_of(t, y, and_r(Nat.is_eq(d, x), Nat.is_eq(t, y), e))) : T(K.before(ws, x, _, False{}))
          and_l(K.before(ws, x, y, False{}), K.ordered(r, ws), h)),
        i => ordered_use(r, ws, d, t, and_r(K.before(ws, x, y, False{}), K.ordered(r, ws), h), i))

def seen_ok(+ws: List<&2, List<&2, Nat>>, +d: Nat, +t: Nat, +b: Nat, +h: S.In(t, S.nth(ws, b))) -> T(K.before(ws, d, t, True{})):
  match ws b:
    case Nil{} _:
      Empty.absurd(T(False{}), tf(False{}, h, {==}))
    case Con{w, r} 0n:
      or_l(S.mem(w, t), K.before(r, d, t, True{}), h)
    case Con{w, r} 1n+p:
      or_r(S.mem(w, t), K.before(r, d, t, True{}), seen_ok(r, d, t, p, h))

def before_ok(+ws: List<&2, List<&2, Nat>>, +d: Nat, +t: Nat, +s: Bool, +a: Nat, +b: Nat, +l: S.Lt(a, b), +hd: S.In(d, S.nth(ws, a)), +ht: S.In(t, S.nth(ws, b))) -> T(K.before(ws, d, t, s)):
  match ws a b:
    case Nil{} _ _:
      Empty.absurd(T(False{}), tf(False{}, hd, {==}))
    case Con{w, r} 0n 0n:
      Empty.absurd(T(K.before(w <> r, d, t, s)), tf(False{}, l, {==}))
    case Con{w, r} 1n+p 0n:
      Empty.absurd(T(K.before(w <> r, d, t, s)), tf(False{}, l, {==}))
    case Con{w, r} 0n 1n+q:
      or_r(Bool.and(s, S.mem(w, t)), K.before(r, d, t, Bool.or(s, S.mem(w, d))), (
        %Equal.sym(Bool, Bool.or(s, S.mem(w, d)), True{}, or_r(s, S.mem(w, d), hd)) : T(K.before(r, d, t, _))
        seen_ok(r, d, t, q, ht)))
    case Con{w, r} 1n+p 1n+q:
      or_r(Bool.and(s, S.mem(w, t)), K.before(r, d, t, Bool.or(s, S.mem(w, d))),
        before_ok(r, d, t, Bool.or(s, S.mem(w, d)), p, q, l, hd, ht))

def order_ok(+ws: List<&2, List<&2, Nat>>, +d: Nat, +t: Nat, e: Order(ws, d, t)) -> T(K.before(ws, d, t, False{})):
  (+a, (+b, (+l, (+x, y)))) = e
  before_ok(ws, d, t, False{}, a, b, l, x, y)

def memp_0(+x: Nat, +y: Nat, +r: List<&2, S.Pr>) -> S.InP(x, y, S.Pr{x, y} <> r):
  or_l(Bool.and(Nat.is_eq(x, x), Nat.is_eq(y, y)), S.memp(r, x, y), and_i(Nat.is_eq(x, x), Nat.is_eq(y, y), eq_refl(x), eq_refl(y)))

def memp_s(+d: Nat, +t: Nat, +x: Nat, +y: Nat, +r: List<&2, S.Pr>, +h: S.InP(d, t, r)) -> S.InP(d, t, S.Pr{x, y} <> r):
  or_r(Bool.and(Nat.is_eq(d, x), Nat.is_eq(t, y)), S.memp(r, d, t), h)

def ordered_ok(+es: List<&2, S.Pr>, +ws: List<&2, List<&2, Nat>>, f: S.V2(es, ws)) -> T(K.ordered(es, ws)):
  match es:
    case Nil{}:
      {==}
    case Con{S.Pr{x, y}, r}:
      and_by(S.V2(S.Pr{x, y} <> r, ws), K.before(ws, x, y, False{}), K.ordered(r, ws),
        g => order_ok(ws, x, y, g(x, y, memp_0(x, y, r))),
        g => ordered_ok(r, ws, +d => +t => m => g(d, t, memp_s(d, t, x, y, r, m))), f)

# V3, apart
# ---------

# What V3 says of one wave w.
def Apart(cs: List<&2, S.Pr>, w: List<&2, Nat>) -> Type:
  @i: Nat -> @j: Nat -> S.In(i, w) -> S.In(j, w) -> {i != j : Nat} -> S.Clash(i, j, cs) -> Empty

# The test apart makes for one clashing pair.
def okpair(+w: List<&2, Nat>, +x: Nat, +y: Nat) -> Bool:
  Bool.or(Nat.is_eq(x, y), Bool.not(Bool.and(S.mem(w, x), S.mem(w, y))))

def okpair_use(+w: List<&2, Nat>, +x: Nat, +y: Nat, +h: T(okpair(w, x, y)), +mx: S.In(x, w), +my: S.In(y, w), ne: {x != y : Nat}) -> Empty:
  either(T(Nat.is_eq(x, y)), T(Bool.not(Bool.and(S.mem(w, x), S.mem(w, y)))), {x != y : Nat} -> Empty,
    or_e(Nat.is_eq(x, y), Bool.not(Bool.and(S.mem(w, x), S.mem(w, y))), h),
    e => n => n(eq_of(x, y, e)),
    e => n => tf(Bool.and(S.mem(w, x), S.mem(w, y)), and_i(S.mem(w, x), S.mem(w, y), mx, my), not_f(Bool.and(S.mem(w, x), S.mem(w, y)), e)))(ne)

def apart_use(+cs: List<&2, S.Pr>, +w: List<&2, Nat>, +i: Nat, +j: Nat, +h: T(K.apart(cs, w)), +mi: S.In(i, w), +mj: S.In(j, w), ne: {i != j : Nat}, +c: S.InP(i, j, cs)) -> Empty:
  match cs:
    case Nil{}:
      tf(False{}, c, {==})
    case Con{S.Pr{x, y}, r}:
      either(T(Bool.and(Nat.is_eq(i, x), Nat.is_eq(j, y))), S.InP(i, j, r), {i != j : Nat} -> Empty,
        or_e(Bool.and(Nat.is_eq(i, x), Nat.is_eq(j, y)), S.memp(r, i, j), c),
        +e => okpair_use(w, i, j, (
          %Equal.sym(Nat, i, x, eq_of(i, x, and_l(Nat.is_eq(i, x), Nat.is_eq(j, y), e))) : T(okpair(w, _, j))
          %Equal.sym(Nat, j, y, eq_of(j, y, and_r(Nat.is_eq(i, x), Nat.is_eq(j, y), e))) : T(okpair(w, x, _))
          and_l(okpair(w, x, y), K.apart(r, w), h)), mi, mj),
        m => n => apart_use(r, w, i, j, and_r(okpair(w, x, y), K.apart(r, w), h), mi, mj, n, m))(ne)

def apart_nil(+cs: List<&2, S.Pr>) -> T(K.apart(cs, Nil{})):
  match cs:
    case Nil{}:
      {==}
    case Con{S.Pr{x, y}, r}:
      and_i(okpair(Nil{}, x, y), K.apart(r, Nil{}), or_r(Nat.is_eq(x, y), True{}, {==}), apart_nil(r))

def aparts_use(+ws: List<&2, List<&2, Nat>>, +cs: List<&2, S.Pr>, +k: Nat, +h: T(K.aparts(ws, cs))) -> T(K.apart(cs, S.nth(ws, k))):
  match ws k:
    case Nil{} _:
      apart_nil(cs)
    case Con{w, r} 0n:
      and_l(K.apart(cs, w), K.aparts(r, cs), h)
    case Con{w, r} 1n+p:
      aparts_use(r, cs, p, and_r(K.apart(cs, w), K.aparts(r, cs), h))

def clash_use(+cs: List<&2, S.Pr>, +w: List<&2, Nat>, +i: Nat, +j: Nat, +h: T(K.apart(cs, w)), +mi: S.In(i, w), +mj: S.In(j, w), ne: {i != j : Nat}, c: S.Clash(i, j, cs)) -> Empty:
  either(S.InP(i, j, cs), S.InP(j, i, cs), {i != j : Nat} -> Empty, c,
    a => n => apart_use(cs, w, i, j, h, mi, mj, n, a),
    a => n => apart_use(cs, w, j, i, h, mj, mi, e => n(Equal.sym(Nat, j, i, e)), a))(ne)

def ne_of(+x: Nat, +y: Nat, +h: F(Nat.is_eq(x, y))) -> {x != y : Nat}:
  e => tf(Nat.is_eq(x, y), of_eq(x, y, e), h)

def okpair_ok(+cs: List<&2, S.Pr>, +w: List<&2, Nat>, +x: Nat, +y: Nat, +c: S.InP(x, y, cs), f: Apart(cs, w)) -> T(okpair(w, x, y)):
  either(T(okpair(w, x, y)), F(okpair(w, x, y)), Apart(cs, w) -> T(okpair(w, x, y)), split(okpair(w, x, y)),
    e => _ => e,
    +e => g => (
      +m = and_ft(Bool.and(S.mem(w, x), S.mem(w, y)), or_fr(Nat.is_eq(x, y), Bool.not(Bool.and(S.mem(w, x), S.mem(w, y))), e))
      Empty.absurd(T(okpair(w, x, y)), g(x, y, and_l(S.mem(w, x), S.mem(w, y), m), and_r(S.mem(w, x), S.mem(w, y), m),
        ne_of(x, y, or_fl(Nat.is_eq(x, y), Bool.not(Bool.and(S.mem(w, x), S.mem(w, y))), e)), Inl{c}))))(f)

def clash_s(+i: Nat, +j: Nat, +x: Nat, +y: Nat, +r: List<&2, S.Pr>, c: S.Clash(i, j, r)) -> S.Clash(i, j, S.Pr{x, y} <> r):
  either(S.InP(i, j, r), S.InP(j, i, r), S.Clash(i, j, S.Pr{x, y} <> r), c,
    a => Inl{memp_s(i, j, x, y, r, a)}, a => Inr{memp_s(j, i, x, y, r, a)})

def apart_ok(+cs: List<&2, S.Pr>, +w: List<&2, Nat>, f: Apart(cs, w)) -> T(K.apart(cs, w)):
  match cs:
    case Nil{}:
      {==}
    case Con{S.Pr{x, y}, r}:
      and_by(Apart(S.Pr{x, y} <> r, w), okpair(w, x, y), K.apart(r, w),
        g => okpair_ok(S.Pr{x, y} <> r, w, x, y, memp_0(x, y, r), g),
        g => apart_ok(r, w, +i => +j => a => b => n => c => g(i, j, a, b, n, clash_s(i, j, x, y, r, c))), f)

def aparts_ok(+ws: List<&2, List<&2, Nat>>, +cs: List<&2, S.Pr>, f: S.V3(cs, ws)) -> T(K.aparts(ws, cs)):
  match ws:
    case Nil{}:
      {==}
    case Con{w, r}:
      and_by(S.V3(cs, w <> r), K.apart(cs, w), K.aparts(r, cs),
        g => apart_ok(cs, w, g(0n)),
        g => aparts_ok(r, cs, k => g(1n+k)), f)

# V4, no empty wave
# -----------------

def full_use(+w: List<&2, Nat>, +h: T(K.full(w)), e: {w == Nil{} : List<&2, Nat>}) -> Empty:
  tf(False{}, (
    %e : T(K.full(_))
    h), {==})

def full_ok(+w: List<&2, Nat>, f: {w != Nil{} : List<&2, Nat>}) -> T(K.full(w)):
  match w:
    case Nil{}:
      Empty.absurd(T(False{}), f({==}))
    case Con{_, _}:
      {==}

def fulls_use(+ws: List<&2, List<&2, Nat>>, +k: Nat, +l: S.Lt(k, List.length(&2, List<&2, Nat>, ws)), +h: T(K.fulls(ws)), e: {S.nth(ws, k) == Nil{} : List<&2, Nat>}) -> Empty:
  match ws k:
    case Nil{} 0n:
      tf(False{}, l, {==})
    case Nil{} 1n+p:
      tf(False{}, l, {==})
    case Con{w, r} 0n:
      full_use(w, and_l(K.full(w), K.fulls(r), h), e)
    case Con{w, r} 1n+p:
      fulls_use(r, p, l, and_r(K.full(w), K.fulls(r), h), e)

def fulls_ok(+ws: List<&2, List<&2, Nat>>, f: S.V4(ws)) -> T(K.fulls(ws)):
  match ws:
    case Nil{}:
      {==}
    case Con{w, r}:
      and_by(S.V4(w <> r), K.full(w), K.fulls(r),
        g => full_ok(w, g(0n, {==})),
        g => fulls_ok(r, k => l => g(1n+k, l)), f)

# T1 and T2: the checker is exact
# -------------------------------

def rest2(+es: List<&2, S.Pr>, +cs: List<&2, S.Pr>, +ws: List<&2, List<&2, Nat>>) -> Bool:
  Bool.and(K.ordered(es, ws), Bool.and(K.aparts(ws, cs), K.fulls(ws)))

# T1 sound: check says yes => Valid.
law T1_sound:
  for +n: Nat
  for +es: List<&2, S.Pr>
  for +cs: List<&2, S.Pr>
  for +ws: List<&2, List<&2, Nat>>
  for +h: {K.check(n, es, cs, ws) == True{} : Bool}
  S.Valid(n, es, cs, ws)

def T1_sound(n, es, cs, ws, h):
  +p = K.permb(S.joined(ws), List.range(n))
  +h2 = and_r(p, rest2(es, cs, ws), h)
  +h3 = and_r(K.ordered(es, ws), Bool.and(K.aparts(ws, cs), K.fulls(ws)), h2)
  (+x => permb_use(S.joined(ws), List.range(n), x, and_l(p, rest2(es, cs, ws), h)),
  (+d => +t => m => before_order(ws, d, t, ordered_use(es, ws, d, t, and_l(K.ordered(es, ws), Bool.and(K.aparts(ws, cs), K.fulls(ws)), h2), m)),
  (+k => +i => +j => mi => mj => ne => c => clash_use(cs, S.nth(ws, k), i, j, aparts_use(ws, cs, k, and_l(K.aparts(ws, cs), K.fulls(ws), h3)), mi, mj, ne, c),
   +k => l => e => fulls_use(ws, k, l, and_r(K.aparts(ws, cs), K.fulls(ws), h3), e))))

# T2 complete: Valid => check says yes.
law T2_complete:
  for +n: Nat
  for +es: List<&2, S.Pr>
  for +cs: List<&2, S.Pr>
  for +ws: List<&2, List<&2, Nat>>
  for v: S.Valid(n, es, cs, ws)
  {K.check(n, es, cs, ws) == True{} : Bool}

def T2_complete(n, es, cs, ws, v):
  (v1, (v2, (v3, v4))) = v
  and_i(K.permb(S.joined(ws), List.range(n)), rest2(es, cs, ws), permb_ok(S.joined(ws), List.range(n), v1),
  and_i(K.ordered(es, ws), Bool.and(K.aparts(ws, cs), K.fulls(ws)), ordered_ok(es, ws, v2),
  and_i(K.aparts(ws, cs), K.fulls(ws), aparts_ok(ws, cs, v3), fulls_ok(ws, v4))))

# The scheduler, one wave at a time
# ---------------------------------

def cnt(js: List<&2, K.Job>, +x: Nat) -> Nat:
  S.count(K.tasks(js), x)

# Placing or holding a job moves it between the wave and the rest.
def wave_count_b(+b: Bool, +t: Nat, +ds: List<&2, Nat>, +fs: List<&2, Nat>, +r: List<&2, K.Job>, +w: List<&2, Nat>, +x: Nat,
  +ih: {Nat.add(S.count(K.wave(r, K.keep(b, t, w)), x), cnt(K.left(r, K.keep(b, t, w)), x)) == Nat.add(S.count(K.keep(b, t, w), x), cnt(r, x)) : Nat}) ->
  {Nat.add(S.count(K.wave(r, K.keep(b, t, w)), x), cnt(K.hold(b, K.Job{t, ds, fs}, K.left(r, K.keep(b, t, w))), x)) == Nat.add(S.count(w, x), Nat.add(one(Nat.is_eq(x, t)), cnt(r, x))) : Nat}:
  match b:
    case True{}:
      +e = one(Nat.is_eq(x, t))
      +c = S.count(w, x)
      +l = Nat.add(S.count(K.wave(r, t <> w), x), cnt(K.left(r, t <> w), x))
      Equal.trans(Nat, l, Nat.add(Nat.add(e, c), cnt(r, x)), Nat.add(c, Nat.add(e, cnt(r, x))), ih,
        Equal.trans(Nat, Nat.add(Nat.add(e, c), cnt(r, x)), Nat.add(e, Nat.add(c, cnt(r, x))), Nat.add(c, Nat.add(e, cnt(r, x))),
          add_assoc(e, c, cnt(r, x)), add_swap(e, c, cnt(r, x))))
    case False{}:
      +e = one(Nat.is_eq(x, t))
      +c = S.count(w, x)
      +a = S.count(K.wave(r, w), x)
      +l = cnt(K.left(r, w), x)
      Equal.trans(Nat, Nat.add(a, Nat.add(e, l)), Nat.add(e, Nat.add(a, l)), Nat.add(c, Nat.add(e, cnt(r, x))), add_swap(a, e, l),
        Equal.trans(Nat, Nat.add(e, Nat.add(a, l)), Nat.add(e, Nat.add(c, cnt(r, x))), Nat.add(c, Nat.add(e, cnt(r, x))),
          Equal.cong(Nat, Nat, y => Nat.add(e, y), Nat.add(a, l), Nat.add(c, cnt(r, x)), ih), add_swap(e, c, cnt(r, x))))

def wave_count(+js: List<&2, K.Job>, +w: List<&2, Nat>, +x: Nat) ->
  {Nat.add(S.count(K.wave(js, w), x), cnt(K.left(js, w), x)) == Nat.add(S.count(w, x), cnt(js, x)) : Nat}:
  match js:
    case Nil{}:
      {==}
    case Con{K.Job{t, ds, fs}, r}:
      wave_count_b(K.fits(ds, fs, w), t, ds, fs, r, w, x, wave_count(r, K.keep(K.fits(ds, fs, w), t, w), x))

def tasks_prune(+js: List<&2, K.Job>, +w: List<&2, Nat>) -> {K.tasks(K.prune(js, w)) == K.tasks(js) : List<&2, Nat>}:
  match js:
    case Nil{}:
      {==}
    case Con{K.Job{t, ds, fs}, r}:
      Equal.cong(List<&2, Nat>, List<&2, Nat>, xs => t <> xs, K.tasks(K.prune(r, w)), K.tasks(r), tasks_prune(r, w))

# The jobs the next round starts with.
def next(js: List<&2, K.Job>, w: List<&2, Nat>) -> List<&2, K.Job>:
  K.prune(K.left(js, Nil{}), w)

# w is the wave the scheduler builds from js.
def Is(w: List<&2, Nat>, js: List<&2, K.Job>) -> Data:
  {w == K.wave(js, Nil{}) : List<&2, Nat>}

# Every job is in the wave or in the next round, never both, never lost.
def part(+js: List<&2, K.Job>, +w: List<&2, Nat>, +x: Nat, +e: Is(w, js)) ->
  {Nat.add(S.count(w, x), cnt(next(js, w), x)) == cnt(js, x) : Nat}:
  %Equal.sym(List<&2, Nat>, K.tasks(next(js, w)), K.tasks(K.left(js, Nil{})), tasks_prune(K.left(js, Nil{}), w)) : {Nat.add(S.count(w, x), S.count(_, x)) == cnt(js, x) : Nat}
  %Equal.sym(List<&2, Nat>, w, K.wave(js, Nil{}), e) : {Nat.add(S.count(_, x), cnt(K.left(js, Nil{}), x)) == cnt(js, x) : Nat}
  wave_count(js, Nil{}, x)

def pos_add(+a: Nat, +b: Nat) -> {pos(Nat.add(a, b)) == Bool.or(pos(a), pos(b)) : Bool}:
  match a:
    case 0n:
      {==}
    case 1n+_:
      {==}

def mem_part(+js: List<&2, K.Job>, +w: List<&2, Nat>, +x: Nat, +e: Is(w, js)) ->
  {S.mem(K.tasks(js), x) == Bool.or(S.mem(w, x), S.mem(K.tasks(next(js, w)), x)) : Bool}:
  %Equal.sym(Bool, S.mem(K.tasks(js), x), pos(cnt(js, x)), mem_pos(K.tasks(js), x)) : {_ == Bool.or(S.mem(w, x), S.mem(K.tasks(next(js, w)), x)) : Bool}
  %Equal.sym(Bool, S.mem(w, x), pos(S.count(w, x)), mem_pos(w, x)) : {pos(cnt(js, x)) == Bool.or(_, S.mem(K.tasks(next(js, w)), x)) : Bool}
  %Equal.sym(Bool, S.mem(K.tasks(next(js, w)), x), pos(cnt(next(js, w), x)), mem_pos(K.tasks(next(js, w)), x)) : {pos(cnt(js, x)) == Bool.or(pos(S.count(w, x)), _) : Bool}
  %part(js, w, x, e) : {pos(_) == Bool.or(pos(S.count(w, x)), pos(cnt(next(js, w), x))) : Bool}
  pos_add(S.count(w, x), cnt(next(js, w), x))

def rev_count(+xs: List<&2, Nat>, +ys: List<&2, Nat>, +x: Nat) -> {S.count(K.rev(xs, ys), x) == Nat.add(S.count(xs, x), S.count(ys, x)) : Nat}:
  match xs:
    case Nil{}:
      {==}
    case Con{h, t}:
      +e = one(Nat.is_eq(x, h))
      +a = S.count(t, x)
      +b = S.count(ys, x)
      Equal.trans(Nat, S.count(K.rev(t, h <> ys), x), Nat.add(a, Nat.add(e, b)), Nat.add(Nat.add(e, a), b), rev_count(t, h <> ys, x),
        Equal.trans(Nat, Nat.add(a, Nat.add(e, b)), Nat.add(e, Nat.add(a, b)), Nat.add(Nat.add(e, a), b), add_swap(a, e, b),
          Equal.sym(Nat, Nat.add(Nat.add(e, a), b), Nat.add(e, Nat.add(a, b)), add_assoc(e, a, b))))

def rev0(+w: List<&2, Nat>, +x: Nat) -> {S.count(K.rev(w, Nil{}), x) == S.count(w, x) : Nat}:
  Equal.trans(Nat, S.count(K.rev(w, Nil{}), x), Nat.add(S.count(w, x), 0n), S.count(w, x), rev_count(w, Nil{}, x), add_0(S.count(w, x)))

def rev_mem(+w: List<&2, Nat>, +x: Nat) -> {S.mem(K.rev(w, Nil{}), x) == S.mem(w, x) : Bool}:
  %Equal.sym(Bool, S.mem(w, x), pos(S.count(w, x)), mem_pos(w, x)) : {S.mem(K.rev(w, Nil{}), x) == _ : Bool}
  %rev0(w, x) : {S.mem(K.rev(w, Nil{}), x) == pos(_) : Bool}
  mem_pos(K.rev(w, Nil{}), x)

# T4, V1: the waves hold exactly the jobs' tasks
# ----------------------------------------------

def OutCount(js: List<&2, K.Job>, x: Nat, o: K.Out) -> Data:
  match o:
    case K.Bad{}:
      Unit
    case K.Limit{}:
      Unit
    case K.Jam{_}:
      Unit
    case K.Waves{ws}:
      {S.count(S.joined(ws), x) == cnt(js, x) : Nat}

def addw_count(+o: K.Out, +js: List<&2, K.Job>, +w: List<&2, Nat>, +x: Nat, +e: Is(w, js), +ih: OutCount(next(js, w), x, o)) -> OutCount(js, x, K.addw(K.rev(w, Nil{}), o)):
  match o:
    case K.Bad{}:
      Unit{}
    case K.Limit{}:
      Unit{}
    case K.Jam{_}:
      Unit{}
    case K.Waves{ws}:
      %part(js, w, x, e) : {S.count(app(K.rev(w, Nil{}), S.joined(ws)), x) == _ : Nat}
      %ih : {S.count(app(K.rev(w, Nil{}), S.joined(ws)), x) == Nat.add(S.count(w, x), _) : Nat}
      %rev0(w, x) : {S.count(app(K.rev(w, Nil{}), S.joined(ws)), x) == Nat.add(_, S.count(S.joined(ws), x)) : Nat}
      count_app(K.rev(w, Nil{}), S.joined(ws), x)

def finish_count(+js: List<&2, K.Job>, +x: Nat) -> OutCount(js, x, K.finish(js)):
  match js:
    case Nil{}:
      {==}
    case Con{_, _}:
      Unit{}

def go(f: Nat, +js: List<&2, K.Job>) -> K.Out:
  K.loop(f, K.wave(js, Nil{}), js)

def loop_count(+f: Nat, +w: List<&2, Nat>, +js: List<&2, K.Job>, +x: Nat, +e: Is(w, js)) -> OutCount(js, x, K.loop(f, w, js)):
  match f w:
    case 0n Nil{}:
      finish_count(js, x)
    case 0n Con{_, _}:
      Unit{}
    case 1n+p Nil{}:
      finish_count(js, x)
    case 1n+p Con{h, t}:
      addw_count(go(p, next(js, h <> t)), js, h <> t, x, e, loop_count(p, K.wave(next(js, h <> t), Nil{}), next(js, h <> t), x, {==}))

# T4, V2: nothing starts before what it waits for
# -----------------------------------------------

# Some job for t still waits for d.
def waits(js: List<&2, K.Job>, +t: Nat, +d: Nat) -> Bool:
  match js:
    case Nil{}:
      False{}
    case Con{K.Job{u, ds, _}, r}:
      Bool.or(Bool.and(Nat.is_eq(t, u), S.mem(ds, d)), waits(r, t, d))

def hold_waits(+b: Bool, +j: K.Job, +js: List<&2, K.Job>, +t: Nat, +d: Nat, +h: T(waits(js, t, d))) -> T(waits(K.hold(b, j, js), t, d)):
  match b j:
    case True{} _:
      h
    case False{} K.Job{u, ds, _}:
      or_r(Bool.and(Nat.is_eq(t, u), S.mem(ds, d)), waits(js, t, d), h)

# A job that waits for something is not placed.
def hold_here(+ds: List<&2, Nat>, +fs: List<&2, Nat>, +w: List<&2, Nat>, +u: Nat, +js: List<&2, K.Job>, +t: Nat, +d: Nat, +h: T(Bool.and(Nat.is_eq(t, u), S.mem(ds, d)))) ->
  T(waits(K.hold(K.fits(ds, fs, w), K.Job{u, ds, fs}, js), t, d)):
  match ds:
    case Nil{}:
      Empty.absurd(T(waits(K.hold(K.fits(Nil{}, fs, w), K.Job{u, Nil{}, fs}, js), t, d)), tf(False{}, and_r(Nat.is_eq(t, u), False{}, h), {==}))
    case Con{a, r}:
      or_l(Bool.and(Nat.is_eq(t, u), S.mem(a <> r, d)), waits(js, t, d), h)

def left_waits(+js: List<&2, K.Job>, +w: List<&2, Nat>, +t: Nat, +d: Nat, +h: T(waits(js, t, d))) -> T(waits(K.left(js, w), t, d)):
  match js:
    case Nil{}:
      h
    case Con{K.Job{u, ds, fs}, r}:
      either(T(Bool.and(Nat.is_eq(t, u), S.mem(ds, d))), T(waits(r, t, d)), T(waits(K.left(K.Job{u, ds, fs} <> r, w), t, d)),
        or_e(Bool.and(Nat.is_eq(t, u), S.mem(ds, d)), waits(r, t, d), h),
        a => hold_here(ds, fs, w, u, K.left(r, K.keep(K.fits(ds, fs, w), u, w)), t, d, a),
        a => hold_waits(K.fits(ds, fs, w), K.Job{u, ds, fs}, K.left(r, K.keep(K.fits(ds, fs, w), u, w)), t, d,
          left_waits(r, K.keep(K.fits(ds, fs, w), u, w), t, d, a)))

def keep_mem(+b: Bool, +y: Nat, +xs: List<&2, Nat>, +x: Nat, +h: S.In(x, xs)) -> S.In(x, K.keep(b, y, xs)):
  match b:
    case True{}:
      or_r(Nat.is_eq(x, y), S.mem(xs, x), h)
    case False{}:
      h

def mem_0(+x: Nat, +xs: List<&2, Nat>) -> S.In(x, x <> xs):
  or_l(Nat.is_eq(x, x), S.mem(xs, x), eq_refl(x))

def drop_mem(+ds: List<&2, Nat>, +w: List<&2, Nat>, +d: Nat, +h: S.In(d, ds), +n: F(S.mem(w, d))) -> S.In(d, K.drop(ds, w)):
  match ds:
    case Nil{}:
      h
    case Con{a, r}:
      either(T(Nat.is_eq(d, a)), S.In(d, r), S.In(d, K.drop(a <> r, w)), or_e(Nat.is_eq(d, a), S.mem(r, d), h),
        e => (
          %eq_of(d, a, e) : S.In(d, K.keep(Bool.not(S.mem(w, _)), _, K.drop(r, w)))
          %Equal.sym(Bool, S.mem(w, d), False{}, n) : S.In(d, K.keep(Bool.not(_), d, K.drop(r, w)))
          mem_0(d, K.drop(r, w))),
        i => keep_mem(Bool.not(S.mem(w, a)), a, K.drop(r, w), d, drop_mem(r, w, d, i, n)))

def prune_waits(+js: List<&2, K.Job>, +w: List<&2, Nat>, +t: Nat, +d: Nat, +h: T(waits(js, t, d)), +n: F(S.mem(w, d))) -> T(waits(K.prune(js, w), t, d)):
  match js:
    case Nil{}:
      h
    case Con{K.Job{u, ds, fs}, r}:
      either(T(Bool.and(Nat.is_eq(t, u), S.mem(ds, d))), T(waits(r, t, d)), T(waits(K.prune(K.Job{u, ds, fs} <> r, w), t, d)),
        or_e(Bool.and(Nat.is_eq(t, u), S.mem(ds, d)), waits(r, t, d), h),
        +a => or_l(Bool.and(Nat.is_eq(t, u), S.mem(K.drop(ds, w), d)), waits(K.prune(r, w), t, d),
          and_i(Nat.is_eq(t, u), S.mem(K.drop(ds, w), d), and_l(Nat.is_eq(t, u), S.mem(ds, d), a), drop_mem(ds, w, d, and_r(Nat.is_eq(t, u), S.mem(ds, d), a), n))),
        a => or_r(Bool.and(Nat.is_eq(t, u), S.mem(K.drop(ds, w), d)), waits(K.prune(r, w), t, d), prune_waits(r, w, t, d, a, n)))

def waits_task(+js: List<&2, K.Job>, +t: Nat, +d: Nat, +h: T(waits(js, t, d))) -> S.In(t, K.tasks(js)):
  match js:
    case Nil{}:
      h
    case Con{K.Job{u, ds, fs}, r}:
      either(T(Bool.and(Nat.is_eq(t, u), S.mem(ds, d))), T(waits(r, t, d)), S.In(t, u <> K.tasks(r)),
        or_e(Bool.and(Nat.is_eq(t, u), S.mem(ds, d)), waits(r, t, d), h),
        a => or_l(Nat.is_eq(t, u), S.mem(K.tasks(r), t), and_l(Nat.is_eq(t, u), S.mem(ds, d), a)),
        a => or_r(Nat.is_eq(t, u), S.mem(K.tasks(r), t), waits_task(r, t, d, a)))

def seen_in(+ws: List<&2, List<&2, Nat>>, +d: Nat, +t: Nat, +h: S.In(t, S.joined(ws))) -> T(K.before(ws, d, t, True{})):
  match ws:
    case Nil{}:
      h
    case Con{w, r}:
      either(S.In(t, w), S.In(t, S.joined(r)), T(K.before(w <> r, d, t, True{})),
        or_e(S.mem(w, t), S.mem(S.joined(r), t), (
          %mem_app(w, S.joined(r), t) : T(_)
          h)),
        a => or_l(S.mem(w, t), K.before(r, d, t, True{}), a),
        a => or_r(S.mem(w, t), K.before(r, d, t, True{}), seen_in(r, d, t, a)))

def OutOrder(d: Nat, t: Nat, o: K.Out) -> Data:
  match o:
    case K.Bad{}:
      Unit
    case K.Limit{}:
      Unit
    case K.Jam{_}:
      Unit
    case K.Waves{ws}:
      T(K.before(ws, d, t, False{}))

# d is in this wave, t still to come.
def addw_order_t(+o: K.Out, +js: List<&2, K.Job>, +w: List<&2, Nat>, +d: Nat, +t: Nat, +m: S.In(d, w), +i: S.In(t, K.tasks(js)), +c: OutCount(js, t, o)) -> OutOrder(d, t, K.addw(K.rev(w, Nil{}), o)):
  match o:
    case K.Bad{}:
      Unit{}
    case K.Limit{}:
      Unit{}
    case K.Jam{_}:
      Unit{}
    case K.Waves{ws}:
      %Equal.sym(Bool, S.mem(K.rev(w, Nil{}), d), S.mem(w, d), rev_mem(w, d)) : T(K.before(ws, d, t, _))
      %Equal.sym(Bool, S.mem(w, d), True{}, m) : T(K.before(ws, d, t, _))
      seen_in(ws, d, t, mem_same(K.tasks(js), S.joined(ws), t, Equal.sym(Nat, S.count(S.joined(ws), t), cnt(js, t), c), i))

# Neither is settled by this wave.
def addw_order_f(+o: K.Out, +w: List<&2, Nat>, +d: Nat, +t: Nat, +m: F(S.mem(w, d)), +ih: OutOrder(d, t, o)) -> OutOrder(d, t, K.addw(K.rev(w, Nil{}), o)):
  match o:
    case K.Bad{}:
      Unit{}
    case K.Limit{}:
      Unit{}
    case K.Jam{_}:
      Unit{}
    case K.Waves{ws}:
      %Equal.sym(Bool, S.mem(K.rev(w, Nil{}), d), S.mem(w, d), rev_mem(w, d)) : T(K.before(ws, d, t, _))
      %Equal.sym(Bool, S.mem(w, d), False{}, m) : T(K.before(ws, d, t, _))
      ih

def finish_order(+js: List<&2, K.Job>, +d: Nat, +t: Nat, +h: T(waits(js, t, d))) -> OutOrder(d, t, K.finish(js)):
  match js:
    case Nil{}:
      h
    case Con{_, _}:
      Unit{}

def loop_order(+f: Nat, +w: List<&2, Nat>, +js: List<&2, K.Job>, +d: Nat, +t: Nat, +e: Is(w, js), +h: T(waits(js, t, d))) -> OutOrder(d, t, K.loop(f, w, js)):
  match f w:
    case 0n Nil{}:
      finish_order(js, d, t, h)
    case 0n Con{_, _}:
      Unit{}
    case 1n+p Nil{}:
      finish_order(js, d, t, h)
    case 1n+p Con{a, r}:
      +js2 = next(js, a <> r)
      +l = left_waits(js, Nil{}, t, d, h)
      either(S.In(d, a <> r), F(S.mem(a <> r, d)), OutOrder(d, t, K.addw(K.rev(a <> r, Nil{}), go(p, js2))), split(S.mem(a <> r, d)),
        m => addw_order_t(go(p, js2), js2, a <> r, d, t, m, (
            %Equal.sym(List<&2, Nat>, K.tasks(js2), K.tasks(K.left(js, Nil{})), tasks_prune(K.left(js, Nil{}), a <> r)) : S.In(t, _)
            waits_task(K.left(js, Nil{}), t, d, l)),
          loop_count(p, K.wave(js2, Nil{}), js2, t, {==})),
        +m => addw_order_f(go(p, js2), a <> r, d, t, m, loop_order(p, K.wave(js2, Nil{}), js2, d, t, {==}, prune_waits(K.left(js, Nil{}), a <> r, t, d, l, m))))

# T4, V3: no wave holds a clash
# -----------------------------

# Every job carries exactly the clashes of its task.
def Foes(js: List<&2, K.Job>, cs: List<&2, S.Pr>) -> Data:
  match js:
    case Nil{}:
      Unit
    case Con{K.Job{t, _, fs}, r}:
      Sigma<&2, &2, {fs == K.foes(cs, t) : List<&2, Nat>}, _ => Foes(r, cs)>

def foes_1(+t: Nat, +ds: List<&2, Nat>, +fs: List<&2, Nat>, +r: List<&2, K.Job>, +cs: List<&2, S.Pr>, +h: Foes(K.Job{t, ds, fs} <> r, cs)) -> {fs == K.foes(cs, t) : List<&2, Nat>}:
  (a, b) = h
  a

def foes_2(+t: Nat, +ds: List<&2, Nat>, +fs: List<&2, Nat>, +r: List<&2, K.Job>, +cs: List<&2, S.Pr>, +h: Foes(K.Job{t, ds, fs} <> r, cs)) -> Foes(r, cs):
  (a, b) = h
  b

def hold_foes(+b: Bool, +t: Nat, +ds: List<&2, Nat>, +fs: List<&2, Nat>, +js: List<&2, K.Job>, +cs: List<&2, S.Pr>, +a: {fs == K.foes(cs, t) : List<&2, Nat>}, +h: Foes(js, cs)) -> Foes(K.hold(b, K.Job{t, ds, fs}, js), cs):
  match b:
    case True{}:
      h
    case False{}:
      (a, h)

def left_foes(+js: List<&2, K.Job>, +w: List<&2, Nat>, +cs: List<&2, S.Pr>, +h: Foes(js, cs)) -> Foes(K.left(js, w), cs):
  match js:
    case Nil{}:
      Unit{}
    case Con{K.Job{t, ds, fs}, r}:
      hold_foes(K.fits(ds, fs, w), t, ds, fs, K.left(r, K.keep(K.fits(ds, fs, w), t, w)), cs, foes_1(t, ds, fs, r, cs, h),
        left_foes(r, K.keep(K.fits(ds, fs, w), t, w), cs, foes_2(t, ds, fs, r, cs, h)))

def prune_foes(+js: List<&2, K.Job>, +w: List<&2, Nat>, +cs: List<&2, S.Pr>, +h: Foes(js, cs)) -> Foes(K.prune(js, w), cs):
  match js:
    case Nil{}:
      Unit{}
    case Con{K.Job{t, ds, fs}, r}:
      (foes_1(t, ds, fs, r, cs, h), prune_foes(r, w, cs, foes_2(t, ds, fs, r, cs, h)))

# A foe in the wave makes `meets` true.
def meets_in(+w: List<&2, Nat>, +fs: List<&2, Nat>, +x: Nat, +a: S.In(x, w), +b: S.In(x, fs)) -> T(K.meets(w, fs)):
  match w:
    case Nil{}:
      a
    case Con{y, r}:
      either(T(Nat.is_eq(x, y)), S.In(x, r), T(K.meets(y <> r, fs)), or_e(Nat.is_eq(x, y), S.mem(r, x), a),
        e => or_l(S.mem(fs, y), K.meets(r, fs), (
          %eq_of(x, y, e) : S.In(_, fs)
          b)),
        i => or_r(S.mem(fs, y), K.meets(r, fs), meets_in(r, fs, x, i, b)))

def keep_t(+b: Bool, +y: Nat, +xs: List<&2, Nat>, +h: T(b)) -> S.In(y, K.keep(b, y, xs)):
  match b:
    case True{}:
      mem_0(y, xs)
    case False{}:
      Empty.absurd(S.In(y, xs), tf(False{}, h, {==}))

# (t, j) clash and (j, t) clash both put j among t's foes.
def foes_l(+t: Nat, +j: Nat, +cs: List<&2, S.Pr>, +h: S.InP(t, j, cs)) -> S.In(j, K.foes(cs, t)):
  match cs:
    case Nil{}:
      h
    case Con{S.Pr{x, y}, r}:
      +k2 = K.keep(Nat.is_eq(y, t), x, K.foes(r, t))
      either(T(Bool.and(Nat.is_eq(t, x), Nat.is_eq(j, y))), S.InP(t, j, r), S.In(j, K.foes(S.Pr{x, y} <> r, t)),
        or_e(Bool.and(Nat.is_eq(t, x), Nat.is_eq(j, y)), S.memp(r, t, j), h),
        +e => (
          %Equal.sym(Nat, j, y, eq_of(j, y, and_r(Nat.is_eq(t, x), Nat.is_eq(j, y), e))) : S.In(_, K.keep(Nat.is_eq(x, t), y, k2))
          keep_t(Nat.is_eq(x, t), y, k2, of_eq(x, t, Equal.sym(Nat, t, x, eq_of(t, x, and_l(Nat.is_eq(t, x), Nat.is_eq(j, y), e)))))),
        i => keep_mem(Nat.is_eq(x, t), y, k2, j, keep_mem(Nat.is_eq(y, t), x, K.foes(r, t), j, foes_l(t, j, r, i))))

def foes_r(+t: Nat, +j: Nat, +cs: List<&2, S.Pr>, +h: S.InP(j, t, cs)) -> S.In(j, K.foes(cs, t)):
  match cs:
    case Nil{}:
      h
    case Con{S.Pr{x, y}, r}:
      +k2 = K.keep(Nat.is_eq(y, t), x, K.foes(r, t))
      either(T(Bool.and(Nat.is_eq(j, x), Nat.is_eq(t, y))), S.InP(j, t, r), S.In(j, K.foes(S.Pr{x, y} <> r, t)),
        or_e(Bool.and(Nat.is_eq(j, x), Nat.is_eq(t, y)), S.memp(r, j, t), h),
        +e => keep_mem(Nat.is_eq(x, t), y, k2, j, (
          %Equal.sym(Nat, j, x, eq_of(j, x, and_l(Nat.is_eq(j, x), Nat.is_eq(t, y), e))) : S.In(_, K.keep(Nat.is_eq(y, t), x, K.foes(r, t)))
          keep_t(Nat.is_eq(y, t), x, K.foes(r, t), of_eq(y, t, Equal.sym(Nat, t, y, eq_of(t, y, and_r(Nat.is_eq(j, x), Nat.is_eq(t, y), e))))))),
        i => keep_mem(Nat.is_eq(x, t), y, k2, j, keep_mem(Nat.is_eq(y, t), x, K.foes(r, t), j, foes_r(t, j, r, i))))

# Adding t to w keeps w apart when no foe of t is in w.
def add_apart(+cs: List<&2, S.Pr>, +w: List<&2, Nat>, +t: Nat, +h: T(K.apart(cs, w)), +n: F(K.meets(w, K.foes(cs, t)))) -> Apart(cs, t <> w):
  +i => +j => +mi => +mj => ne => c =>
    either(T(Nat.is_eq(i, t)), S.In(i, w), {i != j : Nat} -> S.Clash(i, j, cs) -> Empty, or_e(Nat.is_eq(i, t), S.mem(w, i), mi),
      +ei => either(T(Nat.is_eq(j, t)), S.In(j, w), {i != j : Nat} -> S.Clash(i, j, cs) -> Empty, or_e(Nat.is_eq(j, t), S.mem(w, j), mj),
        ej => ne => c => ne(Equal.trans(Nat, i, t, j, eq_of(i, t, ei), Equal.sym(Nat, j, t, eq_of(j, t, ej)))),
        +wj => ne => c => tf(K.meets(w, K.foes(cs, t)), meets_in(w, K.foes(cs, t), j, wj, (
          %eq_of(i, t, ei) : S.In(j, K.foes(cs, _))
          either(S.InP(i, j, cs), S.InP(j, i, cs), S.In(j, K.foes(cs, i)), c, a => foes_l(i, j, cs, a), a => foes_r(i, j, cs, a)))), n)),
      +wi => either(T(Nat.is_eq(j, t)), S.In(j, w), {i != j : Nat} -> S.Clash(i, j, cs) -> Empty, or_e(Nat.is_eq(j, t), S.mem(w, j), mj),
        +ej => ne => c => tf(K.meets(w, K.foes(cs, t)), meets_in(w, K.foes(cs, t), i, wi, (
          %eq_of(j, t, ej) : S.In(i, K.foes(cs, _))
          either(S.InP(i, j, cs), S.InP(j, i, cs), S.In(i, K.foes(cs, j)), c, a => foes_r(j, i, cs, a), a => foes_l(j, i, cs, a)))), n),
        +wj => ne => c => clash_use(cs, w, i, j, h, wi, wj, ne, c)))(ne, c)

def fits_meets(+ds: List<&2, Nat>, +fs: List<&2, Nat>, +w: List<&2, Nat>, +h: T(K.fits(ds, fs, w))) -> F(K.meets(w, fs)):
  match ds:
    case Nil{}:
      not_f(K.meets(w, fs), h)
    case Con{_, _}:
      Empty.absurd(F(K.meets(w, fs)), tf(False{}, h, {==}))

def keep_apart(+b: Bool, +t: Nat, +w: List<&2, Nat>, +ds: List<&2, Nat>, +fs: List<&2, Nat>, +cs: List<&2, S.Pr>, +e: {K.fits(ds, fs, w) == b : Bool}, +g: {fs == K.foes(cs, t) : List<&2, Nat>}, +h: T(K.apart(cs, w))) -> T(K.apart(cs, K.keep(b, t, w))):
  match b:
    case True{}:
      apart_ok(cs, t <> w, add_apart(cs, w, t, h, (
        %g : F(K.meets(w, _))
        fits_meets(ds, fs, w, e))))
    case False{}:
      h

def wave_apart(+js: List<&2, K.Job>, +w: List<&2, Nat>, +cs: List<&2, S.Pr>, +g: Foes(js, cs), +h: T(K.apart(cs, w))) -> T(K.apart(cs, K.wave(js, w))):
  match js:
    case Nil{}:
      h
    case Con{K.Job{t, ds, fs}, r}:
      wave_apart(r, K.keep(K.fits(ds, fs, w), t, w), cs, foes_2(t, ds, fs, r, cs, g),
        keep_apart(K.fits(ds, fs, w), t, w, ds, fs, cs, {==}, foes_1(t, ds, fs, r, cs, g), h))

def rev_apart(+w: List<&2, Nat>, +cs: List<&2, S.Pr>, +h: T(K.apart(cs, w))) -> T(K.apart(cs, K.rev(w, Nil{}))):
  apart_ok(cs, K.rev(w, Nil{}), +i => +j => +a => +b => n => c => clash_use(cs, w, i, j, h, (
    %rev_mem(w, i) : T(_)
    a), (
    %rev_mem(w, j) : T(_)
    b), n, c))

def rev_full(+xs: List<&2, Nat>, +y: Nat, +ys: List<&2, Nat>) -> T(K.full(K.rev(xs, y <> ys))):
  match xs:
    case Nil{}:
      {==}
    case Con{h, t}:
      rev_full(t, h, y <> ys)

# V3 and V4 of the waves, as the checker tests them.
def tidy(ws: List<&2, List<&2, Nat>>, +cs: List<&2, S.Pr>) -> Bool:
  match ws:
    case Nil{}:
      True{}
    case Con{+w, r}:
      Bool.and(Bool.and(K.apart(cs, w), K.full(w)), tidy(r, cs))

def tidy_apart(+ws: List<&2, List<&2, Nat>>, +cs: List<&2, S.Pr>, +h: T(tidy(ws, cs))) -> T(K.aparts(ws, cs)):
  match ws:
    case Nil{}:
      {==}
    case Con{w, r}:
      +a = Bool.and(K.apart(cs, w), K.full(w))
      and_i(K.apart(cs, w), K.aparts(r, cs), and_l(K.apart(cs, w), K.full(w), and_l(a, tidy(r, cs), h)), tidy_apart(r, cs, and_r(a, tidy(r, cs), h)))

def tidy_full(+ws: List<&2, List<&2, Nat>>, +cs: List<&2, S.Pr>, +h: T(tidy(ws, cs))) -> T(K.fulls(ws)):
  match ws:
    case Nil{}:
      {==}
    case Con{w, r}:
      +a = Bool.and(K.apart(cs, w), K.full(w))
      and_i(K.full(w), K.fulls(r), and_r(K.apart(cs, w), K.full(w), and_l(a, tidy(r, cs), h)), tidy_full(r, cs, and_r(a, tidy(r, cs), h)))

def OutTidy(cs: List<&2, S.Pr>, o: K.Out) -> Data:
  match o:
    case K.Bad{}:
      Unit
    case K.Limit{}:
      Unit
    case K.Jam{_}:
      Unit
    case K.Waves{ws}:
      T(tidy(ws, cs))

def addw_tidy(+o: K.Out, +w: List<&2, Nat>, +cs: List<&2, S.Pr>, +a: T(Bool.and(K.apart(cs, w), K.full(w))), +ih: OutTidy(cs, o)) -> OutTidy(cs, K.addw(w, o)):
  match o:
    case K.Bad{}:
      Unit{}
    case K.Limit{}:
      Unit{}
    case K.Jam{_}:
      Unit{}
    case K.Waves{ws}:
      and_i(Bool.and(K.apart(cs, w), K.full(w)), tidy(ws, cs), a, ih)

def finish_tidy(+js: List<&2, K.Job>, +cs: List<&2, S.Pr>) -> OutTidy(cs, K.finish(js)):
  match js:
    case Nil{}:
      {==}
    case Con{_, _}:
      Unit{}

def loop_tidy(+f: Nat, +w: List<&2, Nat>, +js: List<&2, K.Job>, +cs: List<&2, S.Pr>, +e: Is(w, js), +g: Foes(js, cs)) -> OutTidy(cs, K.loop(f, w, js)):
  match f w:
    case 0n Nil{}:
      finish_tidy(js, cs)
    case 0n Con{_, _}:
      Unit{}
    case 1n+p Nil{}:
      finish_tidy(js, cs)
    case 1n+p Con{a, r}:
      +js2 = next(js, a <> r)
      +v = K.rev(a <> r, Nil{})
      addw_tidy(go(p, js2), v, cs,
        and_i(K.apart(cs, v), K.full(v), rev_apart(a <> r, cs, (
          %Equal.sym(List<&2, Nat>, a <> r, K.wave(js, Nil{}), e) : T(K.apart(cs, _))
          wave_apart(js, Nil{}, cs, g, apart_nil(cs)))), rev_full(r, a, Nil{})),
        loop_tidy(p, K.wave(js2, Nil{}), js2, cs, {==}, prune_foes(K.left(js, Nil{}), a <> r, cs, left_foes(js, Nil{}, cs, g))))

# T3: the step limit is never hit
# -------------------------------

def len(js: List<&2, K.Job>) -> Nat:
  List.length(&2, K.Job, js)

def lenn(xs: List<&2, Nat>) -> Nat:
  List.length(&2, Nat, xs)

def wave_len_b(+b: Bool, +j: K.Job, +t: Nat, +w: List<&2, Nat>, +r: List<&2, K.Job>, +l: List<&2, K.Job>, +n: Nat,
  +ih: {Nat.add(n, len(l)) == Nat.add(lenn(K.keep(b, t, w)), len(r)) : Nat}) ->
  {Nat.add(n, len(K.hold(b, j, l))) == Nat.add(lenn(w), 1n+len(r)) : Nat}:
  match b:
    case True{}:
      Equal.trans(Nat, Nat.add(n, len(l)), 1n+Nat.add(lenn(w), len(r)), Nat.add(lenn(w), 1n+len(r)), ih,
        Equal.sym(Nat, Nat.add(lenn(w), 1n+len(r)), 1n+Nat.add(lenn(w), len(r)), add_s(lenn(w), len(r))))
    case False{}:
      %Equal.sym(Nat, Nat.add(lenn(w), 1n+len(r)), 1n+Nat.add(lenn(w), len(r)), add_s(lenn(w), len(r))) : {Nat.add(n, 1n+len(l)) == _ : Nat}
      %ih : {Nat.add(n, 1n+len(l)) == 1n+_ : Nat}
      add_s(n, len(l))

def wave_len(+js: List<&2, K.Job>, +w: List<&2, Nat>) -> {Nat.add(lenn(K.wave(js, w)), len(K.left(js, w))) == Nat.add(lenn(w), len(js)) : Nat}:
  match js:
    case Nil{}:
      {==}
    case Con{K.Job{t, ds, fs}, r}:
      +b = K.fits(ds, fs, w)
      wave_len_b(b, K.Job{t, ds, fs}, t, w, r, K.left(r, K.keep(b, t, w)), lenn(K.wave(r, K.keep(b, t, w))), wave_len(r, K.keep(b, t, w)))

def prune_len(+js: List<&2, K.Job>, +w: List<&2, Nat>) -> {len(K.prune(js, w)) == len(js) : Nat}:
  match js:
    case Nil{}:
      {==}
    case Con{K.Job{t, ds, fs}, r}:
      Equal.cong(Nat, Nat, x => 1n+x, len(K.prune(r, w)), len(r), prune_len(r, w))

def Le(a: Nat, b: Nat) -> Data:
  T(Nat.is_le(a, b))

def le_up(+a: Nat, +b: Nat, +h: Le(1n+a, b)) -> Le(a, b):
  match a b:
    case 0n 0n:
      {==}
    case 0n 1n+q:
      {==}
    case 1n+p 0n:
      h
    case 1n+p 1n+q:
      le_up(p, q, h)

def le_add(+a: Nat, +b: Nat, +c: Nat, +h: Le(Nat.add(a, b), c)) -> Le(b, c):
  match a:
    case 0n:
      h
    case 1n+p:
      le_add(p, b, c, le_up(Nat.add(p, b), c, h))

def NotLimit(o: K.Out) -> Type:
  match o:
    case K.Bad{}:
      Unit
    case K.Limit{}:
      Empty
    case K.Jam{_}:
      Unit
    case K.Waves{_}:
      Unit

# The loop itself ends in waves or stuck, nothing else.
def Ends(o: K.Out) -> Type:
  match o:
    case K.Bad{}:
      Empty
    case K.Limit{}:
      Empty
    case K.Jam{_}:
      Unit
    case K.Waves{_}:
      Unit

def addw_ends(+o: K.Out, +w: List<&2, Nat>, h: Ends(o)) -> Ends(K.addw(w, o)):
  match o:
    case K.Bad{}:
      h
    case K.Limit{}:
      h
    case K.Jam{_}:
      Unit{}
    case K.Waves{_}:
      Unit{}

def finish_ends(+js: List<&2, K.Job>) -> Ends(K.finish(js)):
  match js:
    case Nil{}:
      Unit{}
    case Con{_, _}:
      Unit{}

# With no steps left there are no jobs, so nothing was placed.
def no_steps(+a: Nat, +r: List<&2, Nat>, +js: List<&2, K.Job>, +e: Is(a <> r, js), +h: Le(len(js), 0n)) -> Empty:
  match js:
    case Nil{}:
      full_use(a <> r, {==}, e)
    case Con{_, _}:
      tf(False{}, h, {==})

def loop_ends(+f: Nat, +w: List<&2, Nat>, +js: List<&2, K.Job>, +e: Is(w, js), +h: Le(len(js), f)) -> Ends(K.loop(f, w, js)):
  match f w:
    case 0n Nil{}:
      finish_ends(js)
    case 0n Con{a, r}:
      no_steps(a, r, js, e, h)
    case 1n+p Nil{}:
      finish_ends(js)
    case 1n+p Con{a, r}:
      +js2 = next(js, a <> r)
      addw_ends(go(p, js2), K.rev(a <> r, Nil{}), loop_ends(p, K.wave(js2, Nil{}), js2, {==}, (
        %Equal.sym(Nat, len(js2), len(K.left(js, Nil{})), prune_len(K.left(js, Nil{}), a <> r)) : Le(_, p)
        le_add(lenn(r), len(K.left(js, Nil{})), p, (
          %Equal.sym(List<&2, Nat>, a <> r, K.wave(js, Nil{}), e) : Le(Nat.add(lenn(_), len(K.left(js, Nil{}))), 1n+p)
          %Equal.sym(Nat, Nat.add(lenn(K.wave(js, Nil{})), len(K.left(js, Nil{}))), len(js), wave_len(js, Nil{})) : Le(_, 1n+p)
          h)))))

# T5: when the scheduler stops early, the jobs left are a stuck set
# -----------------------------------------------------------------

# Every d in ds is in s.
def within(ds: List<&2, Nat>, +s: List<&2, Nat>) -> Bool:
  match ds:
    case Nil{}:
      True{}
    case Con{d, r}:
      Bool.and(S.mem(s, d), within(r, s))

# Every d in ds is a real dependency: (d, t) in E.
def real(ds: List<&2, Nat>, +es: List<&2, S.Pr>, +t: Nat) -> Bool:
  match ds:
    case Nil{}:
      True{}
    case Con{d, r}:
      Bool.and(S.memp(es, d, t), real(r, es, t))

# What one job must satisfy: it waits only for tasks in s, all of them real
# dependencies, and its own number is below n.
def okjob(ds: List<&2, Nat>, +t: Nat, +s: List<&2, Nat>, +es: List<&2, S.Pr>, +n: Nat) -> Bool:
  +d = ds
  Bool.and(within(d, s), Bool.and(real(d, es, t), Nat.is_lt(t, n)))

def okjobs(js: List<&2, K.Job>, +s: List<&2, Nat>, +es: List<&2, S.Pr>, +n: Nat) -> Bool:
  match js:
    case Nil{}:
      True{}
    case Con{K.Job{t, ds, _}, r}:
      Bool.and(okjob(ds, t, s, es, n), okjobs(r, s, es, n))

def hold_ok(+b: Bool, +t: Nat, +ds: List<&2, Nat>, +fs: List<&2, Nat>, +js: List<&2, K.Job>, +s: List<&2, Nat>, +es: List<&2, S.Pr>, +n: Nat, +a: T(okjob(ds, t, s, es, n)), +h: T(okjobs(js, s, es, n))) -> T(okjobs(K.hold(b, K.Job{t, ds, fs}, js), s, es, n)):
  match b:
    case True{}:
      h
    case False{}:
      and_i(okjob(ds, t, s, es, n), okjobs(js, s, es, n), a, h)

def left_ok(+js: List<&2, K.Job>, +w: List<&2, Nat>, +s: List<&2, Nat>, +es: List<&2, S.Pr>, +n: Nat, +h: T(okjobs(js, s, es, n))) -> T(okjobs(K.left(js, w), s, es, n)):
  match js:
    case Nil{}:
      {==}
    case Con{K.Job{t, ds, fs}, r}:
      +b = K.fits(ds, fs, w)
      hold_ok(b, t, ds, fs, K.left(r, K.keep(b, t, w)), s, es, n, and_l(okjob(ds, t, s, es, n), okjobs(r, s, es, n), h),
        left_ok(r, K.keep(b, t, w), s, es, n, and_r(okjob(ds, t, s, es, n), okjobs(r, s, es, n), h)))

def keep_within(+b: Bool, +d: Nat, +ds: List<&2, Nat>, +s: List<&2, Nat>, a: T(b) -> S.In(d, s), +h: T(within(ds, s))) -> T(within(K.keep(b, d, ds), s)):
  match b:
    case True{}:
      and_i(S.mem(s, d), within(ds, s), a({==}), h)
    case False{}:
      h

# What the wave placed is dropped, so the rest is still to come.
def drop_within(+ds: List<&2, Nat>, +js: List<&2, K.Job>, +w: List<&2, Nat>, +e: Is(w, js), +h: T(within(ds, K.tasks(js)))) -> T(within(K.drop(ds, w), K.tasks(next(js, w)))):
  match ds:
    case Nil{}:
      {==}
    case Con{d, r}:
      keep_within(Bool.not(S.mem(w, d)), d, K.drop(r, w), K.tasks(next(js, w)),
        n => either(S.In(d, w), S.In(d, K.tasks(next(js, w))), S.In(d, K.tasks(next(js, w))),
          or_e(S.mem(w, d), S.mem(K.tasks(next(js, w)), d), (
            %mem_part(js, w, d, e) : T(_)
            and_l(S.mem(K.tasks(js), d), within(r, K.tasks(js)), h))),
          m => Empty.absurd(S.In(d, K.tasks(next(js, w))), tf(S.mem(w, d), m, not_f(S.mem(w, d), n))),
          m => m),
        drop_within(r, js, w, e, and_r(S.mem(K.tasks(js), d), within(r, K.tasks(js)), h)))

def keep_real(+b: Bool, +d: Nat, +ds: List<&2, Nat>, +es: List<&2, S.Pr>, +t: Nat, +a: S.InP(d, t, es), +h: T(real(ds, es, t))) -> T(real(K.keep(b, d, ds), es, t)):
  match b:
    case True{}:
      and_i(S.memp(es, d, t), real(ds, es, t), a, h)
    case False{}:
      h

def drop_real(+ds: List<&2, Nat>, +w: List<&2, Nat>, +es: List<&2, S.Pr>, +t: Nat, +h: T(real(ds, es, t))) -> T(real(K.drop(ds, w), es, t)):
  match ds:
    case Nil{}:
      {==}
    case Con{d, r}:
      keep_real(Bool.not(S.mem(w, d)), d, K.drop(r, w), es, t, and_l(S.memp(es, d, t), real(r, es, t), h),
        drop_real(r, w, es, t, and_r(S.memp(es, d, t), real(r, es, t), h)))

def prune_ok(+ks: List<&2, K.Job>, +js: List<&2, K.Job>, +w: List<&2, Nat>, +es: List<&2, S.Pr>, +n: Nat, +e: Is(w, js), +h: T(okjobs(ks, K.tasks(js), es, n))) -> T(okjobs(K.prune(ks, w), K.tasks(next(js, w)), es, n)):
  match ks:
    case Nil{}:
      {==}
    case Con{K.Job{t, ds, fs}, r}:
      +s = K.tasks(js)
      +s2 = K.tasks(next(js, w))
      +a = and_l(okjob(ds, t, s, es, n), okjobs(r, s, es, n), h)
      +b = and_r(within(ds, s), Bool.and(real(ds, es, t), Nat.is_lt(t, n)), a)
      and_i(okjob(K.drop(ds, w), t, s2, es, n), okjobs(K.prune(r, w), s2, es, n),
        and_i(within(K.drop(ds, w), s2), Bool.and(real(K.drop(ds, w), es, t), Nat.is_lt(t, n)),
          drop_within(ds, js, w, e, and_l(within(ds, s), Bool.and(real(ds, es, t), Nat.is_lt(t, n)), a)),
          and_i(real(K.drop(ds, w), es, t), Nat.is_lt(t, n), drop_real(ds, w, es, t, and_l(real(ds, es, t), Nat.is_lt(t, n), b)), and_r(real(ds, es, t), Nat.is_lt(t, n), b))),
        prune_ok(r, js, w, es, n, e, and_r(okjob(ds, t, s, es, n), okjobs(r, s, es, n), h)))

def keep_full(+b: Bool, +t: Nat, +w: List<&2, Nat>, +h: T(K.full(w))) -> T(K.full(K.keep(b, t, w))):
  match b:
    case True{}:
      {==}
    case False{}:
      h

# A wave that starts with something in it ends with something in it.
def wave_full(+js: List<&2, K.Job>, +w: List<&2, Nat>, +h: T(K.full(w))) -> T(K.full(K.wave(js, w))):
  match js:
    case Nil{}:
      h
    case Con{K.Job{t, ds, fs}, r}:
      wave_full(r, K.keep(K.fits(ds, fs, w), t, w), keep_full(K.fits(ds, fs, w), t, w, h))

def low(+js: List<&2, K.Job>, +s: List<&2, Nat>, +es: List<&2, S.Pr>, +n: Nat, +h: T(okjobs(js, s, es, n)), +t: Nat, +m: S.In(t, K.tasks(js))) -> S.Lt(t, n):
  match js:
    case Nil{}:
      Empty.absurd(S.Lt(t, n), tf(False{}, m, {==}))
    case Con{K.Job{u, ds, fs}, r}:
      either(T(Nat.is_eq(t, u)), S.In(t, K.tasks(r)), S.Lt(t, n), or_e(Nat.is_eq(t, u), S.mem(K.tasks(r), t), m),
        e => (
          %Equal.sym(Nat, t, u, eq_of(t, u, e)) : S.Lt(_, n)
          and_r(real(ds, es, u), Nat.is_lt(u, n), and_r(within(ds, s), Bool.and(real(ds, es, u), Nat.is_lt(u, n)), and_l(okjob(ds, u, s, es, n), okjobs(r, s, es, n), h)))),
        i => low(r, s, es, n, and_r(okjob(ds, u, s, es, n), okjobs(r, s, es, n), h), t, i))

def Needs(es: List<&2, S.Pr>, s: List<&2, Nat>, t: Nat) -> Type:
  Exists(Nat, d => S.InP(d, t, es) & S.In(d, s))

# If nothing was placed, every job is still waiting for some job.
def jam_job(+js: List<&2, K.Job>, +s: List<&2, Nat>, +es: List<&2, S.Pr>, +n: Nat, +e: Is(Nil{}, js), +h: T(okjobs(js, s, es, n)), +t: Nat, +m: S.In(t, K.tasks(js))) -> Needs(es, s, t):
  match js:
    case Nil{}:
      Empty.absurd(Needs(es, s, t), tf(False{}, m, {==}))
    case Con{K.Job{u, Nil{}, fs}, r}:
      Empty.absurd(Needs(es, s, t), full_use(K.wave(r, u <> Nil{}), wave_full(r, u <> Nil{}, {==}), Equal.sym(List<&2, Nat>, Nil{}, K.wave(r, u <> Nil{}), e)))
    case Con{K.Job{u, Con{d, ds}, fs}, r}:
      either(T(Nat.is_eq(t, u)), S.In(t, K.tasks(r)), Needs(es, s, t), or_e(Nat.is_eq(t, u), S.mem(K.tasks(r), t), m),
        q => (
          +a = and_l(okjob(d <> ds, u, s, es, n), okjobs(r, s, es, n), h)
          +b = and_l(real(d <> ds, es, u), Nat.is_lt(u, n), and_r(within(d <> ds, s), Bool.and(real(d <> ds, es, u), Nat.is_lt(u, n)), a))
          %Equal.sym(Nat, t, u, eq_of(t, u, q)) : Needs(es, s, _)
          (d, (and_l(S.memp(es, d, u), real(ds, es, u), b), and_l(S.mem(s, d), within(ds, s), and_l(within(d <> ds, s), Bool.and(real(d <> ds, es, u), Nat.is_lt(u, n)), a))))),
        i => jam_job(r, s, es, n, e, and_r(okjob(d <> ds, u, s, es, n), okjobs(r, s, es, n), h), t, i))

def OutStuck(n: Nat, es: List<&2, S.Pr>, o: K.Out) -> Type:
  match o:
    case K.Bad{}:
      Unit
    case K.Limit{}:
      Unit
    case K.Jam{s}:
      S.Stuck(n, es, s)
    case K.Waves{_}:
      Unit

def addw_stuck(+o: K.Out, +w: List<&2, Nat>, +n: Nat, +es: List<&2, S.Pr>, h: OutStuck(n, es, o)) -> OutStuck(n, es, K.addw(w, o)):
  match o:
    case K.Bad{}:
      Unit{}
    case K.Limit{}:
      Unit{}
    case K.Jam{_}:
      h
    case K.Waves{_}:
      Unit{}

def finish_stuck(+js: List<&2, K.Job>, +n: Nat, +es: List<&2, S.Pr>, +e: Is(Nil{}, js), +h: T(okjobs(js, K.tasks(js), es, n))) -> OutStuck(n, es, K.finish(js)):
  match js:
    case Nil{}:
      Unit{}
    case Con{K.Job{t, ds, fs}, r}:
      +j = {K.Job{t, ds, fs} : K.Job}
      (q => full_use(t <> K.tasks(r), {==}, q),
      (+u => +m => low(j <> r, K.tasks(j <> r), es, n, h, u, m),
       +u => +m => jam_job(j <> r, K.tasks(j <> r), es, n, e, h, u, m)))

def loop_stuck(+f: Nat, +w: List<&2, Nat>, +js: List<&2, K.Job>, +n: Nat, +es: List<&2, S.Pr>, +e: Is(w, js), +h: T(okjobs(js, K.tasks(js), es, n))) -> OutStuck(n, es, K.loop(f, w, js)):
  match f w:
    case 0n Nil{}:
      finish_stuck(js, n, es, e, h)
    case 0n Con{_, _}:
      Unit{}
    case 1n+p Nil{}:
      finish_stuck(js, n, es, e, h)
    case 1n+p Con{a, r}:
      +js2 = next(js, a <> r)
      addw_stuck(go(p, js2), K.rev(a <> r, Nil{}), n, es, loop_stuck(p, K.wave(js2, Nil{}), js2, n, es, {==},
        prune_ok(K.left(js, Nil{}), js, a <> r, es, n, e, left_ok(js, Nil{}, K.tasks(js), es, n, h))))

# The jobs the scheduler starts from
# ----------------------------------

def tasks_jobs(+ps: List<&2, Nat>, +es: List<&2, S.Pr>, +cs: List<&2, S.Pr>) -> {K.tasks(K.jobs(ps, es, cs)) == ps : List<&2, Nat>}:
  match ps:
    case Nil{}:
      {==}
    case Con{t, r}:
      Equal.cong(List<&2, Nat>, List<&2, Nat>, xs => t <> xs, K.tasks(K.jobs(r, es, cs)), r, tasks_jobs(r, es, cs))

def foes_jobs(+ps: List<&2, Nat>, +es: List<&2, S.Pr>, +cs: List<&2, S.Pr>) -> Foes(K.jobs(ps, es, cs), cs):
  match ps:
    case Nil{}:
      Unit{}
    case Con{t, r}:
      ({==}, foes_jobs(r, es, cs))

def needs_mem(+es: List<&2, S.Pr>, +d: Nat, +t: Nat, +h: S.InP(d, t, es)) -> S.In(d, K.needs(es, t)):
  match es:
    case Nil{}:
      h
    case Con{S.Pr{x, y}, r}:
      either(T(Bool.and(Nat.is_eq(d, x), Nat.is_eq(t, y))), S.InP(d, t, r), S.In(d, K.needs(S.Pr{x, y} <> r, t)),
        or_e(Bool.and(Nat.is_eq(d, x), Nat.is_eq(t, y)), S.memp(r, d, t), h),
        +e => (
          %Equal.sym(Nat, d, x, eq_of(d, x, and_l(Nat.is_eq(d, x), Nat.is_eq(t, y), e))) : S.In(_, K.keep(Nat.is_eq(t, y), x, K.needs(r, t)))
          keep_t(Nat.is_eq(t, y), x, K.needs(r, t), and_r(Nat.is_eq(d, x), Nat.is_eq(t, y), e))),
        i => keep_mem(Nat.is_eq(t, y), x, K.needs(r, t), d, needs_mem(r, d, t, i)))

def waits_jobs(+ps: List<&2, Nat>, +es: List<&2, S.Pr>, +cs: List<&2, S.Pr>, +d: Nat, +t: Nat, +h: S.InP(d, t, es), +m: S.In(t, ps)) -> T(waits(K.jobs(ps, es, cs), t, d)):
  match ps:
    case Nil{}:
      m
    case Con{u, r}:
      +a = Bool.and(Nat.is_eq(t, u), S.mem(K.needs(es, u), d))
      either(T(Nat.is_eq(t, u)), S.In(t, r), T(waits(K.jobs(u <> r, es, cs), t, d)), or_e(Nat.is_eq(t, u), S.mem(r, t), m),
        +e => or_l(a, waits(K.jobs(r, es, cs), t, d), and_i(Nat.is_eq(t, u), S.mem(K.needs(es, u), d), e, (
          %eq_of(t, u, e) : S.In(d, K.needs(es, _))
          needs_mem(es, d, t, h)))),
        i => or_r(a, waits(K.jobs(r, es, cs), t, d), waits_jobs(r, es, cs, d, t, h, i)))

def real_s(+ds: List<&2, Nat>, +es: List<&2, S.Pr>, +x: Nat, +y: Nat, +t: Nat, +h: T(real(ds, es, t))) -> T(real(ds, S.Pr{x, y} <> es, t)):
  match ds:
    case Nil{}:
      {==}
    case Con{d, r}:
      and_i(S.memp(S.Pr{x, y} <> es, d, t), real(r, S.Pr{x, y} <> es, t), memp_s(d, t, x, y, es, and_l(S.memp(es, d, t), real(r, es, t), h)),
        real_s(r, es, x, y, t, and_r(S.memp(es, d, t), real(r, es, t), h)))

def needs_real_b(+b: Bool, +es: List<&2, S.Pr>, +x: Nat, +y: Nat, +t: Nat, +e: {Nat.is_eq(t, y) == b : Bool}, +h: T(real(K.needs(es, t), S.Pr{x, y} <> es, t))) -> T(real(K.keep(b, x, K.needs(es, t)), S.Pr{x, y} <> es, t)):
  match b:
    case True{}:
      and_i(S.memp(S.Pr{x, y} <> es, x, t), real(K.needs(es, t), S.Pr{x, y} <> es, t),
        or_l(Bool.and(Nat.is_eq(x, x), Nat.is_eq(t, y)), S.memp(es, x, t), and_i(Nat.is_eq(x, x), Nat.is_eq(t, y), eq_refl(x), e)), h)
    case False{}:
      h

def needs_real(+es: List<&2, S.Pr>, +t: Nat) -> T(real(K.needs(es, t), es, t)):
  match es:
    case Nil{}:
      {==}
    case Con{S.Pr{x, y}, r}:
      needs_real_b(Nat.is_eq(t, y), r, x, y, t, {==}, real_s(K.needs(r, t), r, x, y, t, needs_real(r, t)))

# [0, ..., n-1] holds exactly the numbers below n.
def lt_s(+x: Nat, +p: Nat) -> {Bool.or(Nat.is_lt(x, p), Nat.is_eq(x, p)) == Nat.is_lt(x, 1n+p) : Bool}:
  match x p:
    case 0n 0n:
      {==}
    case 0n 1n+q:
      {==}
    case 1n 0n:
      {==}
    case 2n+_ 0n:
      {==}
    case 1n+y 1n+q:
      lt_s(y, q)

def range_go(+n: Nat, +ys: List<&2, Nat>, +x: Nat) -> {S.mem(List.range.go(n, ys), x) == Bool.or(Nat.is_lt(x, n), S.mem(ys, x)) : Bool}:
  match n:
    case 0n:
      match x:
        case 0n:
          {==}
        case 1n+_:
          {==}
    case 1n+p:
      %lt_s(x, p) : {S.mem(List.range.go(p, p <> ys), x) == Bool.or(_, S.mem(ys, x)) : Bool}
      %or_assoc(Nat.is_lt(x, p), Nat.is_eq(x, p), S.mem(ys, x)) : {S.mem(List.range.go(p, p <> ys), x) == _ : Bool}
      range_go(p, p <> ys, x)

def in_range(+n: Nat, +x: Nat, +h: S.Lt(x, n)) -> S.In(x, List.range(n)):
  %Equal.sym(Bool, S.mem(List.range(n), x), Bool.or(Nat.is_lt(x, n), False{}), range_go(n, Nil{}, x)) : T(_)
  or_l(Nat.is_lt(x, n), False{}, h)

def of_range(+n: Nat, +x: Nat, +h: S.In(x, List.range(n))) -> S.Lt(x, n):
  either(S.Lt(x, n), T(False{}), S.Lt(x, n), or_e(Nat.is_lt(x, n), False{}, (
      %range_go(n, Nil{}, x) : T(_)
      h)),
    a => a, a => Empty.absurd(S.Lt(x, n), tf(False{}, a, {==})))

def in_ps(+n: Nat, +ps: List<&2, Nat>, +x: Nat, +g: T(K.permb(ps, List.range(n))), +h: S.Lt(x, n)) -> S.In(x, ps):
  mem_same(List.range(n), ps, x, Equal.sym(Nat, S.count(ps, x), S.count(List.range(n), x), permb_use(ps, List.range(n), x, g)), in_range(n, x, h))

def of_ps(+n: Nat, +ps: List<&2, Nat>, +x: Nat, +g: T(K.permb(ps, List.range(n))), +h: S.In(x, ps)) -> S.Lt(x, n):
  of_range(n, x, mem_same(ps, List.range(n), x, permb_use(ps, List.range(n), x, g), h))

def below_use(+es: List<&2, S.Pr>, +n: Nat, +d: Nat, +t: Nat, +g: T(K.below(es, n)), +h: S.InP(d, t, es)) -> S.Lt(t, n):
  match es:
    case Nil{}:
      Empty.absurd(S.Lt(t, n), tf(False{}, h, {==}))
    case Con{S.Pr{x, y}, r}:
      +a = Bool.and(Nat.is_lt(x, n), Nat.is_lt(y, n))
      either(T(Bool.and(Nat.is_eq(d, x), Nat.is_eq(t, y))), S.InP(d, t, r), S.Lt(t, n),
        or_e(Bool.and(Nat.is_eq(d, x), Nat.is_eq(t, y)), S.memp(r, d, t), h),
        e => (
          %Equal.sym(Nat, t, y, eq_of(t, y, and_r(Nat.is_eq(d, x), Nat.is_eq(t, y), e))) : S.Lt(_, n)
          and_r(Nat.is_lt(x, n), Nat.is_lt(y, n), and_l(a, K.below(r, n), g))),
        i => below_use(r, n, d, t, and_r(a, K.below(r, n), g), i))

def needs_within(+es: List<&2, S.Pr>, +n: Nat, +ps: List<&2, Nat>, +t: Nat, +g: T(K.permb(ps, List.range(n))), +h: T(K.below(es, n))) -> T(within(K.needs(es, t), ps)):
  match es:
    case Nil{}:
      {==}
    case Con{S.Pr{x, y}, r}:
      +a = Bool.and(Nat.is_lt(x, n), Nat.is_lt(y, n))
      keep_within(Nat.is_eq(t, y), x, K.needs(r, t), ps, _ => in_ps(n, ps, x, g, and_l(Nat.is_lt(x, n), Nat.is_lt(y, n), and_l(a, K.below(r, n), h))),
        needs_within(r, n, ps, t, g, and_r(a, K.below(r, n), h)))

def jobs_ok(+qs: List<&2, Nat>, +ps: List<&2, Nat>, +es: List<&2, S.Pr>, +cs: List<&2, S.Pr>, +n: Nat, +g: T(K.permb(ps, List.range(n))), +h: T(K.below(es, n)), f: @x: Nat -> S.In(x, qs) -> S.Lt(x, n)) -> T(okjobs(K.jobs(qs, es, cs), ps, es, n)):
  match qs:
    case Nil{}:
      {==}
    case Con{t, r}:
      +ds = K.needs(es, t)
      and_by(@x: Nat -> S.In(x, t <> r) -> S.Lt(x, n), okjob(ds, t, ps, es, n), okjobs(K.jobs(r, es, cs), ps, es, n),
        k => and_i(within(ds, ps), Bool.and(real(ds, es, t), Nat.is_lt(t, n)), needs_within(es, n, ps, t, g, h),
          and_i(real(ds, es, t), Nat.is_lt(t, n), needs_real(es, t), k(t, mem_0(t, r)))),
        k => jobs_ok(r, ps, es, cs, n, g, h, +x => m => k(x, or_r(Nat.is_eq(x, t), S.mem(r, x), m))), f)

def le_refl(+a: Nat) -> Le(a, a):
  match a:
    case 0n:
      {==}
    case 1n+p:
      le_refl(p)

# T3, T4, T5
# ----------

# T3: every input gives an answer, and it is never "out of steps". (That
# schedule terminates at all is what Bend's termination check establishes.)
law T3_never_limit:
  for +n: Nat
  for +es: List<&2, S.Pr>
  for +cs: List<&2, S.Pr>
  for +ps: List<&2, Nat>
  {K.schedule(n, es, cs, ps) != K.Limit{} : K.Out}

def ends_limit(+o: K.Out, h: Ends(o)) -> NotLimit(o):
  match o:
    case K.Bad{}:
      Unit{}
    case K.Limit{}:
      h
    case K.Jam{_}:
      Unit{}
    case K.Waves{_}:
      Unit{}

def start_ends(+js: List<&2, K.Job>) -> Ends(K.start(js)):
  loop_ends(len(js), K.wave(js, Nil{}), js, {==}, le_refl(len(js)))

def run_limit(+ok: Bool, +es: List<&2, S.Pr>, +cs: List<&2, S.Pr>, +ps: List<&2, Nat>) -> NotLimit(K.run(ok, es, cs, ps)):
  match ok:
    case False{}:
      Unit{}
    case True{}:
      ends_limit(K.start(K.jobs(ps, es, cs)), start_ends(K.jobs(ps, es, cs)))

def T3_never_limit(n, es, cs, ps):
  e => (
    %e : NotLimit(_)
    run_limit(K.good(n, es, cs, ps), es, cs, ps))

def good_perm(+n: Nat, +es: List<&2, S.Pr>, +cs: List<&2, S.Pr>, +ps: List<&2, Nat>, +g: T(K.good(n, es, cs, ps))) -> T(K.permb(ps, List.range(n))):
  and_l(K.permb(ps, List.range(n)), Bool.and(K.below(es, n), K.below(cs, n)), g)

def good_below(+n: Nat, +es: List<&2, S.Pr>, +cs: List<&2, S.Pr>, +ps: List<&2, Nat>, +g: T(K.good(n, es, cs, ps))) -> T(K.below(es, n)):
  and_l(K.below(es, n), K.below(cs, n), and_r(K.permb(ps, List.range(n)), Bool.and(K.below(es, n), K.below(cs, n)), g))

def is_waves(o: K.Out) -> Bool:
  match o:
    case K.Bad{}:
      False{}
    case K.Limit{}:
      False{}
    case K.Jam{_}:
      False{}
    case K.Waves{_}:
      True{}

def is_jam(o: K.Out) -> Bool:
  match o:
    case K.Bad{}:
      False{}
    case K.Limit{}:
      False{}
    case K.Jam{_}:
      True{}
    case K.Waves{_}:
      False{}

def start_valid(+n: Nat, +es: List<&2, S.Pr>, +cs: List<&2, S.Pr>, +ps: List<&2, Nat>, +ws: List<&2, List<&2, Nat>>, +g: T(K.good(n, es, cs, ps)), +e: {K.start(K.jobs(ps, es, cs)) == K.Waves{ws} : K.Out}) -> S.Valid(n, es, cs, ws):
  +js = K.jobs(ps, es, cs)
  +pm = good_perm(n, es, cs, ps, g)
  +bl = good_below(n, es, cs, ps, g)
  +td = {(
    %e : OutTidy(cs, _)
    loop_tidy(len(js), K.wave(js, Nil{}), js, cs, {==}, foes_jobs(ps, es, cs))) : T(tidy(ws, cs))}
  (+x => Equal.trans(Nat, S.count(S.joined(ws), x), S.count(ps, x), S.count(List.range(n), x), (
      %tasks_jobs(ps, es, cs) : {S.count(S.joined(ws), x) == S.count(_, x) : Nat}
      %e : OutCount(js, x, _)
      loop_count(len(js), K.wave(js, Nil{}), js, x, {==})), permb_use(ps, List.range(n), x, pm)),
  (+d => +t => +m => before_order(ws, d, t, (
      %e : OutOrder(d, t, _)
      loop_order(len(js), K.wave(js, Nil{}), js, d, t, {==}, waits_jobs(ps, es, cs, d, t, m, in_ps(n, ps, t, pm, below_use(es, n, d, t, bl, m)))))),
  (+k => +i => +j => +mi => +mj => ne => c => clash_use(cs, S.nth(ws, k), i, j, aparts_use(ws, cs, k, tidy_apart(ws, cs, td)), mi, mj, ne, c),
   +k => +l => q => fulls_use(ws, k, l, tidy_full(ws, cs, td), q))))

def run_valid(+ok: Bool, +n: Nat, +es: List<&2, S.Pr>, +cs: List<&2, S.Pr>, +ps: List<&2, Nat>, +ws: List<&2, List<&2, Nat>>, +g: {K.good(n, es, cs, ps) == ok : Bool}, +e: {K.run(ok, es, cs, ps) == K.Waves{ws} : K.Out}) -> S.Valid(n, es, cs, ws):
  match ok:
    case False{}:
      Empty.absurd(S.Valid(n, es, cs, ws), tf(True{}, {==}, Equal.sym(Bool, False{}, True{}, Equal.cong(K.Out, Bool, o => is_waves(o), K.Bad{}, K.Waves{ws}, e))))
    case True{}:
      start_valid(n, es, cs, ps, ws, g, e)

# T4 right: schedule returns W => Valid(n, E, C, W). No assumption is needed:
# schedule tests the brief's assumptions itself and answers Bad.
law T4_right:
  for +n: Nat
  for +es: List<&2, S.Pr>
  for +cs: List<&2, S.Pr>
  for +ps: List<&2, Nat>
  for +ws: List<&2, List<&2, Nat>>
  for +e: {K.schedule(n, es, cs, ps) == K.Waves{ws} : K.Out}
  S.Valid(n, es, cs, ws)

def T4_right(n, es, cs, ps, ws, e):
  run_valid(K.good(n, es, cs, ps), n, es, cs, ps, ws, {==}, e)

def start_stuck(+n: Nat, +es: List<&2, S.Pr>, +cs: List<&2, S.Pr>, +ps: List<&2, Nat>, +s: List<&2, Nat>, +g: T(K.good(n, es, cs, ps)), +e: {K.start(K.jobs(ps, es, cs)) == K.Jam{s} : K.Out}) -> S.Stuck(n, es, s):
  +js = K.jobs(ps, es, cs)
  +pm = good_perm(n, es, cs, ps, g)
  %e : OutStuck(n, es, _)
  loop_stuck(len(js), K.wave(js, Nil{}), js, n, es, {==}, (
    %Equal.sym(List<&2, Nat>, K.tasks(js), ps, tasks_jobs(ps, es, cs)) : T(okjobs(js, _, es, n))
    jobs_ok(ps, ps, es, cs, n, pm, good_below(n, es, cs, ps, g), +x => +m => of_ps(n, ps, x, pm, m))))

def run_stuck(+ok: Bool, +n: Nat, +es: List<&2, S.Pr>, +cs: List<&2, S.Pr>, +ps: List<&2, Nat>, +s: List<&2, Nat>, +g: {K.good(n, es, cs, ps) == ok : Bool}, +e: {K.run(ok, es, cs, ps) == K.Jam{s} : K.Out}) -> S.Stuck(n, es, s):
  match ok:
    case False{}:
      Empty.absurd(S.Stuck(n, es, s), tf(True{}, {==}, Equal.sym(Bool, False{}, True{}, Equal.cong(K.Out, Bool, o => is_jam(o), K.Bad{}, K.Jam{s}, e))))
    case True{}:
      start_stuck(n, es, cs, ps, s, g, e)

# T5 honest: schedule returns "stuck" => some S has Stuck(n, E, S). The S is
# the one the scheduler hands back.
law T5_honest:
  for +n: Nat
  for +es: List<&2, S.Pr>
  for +cs: List<&2, S.Pr>
  for +ps: List<&2, Nat>
  for +s: List<&2, Nat>
  for +e: {K.schedule(n, es, cs, ps) == K.Jam{s} : K.Out}
  S.Stuck(n, es, s)

def T5_honest(n, es, cs, ps, s, e):
  run_stuck(K.good(n, es, cs, ps), n, es, cs, ps, s, {==}, e)

# Bad is honest too: input that meets the brief's assumptions never gets it.
def AllBelow(ps: List<&2, S.Pr>, n: Nat) -> Type:
  @a: Nat -> @b: Nat -> S.InP(a, b, ps) -> S.Lt(a, n) & S.Lt(b, n)

def below_ok(+ps: List<&2, S.Pr>, +n: Nat, f: AllBelow(ps, n)) -> T(K.below(ps, n)):
  match ps:
    case Nil{}:
      {==}
    case Con{S.Pr{x, y}, r}:
      and_by(AllBelow(S.Pr{x, y} <> r, n), Bool.and(Nat.is_lt(x, n), Nat.is_lt(y, n)), K.below(r, n),
        g => pairelim(S.Lt(x, n), S.Lt(y, n), T(Bool.and(Nat.is_lt(x, n), Nat.is_lt(y, n))), g(x, y, memp_0(x, y, r)),
          +a => +b => and_i(Nat.is_lt(x, n), Nat.is_lt(y, n), a, b)),
        g => below_ok(r, n, +a => +b => m => g(a, b, memp_s(a, b, x, y, r, m))), f)

law not_bad:
  for +n: Nat
  for +es: List<&2, S.Pr>
  for +cs: List<&2, S.Pr>
  for +ps: List<&2, Nat>
  for p: AllSame(ps, List.range(n))
  for a: AllBelow(es, n)
  for b: AllBelow(cs, n)
  {K.schedule(n, es, cs, ps) != K.Bad{} : K.Out}

def not_bad(n, es, cs, ps, p, a, b):
  +g = and_i(K.permb(ps, List.range(n)), Bool.and(K.below(es, n), K.below(cs, n)), permb_ok(ps, List.range(n), p),
    and_i(K.below(es, n), K.below(cs, n), below_ok(es, n, a), below_ok(cs, n, b)))
  e => (
    %e : Ends(_)
    %Equal.sym(Bool, K.good(n, es, cs, ps), True{}, g) : Ends(K.run(_, es, cs, ps))
    start_ends(K.jobs(ps, es, cs)))

# T6: no pointless waiting
# ------------------------

def eq_flip(+a: Nat, +b: Nat, +h: T(Nat.is_eq(a, b))) -> T(Nat.is_eq(b, a)):
  of_eq(b, a, Equal.sym(Nat, a, b, eq_of(a, b, h)))

def keep_inv(+b: Bool, +y: Nat, +xs: List<&2, Nat>, +x: Nat, +h: S.In(x, K.keep(b, y, xs))) -> T(Bool.and(b, Nat.is_eq(x, y))) | S.In(x, xs):
  match b:
    case True{}:
      or_e(Nat.is_eq(x, y), S.mem(xs, x), h)
    case False{}:
      Inr{h}

def foes_inv(+cs: List<&2, S.Pr>, +t: Nat, +x: Nat, +h: S.In(x, K.foes(cs, t))) -> S.Clash(t, x, cs):
  match cs:
    case Nil{}:
      Inl{h}
    case Con{S.Pr{a, b}, r}:
      +k2 = K.keep(Nat.is_eq(b, t), a, K.foes(r, t))
      either(T(Bool.and(Nat.is_eq(a, t), Nat.is_eq(x, b))), S.In(x, k2), S.Clash(t, x, S.Pr{a, b} <> r), keep_inv(Nat.is_eq(a, t), b, k2, x, h),
        +e => Inl{or_l(Bool.and(Nat.is_eq(t, a), Nat.is_eq(x, b)), S.memp(r, t, x), and_i(Nat.is_eq(t, a), Nat.is_eq(x, b),
          eq_flip(a, t, and_l(Nat.is_eq(a, t), Nat.is_eq(x, b), e)), and_r(Nat.is_eq(a, t), Nat.is_eq(x, b), e)))},
        i => either(T(Bool.and(Nat.is_eq(b, t), Nat.is_eq(x, a))), S.In(x, K.foes(r, t)), S.Clash(t, x, S.Pr{a, b} <> r), keep_inv(Nat.is_eq(b, t), a, K.foes(r, t), x, i),
          +e => Inr{or_l(Bool.and(Nat.is_eq(x, a), Nat.is_eq(t, b)), S.memp(r, x, t), and_i(Nat.is_eq(x, a), Nat.is_eq(t, b),
            and_r(Nat.is_eq(b, t), Nat.is_eq(x, a), e), eq_flip(b, t, and_l(Nat.is_eq(b, t), Nat.is_eq(x, a), e))))},
          i => clash_s(t, x, a, b, r, foes_inv(r, t, x, i))))

def needs_inv(+es: List<&2, S.Pr>, +t: Nat, +d: Nat, +h: S.In(d, K.needs(es, t))) -> S.InP(d, t, es):
  match es:
    case Nil{}:
      h
    case Con{S.Pr{a, b}, r}:
      either(T(Bool.and(Nat.is_eq(t, b), Nat.is_eq(d, a))), S.In(d, K.needs(r, t)), S.InP(d, t, S.Pr{a, b} <> r), keep_inv(Nat.is_eq(t, b), a, K.needs(r, t), d, h),
        +e => or_l(Bool.and(Nat.is_eq(d, a), Nat.is_eq(t, b)), S.memp(r, d, t), and_i(Nat.is_eq(d, a), Nat.is_eq(t, b),
          and_r(Nat.is_eq(t, b), Nat.is_eq(d, a), e), and_l(Nat.is_eq(t, b), Nat.is_eq(d, a), e))),
        i => memp_s(d, t, a, b, r, needs_inv(r, t, d, i)))

def waits_jobs_inv(+ps: List<&2, Nat>, +es: List<&2, S.Pr>, +cs: List<&2, S.Pr>, +t: Nat, +d: Nat, +h: T(waits(K.jobs(ps, es, cs), t, d))) -> S.InP(d, t, es):
  match ps:
    case Nil{}:
      Empty.absurd(S.InP(d, t, es), tf(False{}, h, {==}))
    case Con{u, r}:
      +m = S.mem(K.needs(es, u), d)
      either(T(Bool.and(Nat.is_eq(t, u), m)), T(waits(K.jobs(r, es, cs), t, d)), S.InP(d, t, es), or_e(Bool.and(Nat.is_eq(t, u), m), waits(K.jobs(r, es, cs), t, d), h),
        +e => (
          %Equal.sym(Nat, t, u, eq_of(t, u, and_l(Nat.is_eq(t, u), m, e))) : S.InP(d, _, es)
          needs_inv(es, u, d, and_r(Nat.is_eq(t, u), m, e))),
        i => waits_jobs_inv(r, es, cs, t, d, i))

# What waits after a round waited before it, and was not in the wave.
def hold_waits_inv(+b: Bool, +u: Nat, +ds: List<&2, Nat>, +fs: List<&2, Nat>, +js: List<&2, K.Job>, +t: Nat, +d: Nat, +h: T(waits(K.hold(b, K.Job{u, ds, fs}, js), t, d))) ->
  T(Bool.or(Bool.and(Nat.is_eq(t, u), S.mem(ds, d)), waits(js, t, d))):
  match b:
    case True{}:
      or_r(Bool.and(Nat.is_eq(t, u), S.mem(ds, d)), waits(js, t, d), h)
    case False{}:
      h

def left_waits_inv(+js: List<&2, K.Job>, +w: List<&2, Nat>, +t: Nat, +d: Nat, +h: T(waits(K.left(js, w), t, d))) -> T(waits(js, t, d)):
  match js:
    case Nil{}:
      h
    case Con{K.Job{u, ds, fs}, r}:
      +b = K.fits(ds, fs, w)
      +a = Bool.and(Nat.is_eq(t, u), S.mem(ds, d))
      +l = K.left(r, K.keep(b, u, w))
      either(T(a), T(waits(l, t, d)), T(Bool.or(a, waits(r, t, d))), or_e(a, waits(l, t, d), hold_waits_inv(b, u, ds, fs, l, t, d, h)),
        e => or_l(a, waits(r, t, d), e),
        i => or_r(a, waits(r, t, d), left_waits_inv(r, K.keep(b, u, w), t, d, i)))

def drop_inv(+ds: List<&2, Nat>, +w: List<&2, Nat>, +d: Nat, +h: S.In(d, K.drop(ds, w))) -> T(Bool.and(S.mem(ds, d), Bool.not(S.mem(w, d)))):
  match ds:
    case Nil{}:
      h
    case Con{a, r}:
      +n = Bool.not(S.mem(w, a))
      +g = Bool.not(S.mem(w, d))
      either(T(Bool.and(n, Nat.is_eq(d, a))), S.In(d, K.drop(r, w)), T(Bool.and(Bool.or(Nat.is_eq(d, a), S.mem(r, d)), g)), keep_inv(n, a, K.drop(r, w), d, h),
        +e => and_i(Bool.or(Nat.is_eq(d, a), S.mem(r, d)), g, or_l(Nat.is_eq(d, a), S.mem(r, d), and_r(n, Nat.is_eq(d, a), e)), (
          %Equal.sym(Nat, d, a, eq_of(d, a, and_r(n, Nat.is_eq(d, a), e))) : T(Bool.not(S.mem(w, _)))
          and_l(n, Nat.is_eq(d, a), e))),
        i => (
          +q = drop_inv(r, w, d, i)
          and_i(Bool.or(Nat.is_eq(d, a), S.mem(r, d)), g, or_r(Nat.is_eq(d, a), S.mem(r, d), and_l(S.mem(r, d), g, q)), and_r(S.mem(r, d), g, q))))

def prune_waits_inv(+js: List<&2, K.Job>, +w: List<&2, Nat>, +t: Nat, +d: Nat, +h: T(waits(K.prune(js, w), t, d))) -> T(Bool.and(waits(js, t, d), Bool.not(S.mem(w, d)))):
  match js:
    case Nil{}:
      h
    case Con{K.Job{u, ds, fs}, r}:
      +g = Bool.not(S.mem(w, d))
      +a = Bool.and(Nat.is_eq(t, u), S.mem(ds, d))
      +a2 = Bool.and(Nat.is_eq(t, u), S.mem(K.drop(ds, w), d))
      either(T(a2), T(waits(K.prune(r, w), t, d)), T(Bool.and(Bool.or(a, waits(r, t, d)), g)), or_e(a2, waits(K.prune(r, w), t, d), h),
        +e => (
          +q = drop_inv(ds, w, d, and_r(Nat.is_eq(t, u), S.mem(K.drop(ds, w), d), e))
          and_i(Bool.or(a, waits(r, t, d)), g, or_l(a, waits(r, t, d), and_i(Nat.is_eq(t, u), S.mem(ds, d), and_l(Nat.is_eq(t, u), S.mem(K.drop(ds, w), d), e), and_l(S.mem(ds, d), g, q))), and_r(S.mem(ds, d), g, q))),
        i => (
          +q = prune_waits_inv(r, w, t, d, i)
          and_i(Bool.or(a, waits(r, t, d)), g, or_r(a, waits(r, t, d), and_l(waits(r, t, d), g, q)), and_r(waits(r, t, d), g, q))))

# Ahead, as a test: u is somewhere in xs with t after it.
def ahead(xs: List<&2, Nat>, +u: Nat, +t: Nat) -> Bool:
  match xs:
    case Nil{}:
      False{}
    case Con{h, +r}:
      Bool.or(Bool.and(Nat.is_eq(u, h), S.mem(r, t)), ahead(r, u, t))

def ahead_s(+h: Nat, +r: List<&2, Nat>, +u: Nat, +t: Nat, e: S.Ahead(u, t, r)) -> S.Ahead(u, t, h <> r):
  (+xs, (+ys, (+q, m))) = e
  (h <> xs, (ys, (Equal.cong(List<&2, Nat>, List<&2, Nat>, l => h <> l, r, app(xs, u <> ys), q), m)))

def ahead_use(+xs: List<&2, Nat>, +u: Nat, +t: Nat, +h: T(ahead(xs, u, t))) -> S.Ahead(u, t, xs):
  match xs:
    case Nil{}:
      Empty.absurd(S.Ahead(u, t, Nil{}), tf(False{}, h, {==}))
    case Con{a, r}:
      either(T(Bool.and(Nat.is_eq(u, a), S.mem(r, t))), T(ahead(r, u, t)), S.Ahead(u, t, a <> r), or_e(Bool.and(Nat.is_eq(u, a), S.mem(r, t)), ahead(r, u, t), h),
        +e => (
          %eq_of(u, a, and_l(Nat.is_eq(u, a), S.mem(r, t), e)) : S.Ahead(u, t, _ <> r)
          (Nil{}, (r, ({==}, and_r(Nat.is_eq(u, a), S.mem(r, t), e))))),
        i => ahead_s(a, r, u, t, ahead_use(r, u, t, i)))

# The jobs held back keep their order.
def hold_mem_inv(+b: Bool, +j: K.Job, +u: Nat, +l: List<&2, Nat>, +js: List<&2, K.Job>, +t: Nat, +q: {K.tasks(K.hold(False{}, j, js)) == u <> K.tasks(js) : List<&2, Nat>}, +h: S.In(t, K.tasks(K.hold(b, j, js)))) -> S.In(t, u <> K.tasks(js)):
  match b:
    case True{}:
      or_r(Nat.is_eq(t, u), S.mem(K.tasks(js), t), h)
    case False{}:
      %q : S.In(t, _)
      h

def left_mem(+js: List<&2, K.Job>, +w: List<&2, Nat>, +t: Nat, +h: S.In(t, K.tasks(K.left(js, w)))) -> S.In(t, K.tasks(js)):
  match js:
    case Nil{}:
      h
    case Con{K.Job{u, ds, fs}, r}:
      +b = K.fits(ds, fs, w)
      +l = K.left(r, K.keep(b, u, w))
      either(T(Nat.is_eq(t, u)), S.In(t, K.tasks(l)), S.In(t, u <> K.tasks(r)), or_e(Nat.is_eq(t, u), S.mem(K.tasks(l), t), hold_mem_inv(b, K.Job{u, ds, fs}, u, Nil{}, l, t, {==}, h)),
        e => or_l(Nat.is_eq(t, u), S.mem(K.tasks(r), t), e),
        i => or_r(Nat.is_eq(t, u), S.mem(K.tasks(r), t), left_mem(r, K.keep(b, u, w), t, i)))

def hold_ahead_inv(+b: Bool, +v: Nat, +ds: List<&2, Nat>, +fs: List<&2, Nat>, +js: List<&2, K.Job>, +u: Nat, +t: Nat, +h: T(ahead(K.tasks(K.hold(b, K.Job{v, ds, fs}, js)), u, t))) ->
  T(Bool.or(Bool.and(Nat.is_eq(u, v), S.mem(K.tasks(js), t)), ahead(K.tasks(js), u, t))):
  match b:
    case True{}:
      or_r(Bool.and(Nat.is_eq(u, v), S.mem(K.tasks(js), t)), ahead(K.tasks(js), u, t), h)
    case False{}:
      h

def left_ahead(+js: List<&2, K.Job>, +w: List<&2, Nat>, +u: Nat, +t: Nat, +h: T(ahead(K.tasks(K.left(js, w)), u, t))) -> T(ahead(K.tasks(js), u, t)):
  match js:
    case Nil{}:
      h
    case Con{K.Job{v, ds, fs}, r}:
      +b = K.fits(ds, fs, w)
      +l = K.left(r, K.keep(b, v, w))
      +a = Bool.and(Nat.is_eq(u, v), S.mem(K.tasks(l), t))
      +a2 = Bool.and(Nat.is_eq(u, v), S.mem(K.tasks(r), t))
      either(T(a), T(ahead(K.tasks(l), u, t)), T(Bool.or(a2, ahead(K.tasks(r), u, t))), or_e(a, ahead(K.tasks(l), u, t), hold_ahead_inv(b, v, ds, fs, l, u, t, h)),
        +e => or_l(a2, ahead(K.tasks(r), u, t), and_i(Nat.is_eq(u, v), S.mem(K.tasks(r), t), and_l(Nat.is_eq(u, v), S.mem(K.tasks(l), t), e),
          left_mem(r, K.keep(b, v, w), t, and_r(Nat.is_eq(u, v), S.mem(K.tasks(l), t), e)))),
        i => or_r(a2, ahead(K.tasks(r), u, t), left_ahead(r, K.keep(b, v, w), u, t, i)))

def wave_mem(+js: List<&2, K.Job>, +w: List<&2, Nat>, +x: Nat, +h: S.In(x, w)) -> S.In(x, K.wave(js, w)):
  match js:
    case Nil{}:
      h
    case Con{K.Job{u, ds, fs}, r}:
      wave_mem(r, K.keep(K.fits(ds, fs, w), u, w), x, keep_mem(K.fits(ds, fs, w), u, w, x, h))

def meets_inv(+w: List<&2, Nat>, +fs: List<&2, Nat>, +h: T(K.meets(w, fs))) -> Exists(Nat, u => S.In(u, w) & S.In(u, fs)):
  match w:
    case Nil{}:
      Empty.absurd(Exists(Nat, u => S.In(u, Nil{}) & S.In(u, fs)), tf(False{}, h, {==}))
    case Con{x, r}:
      either(S.In(x, fs), T(K.meets(r, fs)), Exists(Nat, u => S.In(u, x <> r) & S.In(u, fs)), or_e(S.mem(fs, x), K.meets(r, fs), h),
        a => (x, (mem_0(x, r), a)),
        a => exelim(Nat, u => S.In(u, r) & S.In(u, fs), Exists(Nat, u => S.In(u, x <> r) & S.In(u, fs)), meets_inv(r, fs, a),
          +u => p => pairelim(S.In(u, r), S.In(u, fs), Exists(Nat, u => S.In(u, x <> r) & S.In(u, fs)), p,
            m => q => (u, (or_r(Nat.is_eq(u, x), S.mem(r, u), m), q)))))

# t waits for nothing.
def Free(js: List<&2, K.Job>, t: Nat) -> Type:
  @d: Nat -> T(waits(js, t, d)) -> Empty

# Some u clashes with t, is in the finished wave, and was placed before t was
# looked at: it was in w already, or stands ahead of t.
def Why(js: List<&2, K.Job>, w: List<&2, Nat>, t: Nat, cs: List<&2, S.Pr>) -> Type:
  Exists(Nat, u => S.Clash(t, u, cs) & (S.In(u, K.wave(js, w)) & T(Bool.or(S.mem(w, u), ahead(K.tasks(js), u, t)))))

# A due job that does not fit meets a foe.
def nofit(+u: Nat, +ds: List<&2, Nat>, +fs: List<&2, Nat>, +r: List<&2, K.Job>, +w: List<&2, Nat>, +h: F(K.fits(ds, fs, w)), f: Free(K.Job{u, ds, fs} <> r, u)) -> T(K.meets(w, fs)):
  match ds:
    case Nil{}:
      and_ft(K.meets(w, fs), h)
    case Con{d, q}:
      Empty.absurd(T(K.meets(w, fs)), f(d, or_l(Bool.and(Nat.is_eq(u, u), S.mem(d <> q, d)), waits(r, u, d), and_i(Nat.is_eq(u, u), S.mem(d <> q, d), eq_refl(u), mem_0(d, q)))))

# A job left over is the one just refused, or one left over later.
def hold_mem(+b: Bool, +c: Bool, +u: Nat, +ds: List<&2, Nat>, +fs: List<&2, Nat>, +l: List<&2, K.Job>, +t: Nat, +e: {c == b : Bool}, +h: S.In(t, K.tasks(K.hold(b, K.Job{u, ds, fs}, l)))) -> (F(c) & T(Nat.is_eq(t, u))) | S.In(t, K.tasks(l)):
  match b:
    case True{}:
      Inr{h}
    case False{}:
      either(T(Nat.is_eq(t, u)), S.In(t, K.tasks(l)), (F(c) & T(Nat.is_eq(t, u))) | S.In(t, K.tasks(l)), or_e(Nat.is_eq(t, u), S.mem(K.tasks(l), t), h),
        a => Inl{(e, a)}, a => Inr{a})

def why_s(+b: Bool, +u: Nat, +ds: List<&2, Nat>, +fs: List<&2, Nat>, +r: List<&2, K.Job>, +w: List<&2, Nat>, +t: Nat, +cs: List<&2, S.Pr>, +e: {K.fits(ds, fs, w) == b : Bool}, +m: S.In(t, K.tasks(r)), y: Why(r, K.keep(b, u, w), t, cs)) -> Why(K.Job{u, ds, fs} <> r, w, t, cs):
  (+x, (c, (+i, o))) = y
  +a = Bool.and(Nat.is_eq(x, u), S.mem(K.tasks(r), t))
  +z = ahead(K.tasks(r), x, t)
  (x, (c, (
    (
    %Equal.sym(Bool, K.fits(ds, fs, w), b, e) : S.In(x, K.wave(r, K.keep(_, u, w)))
    i),
    either(S.In(x, K.keep(b, u, w)), T(z), T(Bool.or(S.mem(w, x), Bool.or(a, z))), or_e(S.mem(K.keep(b, u, w), x), z, o),
      k => either(T(Bool.and(b, Nat.is_eq(x, u))), S.In(x, w), T(Bool.or(S.mem(w, x), Bool.or(a, z))), keep_inv(b, u, w, x, k),
        q => or_r(S.mem(w, x), Bool.or(a, z), or_l(a, z, and_i(Nat.is_eq(x, u), S.mem(K.tasks(r), t), and_r(b, Nat.is_eq(x, u), q), m))),
        q => or_l(S.mem(w, x), Bool.or(a, z), q)),
      k => or_r(S.mem(w, x), Bool.or(a, z), or_r(a, z, k))))))

def why_0(+t: Nat, +ds: List<&2, Nat>, +fs: List<&2, Nat>, +r: List<&2, K.Job>, +w: List<&2, Nat>, +cs: List<&2, S.Pr>, +g: {fs == K.foes(cs, t) : List<&2, Nat>}, +h: T(K.meets(w, fs))) -> Why(K.Job{t, ds, fs} <> r, w, t, cs):
  +j = {K.Job{t, ds, fs} : K.Job}
  exelim(Nat, u => S.In(u, w) & S.In(u, fs), Why(j <> r, w, t, cs), meets_inv(w, fs, h),
    +u => p => pairelim(S.In(u, w), S.In(u, fs), Why(j <> r, w, t, cs), p,
      +m => +q => (u, (foes_inv(cs, t, u, (
          %g : S.In(u, _)
          q)), (wave_mem(j <> r, w, u, m), or_l(S.mem(w, u), ahead(K.tasks(j <> r), u, t), m))))))

def left_why(+js: List<&2, K.Job>, +w: List<&2, Nat>, +t: Nat, +cs: List<&2, S.Pr>, +g: Foes(js, cs), +h: S.In(t, K.tasks(K.left(js, w))), f: Free(js, t)) -> Why(js, w, t, cs):
  match js:
    case Nil{}:
      Empty.absurd(Why(Nil{}, w, t, cs), tf(False{}, h, {==}))
    case Con{K.Job{u, ds, fs}, r}:
      +b = K.fits(ds, fs, w)
      +l = K.left(r, K.keep(b, u, w))
      +j = {K.Job{u, ds, fs} : K.Job}
      either(F(b) & T(Nat.is_eq(t, u)), S.In(t, K.tasks(l)), Free(j <> r, t) -> Why(j <> r, w, t, cs), hold_mem(b, b, u, ds, fs, l, t, {==}, h),
        p => pairelim(F(b), T(Nat.is_eq(t, u)), Free(j <> r, t) -> Why(j <> r, w, t, cs), p,
          +n => +e => (
            %Equal.sym(Nat, t, u, eq_of(t, u, e)) : Free(j <> r, _) -> Why(j <> r, w, _, cs)
            f => why_0(u, ds, fs, r, w, cs, foes_1(u, ds, fs, r, cs, g), nofit(u, ds, fs, r, w, n, f)))),
        +i => f => why_s(b, u, ds, fs, r, w, t, cs, {==}, left_mem(r, K.keep(b, u, w), t, i),
          left_why(r, K.keep(b, u, w), t, cs, foes_2(u, ds, fs, r, cs, g), i,
            +d => q => f(d, or_r(Bool.and(Nat.is_eq(t, u), S.mem(ds, d)), waits(r, t, d), q)))))(f)

# Everything t still waits for in js is in a wave of ws before wave j.
def DueIn(js: List<&2, K.Job>, t: Nat, j: Nat, ws: List<&2, List<&2, Nat>>) -> Type:
  @d: Nat -> T(waits(js, t, d)) -> Exists(Nat, a => S.Lt(a, j) & S.In(d, S.nth(ws, a)))

def Blame(xs: List<&2, Nat>, t: Nat, cs: List<&2, S.Pr>, w: List<&2, Nat>) -> Type:
  Exists(Nat, u => S.In(u, w) & (S.Clash(t, u, cs) & T(ahead(xs, u, t))))

def OutWhy(js: List<&2, K.Job>, t: Nat, k: Nat, j: Nat, cs: List<&2, S.Pr>, o: K.Out) -> Type:
  match o:
    case K.Bad{}:
      Unit
    case K.Limit{}:
      Unit
    case K.Jam{_}:
      Unit
    case K.Waves{ws}:
      S.In(t, S.nth(ws, k)) -> S.Lt(j, k) -> DueIn(js, t, j, ws) -> Blame(K.tasks(js), t, cs, S.nth(ws, j))

def finish_why(+js: List<&2, K.Job>, +t: Nat, +k: Nat, +j: Nat, +cs: List<&2, S.Pr>) -> OutWhy(js, t, k, j, cs, K.finish(js)):
  match js:
    case Nil{}:
      +m => _ => _ => Empty.absurd(Blame(Nil{}, t, cs, Nil{}), tf(False{}, m, {==}))
    case Con{_, _}:
      Unit{}

def not_lt0(+j: Nat, +l: S.Lt(j, 0n)) -> Empty:
  match j:
    case 0n:
      tf(False{}, l, {==})
    case 1n+_:
      tf(False{}, l, {==})

# Wave 0 is before no wave.
def why_k0(+o: K.Out, +js: List<&2, K.Job>, +t: Nat, +j: Nat, +cs: List<&2, S.Pr>) -> OutWhy(js, t, 0n, j, cs, o):
  match o:
    case K.Bad{}:
      Unit{}
    case K.Limit{}:
      Unit{}
    case K.Jam{_}:
      Unit{}
    case K.Waves{ws}:
      _ => +l => _ => Empty.absurd(Blame(K.tasks(js), t, cs, S.nth(ws, j)), not_lt0(j, l))

def nth_joined(+ws: List<&2, List<&2, Nat>>, +k: Nat, +t: Nat, +h: S.In(t, S.nth(ws, k))) -> S.In(t, S.joined(ws)):
  match ws k:
    case Nil{} _:
      h
    case Con{w, r} 0n:
      %Equal.sym(Bool, S.mem(app(w, S.joined(r)), t), Bool.or(S.mem(w, t), S.mem(S.joined(r), t)), mem_app(w, S.joined(r), t)) : T(_)
      or_l(S.mem(w, t), S.mem(S.joined(r), t), h)
    case Con{w, r} 1n+p:
      %Equal.sym(Bool, S.mem(app(w, S.joined(r)), t), Bool.or(S.mem(w, t), S.mem(S.joined(r), t)), mem_app(w, S.joined(r), t)) : T(_)
      or_r(S.mem(w, t), S.mem(S.joined(r), t), nth_joined(r, p, t, h))

def why_blame(+js: List<&2, K.Job>, +w: List<&2, Nat>, +t: Nat, +cs: List<&2, S.Pr>, +e: Is(w, js), y: Why(js, Nil{}, t, cs)) -> Blame(K.tasks(js), t, cs, K.rev(w, Nil{})):
  (+u, (c, (+i, o))) = y
  (u, ((
    %Equal.sym(Bool, S.mem(K.rev(w, Nil{}), u), S.mem(w, u), rev_mem(w, u)) : T(_)
    %Equal.sym(List<&2, Nat>, w, K.wave(js, Nil{}), e) : S.In(u, _)
    i), (c, o)))

# j is this very wave.
def addw_why_0(+o: K.Out, +js: List<&2, K.Job>, +w: List<&2, Nat>, +t: Nat, +k: Nat, +cs: List<&2, S.Pr>, +e: Is(w, js), +g: Foes(js, cs), +c: OutCount(next(js, w), t, o)) -> OutWhy(js, t, 1n+k, 0n, cs, K.addw(K.rev(w, Nil{}), o)):
  match o:
    case K.Bad{}:
      Unit{}
    case K.Limit{}:
      Unit{}
    case K.Jam{_}:
      Unit{}
    case K.Waves{ws}:
      +m => _ => f => why_blame(js, w, t, cs, e, left_why(js, Nil{}, t, cs, g, (
          %tasks_prune(K.left(js, Nil{}), w) : S.In(t, _)
          mem_same(S.joined(ws), K.tasks(next(js, w)), t, c, nth_joined(ws, k, t, m))),
        +d => q => exelim(Nat, a => S.Lt(a, 0n) & S.In(d, S.nth(K.rev(w, Nil{}) <> ws, a)), Empty, f(d, q),
          +a => p => not_lt0(a, Pair.fst(S.Lt(a, 0n), S.In(d, S.nth(K.rev(w, Nil{}) <> ws, a)), p)))))

# An earlier wave that holds d is not this one, so count it from the next.
def due_s(+w: List<&2, Nat>, +ws: List<&2, List<&2, Nat>>, +d: Nat, +j: Nat, +a: Nat, +n: F(S.mem(w, d)), +l: S.Lt(a, 1n+j), +m: S.In(d, S.nth(K.rev(w, Nil{}) <> ws, a))) -> Exists(Nat, a => S.Lt(a, j) & S.In(d, S.nth(ws, a))):
  match a:
    case 0n:
      Empty.absurd(Exists(Nat, a => S.Lt(a, j) & S.In(d, S.nth(ws, a))), tf(S.mem(w, d), (
        %rev_mem(w, d) : T(_)
        m), n))
    case 1n+b:
      (b, (l, m))

def blame_s(+js: List<&2, K.Job>, +w: List<&2, Nat>, +t: Nat, +cs: List<&2, S.Pr>, +v: List<&2, Nat>, y: Blame(K.tasks(next(js, w)), t, cs, v)) -> Blame(K.tasks(js), t, cs, v):
  (+u, (i, (c, o))) = y
  (u, (i, (c, left_ahead(js, Nil{}, u, t, (
    %tasks_prune(K.left(js, Nil{}), w) : T(ahead(_, u, t))
    o)))))

def addw_why_s(+o: K.Out, +js: List<&2, K.Job>, +w: List<&2, Nat>, +t: Nat, +k: Nat, +j: Nat, +cs: List<&2, S.Pr>, ih: OutWhy(next(js, w), t, k, j, cs, o)) -> OutWhy(js, t, 1n+k, 1n+j, cs, K.addw(K.rev(w, Nil{}), o)):
  match o:
    case K.Bad{}:
      Unit{}
    case K.Limit{}:
      Unit{}
    case K.Jam{_}:
      Unit{}
    case K.Waves{ws}:
      m => l => f => blame_s(js, w, t, cs, S.nth(ws, j), ih(m, l, +d => +q => (
        +z = prune_waits_inv(K.left(js, Nil{}), w, t, d, q)
        +n = not_f(S.mem(w, d), and_r(waits(K.left(js, Nil{}), t, d), Bool.not(S.mem(w, d)), z))
        exelim(Nat, a => S.Lt(a, 1n+j) & S.In(d, S.nth(K.rev(w, Nil{}) <> ws, a)), Exists(Nat, a => S.Lt(a, j) & S.In(d, S.nth(ws, a))),
          f(d, left_waits_inv(js, Nil{}, t, d, and_l(waits(K.left(js, Nil{}), t, d), Bool.not(S.mem(w, d)), z))),
          +a => p => pairelim(S.Lt(a, 1n+j), S.In(d, S.nth(K.rev(w, Nil{}) <> ws, a)), Exists(Nat, a => S.Lt(a, j) & S.In(d, S.nth(ws, a))), p,
            x => y => due_s(w, ws, d, j, a, n, x, y))))))

def loop_why(+f: Nat, +w: List<&2, Nat>, +js: List<&2, K.Job>, +t: Nat, +k: Nat, +j: Nat, +cs: List<&2, S.Pr>, +e: Is(w, js), +g: Foes(js, cs)) -> OutWhy(js, t, k, j, cs, K.loop(f, w, js)):
  match f w k j:
    case 0n Nil{} k j:
      finish_why(js, t, k, j, cs)
    case 0n Con{_, _} k j:
      Unit{}
    case 1n+p Nil{} k j:
      finish_why(js, t, k, j, cs)
    case 1n+p Con{a, r} 0n j:
      why_k0(K.addw(K.rev(a <> r, Nil{}), go(p, next(js, a <> r))), js, t, j, cs)
    case 1n+p Con{a, r} 1n+k 0n:
      +js2 = next(js, a <> r)
      addw_why_0(go(p, js2), js, a <> r, t, k, cs, e, g, loop_count(p, K.wave(js2, Nil{}), js2, t, {==}))
    case 1n+p Con{a, r} 1n+k 1n+j:
      +js2 = next(js, a <> r)
      addw_why_s(go(p, js2), js, a <> r, t, k, j, cs, loop_why(p, K.wave(js2, Nil{}), js2, t, k, j, cs, {==}, prune_foes(K.left(js, Nil{}), a <> r, cs, left_foes(js, Nil{}, cs, g))))

def blame_end(+ps: List<&2, Nat>, +es: List<&2, S.Pr>, +cs: List<&2, S.Pr>, +t: Nat, +u: Nat, +w: List<&2, Nat>, y: S.In(u, w) & (S.Clash(t, u, cs) & T(ahead(K.tasks(K.jobs(ps, es, cs)), u, t)))) -> Exists(Nat, u => S.In(u, w) & (S.Clash(t, u, cs) & S.Ahead(u, t, ps))):
  (i, (c, o)) = y
  (u, (i, (c, ahead_use(ps, u, t, (
    %tasks_jobs(ps, es, cs) : T(ahead(_, u, t))
    o)))))

def run_why(+ok: Bool, +es: List<&2, S.Pr>, +cs: List<&2, S.Pr>, +ps: List<&2, Nat>, +ws: List<&2, List<&2, Nat>>, +e: {K.run(ok, es, cs, ps) == K.Waves{ws} : K.Out}) -> S.NoWaste(es, cs, ps, ws):
  match ok:
    case False{}:
      Empty.absurd(S.NoWaste(es, cs, ps, ws), tf(True{}, {==}, Equal.sym(Bool, False{}, True{}, Equal.cong(K.Out, Bool, o => is_waves(o), K.Bad{}, K.Waves{ws}, e))))
    case True{}:
      +js = K.jobs(ps, es, cs)
      +t => +k => +j => m => l => f =>
        exelim(Nat, u => S.In(u, S.nth(ws, j)) & (S.Clash(t, u, cs) & T(ahead(K.tasks(js), u, t))), Exists(Nat, u => S.In(u, S.nth(ws, j)) & (S.Clash(t, u, cs) & S.Ahead(u, t, ps))),
          {(
            %e : OutWhy(js, t, k, j, cs, _)
            loop_why(len(js), K.wave(js, Nil{}), js, t, k, j, cs, {==}, foes_jobs(ps, es, cs))) :
            S.In(t, S.nth(ws, k)) -> S.Lt(j, k) -> DueIn(js, t, j, ws) -> Blame(K.tasks(js), t, cs, S.nth(ws, j))}(m, l, +d => q => f(d, waits_jobs_inv(ps, es, cs, t, d, q))),
          +u => y => blame_end(ps, es, cs, t, u, S.nth(ws, j), y))

# T6 no pointless waiting, for whatever waves schedule returns.
law T6_no_waste:
  for +n: Nat
  for +es: List<&2, S.Pr>
  for +cs: List<&2, S.Pr>
  for +ps: List<&2, Nat>
  for +ws: List<&2, List<&2, Nat>>
  for +e: {K.schedule(n, es, cs, ps) == K.Waves{ws} : K.Out}
  S.NoWaste(es, cs, ps, ws)

def T6_no_waste(n, es, cs, ps, ws, e):
  run_why(K.good(n, es, cs, ps), es, cs, ps, ws, e)
