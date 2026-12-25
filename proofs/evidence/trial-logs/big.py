"""Rattle, Lean, Bend and the shipped Rust worker on the same plans. Correctness only; parallel."""
import sys,json,random,subprocess,concurrent.futures as cf
W='/Users/elibelilty/Projects/go-harnesstool/.worktrees'; sys.path.insert(0,W+'/shared'); import gen
B='/private/tmp/mellifera-dag.KSmqjB/ret-bin/.mellifera.G9AE8Nv9/mellifera-graph'
T={'lean':[W+'/lean/proofs/lean/run.sh'],'bend':['bash',W+'/bend/proofs/bend/run.sh'],'rattle':['bash',W+'/rattle/proofs/rattle/run.sh']}
T['lean']=['bash']+T['lean']
def run(c,i): return subprocess.run(c,input=i,capture_output=True,text=True,timeout=120).stdout
def ov(x,y): return any(p==q or p.startswith(q+'/') or q.startswith(p+'/') for p in x for q in y)
def one(a):
    seed,big,only=a; r=random.Random(seed)
    if big: n=r.choice([50,100,200,400,800,1200]); k=r.choice([3,10,50,400]); paths=[f'd{i}' for i in range(k)]
    else: n=r.randint(1,14); paths=['a','a/b','a/b/c','d','d/e','f']
    E,_,_=gen.rnd(r,n); A=[r.sample(paths,r.randint(1,2)) for _ in range(n)]; dep=[set() for _ in range(n)]
    for d,t in E: dep[t].add(d)
    tasks=[dict(id=f't{i}',depends_on=[f't{d}' for d in sorted(dep[i])],milestone=r.choice(['M1','M2']),effort=r.choice('SML'),area=A[i]) for i in range(n)]
    res=json.loads(run([B],json.dumps(dict(protocol=1,operation='analyze',milestones=['M1','M2'],tasks=tasks))))['result']
    P=[int(t['id'][1:]) for t in sorted(res['tasks'],key=lambda t:t['priority'])]; V=[[int(x[1:]) for x in w] for w in res['waves']]
    C=[(i,j) for i in range(n) for j in range(i) if ov(A[i],A[j])]; M=gen.mutate(r,n,V); bad=[]
    if gen.sched(n,E,C,P)!=V: bad.append('reference')
    mv='valid' if gen.valid(n,E,C,M) else 'invalid'
    for t in only:
        o=[[int(x) for x in l.split()] for l in run(T[t],gen.sin(n,E,C,P)).splitlines()]
        if o!=V: bad.append(t+':waves')
        if run(T[t],gen.cin(n,E,C,V)).strip()!='valid': bad.append(t+':check')
        if run(T[t],gen.cin(n,E,C,M)).strip()!=mv: bad.append(t+':mutant')
    return n,len(C),bad
def go(name,jobs):
    import collections
    with cf.ThreadPoolExecutor(6) as x: R=list(x.map(one,jobs))
    print(name,len(R),'plans; tasks',min(a for a,_,_ in R),'-',max(a for a,_,_ in R),'; max clash pairs',max(b for _,b,_ in R),'; failures',dict(collections.Counter(f for *_,b in R for f in b)),flush=True)
if __name__=='__main__':
    if sys.argv[1]=='small': go('small',[(5000+i,False,['rattle']) for i in range(1500)])
    else: go('big',[(9000+i,True,list(T)) for i in range(100)])
