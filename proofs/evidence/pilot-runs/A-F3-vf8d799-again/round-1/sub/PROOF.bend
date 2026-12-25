import Base
import ./SPEC.bend as S
import ./CODE.bend as C
import ./LAWS.bend as L

def disc(b: Bool) -> Type:
  match b:
    case True{}:
      Empty
    case False{}:
      Unit

def ff(h: {False{} == True{} : Bool}) -> Empty:
  %h : disc(_)
  Unit{}

def or_l(a: Bool, b: Bool, h: {a == True{} : Bool}) -> {Bool.or(a, b) == True{} : Bool}:
  match a:
    case True{}:
      {==}
    case False{}:
      Empty.absurd({Bool.or(False{}, b) == True{} : Bool}, ff(h))

def or_r(a: Bool, b: Bool, h: {b == True{} : Bool}) -> {Bool.or(a, b) == True{} : Bool}:
  match a:
    case True{}:
      {==}
    case False{}:
      h

# Equality tests

def eq_refl(n: Nat) -> {Nat.is_eq(n, n) == True{} : Bool}:
  match n:
    case 0n:
      {==}
    case 1n+p:
      eq_refl(p)

def nat_eq(+a: Nat, +b: Nat, h: {Nat.is_eq(a, b) == True{} : Bool}) -> {a == b : Nat}:
  match a b:
    case 0n 0n:
      {==}
    case 0n 1n+q:
      Empty.absurd({0n == 1n+q : Nat}, ff(h))
    case 1n+p 0n:
      Empty.absurd({1n+p == 0n : Nat}, ff(h))
    case 1n+p 1n+q:
      %nat_eq(p, q, h) : {1n+p == 1n+_ : Nat}
      {==}

def same_refl(+x: List<&2, Nat>) -> {C.same(x, x) == True{} : Bool}:
  match x:
    case Nil{}:
      {==}
    case Con{h, t}:
      %Equal.sym(Bool, Nat.is_eq(h, h), True{}, eq_refl(h)) : {Bool.and(_, C.same(t, t)) == True{} : Bool}
      same_refl(t)

def cons_nat(
  -a: Nat, -b: Nat, -s: List<&2, Nat>, -t: List<&2, Nat>,
  e: {a == b : Nat}, q: {s == t : List<&2, Nat>}
) -> {Con{a, s} == Con{b, t} : List<&2, Nat>}:
  %q : {Con{a, s} == Con{b, _} : List<&2, Nat>}
  %e : {Con{a, s} == Con{_, s} : List<&2, Nat>}
  {==}

def same_cons(
  +a: Nat, +b: Nat, +s: List<&2, Nat>, +t: List<&2, Nat>, k: Bool,
  ek: {Nat.is_eq(a, b) == k : Bool},
  ih: {C.same(s, t) == True{} : Bool} -> {s == t : List<&2, Nat>},
  h: {Bool.and(k, C.same(s, t)) == True{} : Bool}
) -> {Con{a, s} == Con{b, t} : List<&2, Nat>}:
  match k:
    case True{}:
      cons_nat(a, b, s, t, nat_eq(a, b, ek), ih(h))
    case False{}:
      Empty.absurd({Con{a, s} == Con{b, t} : List<&2, Nat>}, ff(h))

def same_eq(+x: List<&2, Nat>, +y: List<&2, Nat>, h: {C.same(x, y) == True{} : Bool}) -> {x == y : List<&2, Nat>}:
  match x y:
    case Nil{} Nil{}:
      {==}
    case Nil{} Con{b, t}:
      Empty.absurd({Nil{} == Con{b, t} : List<&2, Nat>}, ff(h))
    case Con{a, s} Nil{}:
      Empty.absurd({Con{a, s} == Nil{} : List<&2, Nat>}, ff(h))
    case Con{a, s} Con{b, t}:
      same_cons(a, b, s, t, Nat.is_eq(a, b), {==}, u => same_eq(s, t, u), h)

# starts is Covers

def starts_app(+u: List<&2, List<&2, Nat>>, +r: List<&2, List<&2, Nat>>) -> {C.starts(u, List.append(&2, List<&2, Nat>, u, r)) == True{} : Bool}:
  match u:
    case Nil{}:
      {==}
    case Con{h, t}:
      %Equal.sym(Bool, C.same(h, h), True{}, same_refl(h)) : {Bool.and(_, C.starts(t, List.append(&2, List<&2, Nat>, t, r))) == True{} : Bool}
      starts_app(t, r)

def starts_in(+u: List<&2, List<&2, Nat>>, +v: List<&2, List<&2, Nat>>, p: S.Covers(u, v)) -> {C.starts(u, v) == True{} : Bool}:
  (+r, e) = p
  %Equal.sym(List<&2, List<&2, Nat>>, v, List.append(&2, List<&2, Nat>, u, r), e) : {C.starts(u, _) == True{} : Bool}
  starts_app(u, r)

def cons_path(
  -x: List<&2, Nat>, -y: List<&2, Nat>, -s: List<&2, List<&2, Nat>>, -t: List<&2, List<&2, Nat>>,
  e: {x == y : List<&2, Nat>}, q: {s == t : List<&2, List<&2, Nat>>}
) -> {Con{y, s} == Con{x, t} : List<&2, List<&2, Nat>>}:
  %q : {Con{y, s} == Con{x, _} : List<&2, List<&2, Nat>>}
  %e : {Con{_, s} == Con{x, s} : List<&2, List<&2, Nat>>}
  {==}

def covers_cons(
  +x: List<&2, Nat>, +y: List<&2, Nat>, +s: List<&2, List<&2, Nat>>, +t: List<&2, List<&2, Nat>>,
  e: {x == y : List<&2, Nat>}, c: S.Covers(s, t)
) -> S.Covers(Con{x, s}, Con{y, t}):
  (+r, q) = c
  (r, cons_path(x, y, t, List.append(&2, List<&2, Nat>, s, r), e, q))

def starts_cons(
  +x: List<&2, Nat>, +y: List<&2, Nat>, +s: List<&2, List<&2, Nat>>, +t: List<&2, List<&2, Nat>>, k: Bool,
  ek: {C.same(x, y) == k : Bool},
  ih: {C.starts(s, t) == True{} : Bool} -> S.Covers(s, t),
  h: {Bool.and(k, C.starts(s, t)) == True{} : Bool}
) -> S.Covers(Con{x, s}, Con{y, t}):
  match k:
    case True{}:
      covers_cons(x, y, s, t, same_eq(x, y, ek), ih(h))
    case False{}:
      Empty.absurd(S.Covers(Con{x, s}, Con{y, t}), ff(h))

def starts_only(+u: List<&2, List<&2, Nat>>, +v: List<&2, List<&2, Nat>>, h: {C.starts(u, v) == True{} : Bool}) -> S.Covers(u, v):
  match u:
    case Nil{}:
      (v, {==})
    case Con{x, s}:
      match v:
        case Nil{}:
          Empty.absurd(S.Covers(Con{x, s}, Nil{}), ff(h))
        case Con{y, t}:
          starts_cons(x, y, s, t, C.same(x, y), {==}, w => starts_only(s, t, w), h)

def touch_only(
  +u: List<&2, List<&2, Nat>>, +v: List<&2, List<&2, Nat>>, a: Bool,
  ea: {C.starts(u, v) == a : Bool},
  h: {Bool.or(a, C.starts(v, u)) == True{} : Bool}
) -> S.Covers(u, v) | S.Covers(v, u):
  match a:
    case True{}:
      Left{starts_only(u, v, ea)}
    case False{}:
      Right{starts_only(v, u, h)}

def touch_in(+u: List<&2, List<&2, Nat>>, +v: List<&2, List<&2, Nat>>, w: S.Covers(u, v) | S.Covers(v, u)) -> {C.touch(u, v) == True{} : Bool}:
  match w:
    case Left{p}:
      or_l(C.starts(u, v), C.starts(v, u), starts_in(u, v, p))
    case Right{p}:
      or_r(C.starts(u, v), C.starts(v, u), starts_in(v, u, p))

# For relative paths, an area is just its tidied paths

def near(+tb: List<&2, S.Low>, +sp: List<&2, Nat>, ps: List<&2, List<&2, Nat>>) -> List<&2, List<&2, List<&2, Nat>>>:
  match ps:
    case Nil{}:
      Nil{}
    case Con{+h, t}:
      C.put(S.blank(sp, h), S.tidy(tb, h), near(tb, sp, t))

def area_cons(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +h: List<&2, Nat>, +t: List<&2, List<&2, Nat>>, r: Bool,
  b: {Bool.and(r, S.relatives(t)) == True{} : Bool},
  ih: {S.relatives(t) == True{} : Bool} -> {C.area(tb, sp, t) == near(tb, sp, t) : List<&2, List<&2, List<&2, Nat>>>}
) -> {C.put(S.blank(sp, h), C.comps(r, tb, h), C.area(tb, sp, t)) == C.put(S.blank(sp, h), S.tidy(tb, h), near(tb, sp, t)) : List<&2, List<&2, List<&2, Nat>>>}:
  match r:
    case True{}:
      %ih(b) : {C.put(S.blank(sp, h), S.tidy(tb, h), C.area(tb, sp, t)) == C.put(S.blank(sp, h), S.tidy(tb, h), _) : List<&2, List<&2, List<&2, Nat>>>}
      {==}
    case False{}:
      Empty.absurd({C.put(S.blank(sp, h), C.comps(False{}, tb, h), C.area(tb, sp, t)) == C.put(S.blank(sp, h), S.tidy(tb, h), near(tb, sp, t)) : List<&2, List<&2, List<&2, Nat>>>}, ff(b))

def area_near(+tb: List<&2, S.Low>, +sp: List<&2, Nat>, +ps: List<&2, List<&2, Nat>>, b: {S.relatives(ps) == True{} : Bool}) -> {C.area(tb, sp, ps) == near(tb, sp, ps) : List<&2, List<&2, List<&2, Nat>>>}:
  match ps:
    case Nil{}:
      {==}
    case Con{h, t}:
      area_cons(tb, sp, h, t, S.relative(h), b, u => area_near(tb, sp, t, u))

# Some real path of ps passes g

def Has(g: List<&2, Nat> -> Bool, ps: List<&2, List<&2, Nat>>, sp: List<&2, Nat>) -> Type:
  Exists(List<&2, Nat>, z => S.Real(z, ps, sp) & {g(z) == True{} : Bool})

def in_here(-y: List<&2, Nat>, t: List<&2, List<&2, Nat>>) -> S.In(y, Con{y, t}):
  (Nil{}, (t, {==}))

def in_there(-p: List<&2, Nat>, +y: List<&2, Nat>, -t: List<&2, List<&2, Nat>>, i: S.In(p, t)) -> S.In(p, Con{y, t}):
  (+a, r) = i
  (+b, e) = r
  (Con{y, a}, (b, Equal.cong(List<&2, List<&2, Nat>>, List<&2, List<&2, Nat>>, z => Con{y, z}, t, List.append(&2, List<&2, Nat>, a, Con{p, b}), e)))

def there(-g: List<&2, Nat> -> Bool, -sp: List<&2, Nat>, +y: List<&2, Nat>, -t: List<&2, List<&2, Nat>>, w: Has(g, t, sp)) -> Has(g, Con{y, t}, sp):
  (+x, r) = w
  (m, q) = r
  (i, bl) = m
  (x, ((in_there(x, y, t, i), bl), q))

def only_step(
  +sp: List<&2, Nat>, +y: List<&2, Nat>, +t: List<&2, List<&2, Nat>>,
  -g: List<&2, Nat> -> Bool, -rest: Bool, k: Bool, a: Bool,
  ek: {S.blank(sp, y) == k : Bool},
  ea: {g(y) == a : Bool},
  ih: {rest == True{} : Bool} -> Has(g, t, sp),
  h: {Bool.or(Bool.and(Bool.not(k), a), rest) == True{} : Bool}
) -> Has(g, Con{y, t}, sp):
  match k:
    case True{}:
      there(g, sp, y, t, ih(h))
    case False{}:
      match a:
        case True{}:
          (y, ((in_here(y, t), ek), ea))
        case False{}:
          there(g, sp, y, t, ih(h))

def hits_open(
  k: Bool, +x: List<&2, List<&2, Nat>>, +r: List<&2, List<&2, List<&2, Nat>>>, +c: List<&2, List<&2, Nat>>,
  h: {C.hits(C.put(k, x, r), c) == True{} : Bool}
) -> {Bool.or(Bool.and(Bool.not(k), C.touch(c, x)), C.hits(r, c)) == True{} : Bool}:
  match k:
    case True{}:
      h
    case False{}:
      h

def meets_open(
  k: Bool, +x: List<&2, List<&2, Nat>>, +r: List<&2, List<&2, List<&2, Nat>>>, +zs: List<&2, List<&2, List<&2, Nat>>>,
  h: {C.meets(C.put(k, x, r), zs) == True{} : Bool}
) -> {Bool.or(Bool.and(Bool.not(k), C.hits(zs, x)), C.meets(r, zs)) == True{} : Bool}:
  match k:
    case True{}:
      h
    case False{}:
      h

def hits_only(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +ys: List<&2, List<&2, Nat>>, +c: List<&2, List<&2, Nat>>,
  h: {C.hits(near(tb, sp, ys), c) == True{} : Bool}
) -> Has(z => C.touch(c, S.tidy(tb, z)), ys, sp):
  match ys:
    case Nil{}:
      Empty.absurd(Has(z => C.touch(c, S.tidy(tb, z)), Nil{}, sp), ff(h))
    case Con{y, t}:
      only_step(sp, y, t, z => C.touch(c, S.tidy(tb, z)), C.hits(near(tb, sp, t), c),
        S.blank(sp, y), C.touch(c, S.tidy(tb, y)), {==}, {==},
        u => hits_only(tb, sp, t, c, u),
        hits_open(S.blank(sp, y), S.tidy(tb, y), near(tb, sp, t), c, h))

def meets_only(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +xs: List<&2, List<&2, Nat>>, +zs: List<&2, List<&2, List<&2, Nat>>>,
  h: {C.meets(near(tb, sp, xs), zs) == True{} : Bool}
) -> Has(z => C.hits(zs, S.tidy(tb, z)), xs, sp):
  match xs:
    case Nil{}:
      Empty.absurd(Has(z => C.hits(zs, S.tidy(tb, z)), Nil{}, sp), ff(h))
    case Con{x, t}:
      only_step(sp, x, t, z => C.hits(zs, S.tidy(tb, z)), C.meets(near(tb, sp, t), zs),
        S.blank(sp, x), C.hits(zs, S.tidy(tb, x)), {==}, {==},
        u => meets_only(tb, sp, t, zs, u),
        meets_open(S.blank(sp, x), S.tidy(tb, x), near(tb, sp, t), zs, h))

# The other way round

def hits_skip(
  k: Bool, +x: List<&2, List<&2, Nat>>, +r: List<&2, List<&2, List<&2, Nat>>>, +c: List<&2, List<&2, Nat>>,
  h: {C.hits(r, c) == True{} : Bool}
) -> {C.hits(C.put(k, x, r), c) == True{} : Bool}:
  match k:
    case True{}:
      h
    case False{}:
      or_r(C.touch(c, x), C.hits(r, c), h)

def meets_skip(
  k: Bool, +x: List<&2, List<&2, Nat>>, +r: List<&2, List<&2, List<&2, Nat>>>, +zs: List<&2, List<&2, List<&2, Nat>>>,
  h: {C.meets(r, zs) == True{} : Bool}
) -> {C.meets(C.put(k, x, r), zs) == True{} : Bool}:
  match k:
    case True{}:
      h
    case False{}:
      or_r(C.hits(zs, x), C.meets(r, zs), h)

def hits_at(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +a: List<&2, List<&2, Nat>>, +b: List<&2, List<&2, Nat>>,
  +y: List<&2, Nat>, +c: List<&2, List<&2, Nat>>,
  bl: {S.blank(sp, y) == False{} : Bool},
  q: {C.touch(c, S.tidy(tb, y)) == True{} : Bool}
) -> {C.hits(near(tb, sp, List.append(&2, List<&2, Nat>, a, Con{y, b})), c) == True{} : Bool}:
  match a:
    case Nil{}:
      %Equal.sym(Bool, S.blank(sp, y), False{}, bl) : {C.hits(C.put(_, S.tidy(tb, y), near(tb, sp, b)), c) == True{} : Bool}
      or_l(C.touch(c, S.tidy(tb, y)), C.hits(near(tb, sp, b), c), q)
    case Con{h, t}:
      hits_skip(S.blank(sp, h), S.tidy(tb, h), near(tb, sp, List.append(&2, List<&2, Nat>, t, Con{y, b})), c,
        hits_at(tb, sp, t, b, y, c, bl, q))

def meets_at(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +a: List<&2, List<&2, Nat>>, +b: List<&2, List<&2, Nat>>,
  +x: List<&2, Nat>, +zs: List<&2, List<&2, List<&2, Nat>>>,
  bl: {S.blank(sp, x) == False{} : Bool},
  q: {C.hits(zs, S.tidy(tb, x)) == True{} : Bool}
) -> {C.meets(near(tb, sp, List.append(&2, List<&2, Nat>, a, Con{x, b})), zs) == True{} : Bool}:
  match a:
    case Nil{}:
      %Equal.sym(Bool, S.blank(sp, x), False{}, bl) : {C.meets(C.put(_, S.tidy(tb, x), near(tb, sp, b)), zs) == True{} : Bool}
      or_l(C.hits(zs, S.tidy(tb, x)), C.meets(near(tb, sp, b), zs), q)
    case Con{h, t}:
      meets_skip(S.blank(sp, h), S.tidy(tb, h), near(tb, sp, List.append(&2, List<&2, Nat>, t, Con{x, b})), zs,
        meets_at(tb, sp, t, b, x, zs, bl, q))

def hits_in(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +ys: List<&2, List<&2, Nat>>,
  +y: List<&2, Nat>, +c: List<&2, List<&2, Nat>>,
  m: S.Real(y, ys, sp),
  q: {C.touch(c, S.tidy(tb, y)) == True{} : Bool}
) -> {C.hits(near(tb, sp, ys), c) == True{} : Bool}:
  (i, bl) = m
  (+a, r) = i
  (+b, e) = r
  %Equal.sym(List<&2, List<&2, Nat>>, ys, List.append(&2, List<&2, Nat>, a, Con{y, b}), e) : {C.hits(near(tb, sp, _), c) == True{} : Bool}
  hits_at(tb, sp, a, b, y, c, bl, q)

def meets_in(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +xs: List<&2, List<&2, Nat>>,
  +x: List<&2, Nat>, +zs: List<&2, List<&2, List<&2, Nat>>>,
  m: S.Real(x, xs, sp),
  q: {C.hits(zs, S.tidy(tb, x)) == True{} : Bool}
) -> {C.meets(near(tb, sp, xs), zs) == True{} : Bool}:
  (i, bl) = m
  (+a, r) = i
  (+b, e) = r
  %Equal.sym(List<&2, List<&2, Nat>>, xs, List.append(&2, List<&2, Nat>, a, Con{x, b}), e) : {C.meets(near(tb, sp, _), zs) == True{} : Bool}
  meets_at(tb, sp, a, b, x, zs, bl, q)

# Swapping equal areas

def swap(
  -a: List<&2, List<&2, List<&2, Nat>>>, -b: List<&2, List<&2, List<&2, Nat>>>,
  -c: List<&2, List<&2, List<&2, Nat>>>, -d: List<&2, List<&2, List<&2, Nat>>>,
  e: {a == b : List<&2, List<&2, List<&2, Nat>>>},
  f: {c == d : List<&2, List<&2, List<&2, Nat>>>},
  h: {C.meets(a, c) == True{} : Bool}
) -> {C.meets(b, d) == True{} : Bool}:
  %e : {C.meets(_, d) == True{} : Bool}
  %f : {C.meets(a, _) == True{} : Bool}
  h

# The laws

def finish_y(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +xs: List<&2, List<&2, Nat>>, +ys: List<&2, List<&2, Nat>>,
  +x: List<&2, Nat>, rx: S.Real(x, xs, sp),
  w: Has(z => C.touch(S.tidy(tb, x), S.tidy(tb, z)), ys, sp)
) -> S.Clash(tb, sp, xs, ys):
  (+y, r) = w
  (ry, q) = r
  (x, (y, (rx, (ry, touch_only(S.tidy(tb, x), S.tidy(tb, y), C.starts(S.tidy(tb, x), S.tidy(tb, y)), {==}, q)))))

def finish_x(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +xs: List<&2, List<&2, Nat>>, +ys: List<&2, List<&2, Nat>>,
  w: Has(z => C.hits(near(tb, sp, ys), S.tidy(tb, z)), xs, sp)
) -> S.Clash(tb, sp, xs, ys):
  (+x, r) = w
  (rx, q) = r
  finish_y(tb, sp, xs, ys, x, rx, hits_only(tb, sp, ys, S.tidy(tb, x), q))

def clash_in(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +xs: List<&2, List<&2, Nat>>, +ys: List<&2, List<&2, Nat>>,
  h: S.Clash(tb, sp, xs, ys)
) -> {C.meets(near(tb, sp, xs), near(tb, sp, ys)) == True{} : Bool}:
  (+x, r) = h
  (+y, s) = r
  (rx, u) = s
  (ry, w) = u
  meets_in(tb, sp, xs, x, near(tb, sp, ys), rx,
    hits_in(tb, sp, ys, y, S.tidy(tb, x), ry, touch_in(S.tidy(tb, x), S.tidy(tb, y), w)))

def L.only(tb, sp, xs, ys, t, a, b, h):
  finish_x(tb, sp, xs, ys, meets_only(tb, sp, xs, near(tb, sp, ys),
    swap(C.area(tb, sp, xs), near(tb, sp, xs), C.area(tb, sp, ys), near(tb, sp, ys),
      area_near(tb, sp, xs, a), area_near(tb, sp, ys, b), h)))

def L.always(tb, sp, xs, ys, t, a, b, h):
  swap(near(tb, sp, xs), C.area(tb, sp, xs), near(tb, sp, ys), C.area(tb, sp, ys),
    Equal.sym(List<&2, List<&2, List<&2, Nat>>>, C.area(tb, sp, xs), near(tb, sp, xs), area_near(tb, sp, xs, a)),
    Equal.sym(List<&2, List<&2, List<&2, Nat>>>, C.area(tb, sp, ys), near(tb, sp, ys), area_near(tb, sp, ys, b)),
    clash_in(tb, sp, xs, ys, h))
