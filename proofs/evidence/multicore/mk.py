import sys
src,out,depth,clone=sys.argv[1],sys.argv[2],sys.argv[3],sys.argv[4]=='clone'
s=open(src+'/code.bend').read()
a=s.index('def check(n: Nat'); b=s.index('# Scheduler\n')
cl=(lambda f,x:f'{f}({x})') if clone else (lambda f,x:x)
new='''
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
      a b = psame(p, alt(Nat, zs, False{}), CN(xs), CN(ys)) psame(p, alt(Nat, zs, True{}), CN(xs), CN(ys))
      Bool.and(a, b)

def pordered(+d: Nat, +es: List<&2, S.Pr>, +ws: List<&2, List<&2, Nat>>) -> Bool:
  match d:
    case 0n:
      ordered(es, ws)
    case 1n++p:
      a b = pordered(p, alt(S.Pr, es, False{}), CW(ws)) pordered(p, alt(S.Pr, es, True{}), CW(ws))
      Bool.and(a, b)

def paparts(+d: Nat, +ws: List<&2, List<&2, Nat>>, +cs: List<&2, S.Pr>) -> Bool:
  match d:
    case 0n:
      aparts(ws, cs)
    case 1n++p:
      a b = paparts(p, alt(List<&2, Nat>, ws, False{}), CP(cs)) paparts(p, alt(List<&2, Nat>, ws, True{}), CP(cs))
      Bool.and(a, b)

def ppermb(+xs: List<&2, Nat>, +ys: List<&2, Nat>) -> Bool:
  Bool.and(psame(DEPTH, xs, xs, ys), psame(DEPTH, ys, xs, ys))

def check(+n: Nat, es: List<&2, S.Pr>, cs: List<&2, S.Pr>, +ws: List<&2, List<&2, Nat>>) -> Bool:
  Bool.and(ppermb(S.joined(ws), List.range(n)),
  Bool.and(pordered(DEPTH, es, ws),
  Bool.and(paparts(DEPTH, ws, cs), fulls(ws))))

'''
for k,f in(('CN','cpn'),('CW','cpw'),('CP','cpp')): new=new.replace(k+'(',(f if clone else '')+'(')
open(out+'/code.bend','w').write(s[:a]+new.replace('DEPTH',depth+'n')+s[b:])
