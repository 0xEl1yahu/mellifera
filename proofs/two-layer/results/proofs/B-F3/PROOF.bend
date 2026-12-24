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

def no(h: {False{} == True{} : Bool}) -> Empty:
  %h : disc(_)
  Unit{}

def absurd(-A: Type, h: {False{} == True{} : Bool}) -> A:
  Empty.absurd(A, no(h))

def and_case(
  -R: Type, a: Bool, -b: Bool, h: {Bool.and(a, b) == True{} : Bool},
  f: {a == True{} : Bool} -> {b == True{} : Bool} -> R
) -> R:
  match a:
    case False{}:
      absurd(R, h)
    case True{}:
      f({==}, h)

def or_case(
  -R: Type, a: Bool, -b: Bool, h: {Bool.or(a, b) == True{} : Bool},
  f: {a == True{} : Bool} -> R, g: {b == True{} : Bool} -> R
) -> R:
  match a:
    case False{}:
      g(h)
    case True{}:
      f({==})

def and_join(a: Bool, -b: Bool, ha: {a == True{} : Bool}, hb: {b == True{} : Bool}) -> {Bool.and(a, b) == True{} : Bool}:
  match a:
    case False{}:
      ha
    case True{}:
      hb

def or_l(a: Bool, -b: Bool, h: {a == True{} : Bool}) -> {Bool.or(a, b) == True{} : Bool}:
  match a:
    case False{}:
      absurd({b == True{} : Bool}, h)
    case True{}:
      {==}

def or_r(a: Bool, -b: Bool, h: {b == True{} : Bool}) -> {Bool.or(a, b) == True{} : Bool}:
  match a:
    case False{}:
      h
    case True{}:
      {==}

def not_out(b: Bool, h: {Bool.not(b) == True{} : Bool}) -> {b == False{} : Bool}:
  match b:
    case False{}:
      {==}
    case True{}:
      absurd({True{} == False{} : Bool}, h)

def not_in(b: Bool, h: {b == False{} : Bool}) -> {Bool.not(b) == True{} : Bool}:
  match b:
    case False{}:
      {==}
    case True{}:
      Equal.sym(Bool, True{}, False{}, h)

# Equality tests

def eqn_ok(a: Nat, b: Nat, h: {C.eqn(a, b) == True{} : Bool}) -> {a == b : Nat}:
  match a b:
    case 0n 0n:
      {==}
    case 0n 1n+q:
      absurd({0n == 1n+q : Nat}, h)
    case 1n+p 0n:
      absurd({1n+p == 0n : Nat}, h)
    case 1n+p 1n+q:
      %eqn_ok(p, q, h) : {1n+p == 1n+_ : Nat}
      {==}

def eqn_refl(a: Nat) -> {C.eqn(a, a) == True{} : Bool}:
  match a:
    case 0n:
      {==}
    case 1n+p:
      eqn_refl(p)

def con_ok(
  -x: Nat, -i: Nat, -t: List<&2, Nat>, -u: List<&2, Nat>,
  e: {x == i : Nat}, f: {t == u : List<&2, Nat>}
) -> {Con{x, t} == Con{i, u} : List<&2, Nat>}:
  %e : {Con{x, t} == Con{_, u} : List<&2, Nat>}
  %f : {Con{x, t} == Con{x, _} : List<&2, Nat>}
  {==}

def eql_ok(a: List<&2, Nat>, b: List<&2, Nat>, h: {C.eql(a, b) == True{} : Bool}) -> {a == b : List<&2, Nat>}:
  match a b:
    case Nil{} Nil{}:
      {==}
    case Nil{} Con{i, u}:
      absurd({Nil{} == Con{i, u} : List<&2, Nat>}, h)
    case Con{x, t} Nil{}:
      absurd({Con{x, t} == Nil{} : List<&2, Nat>}, h)
    case Con{+x, +t} Con{+i, +u}:
      and_case({Con{x, t} == Con{i, u} : List<&2, Nat>}, C.eqn(x, i), C.eql(t, u), h,
        m => n => con_ok(x, i, t, u, eqn_ok(x, i, m), eql_ok(t, u, n)))

def eql_refl(a: List<&2, Nat>) -> {C.eql(a, a) == True{} : Bool}:
  match a:
    case Nil{}:
      {==}
    case Con{+x, +t}:
      and_join(C.eqn(x, x), C.eql(t, t), eqn_refl(x), eql_refl(t))

# Covering

def cov_eq(
  -p: List<&2, Nat>, -q: List<&2, Nat>,
  -t: List<&2, List<&2, Nat>>, -u: List<&2, List<&2, Nat>>, -r: List<&2, List<&2, Nat>>,
  e: {p == q : List<&2, Nat>},
  f: {u == List.append(&2, List<&2, Nat>, t, r) : List<&2, List<&2, Nat>>}
) -> {Con{q, u} == List.append(&2, List<&2, Nat>, Con{p, t}, r) : List<&2, List<&2, Nat>>}:
  %f : {Con{q, u} == Con{p, _} : List<&2, List<&2, Nat>>}
  %e : {Con{_, u} == Con{p, u} : List<&2, List<&2, Nat>>}
  {==}

def cov_con(
  -p: List<&2, Nat>, -q: List<&2, Nat>,
  -t: List<&2, List<&2, Nat>>, -u: List<&2, List<&2, Nat>>,
  e: {p == q : List<&2, Nat>}, c: S.Covers(t, u)
) -> S.Covers(Con{p, t}, Con{q, u}):
  (r, f) = c
  (r, cov_eq(p, q, t, u, r, e, f))

def pre_ok(
  x: List<&2, List<&2, Nat>>, y: List<&2, List<&2, Nat>>,
  h: {C.pre(x, y) == True{} : Bool}
) -> S.Covers(x, y):
  match x y:
    case Nil{} _:
      (y, {==})
    case Con{p, t} Nil{}:
      absurd(S.Covers(Con{p, t}, Nil{}), h)
    case Con{+p, +t} Con{+q, +u}:
      and_case(S.Covers(Con{p, t}, Con{q, u}), C.eql(p, q), C.pre(t, u), h,
        m => n => cov_con(p, q, t, u, eql_ok(p, q, m), pre_ok(t, u, n)))

def pre_app(x: List<&2, List<&2, Nat>>, -r: List<&2, List<&2, Nat>>) ->
  {C.pre(x, List.append(&2, List<&2, Nat>, x, r)) == True{} : Bool}:
  match x:
    case Nil{}:
      {==}
    case Con{+p, +t}:
      and_join(C.eql(p, p), C.pre(t, List.append(&2, List<&2, Nat>, t, r)), eql_refl(p), pre_app(t, r))

def cov_pre(x: List<&2, List<&2, Nat>>, -y: List<&2, List<&2, Nat>>, c: S.Covers(x, y)) ->
  {C.pre(x, y) == True{} : Bool}:
  (r, f) = c
  %Equal.sym(List<&2, List<&2, Nat>>, y, List.append(&2, List<&2, Nat>, x, r), f) : {C.pre(x, _) == True{} : Bool}
  pre_app(x, r)

# Inl and Inr are assumed to be the constructors of Base's Either, which the
# Base excerpt does not show.
def touch_ok(
  +a: List<&2, List<&2, Nat>>, +b: List<&2, List<&2, Nat>>,
  h: {C.touch(a, b) == True{} : Bool}
) -> S.Covers(a, b) | S.Covers(b, a):
  or_case(S.Covers(a, b) | S.Covers(b, a), C.pre(a, b), C.pre(b, a), h,
    m => Inl{pre_ok(a, b, m)},
    n => Inr{pre_ok(b, a, n)})

def touch_all(
  +a: List<&2, List<&2, Nat>>, +b: List<&2, List<&2, Nat>>,
  c: S.Covers(a, b) | S.Covers(b, a)
) -> {C.touch(a, b) == True{} : Bool}:
  match c:
    case Inl{l}:
      or_l(C.pre(a, b), C.pre(b, a), cov_pre(a, b, l))
    case Inr{r}:
      or_r(C.pre(a, b), C.pre(b, a), cov_pre(b, a, r))

# Membership

def in_here(-p: List<&2, Nat>, t: List<&2, List<&2, Nat>>) -> S.In(p, Con{p, t}):
  (Nil{}, (t, {==}))

def there_eq(
  -p: List<&2, Nat>, -h: List<&2, Nat>, -t: List<&2, List<&2, Nat>>,
  -a: List<&2, List<&2, Nat>>, -b: List<&2, List<&2, Nat>>,
  e: {t == List.append(&2, List<&2, Nat>, a, Con{p, b}) : List<&2, List<&2, Nat>>}
) -> {Con{h, t} == List.append(&2, List<&2, Nat>, Con{h, a}, Con{p, b}) : List<&2, List<&2, Nat>>}:
  %e : {Con{h, t} == Con{h, _} : List<&2, List<&2, Nat>>}
  {==}

def in_there(-p: List<&2, Nat>, h: List<&2, Nat>, -t: List<&2, List<&2, Nat>>, i: S.In(p, t)) -> S.In(p, Con{h, t}):
  (a, w) = i
  (b, e) = w
  (Con{h, a}, (b, there_eq(p, h, t, a, b, e)))

def real_there(
  -p: List<&2, Nat>, h: List<&2, Nat>, -t: List<&2, List<&2, Nat>>, -sp: List<&2, Nat>,
  r: S.Real(p, t, sp)
) -> S.Real(p, Con{h, t}, sp):
  (i, b) = r
  (in_there(p, h, t, i), b)

# From the answer to the clash

def One(tb: List<&2, S.Low>, sp: List<&2, Nat>, x: List<&2, Nat>, ys: List<&2, List<&2, Nat>>) -> Type:
  Exists(List<&2, Nat>, y =>
    {S.blank(sp, x) == False{} : Bool} & (S.Real(y, ys, sp) & (S.Covers(S.tidy(tb, x), S.tidy(tb, y)) | S.Covers(S.tidy(tb, y), S.tidy(tb, x)))))

def one_here(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +x: List<&2, Nat>, +y: List<&2, Nat>, t: List<&2, List<&2, Nat>>,
  h: {C.hit(C.item(tb, sp, x), C.item(tb, sp, y)) == True{} : Bool}
) -> One(tb, sp, x, Con{y, t}):
  and_case(One(tb, sp, x, Con{y, t}),
    Bool.not(S.blank(sp, x)),
    Bool.and(Bool.not(S.blank(sp, y)), C.touch(S.tidy(tb, x), S.tidy(tb, y))),
    h,
    a => m => and_case(One(tb, sp, x, Con{y, t}),
      Bool.not(S.blank(sp, y)),
      C.touch(S.tidy(tb, x), S.tidy(tb, y)),
      m,
      b => c => (y, (not_out(S.blank(sp, x), a), ((in_here(y, t), not_out(S.blank(sp, y), b)), touch_ok(S.tidy(tb, x), S.tidy(tb, y), c))))))

def one_there(
  -tb: List<&2, S.Low>, -sp: List<&2, Nat>, -x: List<&2, Nat>, y: List<&2, Nat>, -t: List<&2, List<&2, Nat>>,
  o: One(tb, sp, x, t)
) -> One(tb, sp, x, Con{y, t}):
  (z, w) = o
  (bx, v) = w
  (r, c) = v
  (z, (bx, (real_there(z, y, t, sp, r), c)))

def one_ok(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +x: List<&2, Nat>, ys: List<&2, List<&2, Nat>>,
  h: {C.one(C.item(tb, sp, x), C.items(tb, sp, ys)) == True{} : Bool}
) -> One(tb, sp, x, ys):
  match ys:
    case Nil{}:
      absurd(One(tb, sp, x, Nil{}), h)
    case Con{+y, +t}:
      or_case(One(tb, sp, x, Con{y, t}),
        C.hit(C.item(tb, sp, x), C.item(tb, sp, y)),
        C.one(C.item(tb, sp, x), C.items(tb, sp, t)),
        h,
        a => one_here(tb, sp, x, y, t, a),
        b => one_there(tb, sp, x, y, t, one_ok(tb, sp, x, t, b)))

def many_here(
  -tb: List<&2, S.Low>, -sp: List<&2, Nat>, x: List<&2, Nat>, t: List<&2, List<&2, Nat>>, -ys: List<&2, List<&2, Nat>>,
  o: One(tb, sp, x, ys)
) -> S.Clash(tb, sp, Con{x, t}, ys):
  (y, w) = o
  (bx, v) = w
  (r, c) = v
  (x, (y, ((in_here(x, t), bx), (r, c))))

def many_there(
  -tb: List<&2, S.Low>, -sp: List<&2, Nat>, x: List<&2, Nat>, -t: List<&2, List<&2, Nat>>, -ys: List<&2, List<&2, Nat>>,
  k: S.Clash(tb, sp, t, ys)
) -> S.Clash(tb, sp, Con{x, t}, ys):
  (z, w) = k
  (y, v) = w
  (r, c) = v
  (z, (y, (real_there(z, x, t, sp, r), c)))

def many_ok(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, xs: List<&2, List<&2, Nat>>, +ys: List<&2, List<&2, Nat>>,
  h: {C.many(C.items(tb, sp, xs), C.items(tb, sp, ys)) == True{} : Bool}
) -> S.Clash(tb, sp, xs, ys):
  match xs:
    case Nil{}:
      absurd(S.Clash(tb, sp, Nil{}, ys), h)
    case Con{+x, +t}:
      or_case(S.Clash(tb, sp, Con{x, t}, ys),
        C.one(C.item(tb, sp, x), C.items(tb, sp, ys)),
        C.many(C.items(tb, sp, t), C.items(tb, sp, ys)),
        h,
        a => many_here(tb, sp, x, t, ys, one_ok(tb, sp, x, ys, a)),
        b => many_there(tb, sp, x, t, ys, many_ok(tb, sp, t, ys, b)))

def L.only(tb, sp, xs, ys, h):
  many_ok(tb, sp, xs, ys, h)

# From the clash to the answer

def hit_all(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +x: List<&2, Nat>, +y: List<&2, Nat>,
  bx: {S.blank(sp, x) == False{} : Bool},
  by: {S.blank(sp, y) == False{} : Bool},
  c: S.Covers(S.tidy(tb, x), S.tidy(tb, y)) | S.Covers(S.tidy(tb, y), S.tidy(tb, x))
) -> {C.hit(C.item(tb, sp, x), C.item(tb, sp, y)) == True{} : Bool}:
  and_join(
    Bool.not(S.blank(sp, x)),
    Bool.and(Bool.not(S.blank(sp, y)), C.touch(S.tidy(tb, x), S.tidy(tb, y))),
    not_in(S.blank(sp, x), bx),
    and_join(
      Bool.not(S.blank(sp, y)),
      C.touch(S.tidy(tb, x), S.tidy(tb, y)),
      not_in(S.blank(sp, y), by),
      touch_all(S.tidy(tb, x), S.tidy(tb, y), c)))

def one_in(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +x: List<&2, Nat>, +y: List<&2, Nat>,
  a: List<&2, List<&2, Nat>>, -b: List<&2, List<&2, Nat>>,
  h: {C.hit(C.item(tb, sp, x), C.item(tb, sp, y)) == True{} : Bool}
) -> {C.one(C.item(tb, sp, x), C.items(tb, sp, List.append(&2, List<&2, Nat>, a, Con{y, b}))) == True{} : Bool}:
  match a:
    case Nil{}:
      or_l(C.hit(C.item(tb, sp, x), C.item(tb, sp, y)),
        C.one(C.item(tb, sp, x), C.items(tb, sp, b)), h)
    case Con{+c, +t}:
      or_r(C.hit(C.item(tb, sp, x), C.item(tb, sp, c)),
        C.one(C.item(tb, sp, x), C.items(tb, sp, List.append(&2, List<&2, Nat>, t, Con{y, b}))),
        one_in(tb, sp, x, y, t, b, h))

def many_in(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +x: List<&2, Nat>,
  a: List<&2, List<&2, Nat>>, -b: List<&2, List<&2, Nat>>, +ys: List<&2, List<&2, Nat>>,
  h: {C.one(C.item(tb, sp, x), C.items(tb, sp, ys)) == True{} : Bool}
) -> {C.many(C.items(tb, sp, List.append(&2, List<&2, Nat>, a, Con{x, b})), C.items(tb, sp, ys)) == True{} : Bool}:
  match a:
    case Nil{}:
      or_l(C.one(C.item(tb, sp, x), C.items(tb, sp, ys)),
        C.many(C.items(tb, sp, b), C.items(tb, sp, ys)), h)
    case Con{+c, +t}:
      or_r(C.one(C.item(tb, sp, c), C.items(tb, sp, ys)),
        C.many(C.items(tb, sp, List.append(&2, List<&2, Nat>, t, Con{x, b})), C.items(tb, sp, ys)),
        many_in(tb, sp, x, t, b, ys, h))

def one_has(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +x: List<&2, Nat>, +y: List<&2, Nat>, -ys: List<&2, List<&2, Nat>>,
  i: S.In(y, ys),
  h: {C.hit(C.item(tb, sp, x), C.item(tb, sp, y)) == True{} : Bool}
) -> {C.one(C.item(tb, sp, x), C.items(tb, sp, ys)) == True{} : Bool}:
  (a, w) = i
  (b, e) = w
  %Equal.sym(List<&2, List<&2, Nat>>, ys, List.append(&2, List<&2, Nat>, a, Con{y, b}), e) : {C.one(C.item(tb, sp, x), C.items(tb, sp, _)) == True{} : Bool}
  one_in(tb, sp, x, y, a, b, h)

def many_has(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +x: List<&2, Nat>, -xs: List<&2, List<&2, Nat>>, +ys: List<&2, List<&2, Nat>>,
  i: S.In(x, xs),
  h: {C.one(C.item(tb, sp, x), C.items(tb, sp, ys)) == True{} : Bool}
) -> {C.many(C.items(tb, sp, xs), C.items(tb, sp, ys)) == True{} : Bool}:
  (a, w) = i
  (b, e) = w
  %Equal.sym(List<&2, List<&2, Nat>>, xs, List.append(&2, List<&2, Nat>, a, Con{x, b}), e) : {C.many(C.items(tb, sp, _), C.items(tb, sp, ys)) == True{} : Bool}
  many_in(tb, sp, x, a, b, ys, h)

def always_xy(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, -xs: List<&2, List<&2, Nat>>, +ys: List<&2, List<&2, Nat>>,
  +x: List<&2, Nat>, +y: List<&2, Nat>,
  r: S.Real(x, xs, sp), q: S.Real(y, ys, sp),
  c: S.Covers(S.tidy(tb, x), S.tidy(tb, y)) | S.Covers(S.tidy(tb, y), S.tidy(tb, x))
) -> {C.many(C.items(tb, sp, xs), C.items(tb, sp, ys)) == True{} : Bool}:
  (i, bx) = r
  (j, by) = q
  many_has(tb, sp, x, xs, ys, i, one_has(tb, sp, x, y, ys, j, hit_all(tb, sp, x, y, bx, by, c)))

def always_go(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, -xs: List<&2, List<&2, Nat>>, +ys: List<&2, List<&2, Nat>>,
  k: S.Clash(tb, sp, xs, ys)
) -> {C.many(C.items(tb, sp, xs), C.items(tb, sp, ys)) == True{} : Bool}:
  (x, w) = k
  (y, v) = w
  (r, u) = v
  (q, c) = u
  always_xy(tb, sp, xs, ys, x, y, r, q, c)

def L.always(tb, sp, xs, ys, h):
  always_go(tb, sp, xs, ys, h)
