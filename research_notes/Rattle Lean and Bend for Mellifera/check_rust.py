import json,glob,os,sys,random,itertools
sys.path.insert(0,sys.argv[1])
import mellifera_graph as m
W={'S':1,'M':2,'L':4}
def norm(p):
    import posixpath
    return posixpath.normpath(p).lower()
def ins(a,b): return a==b or b=='.' or a.startswith(b.rstrip('/')+'/')
def ov(a,b): return any(ins(p,q) or ins(q,p) for p in a for q in b)
def path_weight(tasks,waves,literal,prio):
    A={t['id']:[norm(p) for p in t['area']] for t in tasks}; D={t['id']:t.get('depends_on') or [] for t in tasks}; E={t['id']:W[t['effort']] for t in tasks}
    wave={i:n for n,w in enumerate(waves) for i in w}
    L={}
    for n,w in enumerate(waves):
        for i in w:
            due=max([wave[d]+1 for d in D[i]],default=0)
            pre=list(D[i])
            for k in range(due,n):
                for j in waves[k]:
                    if ov(A[i],A[j]) and (literal or prio[j]<prio[i]): pre.append(j)
            L[i]=E[i]+max([L[p] for p in pre],default=0)
    return max(L.values()),E
root=sys.argv[2]
for f in sorted(glob.glob(root+'/internal/graph/testdata/corpus/*.json')):
    n=os.path.basename(f)
    g=root+'/internal/render/testdata/corpus/'+n
    if n.startswith('invalid') or not os.path.exists(g): continue
    P=json.load(open(f)); G=json.load(open(g))
    pr={t['id']:t['priority'] for t in G['tasks']}
    lit,E=path_weight(P['tasks'],G['waves'],True,pr); code,_=path_weight(P['tasks'],G['waves'],False,pr)
    got=sum(E[i] for i in G['critical_path'])
    print(f"{n:45} golden={got} code-model={code} literal-spec={lit}", "<<<" if lit!=got else "")
import subprocess
BIN=sys.argv[3]
def solve(req):
    return json.loads(subprocess.run([BIN],input=json.dumps(req).encode(),capture_output=True,check=True).stdout)
def _old(req):
    r=m.handle(json.dumps(req).encode()); 
    return r
rnd=random.Random(7); N=5000; diff=0; bad=0
areas=['a','a/b','b','b/c','c','.','A/b/c']
for t in range(N):
    n=rnd.randint(1,7); ids=[f'T{i}' for i in range(n)]
    perm=ids[:]; rnd.shuffle(perm); ts=[]
    for k,i in enumerate(perm):
        ts.append(dict(id=i,depends_on=[j for j in perm[:k] if rnd.random()<.25],milestone=rnd.choice(['M1','M2']),effort=rnd.choice('SML'),area=rnd.sample(areas,rnd.randint(1,2))))
    ts.sort(key=lambda x:x['id'])
    R=solve(dict(protocol=1,operation='analyze',milestones=['M1','M2'],tasks=ts))
    if t==0: print(type(R), str(R)[:200])
    if isinstance(R,tuple): R=R[0]
    r=R['result']; pr={x['id']:x['priority'] for x in r['tasks']}; T={x['id']:x for x in ts}; fi={x['id']:k for k,x in enumerate(ts)}
    # order oracle: lexicographically least topological order
    left=set(T); o=[]
    while left:
        c=min((i for i in left if not set(T[i]['depends_on'])&left),key=fi.get); o.append(c); left.remove(c)
    ch={i:[x['id'] for x in ts if i in x['depends_on']] for i in T}
    def desc(i):
        s=set(); st=list(ch[i])
        while st:
            c=st.pop()
            if c not in s: s.add(c); st+=ch[c]
        return s
    def chain(i): return W[T[i]['effort']]+max([chain(c) for c in ch[i]],default=0)
    ds={i:desc(i) for i in T}
    key=lambda i:(min(T[j]['milestone'] for j in ds[i]|{i}),-chain(i),-len(ds[i]),fi[i])
    rk=sorted(T,key=key)
    ok=r['order']==o and [i for i in sorted(pr,key=pr.get)]==rk and all(set(x['leads_to'])==ds[x['id']] and x['leads_to']==[j for j in o if j in ds[x['id']]] and x['blocks']==ch[x['id']] for x in r['tasks'])
    A={i:[norm(p) for p in T[i]['area']] for i in T}
    wv=[];done=set()
    while len(done)<n:
        w=[]
        for i in rk:
            if i not in done and set(T[i]['depends_on'])<=done and not any(ov(A[i],A[j]) for j in w): w.append(i)
        wv.append(w); done|=set(w)
    ok=ok and wv==r['waves']
    got=sum(W[T[i]['effort']] for i in r['critical_path'])
    code,_=path_weight(ts,r['waves'],False,pr); lit,_=path_weight(ts,r['waves'],True,pr)
    ok=ok and got==code
    bad+=not ok; diff+= lit!=got
print('plans',N,'oracle failures',bad,'critical path weight below literal spec',diff)
# evaluate + cycle oracles
be=0;nv=0;cy=0;bc=0
for t in range(4000):
    n=rnd.randint(1,7); ids=[f'T{i}' for i in range(n)]; cyc=rnd.random()<.35
    perm=ids[:]; rnd.shuffle(perm); ts=[]
    for k,i in enumerate(perm):
        ts.append(dict(id=i,depends_on=[j for j in (ids if cyc else perm[:k]) if rnd.random()<.25],milestone=rnd.choice(['M1','M2']),effort=rnd.choice('SML'),area=rnd.sample(areas,rnd.randint(1,2))))
    ts.sort(key=lambda x:x['id']); Tm={x['id']:x for x in ts}
    st={i:s for i in ids if (s:=rnd.choice(['running','passed','failed',None,None,'passed']))}
    r=solve(dict(protocol=1,operation='evaluate',milestones=['M1','M2'],tasks=ts,statuses=st))
    left=set(ids)
    while (z:=[i for i in left if not set(Tm[i]['depends_on'])&left]): left-=set(z)
    if left:
        cy+=1
        if r.get('error',{}).get('code')!='cycle': bc+=1; continue
        loop=r['error']['message'][7:].split(' (')[0].split(' → ')
        if not(loop[0]==loop[-1] and len(set(loop[:-1]))==len(loop)-1 and all(b in Tm[a]['depends_on'] for a,b in zip(loop,loop[1:]))): bc+=1
        continue
    nv+=1; r=r['result']; A={i:[norm(p) for p in Tm[i]['area']] for i in ids}
    an=solve(dict(protocol=1,operation='analyze',milestones=['M1','M2'],tasks=ts))['result']; o=an['order']
    up={}
    for i in o:
        up[i]=set()
        for d in Tm[i]['depends_on']: up[i]|={d}|up[d]
    skip=[i for i in o if i not in st and any(st.get(u)=='failed' for u in up[i])]
    busy=[A[i] for i in ids if st.get(i)=='running']; run=[]
    for i in r['ranked']:
        if i in st or i in skip or any(st.get(d)!='passed' for d in Tm[i]['depends_on']) or any(ov(A[i],b) for b in busy): continue
        run.append(i); busy.append(A[i])
    ab={i:min((u for u in up[i] if st.get(u)=='failed'),key=o.index) for i in skip}
    if (r['run'],r['skip'],r['failed_above'],r['done'])!=(run,skip,ab,not run and 'running' not in st.values()): be+=1
print('evaluate acyclic',nv,'bad',be,'cyclic',cy,'bad',bc)
