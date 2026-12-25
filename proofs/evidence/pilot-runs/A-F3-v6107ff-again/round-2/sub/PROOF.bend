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

def and_l(a: Bool, -b: Bool, h: {Bool.and(a, b) == True{} : Bool}) -> {a == True{} : Bool}:
  match a:
    case False{}:
      h
    case True{}:
      {==}

def and_r(a: Bool, -b: Bool, h: {Bool.and(a, b) == True{} : Bool}) -> {b == True{} : Bool}:
  match a:
    case False{}:
      Empty.absurd({b == True{} : Bool}, no(h))
    case True{}:
      h

# Hands both halves of a true "and" to k.
def and_then(a: Bool, -b: Bool, -R: Type, h: {Bool.and(a, b) == True{} : Bool}, k: {a == True{} : Bool} -> {b == True{} : Bool} -> R) -> R:
  match a:
    case False{}:
      Empty.absurd(R, no(h))
    case True{}:
      k({==}, h)

def and_join(-a: Bool, -b: Bool, e: {a == True{} : Bool}, f: {b == True{} : Bool}) -> {Bool.and(a, b) == True{} : Bool}:
  %Equal.sym(Bool, a, True{}, e) : {Bool.and(_, b) == True{} : Bool}
  f

def or_l(-a: Bool, -b: Bool, e: {a == True{} : Bool}) -> {Bool.or(a, b) == True{} : Bool}:
  %Equal.sym(Bool, a, True{}, e) : {Bool.or(_, b) == True{} : Bool}
  {==}

def or_r(a: Bool, -b: Bool, e: {b == True{} : Bool}) -> {Bool.or(a, b) == True{} : Bool}:
  match a:
    case False{}:
      e
    case True{}:
      {==}

# Equality tests

def nat_only(+a: Nat, +b: Nat, h: {Nat.is_eq(a, b) == True{} : Bool}) -> {a == b : Nat}:
  match a b:
    case 0n 0n:
      {==}
    case 0n 1n+q:
      Empty.absurd({0n == 1n+q : Nat}, no(h))
    case 1n+p 0n:
      Empty.absurd({1n+p == 0n : Nat}, no(h))
    case 1n+p 1n+q:
      %nat_only(p, q, h) : {1n+p == 1n+_ : Nat}
      {==}

def nat_refl(n: Nat) -> {Nat.is_eq(n, n) == True{} : Bool}:
  match n:
    case 0n:
      {==}
    case 1n+p:
      nat_refl(p)

def cons_nat(-x: Nat, -y: Nat, -r: List<&2, Nat>, -s: List<&2, Nat>, e: {x == y : Nat}, f: {r == s : List<&2, Nat>}) -> {x <> r == y <> s : List<&2, Nat>}:
  %e : {x <> r == _ <> s : List<&2, Nat>}
  %f : {x <> r == x <> _ : List<&2, Nat>}
  {==}

def same_only(+a: List<&2, Nat>, +b: List<&2, Nat>, h: {C.same(a, b) == True{} : Bool}) -> {a == b : List<&2, Nat>}:
  match a b:
    case Nil{} Nil{}:
      {==}
    case Nil{} Con{y, s}:
      Empty.absurd({Nil{} == y <> s : List<&2, Nat>}, no(h))
    case Con{x, r} Nil{}:
      Empty.absurd({x <> r == Nil{} : List<&2, Nat>}, no(h))
    case Con{+x, +r} Con{+y, +s}:
      and_then(Nat.is_eq(x, y), C.same(r, s), {x <> r == y <> s : List<&2, Nat>}, h,
        e => f => cons_nat(x, y, r, s, nat_only(x, y, e), same_only(r, s, f)))

def same_refl(+a: List<&2, Nat>) -> {C.same(a, a) == True{} : Bool}:
  match a:
    case Nil{}:
      {==}
    case Con{+x, +r}:
      and_join(Nat.is_eq(x, x), C.same(r, r), nat_refl(x), same_refl(r))

# under is Covers

def cons_eq(-a: List<&2, Nat>, -b: List<&2, Nat>, -s: List<&2, List<&2, Nat>>, -w: List<&2, List<&2, Nat>>, e: {a == b : List<&2, Nat>}, g: {s == w : List<&2, List<&2, Nat>>}) -> {b <> s == a <> w : List<&2, List<&2, Nat>>}:
  %g : {b <> s == a <> _ : List<&2, List<&2, Nat>>}
  %e : {_ <> s == a <> s : List<&2, List<&2, Nat>>}
  {==}

def under_step(-a: List<&2, Nat>, -b: List<&2, Nat>, -r: List<&2, List<&2, Nat>>, -s: List<&2, List<&2, Nat>>, e: {a == b : List<&2, Nat>}, c: S.Covers(r, s)) -> S.Covers(a <> r, b <> s):
  (q, g) = c
  (q, cons_eq(a, b, s, List.append(&2, List<&2, Nat>, r, q), e, g))

def under_only(+x: List<&2, List<&2, Nat>>, +y: List<&2, List<&2, Nat>>, h: {C.under(x, y) == True{} : Bool}) -> S.Covers(x, y):
  match x y:
    case Nil{} _:
      (y, {==})
    case Con{a, r} Nil{}:
      Empty.absurd(S.Covers(a <> r, Nil{}), no(h))
    case Con{+a, +r} Con{+b, +s}:
      and_then(C.same(a, b), C.under(r, s), S.Covers(a <> r, b <> s), h,
        e => f => under_step(a, b, r, s, same_only(a, b, e), under_only(r, s, f)))

def under_append(+x: List<&2, List<&2, Nat>>, -r: List<&2, List<&2, Nat>>) -> {C.under(x, List.append(&2, List<&2, Nat>, x, r)) == True{} : Bool}:
  match x:
    case Nil{}:
      {==}
    case Con{+a, +t}:
      and_join(C.same(a, a), C.under(t, List.append(&2, List<&2, Nat>, t, r)), same_refl(a), under_append(t, r))

def under_always(+x: List<&2, List<&2, Nat>>, -y: List<&2, List<&2, Nat>>, c: S.Covers(x, y)) -> {C.under(x, y) == True{} : Bool}:
  (r, e) = c
  %Equal.sym(List<&2, List<&2, Nat>>, y, List.append(&2, List<&2, Nat>, x, r), e) : {C.under(x, _) == True{} : Bool}
  under_append(x, r)

def touch_only.go(+x: List<&2, List<&2, Nat>>, +y: List<&2, List<&2, Nat>>, b: Bool, e: {C.under(x, y) == b : Bool}, h: {Bool.or(b, C.under(y, x)) == True{} : Bool}) -> Or(S.Covers(x, y), S.Covers(y, x)):
  match b:
    case False{}:
      Right{under_only(y, x, h)}
    case True{}:
      Left{under_only(x, y, e)}

def touch_only(+x: List<&2, List<&2, Nat>>, +y: List<&2, List<&2, Nat>>, h: {C.touch(x, y) == True{} : Bool}) -> Or(S.Covers(x, y), S.Covers(y, x)):
  touch_only.go(x, y, C.under(x, y), {==}, h)

def touch_always(+x: List<&2, List<&2, Nat>>, +y: List<&2, List<&2, Nat>>, o: Or(S.Covers(x, y), S.Covers(y, x))) -> {C.touch(x, y) == True{} : Bool}:
  match o:
    case Left{c}:
      or_l(C.under(x, y), C.under(y, x), under_always(x, y, c))
    case Right{c}:
      or_r(C.under(x, y), C.under(y, x), under_always(y, x, c))

# On relative paths, comps is tidy

def pop_ok(top: S.Step, -h: List<&2, Nat>, -t: List<&2, List<&2, Nat>>) -> {C.pop(top, False{}, h, t) == S.up(top, h, t) : List<&2, List<&2, Nat>>}:
  match top:
    case S.Skip{}:
      {==}
    case S.Up{}:
      {==}
    case S.Down{n}:
      {==}

def enter_ok(+s: S.Step, +at: List<&2, List<&2, Nat>>) -> {C.enter(s, False{}, at) == S.next(s, at) : List<&2, List<&2, Nat>>}:
  match s at:
    case S.Skip{} _:
      {==}
    case S.Down{n} _:
      {==}
    case S.Up{} Nil{}:
      {==}
    case S.Up{} Con{+h, +t}:
      pop_ok(S.step(h), h, t)

def clean_ok(+ps: List<&2, List<&2, Nat>>, +at: List<&2, List<&2, Nat>>) -> {C.clean(ps, False{}, at) == S.walk(ps, at) : List<&2, List<&2, Nat>>}:
  match ps:
    case Nil{}:
      {==}
    case Con{+p, +r}:
      %enter_ok(S.step(p), at) : {C.clean(r, False{}, C.enter(S.step(p), False{}, at)) == S.walk(r, _) : List<&2, List<&2, Nat>>}
      clean_ok(r, C.enter(S.step(p), False{}, at))

def comps_ok(+tb: List<&2, S.Low>, +p: List<&2, Nat>, e: {S.relative(p) == True{} : Bool}) -> {C.comps(tb, p) == S.tidy(tb, p) : List<&2, List<&2, Nat>>}:
  %Equal.sym(Bool, S.relative(p), True{}, e) : {C.comps.at(_, tb, S.split(p)) == S.tidy(tb, p) : List<&2, List<&2, Nat>>}
  %clean_ok(S.split(p), Nil{}) : {S.folded(tb, C.clean(S.split(p), False{}, Nil{})) == S.folded(tb, _) : List<&2, List<&2, Nat>>}
  {==}

# Finding a real path in an area

def Found(-Q: @-x: List<&2, Nat> -> Type, xs: List<&2, List<&2, Nat>>, sp: List<&2, Nat>) -> Type:
  Exists(List<&2, Nat>, x => S.Real(x, xs, sp) & Q(x))

def cons_in(-x: List<&2, Nat>, -t: List<&2, List<&2, Nat>>, -w: List<&2, List<&2, Nat>>, e: {t == w : List<&2, List<&2, Nat>>}) -> {x <> t == x <> w : List<&2, List<&2, Nat>>}:
  %e : {x <> t == x <> _ : List<&2, List<&2, Nat>>}
  {==}

def later(-Q: @-x: List<&2, Nat> -> Type, -sp: List<&2, Nat>, +x: List<&2, Nat>, -t: List<&2, List<&2, Nat>>, s: Found(Q, t, sp)) -> Found(Q, x <> t, sp):
  (y, r) = s
  (m, q) = r
  (i, n) = m
  (a, w) = i
  (b, e) = w
  (y, (((x <> a, (b, cons_in(x, t, List.append(&2, List<&2, Nat>, a, y <> b), e))), n), q))

def choose(
  -Q: @-x: List<&2, Nat> -> Type, -sp: List<&2, Nat>, +x: List<&2, Nat>, +t: List<&2, List<&2, Nat>>,
  b: Bool, u: Bool, -v: Bool,
  e: {S.blank(sp, x) == b : Bool},
  h: {Bool.or(Bool.and(Bool.not(b), u), v) == True{} : Bool},
  q: {u == True{} : Bool} -> Q(x),
  ih: {v == True{} : Bool} -> Found(Q, t, sp)
) -> Found(Q, x <> t, sp):
  match b u:
    case True{} _:
      later(Q, sp, x, t, ih(h))
    case False{} True{}:
      (x, (((Nil{}, (t, {==})), e), q({==})))
    case False{} False{}:
      later(Q, sp, x, t, ih(h))

# The index side

def visit_keep(b: Bool, -c: List<&2, List<&2, Nat>>, -r: List<&2, List<&2, List<&2, Nat>>>, -j: List<&2, List<&2, Nat>>, h: {C.visit(C.keep(b, c, r), j) == True{} : Bool}) -> {Bool.or(Bool.and(Bool.not(b), C.touch(c, j)), C.visit(r, j)) == True{} : Bool}:
  match b:
    case False{}:
      h
    case True{}:
      h

def visit_skip(b: Bool, +c: List<&2, List<&2, Nat>>, -r: List<&2, List<&2, List<&2, Nat>>>, +j: List<&2, List<&2, Nat>>, e: {C.visit(r, j) == True{} : Bool}) -> {C.visit(C.keep(b, c, r), j) == True{} : Bool}:
  match b:
    case False{}:
      or_r(C.touch(c, j), C.visit(r, j), e)
    case True{}:
      e

def touch_ok(+tb: List<&2, S.Low>, +x: List<&2, Nat>, -j: List<&2, List<&2, Nat>>, e: {S.relative(x) == True{} : Bool}, k: {C.touch(C.comps(tb, x), j) == True{} : Bool}) -> {C.touch(S.tidy(tb, x), j) == True{} : Bool}:
  %comps_ok(tb, x, e) : {C.touch(_, j) == True{} : Bool}
  k

def touch_back(+tb: List<&2, S.Low>, +x: List<&2, Nat>, -j: List<&2, List<&2, Nat>>, e: {S.relative(x) == True{} : Bool}, k: {C.touch(S.tidy(tb, x), j) == True{} : Bool}) -> {C.touch(C.comps(tb, x), j) == True{} : Bool}:
  %Equal.sym(List<&2, List<&2, Nat>>, C.comps(tb, x), S.tidy(tb, x), comps_ok(tb, x, e)) : {C.touch(_, j) == True{} : Bool}
  k

def visit_only(+tb: List<&2, S.Low>, +sp: List<&2, Nat>, +xs: List<&2, List<&2, Nat>>, +j: List<&2, List<&2, Nat>>, a: {S.relatives(xs) == True{} : Bool}, h: {C.visit(C.area(tb, sp, xs), j) == True{} : Bool}) -> Found(z => {C.touch(S.tidy(tb, z), j) == True{} : Bool}, xs, sp):
  match xs:
    case Nil{}:
      Empty.absurd(Found(z => {C.touch(S.tidy(tb, z), j) == True{} : Bool}, Nil{}, sp), no(h))
    case Con{+x, +t}:
      and_then(S.relative(x), S.relatives(t), Found(z => {C.touch(S.tidy(tb, z), j) == True{} : Bool}, x <> t, sp), a,
        r => s => choose(
          z => {C.touch(S.tidy(tb, z), j) == True{} : Bool}, sp, x, t,
          S.blank(sp, x), C.touch(C.comps(tb, x), j), C.visit(C.area(tb, sp, t), j),
          {==},
          visit_keep(S.blank(sp, x), C.comps(tb, x), C.area(tb, sp, t), j, h),
          k => touch_ok(tb, x, j, r, k),
          k => visit_only(tb, sp, t, j, s, k)))

def visit_has(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +a: List<&2, List<&2, Nat>>, +x: List<&2, Nat>, +c: List<&2, List<&2, Nat>>, +j: List<&2, List<&2, Nat>>,
  r: {S.relatives(List.append(&2, List<&2, Nat>, a, x <> c)) == True{} : Bool},
  n: {S.blank(sp, x) == False{} : Bool},
  k: {C.touch(S.tidy(tb, x), j) == True{} : Bool}
) -> {C.visit(C.area(tb, sp, List.append(&2, List<&2, Nat>, a, x <> c)), j) == True{} : Bool}:
  match a:
    case Nil{}:
      %Equal.sym(Bool, S.blank(sp, x), False{}, n) : {C.visit(C.keep(_, C.comps(tb, x), C.area(tb, sp, c)), j) == True{} : Bool}
      or_l(C.touch(C.comps(tb, x), j), C.visit(C.area(tb, sp, c), j), touch_back(tb, x, j, and_l(S.relative(x), S.relatives(c), r), k))
    case Con{+h, +t}:
      visit_skip(S.blank(sp, h), C.comps(tb, h), C.area(tb, sp, List.append(&2, List<&2, Nat>, t, x <> c)), j,
        visit_has(tb, sp, t, x, c, j, and_r(S.relative(h), S.relatives(List.append(&2, List<&2, Nat>, t, x <> c)), r), n, k))

def visit_real(+tb: List<&2, S.Low>, +sp: List<&2, Nat>, -xs: List<&2, List<&2, Nat>>, +j: List<&2, List<&2, Nat>>, +x: List<&2, Nat>, m: S.Real(x, xs, sp), k: {C.touch(S.tidy(tb, x), j) == True{} : Bool}) -> {S.relatives(xs) == True{} : Bool} -> {C.visit(C.area(tb, sp, xs), j) == True{} : Bool}:
  (i, n) = m
  (a, w) = i
  (c, e) = w
  %Equal.sym(List<&2, List<&2, Nat>>, xs, List.append(&2, List<&2, Nat>, a, x <> c), e) : {S.relatives(_) == True{} : Bool} -> {C.visit(C.area(tb, sp, _), j) == True{} : Bool}
  r => visit_has(tb, sp, a, x, c, j, r, n, k)

# The asking side

def conf_keep(b: Bool, -c: List<&2, List<&2, Nat>>, -r: List<&2, List<&2, List<&2, Nat>>>, -ix: List<&2, List<&2, List<&2, Nat>>>, h: {C.conflicts(ix, C.keep(b, c, r)) == True{} : Bool}) -> {Bool.or(Bool.and(Bool.not(b), C.visit(ix, c)), C.conflicts(ix, r)) == True{} : Bool}:
  match b:
    case False{}:
      h
    case True{}:
      h

def conf_skip(b: Bool, +c: List<&2, List<&2, Nat>>, -r: List<&2, List<&2, List<&2, Nat>>>, +ix: List<&2, List<&2, List<&2, Nat>>>, e: {C.conflicts(ix, r) == True{} : Bool}) -> {C.conflicts(ix, C.keep(b, c, r)) == True{} : Bool}:
  match b:
    case False{}:
      or_r(C.visit(ix, c), C.conflicts(ix, r), e)
    case True{}:
      e

def hit_ok(+tb: List<&2, S.Low>, +y: List<&2, Nat>, -ix: List<&2, List<&2, List<&2, Nat>>>, e: {S.relative(y) == True{} : Bool}, k: {C.visit(ix, C.comps(tb, y)) == True{} : Bool}) -> {C.visit(ix, S.tidy(tb, y)) == True{} : Bool}:
  %comps_ok(tb, y, e) : {C.visit(ix, _) == True{} : Bool}
  k

def hit_back(+tb: List<&2, S.Low>, +y: List<&2, Nat>, -ix: List<&2, List<&2, List<&2, Nat>>>, e: {S.relative(y) == True{} : Bool}, k: {C.visit(ix, S.tidy(tb, y)) == True{} : Bool}) -> {C.visit(ix, C.comps(tb, y)) == True{} : Bool}:
  %Equal.sym(List<&2, List<&2, Nat>>, C.comps(tb, y), S.tidy(tb, y), comps_ok(tb, y, e)) : {C.visit(ix, _) == True{} : Bool}
  k

def conf_only(+tb: List<&2, S.Low>, +sp: List<&2, Nat>, +ys: List<&2, List<&2, Nat>>, +ix: List<&2, List<&2, List<&2, Nat>>>, a: {S.relatives(ys) == True{} : Bool}, h: {C.conflicts(ix, C.area(tb, sp, ys)) == True{} : Bool}) -> Found(z => {C.visit(ix, S.tidy(tb, z)) == True{} : Bool}, ys, sp):
  match ys:
    case Nil{}:
      Empty.absurd(Found(z => {C.visit(ix, S.tidy(tb, z)) == True{} : Bool}, Nil{}, sp), no(h))
    case Con{+y, +t}:
      and_then(S.relative(y), S.relatives(t), Found(z => {C.visit(ix, S.tidy(tb, z)) == True{} : Bool}, y <> t, sp), a,
        r => s => choose(
          z => {C.visit(ix, S.tidy(tb, z)) == True{} : Bool}, sp, y, t,
          S.blank(sp, y), C.visit(ix, C.comps(tb, y)), C.conflicts(ix, C.area(tb, sp, t)),
          {==},
          conf_keep(S.blank(sp, y), C.comps(tb, y), C.area(tb, sp, t), ix, h),
          k => hit_ok(tb, y, ix, r, k),
          k => conf_only(tb, sp, t, ix, s, k)))

def conf_has(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +a: List<&2, List<&2, Nat>>, +y: List<&2, Nat>, +c: List<&2, List<&2, Nat>>, +ix: List<&2, List<&2, List<&2, Nat>>>,
  r: {S.relatives(List.append(&2, List<&2, Nat>, a, y <> c)) == True{} : Bool},
  n: {S.blank(sp, y) == False{} : Bool},
  k: {C.visit(ix, S.tidy(tb, y)) == True{} : Bool}
) -> {C.conflicts(ix, C.area(tb, sp, List.append(&2, List<&2, Nat>, a, y <> c))) == True{} : Bool}:
  match a:
    case Nil{}:
      %Equal.sym(Bool, S.blank(sp, y), False{}, n) : {C.conflicts(ix, C.keep(_, C.comps(tb, y), C.area(tb, sp, c))) == True{} : Bool}
      or_l(C.visit(ix, C.comps(tb, y)), C.conflicts(ix, C.area(tb, sp, c)), hit_back(tb, y, ix, and_l(S.relative(y), S.relatives(c), r), k))
    case Con{+h, +t}:
      conf_skip(S.blank(sp, h), C.comps(tb, h), C.area(tb, sp, List.append(&2, List<&2, Nat>, t, y <> c)), ix,
        conf_has(tb, sp, t, y, c, ix, and_r(S.relative(h), S.relatives(List.append(&2, List<&2, Nat>, t, y <> c)), r), n, k))

def conf_real(+tb: List<&2, S.Low>, +sp: List<&2, Nat>, -ys: List<&2, List<&2, Nat>>, +ix: List<&2, List<&2, List<&2, Nat>>>, +y: List<&2, Nat>, m: S.Real(y, ys, sp), k: {C.visit(ix, S.tidy(tb, y)) == True{} : Bool}) -> {S.relatives(ys) == True{} : Bool} -> {C.conflicts(ix, C.area(tb, sp, ys)) == True{} : Bool}:
  (i, n) = m
  (a, w) = i
  (c, e) = w
  %Equal.sym(List<&2, List<&2, Nat>>, ys, List.append(&2, List<&2, Nat>, a, y <> c), e) : {S.relatives(_) == True{} : Bool} -> {C.conflicts(ix, C.area(tb, sp, _)) == True{} : Bool}
  r => conf_has(tb, sp, a, y, c, ix, r, n, k)

# The laws

def only_pack(
  +tb: List<&2, S.Low>, -sp: List<&2, Nat>, -xs: List<&2, List<&2, Nat>>, -ys: List<&2, List<&2, Nat>>,
  +x: List<&2, Nat>, +y: List<&2, Nat>,
  rx: S.Real(x, xs, sp), ry: S.Real(y, ys, sp),
  w: {C.touch(S.tidy(tb, x), S.tidy(tb, y)) == True{} : Bool}
) -> S.Clash(tb, sp, xs, ys):
  (x, (y, (rx, (ry, touch_only(S.tidy(tb, x), S.tidy(tb, y), w)))))

def only_x(
  +tb: List<&2, S.Low>, -sp: List<&2, Nat>, -xs: List<&2, List<&2, Nat>>, -ys: List<&2, List<&2, Nat>>,
  +y: List<&2, Nat>, ry: S.Real(y, ys, sp),
  f: Found(z => {C.touch(S.tidy(tb, z), S.tidy(tb, y)) == True{} : Bool}, xs, sp)
) -> S.Clash(tb, sp, xs, ys):
  (x, q) = f
  (rx, w) = q
  only_pack(tb, sp, xs, ys, x, y, rx, ry, w)

def only_at(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +xs: List<&2, List<&2, Nat>>, -ys: List<&2, List<&2, Nat>>,
  +y: List<&2, Nat>, a: {S.relatives(xs) == True{} : Bool}, ry: S.Real(y, ys, sp),
  v: {C.visit(C.area(tb, sp, xs), S.tidy(tb, y)) == True{} : Bool}
) -> S.Clash(tb, sp, xs, ys):
  only_x(tb, sp, xs, ys, y, ry, visit_only(tb, sp, xs, S.tidy(tb, y), a, v))

def only_y(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +xs: List<&2, List<&2, Nat>>, -ys: List<&2, List<&2, Nat>>,
  a: {S.relatives(xs) == True{} : Bool},
  f: Found(z => {C.visit(C.area(tb, sp, xs), S.tidy(tb, z)) == True{} : Bool}, ys, sp)
) -> S.Clash(tb, sp, xs, ys):
  (y, p) = f
  (ry, v) = p
  only_at(tb, sp, xs, ys, y, a, ry, v)

def L.only(tb, sp, xs, ys, t, a, b, h):
  only_y(tb, sp, xs, ys, a, conf_only(tb, sp, ys, C.area(tb, sp, xs), b, h))

def always_at(
  +tb: List<&2, S.Low>, +sp: List<&2, Nat>, +xs: List<&2, List<&2, Nat>>, +ys: List<&2, List<&2, Nat>>,
  +x: List<&2, Nat>, +y: List<&2, Nat>,
  a: {S.relatives(xs) == True{} : Bool}, b: {S.relatives(ys) == True{} : Bool},
  rx: S.Real(x, xs, sp), ry: S.Real(y, ys, sp),
  o: Or(S.Covers(S.tidy(tb, x), S.tidy(tb, y)), S.Covers(S.tidy(tb, y), S.tidy(tb, x)))
) -> {C.clash(tb, sp, xs, ys) == True{} : Bool}:
  f = visit_real(tb, sp, xs, S.tidy(tb, y), x, rx, touch_always(S.tidy(tb, x), S.tidy(tb, y), o))
  g = conf_real(tb, sp, ys, C.area(tb, sp, xs), y, ry, f(a))
  g(b)

def L.always(tb, sp, xs, ys, t, a, b, h):
  (x, p) = h
  (y, q) = p
  (rx, s) = q
  (ry, o) = s
  always_at(tb, sp, xs, ys, x, y, a, b, rx, ry, o)
