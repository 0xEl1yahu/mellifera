"""Shared cases. The scheduler and checker here are independent of all three tools."""
import random,sys,os,json,subprocess
def sched(n,E,C,P):
    cl={frozenset(x) for x in C if x[0]!=x[1]}; dep=[set() for _ in range(n)]
    for d,t in E: dep[t].add(d)
    done=set(); W=[]
    while len(done)<n:
        due=[t for t in P if t not in done and dep[t]<=done]
        if not due: return None
        w=[]
        for t in due:
            if not any(frozenset((t,x)) in cl for x in w): w.append(t)
        W.append(w); done|=set(w)
    return W
def valid(n,E,C,W):
    f=[x for w in W for x in w]
    if sorted(f)!=list(range(n)) or any(not w for w in W): return False
    at={x:k for k,w in enumerate(W) for x in w}
    if any(d not in at or t not in at or at[d]>=at[t] for d,t in E): return False
    cl={frozenset(x) for x in C if x[0]!=x[1]}
    return not any(frozenset((a,b)) in cl for w in W for a in w for b in w if a!=b)
def j(*a): return ' '.join(str(x) for x in a)
def pairs(L): return [j(a,b) for a,b in L]
def cin(n,E,C,W): return '\n'.join([j(0,n,len(E),len(C),len(W))]+pairs(E)+pairs(C)+[j(len(w),*w) for w in W])+'\n'
def sin(n,E,C,P): return '\n'.join([j(1,n,len(E),len(C))]+pairs(E)+pairs(C)+[j(*P)])+'\n'
def rnd(r,n,cyc=False):
    p=list(range(n)); r.shuffle(p); E=[]; C=[]
    for i in range(n):
        for _ in range(r.randint(0,3)):
            if i: E.append((p[r.randrange(i)],p[i]))
        if n>1 and r.random()<.6: C.append((r.randrange(n),r.randrange(n)))
    if cyc and n>1:
        a,b=sorted(r.sample(range(n),2)); E+=[(p[a],p[b]),(p[b],p[a])]
    if cyc and n==1: E.append((0,0))
    r.shuffle(E); P=list(range(n)); r.shuffle(P); return E,C,P
def mutate(r,n,W):
    W=[list(w) for w in W]; k=r.randrange(6); i=r.randrange(len(W))
    if k==0: W[i].append(r.randrange(n))
    elif k==1: W[i].pop(r.randrange(len(W[i])))
    elif k==2: W.insert(i,[])
    elif k==3 and len(W)>1:
        q=r.randrange(len(W)); W[i],W[q]=W[q],W[i]
    elif k==4 and len(W)>1:
        a=W.pop(i); W[i%len(W)]+=a
    else: W[i][0]=n+r.randrange(3)
    return W
def main(out,seed,count):
    r=random.Random(seed); os.makedirs(out,exist_ok=True); k=0; tally={}
    def put(tag,i,o):
        nonlocal k; b=f'{out}/{k:04d}-{tag}'; open(b+'.in','w').write(i); open(b+'.out','w').write(o+'\n'); k+=1; tally[tag]=tally.get(tag,0)+1
    def both(n,E,C,P):
        W=sched(n,E,C,P)
        put('schedule' if W is not None else 'stuck',sin(n,E,C,P),'stuck' if W is None else '\n'.join(j(*w) for w in W))
        if W:
            put('check-valid',cin(n,E,C,W),'valid')
            M=mutate(r,n,W); put('check-mutant',cin(n,E,C,M),'valid' if valid(n,E,C,M) else 'invalid')
    put('check-empty',cin(0,[],[],[]),'valid'); put('check-empty-wave',cin(0,[],[],[[]]),'invalid'); put('schedule-empty',sin(0,[],[],[]),'')
    put('check-self-clash',cin(1,[],[(0,0)],[[0]]),'valid'); put('check-self-dep',cin(1,[(0,0)],[],[[0]]),'invalid')
    put('check-dup-edge',cin(2,[(0,1),(0,1)],[(1,0),(0,1)],[[0],[1]]),'valid')
    for _ in range(count):
        n=r.choice([1,2,3,4,5,6,7,8,12,20,40]); E,C,P=rnd(r,n,r.random()<.2); both(n,E,C,P)
    for n in (100,300): both(n,*rnd(r,n))
    n=1200; both(n,[(i,i+1) for i in range(n-1)],[],list(range(n)))
    print(k,tally)
if __name__=='__main__': main(sys.argv[1],int(sys.argv[2]),int(sys.argv[3]))
