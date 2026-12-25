# The program. Reading and printing here are not proved; the decisions come
# from K.check and K.schedule, the functions proof.bend is about.
import Base
import ./spec.bend as S
import ./code.bend as K

type Num is Data:
  Num{on: Bool, val: Nat}

def flush(n: Num, r: List<&2, Nat>) -> List<&2, Nat>:
  match n:
    case Num{True{}, v}:
      v <> r
    case Num{False{}, _}:
      r

# True if the text holds only digits and white space.
def clean(bs: List<&2, U32>) -> Bool:
  match bs:
    case Nil{}:
      True{}
    case Con{+b, t}:
      Bool.and(Bool.or(U32.is_lt((b - 48 : U32), 10), Bool.or(U32.is_lt((b - 9 : U32), 5), U32.is_eq(b, 32))), clean(t))

# The decimal numbers in the text, last first; white space separates them.
def nums.step(digit: Bool, d: Nat, n: Num, r: List<&2, Nat>) -> Num & List<&2, Nat>:
  match digit n:
    case True{} Num{_, v}:
      (Num{True{}, Nat.add(Nat.mul(v, 10n), d)}, r)
    case False{} n:
      (Num{False{}, 0n}, flush(n, r))

def nums(bs: List<&2, U32>, st: Num & List<&2, Nat>) -> List<&2, Nat>:
  match bs:
    case Nil{}:
      (n, r) = st
      flush(n, r)
    case Con{+b, t}:
      (n, r) = st
      +d = (b - 48 : U32)
      nums(t, nums.step(U32.is_lt(d, 10), U32.to_nat(d), n, r))

# Each reader takes what it needs from the front and returns the rest.
def front(-A: Data, x: A, got: List<&2, A> & List<&2, Nat>) -> List<&2, A> & List<&2, Nat>:
  (xs, rest) = got
  (x <> xs, rest)

def pairs(k: Nat, xs: List<&2, Nat>) -> List<&2, S.Pr> & List<&2, Nat>:
  match k xs:
    case 1n+p Con{a, Con{b, r}}:
      front(S.Pr, S.Pr{a, b}, pairs(p, r))
    case _ xs:
      (Nil{}, xs)

def take(k: Nat, xs: List<&2, Nat>) -> List<&2, Nat> & List<&2, Nat>:
  match k xs:
    case 1n+p Con{a, r}:
      front(Nat, a, take(p, r))
    case _ xs:
      (Nil{}, xs)

def waves(k: Nat, xs: List<&2, Nat>) -> List<&2, List<&2, Nat>>:
  match k xs:
    case 1n+p Con{+len, +r}:
      Pair.fst(List<&2, Nat>, List<&2, Nat>, take(len, r)) <>
        waves(p, List.drop(&2, Nat, r, len))
    case _ _:
      Nil{}

def line(w: List<&2, Nat>) -> String:
  match w:
    case Nil{}:
      ""
    case Con{x, Nil{}}:
      Nat.show(x)
    case Con{x, t}:
      Nat.show(x) ++ " " ++ line(t)

def lines(ws: List<&2, List<&2, Nat>>) -> String:
  match ws:
    case Nil{}:
      ""
    case Con{w, r}:
      line(w) ++ "\n" ++ lines(r)

def show(o: K.Out) -> String:
  match o:
    case K.Bad{}:
      "bad\n"
    case K.Limit{}:
      "limit\n"
    case K.Jam{_}:
      "stuck\n"
    case K.Waves{ws}:
      lines(ws)

def ask(sched: Bool, n: Nat, k: Nat, es: List<&2, S.Pr>, got: List<&2, S.Pr> & List<&2, Nat>) -> String:
  match sched:
    case True{}:
      (cs, r) = got
      show(K.schedule(n, es, cs, r))
    case False{}:
      (cs, r) = got
      Bool.pick(String, K.check(n, es, cs, waves(k, r)), "valid\n", "invalid\n")

def split(sched: Bool, n: Nat, c: Nat, k: Nat, got: List<&2, S.Pr> & List<&2, Nat>) -> String:
  (es, r) = got
  ask(sched, n, k, es, pairs(c, r))

# True if xs is exactly `left` numbers, then k waves, each a length and that many numbers.
def fits(k: Nat, left: Nat, xs: List<&2, Nat>) -> Bool:
  match k left xs:
    case k 1n+l Con{_, t}:
      fits(k, l, t)
    case 1n+p 0n Con{len, t}:
      fits(p, len, t)
    case 0n 0n Nil{}:
      True{}
    case _ _ _:
      False{}

def exact(xs: List<&2, Nat>) -> Bool:
  match xs:
    case Con{0n, Con{_, Con{m, Con{c, Con{k, r}}}}}:
      fits(k, Nat.mul(Nat.add(m, c), 2n), r)
    case Con{1n, Con{n, Con{m, Con{c, r}}}}:
      fits(0n, Nat.add(n, Nat.mul(Nat.add(m, c), 2n)), r)
    case _:
      False{}

def answer(xs: List<&2, Nat>) -> String:
  match xs:
    case Con{0n, Con{n, Con{m, Con{c, Con{k, r}}}}}:
      split(False{}, n, c, k, pairs(m, r))
    case Con{1n, Con{n, Con{m, Con{c, r}}}}:
      split(True{}, n, c, 0n, pairs(m, r))
    case _:
      "bad\n"

def judge(ok: Bool, xs: List<&2, Nat>) -> String:
  match ok:
    case True{}:
      answer(xs)
    case False{}:
      "bad\n"

def guard(ok: Bool, +xs: List<&2, Nat>) -> String:
  match ok:
    case True{}:
      judge(exact(xs), xs)
    case False{}:
      "bad\n"

def reply(got: File & Result<&1, &1, U32 & String, List<&2, U32>>) -> IO(Unit):
  (_, res) = got
  do IO<Unit>:
    +bs : List<&2, U32> <- IO.pass(List<&2, U32>, res)
    IO.write(guard(clean(bs), List.reverse(&2, Nat, nums(bs, (Num{False{}, 0n}, Nil{})))))

def main() -> IO(Unit):
  do IO<Unit>:
    file : File <- IO.try(File, File.open("/dev/stdin", "r"))
    got : File & Result<&1, &1, U32 & String, List<&2, U32>> <- File.read_bytes(file, 67108864)
    reply(got)
