# Asks whether many pairs of areas conflict. Decides nothing.
import Base
import ./SPEC.bend as S
import ./CODE.bend as C

type Num is Data:
  Num{on: Bool, val: Nat}

def flush(n: Num, r: List<&2, Nat>) -> List<&2, Nat>:
  match n:
    case Num{True{}, v}:
      v <> r
    case Num{False{}, _}:
      r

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

def pairs(k: Nat, xs: List<&2, Nat>) -> List<&2, S.Low> & List<&2, Nat>:
  match k xs:
    case 1n+p Con{a, Con{b, r}}:
      front(S.Low, S.Low{a, b}, pairs(p, r))
    case _ xs:
      (Nil{}, xs)

def take(k: Nat, xs: List<&2, Nat>) -> List<&2, Nat> & List<&2, Nat>:
  match k xs:
    case 1n+p Con{a, r}:
      front(Nat, a, take(p, r))
    case _ xs:
      (Nil{}, xs)

type Two is Data:
  Two{xs: List<&2, List<&2, Nat>>, rest: List<&2, Nat>}

def keep(p: List<&2, Nat>, t: Two) -> Two:
  match t:
    case Two{xs, rest}:
      Two{p <> xs, rest}

# k paths, each a length and that many codes.
def area(k: Nat, xs: List<&2, Nat>) -> Two:
  match k xs:
    case 1n+p Con{+len, +r}:
      keep(Pair.fst(List<&2, Nat>, List<&2, Nat>, take(len, r)), area(p, List.drop(&2, Nat, r, len)))
    case _ xs:
      Two{Nil{}, xs}

def second(+tb: List<&2, S.Low>, +sp: List<&2, Nat>, out: String, +xs: List<&2, List<&2, Nat>>, t: Two) -> String & List<&2, Nat>:
  match t:
    case Two{+ys, rest}:
      (Bool.pick(String, C.clash(tb, sp, xs, ys), "1\n", "0\n") ++ out, rest)

def middle(+tb: List<&2, S.Low>, +sp: List<&2, Nat>, out: String, t: Two) -> String & List<&2, Nat>:
  match t:
    case Two{xs, Con{k, r}}:
      second(tb, sp, out, xs, area(k, r))
    case _:
      (out, Nil{})

def one(+tb: List<&2, S.Low>, +sp: List<&2, Nat>, st: String & List<&2, Nat>) -> String & List<&2, Nat>:
  (out, xs) = st
  match xs:
    case Con{k, r}:
      middle(tb, sp, out, area(k, r))
    case Nil{}:
      (out, Nil{})

def run(q: Nat, +tb: List<&2, S.Low>, +sp: List<&2, Nat>, st: String & List<&2, Nat>) -> String:
  match q:
    case 0n:
      Pair.fst(String, List<&2, Nat>, st)
    case 1n+p:
      run(p, tb, sp, one(tb, sp, st))

def begun(q: Nat, tb: List<&2, S.Low>, got: List<&2, Nat> & List<&2, Nat>) -> String:
  (sp, r) = got
  run(q, tb, sp, ("", r))

def begin(q: Nat, got: List<&2, S.Low> & List<&2, Nat>) -> String:
  (tb, r) = got
  match r:
    case Con{k, t}:
      begun(q, tb, take(k, t))
    case Nil{}:
      ""

def answer(xs: List<&2, Nat>) -> String:
  match xs:
    case Con{q, Con{m, r}}:
      begin(q, pairs(m, r))
    case _:
      ""

def reply(got: File & Result<&1, &1, U32 & String, List<&2, U32>>) -> IO(Unit):
  (_, res) = got
  do IO<Unit>:
    bs : List<&2, U32> <- IO.pass(List<&2, U32>, res)
    IO.write(answer(List.reverse(&2, Nat, nums(bs, (Num{False{}, 0n}, Nil{})))))

def main() -> IO(Unit):
  do IO<Unit>:
    file : File <- IO.try(File, File.open("/dev/stdin", "r"))
    got : File & Result<&1, &1, U32 & String, List<&2, U32>> <- File.read_bytes(file, 67108864)
    reply(got)
