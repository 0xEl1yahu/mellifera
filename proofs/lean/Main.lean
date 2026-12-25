import Waves
/-! Reading and printing. Not proved. -/

/-- Digits and white space only: anything else is refused, never skipped. -/
def numbers (b : ByteArray) : Except String (Array Nat) := do
  let mut out := #[]
  let mut cur := 0
  let mut inside := false
  for c in b do
    if 48 ≤ c && c ≤ 57 then
      cur := cur * 10 + (c.toNat - 48); inside := true
    else if c == 32 || (9 ≤ c && c ≤ 13) then
      if inside then
        out := out.push cur; cur := 0; inside := false
    else throw "not a number"
  if inside then out := out.push cur
  return out

abbrev Reader := StateT Nat (ReaderT (Array Nat) (Except String))

def next : Reader Nat := do
  let i ← get
  let some v := (← read)[i]? | throw "input ended early"
  set (i + 1)
  return v

def many (k : Nat) (one : Reader α) : Reader (List α) := do
  let mut out := #[]
  for _ in [0:k] do out := out.push (← one)
  return out.toList

def pair : Reader (Nat × Nat) := return (← next, ← next)

/-- Nothing may be left over. -/
def finish : Reader Unit := do
  if (← get) ≠ (← read).size then throw "input too long"

def answer : Reader String := do
  let mode ← next
  let n ← next
  let m ← next
  let c ← next
  if mode = 0 then
    let k ← next
    let E ← many m pair
    let C ← many c pair
    let W ← many k do many (← next) next
    finish
    return if check n E C W then "valid\n" else "invalid\n"
  else if mode = 1 then
    let E ← many m pair
    let C ← many c pair
    let P ← many n next
    finish
    return match schedule n E C P with
    | .bad => "bad\n"
    | .stuck => "stuck\n"
    | .waves W => String.join (W.map fun w => " ".intercalate (w.map toString) ++ "\n")
  else throw "first number must be 0 or 1"

partial def readAll (h : IO.FS.Stream) (b : ByteArray) : IO ByteArray := do
  let c ← h.read 65536
  if c.isEmpty then return b else readAll h (b ++ c)

def main : IO UInt32 := do
  let b ← readAll (← IO.getStdin) .empty
  match numbers b >>= (answer.run' 0).run with
  | .ok s => IO.print s; return 0
  | .error e => IO.eprintln e; return 1
