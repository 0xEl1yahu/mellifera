# Runs F2's executable definitions on many questions, for spec_test.py. Decides nothing.
import Base
import ./SPEC.bend as S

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

def verdict(kind: Nat, +n: Nat, +es: List<&2, S.Pr>, +xs: List<&2, Nat>) -> Bool:
  match kind:
    case 0n:
      S.order(n, es, xs)
    case _:
      S.loop(es, xs)

def last(out: String, kind: Nat, n: Nat, es: List<&2, S.Pr>, got: List<&2, Nat> & List<&2, Nat>) -> String & List<&2, Nat>:
  (xs, rest) = got
  (Bool.pick(String, verdict(kind, n, es, xs), "1", "0") ++ out, rest)

def third(out: String, kind: Nat, n: Nat, es: List<&2, S.Pr>, r: List<&2, Nat>) -> String & List<&2, Nat>:
  match r:
    case Con{k, t}:
      last(out, kind, n, es, take(k, t))
    case Nil{}:
      (out, Nil{})

def second(out: String, kind: Nat, n: Nat, got: List<&2, S.Pr> & List<&2, Nat>) -> String & List<&2, Nat>:
  (es, r) = got
  third(out, kind, n, es, r)

def first(st: String & List<&2, Nat>) -> String & List<&2, Nat>:
  (out, xs) = st
  match xs:
    case Con{kind, Con{n, Con{m, r}}}:
      second(out, kind, n, pairs(m, r))
    case _:
      (out, Nil{})

# Answers come out last first.
def run(q: Nat, st: String & List<&2, Nat>) -> String:
  match q:
    case 0n:
      Pair.fst(String, List<&2, Nat>, st)
    case 1n+p:
      run(p, first(st))

def answer(xs: List<&2, Nat>) -> String:
  match xs:
    case Con{q, r}:
      run(q, ("", r))
    case Nil{}:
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
