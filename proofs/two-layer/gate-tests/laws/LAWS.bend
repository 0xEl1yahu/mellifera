# A toy law, only for testing the gate: the agent's `zero` always gives 0.
import Base
import ./SPEC.bend as S
import ./CODE.bend as C

law always:
  for x: Nat
  S.IsZero(C.zero(x))
