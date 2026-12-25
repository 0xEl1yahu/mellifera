import sys,json,random,subprocess; sys.path.insert(0,sys.argv[1]); import gen
B='/private/tmp/mellifera-dag.KSmqjB/ret-bin/.mellifera.G9AE8Nv9/mellifera-graph'; r=random.Random(99); TOOLS={'lean':['lean/proofs/lean/build/waves'],'bend':['bend/proofs/bend/build/waves']}; BAD=dict.fromkeys(TOOLS,0); bad=0; N=1500
paths=['a','a/b','a/b/c','d','d/e','f','.']
def ov(x,y): return any(p==q or p=='.' or q=='.' or p.startswith(q+'/') or q.startswith(p+'/') for p in x for q in y)
for _ in range(N):
    n=r.randint(1,14); E,_,_=gen.rnd(r,n); A=[r.sample(paths[:-1],r.randint(1,2)) for _ in range(n)]
    T=[dict(id=f't{i}',depends_on=[f't{d}' for d in sorted({d for d,t in E if t==i})],milestone=r.choice(['M1','M2']),effort=r.choice('SML'),area=A[i]) for i in range(n)]
    p=subprocess.run([B],input=json.dumps(dict(protocol=1,operation='analyze',milestones=['M1','M2'],tasks=T)),capture_output=True,text=True); res=json.loads(p.stdout)['result']
    P=[int(t['id'][1:]) for t in sorted(res['tasks'],key=lambda t:t['priority'])]; W=[[int(x[1:]) for x in w] for w in res['waves']]
    C=[(i,k) for i in range(n) for k in range(i) if ov(A[i],A[k])]
    
    for name,cmd in TOOLS.items():
        o=subprocess.run(cmd,input=gen.sin(n,E,C,P),capture_output=True,text=True).stdout
        v=subprocess.run(cmd,input=gen.cin(n,E,C,W),capture_output=True,text=True).stdout.strip()
        BAD[name]+= [[int(x) for x in l.split()] for l in o.splitlines()]!=W or v!='valid'
print(N,'plans; disagreements with shipped Rust worker:',BAD)
