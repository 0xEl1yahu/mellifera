"""Controlled trial. usage: trial.py cases|agree|raw|repeat|negative|malformed|boundary   (see the plan, steps 4-7)
Every program runs under the rules `sandbox.sh run` uses, with input on stdin only."""
import sys,os,json,re,glob,zipfile,random,hashlib,subprocess,collections as c,concurrent.futures as cf,time,posixpath
T=os.path.dirname(os.path.abspath(__file__)); W=os.path.dirname(os.path.dirname(T)); R=os.path.dirname(W); D=W+'/evals/evals/data'
sys.path[:0]=[T,W+'/shared']; import gen,rules
TOOLS=('rust','lean','bend'); CHECKERS=('lean','bend'); JOBS=14
PROF={t:subprocess.run(['bash',W+'/shared/sandbox.sh','profile',t],capture_output=True,text=True,check=True).stdout for t in TOOLS}
def cmd(t): return ['/usr/bin/sandbox-exec','-p',PROF[t],f'{T}/bin/{t}']+(['+RTS','--threads','1','-RTS'] if t=='bend' else [])
def run(t,i):
    p=subprocess.run(cmd(t),input=i if isinstance(i,bytes) else i.encode(),capture_output=True,timeout=300,cwd='/',env={'PATH':'/usr/bin:/bin'})
    return p.returncode,p.stdout.decode('utf8','replace'),p.stderr.decode('utf8','replace')
def pool(f,xs):
    with cf.ThreadPoolExecutor(JOBS) as x: return list(x.map(f,xs))
sha=lambda s:hashlib.sha256(s.encode() if isinstance(s,str) else s).hexdigest()
# ---- one normalized record: n tasks, E dependencies, G groups that share an area, effort, milestone, P priority
def priority(n,E,eff,mil):
    """SPEC.md `priority`: earliest milestone among it and all it leads to; weighted chain to the end; tasks led to; file order."""
    out=[[] for _ in range(n)]; deg=[0]*n
    for d,t in E: out[d].append(t); deg[t]+=1
    todo=[t for t in range(n) if not deg[t]]; order=[]
    while todo:
        x=todo.pop(); order.append(x)
        for t in out[x]:
            deg[t]-=1
            if not deg[t]: todo.append(t)
    if len(order)<n: return list(range(n))      # a loop has no priorities; file order stands in
    reach=[0]*n; chain=[0]*n; first=list(mil)
    for x in reversed(order):
        for t in out[x]: reach[x]|=reach[t]|1<<t; first[x]=min(first[x],first[t])
        chain[x]={'S':1,'M':2,'L':4}[eff[x]]+max((chain[t] for t in out[x]),default=0)
    return sorted(range(n),key=lambda x:(first[x],-chain[x],-reach[x].bit_count(),x))
def record(n,E,G,eff=None,mil=None):
    E=sorted({(int(d),int(t)) for d,t in E}); G=sorted({tuple(sorted(set(g))) for g in G if len(set(g))>1})
    eff=eff or 'S'*n; mil=mil or [0]*n
    r=dict(n=n,E=E,G=G,eff=eff,mil=mil,P=priority(n,E,eff,mil)); r['id']=sha(json.dumps(r,sort_keys=True,separators=(',',':'))); return r
def clash(r): return sorted({(a,b) for g in r['G'] for i,a in enumerate(g) for b in g[i+1:]})
def as_schedule(r): return gen.sin(r['n'],r['E'],clash(r),r['P'])
def as_check(r,V): return gen.cin(r['n'],r['E'],clash(r),V)
def as_json(r):
    dep=[[] for _ in range(r['n'])]; area=[[] for _ in range(r['n'])]
    for d,t in r['E']: dep[t].append(f't{d}')
    for k,g in enumerate(r['G']):
        for x in g: area[x].append(f's{k}')
    return json.dumps(dict(protocol=1,operation='analyze',milestones=['M0','M1','M2'],tasks=[dict(id=f't{i}',depends_on=dep[i],milestone=f"M{r['mil'][i]}",effort=r['eff'][i],area=area[i] or [f'own{i}']) for i in range(r['n'])]))
def back(js):
    """Reads the worker's JSON back into a record, on its own, to test the conversion."""
    ts=json.loads(js)['tasks']; at={t['id']:i for i,t in enumerate(ts)}; who={}
    for i,t in enumerate(ts):
        for a in t['area']: who.setdefault(a,[]).append(i)
    return record(len(ts),[(at[d],i) for i,t in enumerate(ts) for d in t['depends_on']],who.values(),''.join(t['effort'] for t in ts),[int(t['milestone'][1:]) for t in ts])
def text_back(r,s):
    v=iter(map(int,s.split())); assert next(v)==1; n,m,k=next(v),next(v),next(v)
    E=[(next(v),next(v)) for _ in range(m)]; C=[(next(v),next(v)) for _ in range(k)]; P=list(v)
    return n==r['n'] and E==[tuple(e) for e in r['E']] and C==clash(r) and P==list(r['P'])
def waves(s): return [[int(x) for x in l.split()] for l in s.splitlines()]
# ---- sources
def taskbench(skip):
    for x in('huggingface','multimedia','dailylifeapis'):
        for l in open(f'{D}/answers/raw/taskbench/{x}.json'):
            r=json.loads(l); names=[t['task'] for t in r['task_nodes']]; at={k:i for i,k in enumerate(names)}
            if len(at)<len(names): skip['taskbench: repeated step name']+=1; continue
            if any(e[k] not in at for e in r['task_links'] for k in('source','target')): skip['taskbench: link to unknown step']+=1; continue
            yield f"taskbench/{x}/{r['id']}",len(names),[(at[e['source']],at[e['target']]) for e in r['task_links']],[]
def worfbench(skip):
    for f in sorted(glob.glob(D+'/answers/raw/worfbench/*.json')):
        for q,r in enumerate(json.load(open(f))):
            t=r['conversations'][-1]['content']; h,_,e=t.rpartition('Edge'); ids=[int(x) for x in re.findall(r'^\s*(\d+)\s*[:.]',h,re.M)]; at={k:i for i,k in enumerate(ids)}
            es=re.findall(r'\(\s*(\w+)\s*,\s*(\w+)\s*\)',e)
            if not ids or len(at)<len(ids) or any(x not in('START','END') and not(x.isdigit() and int(x) in at) for p in es for x in p): skip['worfbench: unclear graph']+=1; continue
            yield f'worfbench/{os.path.basename(f)}#{q}',len(ids),[(at[int(a)],at[int(b)]) for a,b in es if a.isdigit() and b.isdigit()],[]
def wfinstances(skip):
    for f in sorted(glob.glob(D+'/graphs/wfinstances/*.json')):
        j=json.load(open(f)); ts=(j['workflow'].get('specification') or j['workflow'])['tasks']; at={t.get('id',t['name']):i for i,t in enumerate(ts)}
        if len(at)<len(ts): skip['wfinstances: repeated task id']+=1; continue
        E={(at[p],i) for i,t in enumerate(ts) for p in t.get('parents',[]) if p in at}|{(i,at[q]) for i,t in enumerate(ts) for q in t.get('children',[]) if q in at}
        who={}
        for i,t in enumerate(ts):
            for o in set(t.get('outputFiles') or []): who.setdefault(o,[]).append(i)
        yield 'wfinstances/'+os.path.basename(f),len(ts),E,who.values()
def psplib(skip):
    for z in sorted(glob.glob(D+'/graphs/psplib/*.zip')):
        Z=zipfile.ZipFile(z)
        for m in sorted(x for x in Z.namelist() if x.endswith('.sm')):
            L=Z.read(m).decode('latin1').splitlines(); g=lambda k:next(i for i,l in enumerate(L) if l.startswith(k)); E=[]; n=0
            for l in L[g('PRECEDENCE')+2:]:
                if l.startswith('*'): break
                v=list(map(int,l.split())); n+=1; E+=[(v[0]-1,s-1) for s in v[3:]]
            q=[list(map(int,l.split()))[3:] for l in L[g('REQUESTS')+3:g('REQUESTS')+3+n]]; cap=list(map(int,L[g('RESOURCEAV')+2].split()))
            yield f'psplib/{os.path.basename(z)}/{m}',n,E,[(k,i) for i in range(n) for k in range(i) if any(a+b>u for a,b,u in zip(q[i],q[k],cap))]
def heldout(skip):
    for f in sorted(glob.glob(W+'/results/heldout/*.in')):
        v=iter(map(int,open(f).read().split())); mode,n,m,k=next(v),next(v),next(v),next(v)
        if mode==0: next(v)
        E=[(next(v),next(v)) for _ in range(m)]; C=[(next(v),next(v)) for _ in range(k)]; h=random.Random('trial-'+sha(json.dumps([n,E,C])))
        yield 'heldout/'+os.path.basename(f),n,E,C,''.join(h.choice('SML') for _ in range(n)),[h.randrange(3) for _ in range(n)]
def cases():
    skip=c.Counter(); by={}; tot=c.Counter()
    for s in(taskbench,worfbench,wfinstances,psplib,heldout):
        for src,*a in s(skip):
            tot[s.__name__]+=1; r=record(*a); by.setdefault(r['id'],(r,[]))[1].append(src)
    with open(T+'/cases.jsonl','w') as f:
        for i in sorted(by):
            r,src=by[i]; V=gen.sched(r['n'],r['E'],clash(r),r['P'])
            assert (V is None)==rules.cyclic(r['n'],r['E']) and (V is None or not rules.broken(r,V)),src   # two independent opinions
            f.write(json.dumps(dict(r,sources=src,expect='stuck' if V is None else V),separators=(',',':'))+'\n')
    diff=c.Counter(s for _,src in by.values() for s in {x.split('/')[0] for x in src})
    print('records read',dict(tot),'| different',len(by),dict(diff),'| skipped',dict(skip))
def load(): return [json.loads(l) for l in open(T+'/cases.jsonl')]
# ---- step 4
def one(r):
    X=r['expect']; bad=[]; outs={}; js=as_json(r); rc,o,e=run('rust',js); outs['rust']=sha(o); d=json.loads(o); res=d.get('result')
    if X=='stuck':
        if (d.get('error') or {}).get('code')!='cycle': bad.append('rust: no cycle error')
    elif not res: bad.append('rust: refused '+o[:100])
    else:
        if [[int(x[1:]) for x in w] for w in res['waves']]!=X: bad.append('rust: waves')
        if [int(t['id'][1:]) for t in sorted(res['tasks'],key=lambda t:t['priority'])]!=r['P']: bad.append('rust: priority differs from spec')
    s=as_schedule(r); k=X!='stuck' and as_check(r,X)
    for t in CHECKERS:
        rc,o,e=run(t,s); outs[t+' schedule']=sha(o)
        if rc or (o!='stuck\n' if X=='stuck' else o!=''.join(' '.join(map(str,w))+'\n' for w in X)): bad.append(t+': waves')
        if k:
            rc,o,e=run(t,k); outs[t+' check']=sha(o)
            if rc or o!='valid\n': bad.append(t+': false rejection')
    return r['id'],bad,outs
def agree():
    C=sorted(load(),key=lambda r:-r['n']); t0=time.time(); Q=pool(one,C); json.dump({i:o for i,_,o in Q},open(T+'/first-outputs.json','w'))
    k=c.Counter('stuck' if r['expect']=='stuck' else 'plans' for r in C); ns=sorted(r['n'] for r in C)
    print(f"{len(C)} cases {dict(k)}; tasks {ns[0]}-{ns[-1]}; with shared areas {sum(bool(r['G']) for r in C)}; runs {sum(len(o) for *_,o in Q)}; FAILURES {dict(c.Counter(b for _,x,_ in Q for b in x))}; {time.time()-t0:.0f}s")
    for i,b,_ in [q for q in Q if q[1]][:5]: print(i[:12],b)
def raw():
    """The held-back files exactly as generated, with their random priorities (Lean and Bend only)."""
    F=sorted(glob.glob(W+'/results/heldout/*.in'))
    for t in CHECKERS:
        z=pool(lambda f:(lambda q:q[0]==0 and q[1].strip().split('\n')==open(f[:-3]+'.out').read().strip().split('\n'))(run(t,open(f).read())),F)
        print(t,f'{sum(z)}/{len(z)} held-back files right')
# ---- step 7
def every(r):
    yield 'rust','rust',as_json(r); s=as_schedule(r)
    for t in CHECKERS:
        yield t,t+' schedule',s
        if r['expect']!='stuck': yield t,t+' check',as_check(r,r['expect'])
def repeat():
    first=json.load(open(T+'/first-outputs.json')); C=sorted(load(),key=lambda r:-r['n']); t0=time.time(); n=c.Counter(); bad=c.Counter()
    def go(r):
        return [(k,sha(run(t,i)[1])==first[r['id']][k]) for t,k,i in every(r)]
    def tally(Q,lab):
        for q in Q:
            for k,ok in q: n[lab,k.split()[0]]+=1; bad[k.split()[0]]+=not ok
    tally(pool(go,C),'second run')
    r=random.Random('trial-repeat'); C.sort(key=lambda x:(x['n'],x['id'])); pick=[r.choice(C[len(C)*i//200:max(len(C)*(i+1)//200,len(C)*i//200+1)]) for i in range(200)]
    tally(pool(go,[p for p in pick for _ in range(20)]),'200 cases x 20')
    print({f'{a}, {b}':v for (a,b),v in sorted(n.items())},'DIFFERENCES',dict(bad),f"sizes {pick[0]['n']}-{pick[-1]['n']}; {time.time()-t0:.0f}s")
# ---- step 5a
CLASSES=('missing task','duplicate task','cycle','dependency order','overlapping areas','empty wave','unjustified delay')
def spoil(kind,x,r,V):
    V=[list(w) for w in V]; r=dict(r); n=r['n']; k=x.randrange(len(V)); t=x.choice(V[k]) if V[k] else None
    if kind=='missing task': V[k].remove(t); V=[w for w in V if w] if x.random()<.5 else V
    elif kind=='duplicate task': q=k if x.random()<.5 else x.randrange(len(V)); V[q].insert(x.randrange(len(V[q])+1),t)
    elif kind=='cycle':
        L=min(n,x.choice([1,2,3,x.randint(4,12)])); p=x.sample(range(n),L); r['E']=sorted({*map(tuple,r['E']),*((p[i],p[(i+1)%L]) for i in range(L))}); r['loop']=L
    elif kind=='dependency order':
        if not r['E']: return None
        d,t=x.choice(r['E']); at={a:i for i,w in enumerate(V) for a in w}; V[at[t]].remove(t); V[x.randint(0,at[d])].append(t); V=[w for w in V if w]
    elif kind=='overlapping areas':
        if not r['G']: return None
        a,b=x.sample(x.choice(r['G']),2); at={y:i for i,w in enumerate(V) for y in w}; V[at[a]].remove(a); V[at[b]].append(a); V=[w for w in V if w]
    elif kind=='empty wave': V.insert(x.choice([0,len(V)//2,len(V)]),[])
    else: q=x.randint(k+1,len(V)); V[k].remove(t); V=V+[[]] if q==len(V) else V; V[q].append(t); V=[w for w in V if w]
    return r,V
def negatives():
    x=random.Random('trial-negatives-23-dec-2026'); base=[r for r in load() if r['expect']!='stuck' and 2<=r['n']<=1200]; src=c.defaultdict(list)
    for r in base: src[r['sources'][0].split('/')[0]].append(r)
    out=[]; seen=set()
    for kind in CLASSES:
        have=0; tries=0; clashing=[r for r in base if r['G']]
        while have<200:
            tries+=1; r=x.choice(clashing) if kind=='overlapping areas' else x.choice(src[x.choice(sorted(src))]); got=spoil(kind,x,r,r['expect'])
            if not got: continue
            r2,V=got; labels=rules.broken(r2,V); single=labels=={kind} or kind=='cycle' and labels<={'cycle','dependency order'}
            if kind not in labels or not single and tries%50: continue
            key=sha(json.dumps([r2['n'],r2['E'],r2['G'],V]))
            if key in seen: continue
            seen.add(key); have+=1; out.append(dict(id=key,kind=kind,labels=sorted(labels),base=r['id'],loop=r2.get('loop'),rec={k:r2[k] for k in('n','E','G','eff','mil','P')},W=V))
    return out
def negative():
    if not os.path.exists(T+'/negatives.jsonl'):
        with open(T+'/negatives.jsonl','w') as f:
            for z in negatives(): f.write(json.dumps(z,separators=(',',':'))+'\n')
    N=[json.loads(l) for l in open(T+'/negatives.jsonl')]; by={r['id']:r for r in load()}
    if 'build' in sys.argv: print(len(N),'schedules;',{k:(sum(z['kind']==k for z in N),'one rule only',sum(z['kind']==k and len(z['labels'])==1 for z in N)) for k in CLASSES},'loops',dict(c.Counter(min(z['loop'],4) for z in N if z['loop']))); return
    def verdict(t,r,V):
        rc,o,e=run(t,as_check(r,V)); first=o.strip() or f'rc{rc}'; rc,o,e=run(t,as_schedule(r)); own=None if rc or o.strip() in('stuck','bad') else [set(w) for w in waves(o)]
        return first,first=='valid' and own==[set(w) for w in V],o.strip()=='stuck'
    def go(z):
        g={t:verdict(t,z['rec'],z['W']) for t in CHECKERS}
        if z['kind']=='cycle': g['rust']=(json.loads(run('rust',as_json(z['rec']))[1]).get('error') or {}).get('code')=='cycle'
        return z,g
    Q=pool(go,N); good=[by[i] for i in sorted({z['base'] for z in N})]; G=pool(lambda r:{t:verdict(t,r,r['expect']) for t in CHECKERS},good)
    print(f"{'class':20}{'cases':>6} | false acceptances: checker alone / checker + second test")
    for k in CLASSES:
        z=[g for y,g in Q if y['kind']==k]; print(f'{k:20}{len(z):6} |','  '.join(f"{t} {sum(g[t][0]=='valid' for g in z)} / {sum(g[t][1] for g in z)}" for t in CHECKERS),
          (f"  | scheduler says stuck: {', '.join(f'{t} {sum(g[t][2] for g in z)}' for t in CHECKERS)}; rust reports cycle {sum(g['rust'] for g in z)}" if k=='cycle' else ''))
    print('answers other than valid/invalid:',{t:dict(c.Counter(g[t][0] for _,g in Q if g[t][0] not in('valid','invalid'))) for t in CHECKERS})
    print(f'false rejections of {len(good)} valid schedules: checker alone / with second test:','  '.join(f"{t} {sum(g[t][0]!='valid' for g in G)} / {sum(not g[t][1] for g in G)}" for t in CHECKERS))
# ---- step 5b
def malformed():
    x=random.Random('trial-malformed'); base=[r for r in load() if r['expect']!='stuck' and 2<=r['n']<=60]; bad=[]
    bad+=[('empty input',''),('white space only',' \n\t\n'),('mode only','0'),('unknown mode','2 1 0 0 0'),('unknown mode','7 1 0 0 1 1 0'),('huge count','1 99999999999 0 0 0'),('huge count','0 1 99999999999 0 1 1 0'),('huge count','0 1 0 0 99999999999 1 0')]
    for big in(2**31,2**32,2**48-1,2**48,2**63,2**64,10**40): bad+=[('huge task',f'0 1 0 0 1 1 {big}'),('huge task',f'1 1 0 0 {big}'),('huge task',f'0 2 1 0 2 {big} 1 1 0 1 1')]
    kinds=('negative','decimal','letter','symbol','early end','extra number','task out of range','area number out of range','wrong count: tasks','wrong count: dependencies','wrong count: areas','wrong count: waves','NUL byte','non-ASCII digit')
    for kind in kinds:
        for _ in range(100):
            r=x.choice(base); mode=x.random()<.5; s=as_check(r,r['expect']) if mode else as_schedule(r); v=s.split(); i=x.randrange(len(v)); n=r['n']
            if kind=='negative': v[i]='-'+v[i]
            elif kind=='decimal': v[i]+='.'+str(x.randrange(10))
            elif kind=='letter': v[i]=x.choice([v[i]+'x','e'+v[i],'0x'+v[i],'NaN'])
            elif kind=='symbol': v[i]=x.choice([v[i]+',','+'+v[i],v[i]+';','"'+v[i]+'"'])
            elif kind=='early end': v=v[:i]
            elif kind=='extra number': v.append(str(x.randrange(n)))
            elif kind=='task out of range': v[-1]=str(n+x.randrange(5))
            elif kind=='area number out of range':
                C=clash(r)+[(x.randrange(n),n+x.randrange(5))]; v=(gen.sin(n,r['E'],C,r['P'])).split()
            elif kind=='wrong count: tasks': v[1]=str(n+x.choice([-1,1]))
            elif kind=='wrong count: dependencies': v[2]=str(int(v[2])+1)
            elif kind=='wrong count: areas': v[3]=str(int(v[3])+1)
            elif kind=='wrong count: waves':
                v=as_check(r,r['expect']).split(); v[4]=str(int(v[4])+x.choice([-1,1]))
            elif kind=='NUL byte': v[i]+='\0'
            else: v[i]=''.join(chr(0x660+int(d)) for d in v[i])
            bad.append((kind,' '.join(v)))
    print(len(bad),'malformed inputs')
    for t in CHECKERS:
        def go(b):
            try: rc,o,e=run(t,b[1])
            except subprocess.TimeoutExpired: return b,'hang'
            o=o.strip(); return b,'ok' if (rc and not o) or o in('bad','invalid','stuck' if b[0]=='never' else 'bad') else f'rc{rc} {o[:40]!r}'
        Q=pool(go,bad); f=[(b[0],b[1][:70],v) for b,v in Q if v!='ok']; print(t,'refused',len(Q)-len(f),'NOT REFUSED',len(f),dict(c.Counter(a for a,*_ in f)))
        for y in f[:6]: print('   ',y)
# ---- step 6
RULE=json.load(open(R+'/internal/graph/testdata/arearule.json')); LOWER={a:b for a,b in RULE['lower']}; SPACE=''.join(map(chr,RULE['space']))
def norm(p):
    p=posixpath.normpath(p); p='/'+p.lstrip('/') if p.startswith('/') else p; return p.translate(LOWER)
def under(a,b): a,b=norm(a),norm(b); return a==b or b=='.' or a.startswith(b.rstrip('/')+'/')
def share(A,B): return any(under(a,b) or under(b,a) for a in A for b in B if a.strip(SPACE) and b.strip(SPACE))
def from_tasks(ts,milestones):
    """Mellifera tasks (JSON) -> record: names to numbers, areas to clashes."""
    at={t['id']:i for i,t in enumerate(ts)}; ms={m:i for i,m in enumerate(milestones)}
    return record(len(ts),[(at[d],i) for i,t in enumerate(ts) for d in t['depends_on']],[(k,i) for i in range(len(ts)) for k in range(i) if share(ts[i]['area'],ts[k]['area'])],''.join(t['effort'] for t in ts),[ms[t['milestone']] for t in ts])
def boundary():
    ok=lambda name,good,total: print(f"{'PASS' if good==total else 'FAIL'}  {name}: {good}/{total}")
    # conversion
    ok('path rule: clean',sum(norm(p)==w for p,_,w in RULE['clean']),len(RULE['clean'])); ok('path rule: inside',sum(under(a,b)==w for a,b,w in RULE['inside']),len(RULE['inside'])); ok('path rule: blank',sum((not s.strip(SPACE))==w for s,w in RULE['blank']),len(RULE['blank']))
    paths=sorted({p for a,b,_ in RULE['inside'] for p in(a,b)}|{'a','A/b','./a//b/','a/../c','third/x/../a','third/a',' ','ab','a/b/c'}); prs=[(a,b) for i,a in enumerate(paths) for b in paths[i:]]
    def two(p):
        o=json.loads(run('rust',json.dumps(dict(protocol=1,operation='analyze',milestones=['M0'],tasks=[dict(id=f't{i}',depends_on=[],milestone='M0',effort='S',area=[a]) for i,a in enumerate(p)])))[1]); return o['result']['waves']==[['t0'],['t1']]
    ok('path rule: our clashes = the worker\'s, every pair of paths',sum(a==b for a,b in zip(pool(two,prs),[share([a],[b]) for a,b in prs])),len(prs))
    C=load(); ok('round trip: record -> JSON -> record',sum(back(as_json(r))['id']==r['id'] for r in C),len(C)); ok('round trip: record -> numbers -> record',sum(text_back(r,as_schedule(r)) for r in C),len(C))
    # JSON parsing
    base=dict(protocol=1,operation='analyze',milestones=['M0'],tasks=[dict(id='A',depends_on=[],milestone='M0',effort='S',area=['a']),dict(id='B',depends_on=['A'],milestone='M0',effort='S',area=['b'])]); g=json.dumps(base)
    def ed(f): d=json.loads(g); f(d); return json.dumps(d)
    bad=['','{','[]','null','1','"x"',g[:-1],g[:len(g)//2],g+g,g+' x',g.replace('"A"','"\\ud800"',1),g.encode()[:-3]+b'\xff}]}',g.replace('"protocol": 1','"protocol": 1, "protocol": 1'),g.replace('"effort": "S"','"effort": "S", "effort": "S"',1)]
    bad+=[ed(lambda d,k=k:d.pop(k)) for k in base]+[ed(lambda d,k=k:d['tasks'][0].pop(k)) for k in base['tasks'][0]]+[ed(lambda d,k=k,v=v:d.update({k:v})) for k in base for v in(None,True,3.5,'x',{}) ]+[ed(lambda d,k=k,v=v:d['tasks'][1].update({k:v})) for k in base['tasks'][0] for v in(None,True,2,{},[1])]
    bad+=[ed(lambda d:d.update(extra=1)),ed(lambda d:d['tasks'][0].update(extra=1)),ed(lambda d:d.update(milestones=[])),ed(lambda d:d.update(milestones=['M0','M0'])),ed(lambda d:d['tasks'][1].update(id='A')),ed(lambda d:d['tasks'][1].update(depends_on=['Z'])),ed(lambda d:d['tasks'][1].update(depends_on=['A','A'])),ed(lambda d:d['tasks'][1].update(depends_on=['B'])),ed(lambda d:d['tasks'][0].update(depends_on=['B'])),ed(lambda d:d['tasks'][0].update(milestone='M9')),ed(lambda d:d['tasks'][0].update(effort='XL')),ed(lambda d:d.update(protocol=2))]
    def refused(b):
        rc,o,e=run('rust',b)
        try: d=json.loads(o)
        except ValueError: return bool(rc)
        return 'error' in d and 'result' not in d
    Q=pool(refused,bad); ok('worker refuses bad requests',sum(Q),len(bad))
    for b,q in zip(bad,Q):
        if not q: print('     planned:',b[:160])
    good=[g,ed(lambda d:d.update(tasks=[])),' \n'+g+'\n',json.dumps(base,indent=3)]; ok('worker plans good requests',sum('result' in json.loads(run('rust',b)[1]) for b in good),len(good))
    # output
    shapes=[record(0,[],[]),record(1,[],[]),record(5000,[(i,i+1) for i in range(4999)],[]),record(5000,[],[]),record(3000,[(i,i+1) for i in range(0,2999,2)],[tuple(range(0,600,7))])]
    for r in shapes: r['expect']=gen.sched(r['n'],r['E'],clash(r),r['P'])
    res=pool(one,shapes); ok('output read back: empty, one, 5000 waves, one wave of 5000, mixed',sum(not b for _,b,_ in res),len(res)); [print('    ',b) for _,b,_ in res if b]
    def form(r):
        z=[]
        for t in CHECKERS:
            o=run(t,as_schedule(r))[1]; z.append(re.fullmatch(r'(?:\d+(?: \d+)*\n)*',o) is not None and all(x==str(int(x)) for x in o.split()))
        o=run('rust',as_json(r))[1]; z.append(o.endswith('}\n') and o.count('\n')==1); return all(z)
    ok('output has exactly the documented form',sum(pool(form,shapes)),len(shapes))
if __name__=='__main__': {f.__name__:f for f in(cases,agree,raw,repeat,negative,malformed,boundary)}[sys.argv[1]]()
