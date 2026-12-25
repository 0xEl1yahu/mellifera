# The checker and the scheduler that the program runs.
import Base
import ./spec.bend as S

# Checker
# -------

# Every z in zs occurs equally often in xs and ys.
def same(zs: List<&2, Nat>, +xs: List<&2, Nat>, +ys: List<&2, Nat>) -> Bool:
  match zs:
    case Nil{}:
      True{}
    case Con{+h, t}:
      Bool.and(Nat.is_eq(S.count(xs, h), S.count(ys, h)), same(t, xs, ys))

def permb(+xs: List<&2, Nat>, +ys: List<&2, Nat>) -> Bool:
  Bool.and(same(xs, xs, ys), same(ys, xs, ys))

# Some wave after a wave holding d holds t. `seen`: d was in a wave already.
def before(ws: List<&2, List<&2, Nat>>, +d: Nat, +t: Nat, +seen: Bool) -> Bool:
  match ws:
    case Nil{}:
      False{}
    case Con{+w, r}:
      Bool.or(Bool.and(seen, S.mem(w, t)), before(r, d, t, Bool.or(seen, S.mem(w, d))))

def ordered(es: List<&2, S.Pr>, +ws: List<&2, List<&2, Nat>>) -> Bool:
  match es:
    case Nil{}:
      True{}
    case Con{S.Pr{d, t}, r}:
      Bool.and(before(ws, d, t, False{}), ordered(r, ws))

# No clashing pair of different tasks is inside w.
def apart(cs: List<&2, S.Pr>, +w: List<&2, Nat>) -> Bool:
  match cs:
    case Nil{}:
      True{}
    case Con{S.Pr{+i, +j}, r}:
      Bool.and(Bool.or(Nat.is_eq(i, j), Bool.not(Bool.and(S.mem(w, i), S.mem(w, j)))), apart(r, w))

def aparts(ws: List<&2, List<&2, Nat>>, +cs: List<&2, S.Pr>) -> Bool:
  match ws:
    case Nil{}:
      True{}
    case Con{w, r}:
      Bool.and(apart(cs, w), aparts(r, cs))

def full(w: List<&2, Nat>) -> Bool:
  match w:
    case Nil{}:
      False{}
    case Con{_, _}:
      True{}

def fulls(ws: List<&2, List<&2, Nat>>) -> Bool:
  match ws:
    case Nil{}:
      True{}
    case Con{w, r}:
      Bool.and(full(w), fulls(r))


def cpn(xs: List<&2, Nat>) -> List<&2, Nat>:
  match xs:
    case Nil{}:
      Nil{}
    case Con{h, t}:
      h <> cpn(t)

def cpp(xs: List<&2, S.Pr>) -> List<&2, S.Pr>:
  match xs:
    case Nil{}:
      Nil{}
    case Con{S.Pr{a, b}, t}:
      S.Pr{a, b} <> cpp(t)

def cpw(xs: List<&2, List<&2, Nat>>) -> List<&2, List<&2, Nat>>:
  match xs:
    case Nil{}:
      Nil{}
    case Con{h, t}:
      cpn(h) <> cpw(t)

# every other element, starting with the first (odd = False) or second
def alt(-A: Data, xs: List<&2, A>, odd: Bool) -> List<&2, A>:
  match xs odd:
    case Nil{} _:
      Nil{}
    case Con{_, t} True{}:
      alt(A, t, False{})
    case Con{h, t} False{}:
      h <> alt(A, t, True{})

def psame(+d: Nat, +zs: List<&2, Nat>, +xs: List<&2, Nat>, +ys: List<&2, Nat>) -> Bool:
  match d:
    case 0n:
      same(zs, xs, ys)
    case 1n++p:
      a b = psame(p, alt(Nat, zs, False{}), cpn(xs), cpn(ys)) psame(p, alt(Nat, zs, True{}), cpn(xs), cpn(ys))
      Bool.and(a, b)

def pordered(+d: Nat, +es: List<&2, S.Pr>, +ws: List<&2, List<&2, Nat>>) -> Bool:
  match d:
    case 0n:
      ordered(es, ws)
    case 1n++p:
      a b = pordered(p, alt(S.Pr, es, False{}), cpw(ws)) pordered(p, alt(S.Pr, es, True{}), cpw(ws))
      Bool.and(a, b)

def paparts(+d: Nat, +ws: List<&2, List<&2, Nat>>, +cs: List<&2, S.Pr>) -> Bool:
  match d:
    case 0n:
      aparts(ws, cs)
    case 1n++p:
      a b = paparts(p, alt(List<&2, Nat>, ws, False{}), cpp(cs)) paparts(p, alt(List<&2, Nat>, ws, True{}), cpp(cs))
      Bool.and(a, b)

def ppermb(+xs: List<&2, Nat>, +ys: List<&2, Nat>) -> Bool:
  Bool.and(psame(6n, xs, xs, ys), psame(6n, ys, xs, ys))

def check(+n: Nat, es: List<&2, S.Pr>, cs: List<&2, S.Pr>, +ws: List<&2, List<&2, Nat>>) -> Bool:
  Bool.and(ppermb(S.joined(ws), List.range(n)),
  Bool.and(pordered(6n, es, ws),
  Bool.and(paparts(6n, ws, cs), fulls(ws))))

# Scheduler
# ---------

# A task still to place: the tasks it waits for, and the tasks it clashes with.
type Job is Data:
  Job{t: Nat, deps: List<&2, Nat>, foes: List<&2, Nat>}

type Out is Data:
  Bad{}                             # the input breaks the assumptions
  Limit{}                           # out of steps (proved impossible)
  Jam{s: List<&2, Nat>}             # stuck, with the stuck set
  Waves{ws: List<&2, List<&2, Nat>>}

def keep(b: Bool, x: Nat, xs: List<&2, Nat>) -> List<&2, Nat>:
  match b:
    case True{}:
      x <> xs
    case False{}:
      xs

def needs(es: List<&2, S.Pr>, +t: Nat) -> List<&2, Nat>:
  match es:
    case Nil{}:
      Nil{}
    case Con{S.Pr{d, u}, r}:
      keep(Nat.is_eq(t, u), d, needs(r, t))

def foes(cs: List<&2, S.Pr>, +t: Nat) -> List<&2, Nat>:
  match cs:
    case Nil{}:
      Nil{}
    case Con{S.Pr{+i, +j}, r}:
      keep(Nat.is_eq(i, t), j, keep(Nat.is_eq(j, t), i, foes(r, t)))

def jobs(ps: List<&2, Nat>, +es: List<&2, S.Pr>, +cs: List<&2, S.Pr>) -> List<&2, Job>:
  match ps:
    case Nil{}:
      Nil{}
    case Con{+t, r}:
      Job{t, needs(es, t), foes(cs, t)} <> jobs(r, es, cs)

def tasks(js: List<&2, Job>) -> List<&2, Nat>:
  match js:
    case Nil{}:
      Nil{}
    case Con{Job{t, _, _}, r}:
      t <> tasks(r)

# Some task of w is in fs.
def meets(w: List<&2, Nat>, +fs: List<&2, Nat>) -> Bool:
  match w:
    case Nil{}:
      False{}
    case Con{x, r}:
      Bool.or(S.mem(fs, x), meets(r, fs))

# Due (nothing left to wait for) and no clash with the wave so far.
def fits(deps: List<&2, Nat>, fs: List<&2, Nat>, w: List<&2, Nat>) -> Bool:
  match deps:
    case Nil{}:
      Bool.not(meets(w, fs))
    case Con{_, _}:
      False{}

# One wave, last placed first: go through the jobs in order, placing what fits.
def wave(js: List<&2, Job>, +w: List<&2, Nat>) -> List<&2, Nat>:
  match js:
    case Nil{}:
      w
    case Con{Job{t, ds, fs}, r}:
      wave(r, keep(fits(ds, fs, w), t, w))

def hold(b: Bool, j: Job, js: List<&2, Job>) -> List<&2, Job>:
  match b:
    case True{}:
      js
    case False{}:
      j <> js

# The jobs that same pass did not place, in order.
def left(js: List<&2, Job>, +w: List<&2, Nat>) -> List<&2, Job>:
  match js:
    case Nil{}:
      Nil{}
    case Con{Job{+t, +ds, +fs}, r}:
      +b = fits(ds, fs, w)
      hold(b, Job{t, ds, fs}, left(r, keep(b, t, w)))

# ds without the tasks of w.
def drop(ds: List<&2, Nat>, +w: List<&2, Nat>) -> List<&2, Nat>:
  match ds:
    case Nil{}:
      Nil{}
    case Con{+d, r}:
      keep(Bool.not(S.mem(w, d)), d, drop(r, w))

def prune(js: List<&2, Job>, +w: List<&2, Nat>) -> List<&2, Job>:
  match js:
    case Nil{}:
      Nil{}
    case Con{Job{t, ds, fs}, r}:
      Job{t, drop(ds, w), fs} <> prune(r, w)

def rev(xs: List<&2, Nat>, acc: List<&2, Nat>) -> List<&2, Nat>:
  match xs:
    case Nil{}:
      acc
    case Con{h, t}:
      rev(t, h <> acc)

def addw(w: List<&2, Nat>, o: Out) -> Out:
  match o:
    case Bad{}:
      Bad{}
    case Limit{}:
      Limit{}
    case Jam{s}:
      Jam{s}
    case Waves{ws}:
      Waves{w <> ws}

# Nothing could be placed: finished if nothing is left, stuck otherwise.
def finish(js: List<&2, Job>) -> Out:
  match js:
    case Nil{}:
      Waves{Nil{}}
    case Con{j, r}:
      Jam{tasks(j <> r)}

# w is always wave(js, []). Each round places at least one task.
def loop(fuel: Nat, w: List<&2, Nat>, js: List<&2, Job>) -> Out:
  match fuel w:
    case 0n Nil{}:
      finish(js)
    case 0n Con{_, _}:
      Limit{}
    case 1n+f Nil{}:
      finish(js)
    case 1n+f Con{+h, +t}:
      +js2 = prune(left(js, Nil{}), h <> t)
      addw(rev(h <> t, Nil{}), loop(f, wave(js2, Nil{}), js2))

def below(ps: List<&2, S.Pr>, +n: Nat) -> Bool:
  match ps:
    case Nil{}:
      True{}
    case Con{S.Pr{a, b}, r}:
      Bool.and(Bool.and(Nat.is_lt(a, n), Nat.is_lt(b, n)), below(r, n))

def start(+js: List<&2, Job>) -> Out:
  loop(List.length(&2, Job, js), wave(js, Nil{}), js)

def run(ok: Bool, es: List<&2, S.Pr>, cs: List<&2, S.Pr>, ps: List<&2, Nat>) -> Out:
  match ok:
    case False{}:
      Bad{}
    case True{}:
      start(jobs(ps, es, cs))

def good(+n: Nat, es: List<&2, S.Pr>, cs: List<&2, S.Pr>, ps: List<&2, Nat>) -> Bool:
  Bool.and(permb(ps, List.range(n)), Bool.and(below(es, n), below(cs, n)))

def schedule(n: Nat, +es: List<&2, S.Pr>, +cs: List<&2, S.Pr>, +ps: List<&2, Nat>) -> Out:
  run(good(n, es, cs, ps), es, cs, ps)
