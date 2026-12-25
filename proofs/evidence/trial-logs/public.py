"""Public datasets -> plans -> shipped Rust worker and the three proved programs. usage: public.py taskbench|worfbench|wf|psplib"""
import sys,json,re,glob,zipfile,collections as c,concurrent.futures as cf,time
W='/Users/elibelilty/Projects/go-harnesstool/.worktrees'; sys.path.insert(0,W+'/results'); from big import gen,run,B,T
if len(sys.argv)>2: # sandboxed: Lean and Bend only, input on stdin
    T.clear(); T.update(lean=['bash',W+'/shared/sandbox.sh','run','lean'],bend=['bash',W+'/shared/sandbox.sh','run','bend','+RTS','--threads','1','-RTS'])
D=W+'/datasets'; skipped=c.Counter()
def taskbench():
    for x in('huggingface','multimedia','dailylifeapis'):
        for l in open(f'{D}/taskbench/{x}.json'):
            r=json.loads(l); names=[t['task'] for t in r['task_nodes']]
            if len(set(names))<len(names): skipped['repeated step name']+=1; continue
            at={k:i for i,k in enumerate(names)}
            if any(e[k] not in at for e in r['task_links'] for k in('source','target')): skipped['link to unknown step']+=1; continue
            yield len(names),[(at[e['source']],at[e['target']]) for e in r['task_links']],[[] for _ in names]
def worfbench():
    for f in glob.glob(D+'/worfbench/*.json'):
        for r in json.load(open(f)):
            t=r['conversations'][-1]['content']; h,_,e=t.rpartition('Edge'); ids=[int(x) for x in re.findall(r'^\s*(\d+)\s*[:.]',h,re.M)]; at={k:i for i,k in enumerate(ids)}
            es=re.findall(r'\(\s*(\w+)\s*,\s*(\w+)\s*\)',e)
            if not ids or len(at)<len(ids) or any(x not in('START','END') and not(x.isdigit() and int(x) in at) for p in es for x in p): skipped['unclear graph']+=1; continue
            yield len(ids),[(at[int(a)],at[int(b)]) for a,b in es if a.isdigit() and b.isdigit()],[[] for _ in ids]
def wf():
    for f in glob.glob(D+'/wf/r/**/*.json',recursive=True):
        j=json.load(open(f)); s=j['workflow'].get('specification') or j['workflow']; ts=s['tasks']; at={t.get('id',t['name']):i for i,t in enumerate(ts)}
        if len(at)<len(ts): skipped['repeated task id']+=1; continue
        E={(at[p],i) for i,t in enumerate(ts) for p in t.get('parents',[]) if p in at}|{(i,at[q]) for i,t in enumerate(ts) for q in t.get('children',[]) if q in at}
        yield len(ts),sorted(E),[sorted(set(t.get('outputFiles') or [])) for t in ts]
def psplib():
    for z in glob.glob(D+'/psplib/*.zip'):
        for m in zipfile.ZipFile(z).infolist():
            if not m.filename.endswith('.sm'): continue
            L=zipfile.ZipFile(z).read(m).decode('latin1').splitlines(); g=lambda k:next(i for i,l in enumerate(L) if l.startswith(k))
            E=[];n=0
            for l in L[g('PRECEDENCE')+2:]:
                if l.startswith('*'): break
                v=list(map(int,l.split())); n+=1; E+=[(v[0]-1,s-1) for s in v[3:]]
            q=[list(map(int,l.split()))[3:] for l in L[g('REQUESTS')+3:g('REQUESTS')+3+n]]; cap=list(map(int,L[g('RESOURCEAV')+2].split()))
            A=[[] for _ in range(n)]
            for i in range(n):
                for k in range(i):
                    if any(a+b>u for a,b,u in zip(q[i],q[k],cap)): A[i].append(f'{k}_{i}'); A[k].append(f'{k}_{i}')
            yield n,E,A
def one(p):
    n,E,A=p; who=c.defaultdict(list); num={}
    for i,a in enumerate(A):
        for x in a: who[x].append(i); num.setdefault(x,len(num))
    C=sorted({(i,k) for v in who.values() for i in v for k in v if k<i}); dep=[set() for _ in range(n)]
    for d,t in E: dep[t].add(d)
    inp=json.dumps(dict(protocol=1,operation='analyze',milestones=['M1'],tasks=[dict(id=f't{i}',depends_on=[f't{d}' for d in sorted(dep[i])],milestone='M1',effort='S',area=[f's{num[x]}' for x in A[i]] or [f'own{i}']) for i in range(n)]))
    raw=json.loads(run([B],inp)); res=raw.get('result') or {}; bad=[]; ws=res.get('waves')
    if ws is None: P=list(range(n)); V=None; kind='loop' if 'cycl' in json.dumps(raw) else 'refused '+json.dumps(raw)[:150]
    else: P=[int(t['id'][1:]) for t in sorted(res['tasks'],key=lambda t:t['priority'])]; V=[[int(x[1:]) for x in w] for w in ws]; kind='waves'
    if gen.sched(n,E,C,P)!=V: bad.append('reference')
    for t in T:
        o=run(T[t],gen.sin(n,E,C,P)); o=None if o.strip()=='stuck' else [[int(x) for x in l.split()] for l in o.splitlines()]
        if o!=V: bad.append(t+':waves')
        if V and run(T[t],gen.cin(n,E,C,V)).strip()!='valid': bad.append(t+':check')
    return n,len(E),len(C),kind,bad
if __name__=='__main__':
    s=sys.argv[1]; t0=time.time(); tot=0; u={}; big=c.Counter()
    for n,E,A in globals()[s]():
        tot+=1; big[0 if n<=10 else 1 if n<=50 else 2 if n<=200 else 3 if n<=1200 else 4]+=1; u.setdefault(json.dumps([n,E,A]),(n,E,A))
    with cf.ThreadPoolExecutor(5) as x: R=list(x.map(one,u.values()))
    ns=sorted(r[0] for r in R)
    print(f"{s}: {tot} graphs, {len(u)} different, skipped {dict(skipped)}; sizes <=10,50,200,1200,more {[big[i] for i in range(5)]}; tasks {ns[0]}-{ns[-1]} median {ns[len(ns)//2]}; max deps {max(r[1] for r in R)}; with clashes {sum(r[2]>0 for r in R)}, max {max(r[2] for r in R)}; {dict(c.Counter(r[3] for r in R))}; FAILURES {dict(c.Counter(b for r in R for b in r[4]))}; {time.time()-t0:.0f}s")
