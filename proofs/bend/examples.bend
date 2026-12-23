# Small concrete checks that the definitions in spec.bend, and the program's
# functions, mean what they should. Each is settled by computing.
import Base
import ./spec.bend as S
import ./code.bend as K

def ab() -> List<&2, S.Pr>:
  [S.Pr{0n, 1n}]

def no() -> List<&2, S.Pr>:
  Nil{}

def ex_range() -> {List.range(3n) == [0n, 1n, 2n] : List<&2, Nat>}:
  {==}

def ex_count() -> {S.count([4n, 2n, 4n], 4n) == 2n : Nat}:
  {==}

def ex_mem() -> {S.mem([4n, 2n], 2n) == True{} : Bool}:
  {==}

def ex_not_mem() -> {S.mem([4n, 2n], 3n) == False{} : Bool}:
  {==}

# Pairs are ordered.
def ex_pair() -> {S.memp([S.Pr{5n, 6n}, S.Pr{0n, 1n}], 0n, 1n) == True{} : Bool}:
  {==}

def ex_pair_flip() -> {S.memp([S.Pr{5n, 6n}, S.Pr{0n, 1n}], 1n, 0n) == False{} : Bool}:
  {==}

def ex_nth() -> {S.nth([[0n], [1n, 2n]], 1n) == [1n, 2n] : List<&2, Nat>}:
  {==}

def ex_nth_past() -> {S.nth([[0n], [1n, 2n]], 2n) == Nil{} : List<&2, Nat>}:
  {==}

# V2 holds of [[0], [1]] for the pair (0, 1), with a = 0 and b = 1.
def ex_order() -> Exists(Nat, a => Exists(Nat, b => S.Lt(a, b) & (S.In(0n, S.nth([[0n], [1n]], a)) & S.In(1n, S.nth([[0n], [1n]], b))))):
  (0n, (1n, ({==}, ({==}, {==}))))

# An empty wave is not Valid.
def ex_empty_wave(v: S.Valid(1n, no(), no(), [[0n], Nil{}])) -> Empty:
  (_, (_, (_, v4))) = v
  v4(1n, {==}, {==})

# Two clashing tasks in one wave are not Valid, whichever way C lists them.
def disc(n: Nat) -> Type:
  match n:
    case 0n:
      Unit
    case 1n+_:
      Empty

def zero_one(e: {0n == 1n : Nat}) -> Empty:
  %e : disc(_)
  Unit{}

def ex_clash(v: S.Valid(2n, no(), [S.Pr{1n, 0n}], [[0n, 1n]])) -> Empty:
  (_, (_, (v3, _))) = v
  v3(0n, 0n, 1n, {==}, {==}, e => zero_one(e), Inr{{==}})

# A cycle of two is stuck, and the scheduler says so and names it.
def ex_jam() -> {K.schedule(2n, [S.Pr{0n, 1n}, S.Pr{1n, 0n}], no(), [0n, 1n]) == K.Jam{[0n, 1n]} : K.Out}:
  {==}

def ex_schedule() -> {K.schedule(3n, ab(), [S.Pr{0n, 2n}], [2n, 0n, 1n]) == K.Waves{[[2n], [0n], [1n]]} : K.Out}:
  {==}

def ex_schedule_wide() -> {K.schedule(3n, ab(), no(), [2n, 1n, 0n]) == K.Waves{[[2n, 0n], [1n]]} : K.Out}:
  {==}

def ex_bad() -> {K.schedule(2n, ab(), no(), [0n, 0n]) == K.Bad{} : K.Out}:
  {==}

def ex_check() -> {K.check(3n, ab(), [S.Pr{0n, 2n}], [[2n], [0n], [1n]]) == True{} : Bool}:
  {==}

def ex_check_order() -> {K.check(2n, ab(), no(), [[0n, 1n]]) == False{} : Bool}:
  {==}

def ex_check_missing() -> {K.check(2n, no(), no(), [[0n]]) == False{} : Bool}:
  {==}

def ex_self_clash() -> {K.check(1n, no(), [S.Pr{0n, 0n}], [[0n]]) == True{} : Bool}:
  {==}
