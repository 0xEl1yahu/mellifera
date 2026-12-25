"""Step 9. usage: perf.py run|proofs|kernel|report   Runs alone, one program at a time. Kept apart from every correctness result."""
import sys,os,json,random,subprocess,shutil,tempfile
from trial import *
S=T+'/perf'; os.makedirs(S,exist_ok=True); ENV=['PATH=/usr/bin:/bin']
def made(shape,n):
    x=random.Random(f'perf-{shape}-{n}')
    if shape=='chain': return record(n,[(i,i+1) for i in range(n-1)],[])
    if shape=='no dependencies': return record(n,[],[])
    if shape=='every task clashes': return record(n,[],[range(n)])
    p=list(range(n)); x.shuffle(p); return record(n,[(p[x.randrange(i)],p[i]) for i in range(1,n) for _ in range(x.randint(0,3))],[x.sample(range(n),2) for _ in range(n//2)])
def cells():
    for s in('chain','no dependencies','random, some clashes'):
        for n in(10,100,1200,5000): yield s,made(s,n)
    for n in(10,100,1200): yield 'every task clashes',made('every task clashes',n)
    w=sorted((r for r in load() if any(s.startswith('wfinstances') for s in r['sources'])),key=lambda r:r['n'])
    for r in(w[0],w[len(w)//2],w[-1]): yield 'real workflow',r
def bench(jobs,out):
    json.dump(jobs,open(S+'/jobs.json','w')); subprocess.run([T+'/launch','bench',S+'/jobs.json',out],check=True)
def go():
    jobs=[]
    for k,(s,r) in enumerate(cells()):
        for t in TOOLS:
            f=f'{S}/{k}-{"json" if t=="rust" else "txt"}'; open(f,'w').write(as_json(r) if t=='rust' else as_schedule(r)); jobs.append(dict(Name=f"{s}|{r['n']}|{len(r['E'])}|{t}",Cmd=cmd(t),Input=f,Dir='/',Env=ENV,Runs=100))
    jobs+=[dict(Name='launch|no sandbox',Cmd=['/usr/bin/true'],Dir='/',Env=ENV,Runs=100),dict(Name='launch|sandbox',Cmd=['/usr/bin/sandbox-exec','-p',PROF['lean'],'/usr/bin/true'],Dir='/',Env=ENV,Runs=100)]
    bench(jobs,S+'/run.json')
def copy(t):
    d=f'{W}/perf-{t}/proofs'; os.makedirs(d); shutil.copytree(f'{W}/{t}/proofs/{t}',d+'/'+t); return d+'/'+t
def proofs():
    jobs=[]; made=[]
    for t,f in(('lean','ScheduleProof.lean'),('bend','proof.bend')):
        d=copy(t); made.append(f'{W}/perf-{t}'); env=['PATH=/usr/bin:/bin:/usr/sbin:/sbin','HOME='+os.path.expanduser('~'),'PROJ='+d,'TMPDIR='+os.environ['TMPDIR']]; sb=['bash',W+'/shared/sandbox.sh','check',t,'bash']
        jobs.append(dict(Name=f'proofs|{t}|from scratch',Cmd=sb+['check.sh','--clean'],Dir=d,Env=env,Runs=20))
        c='-- edit' if t=='lean' else '# edit'; e=f'{S}/edit-{t}.sh'; open(e,'w').write(f'#!/bin/bash\necho "{c} $RANDOM" >> {d}/{f}\nexec {" ".join(sb)} check.sh\n'); jobs.append(dict(Name=f'proofs|{t}|after an edit',Cmd=['/bin/bash',e],Dir=d,Env=env,Runs=20))
    try: bench(jobs,S+'/proofs.json')
    finally: [shutil.rmtree(x) for x in made]
def kernel():
    # Bend builds its proof kernel once and keeps it. A fresh home folder forces a rebuild; ~/.bend is untouched. Not sandboxed.
    d=copy('bend'); e=S+'/kernel.sh'; open(e,'w').write(f'#!/bin/bash\nh=$(mktemp -d); HOME=$h bash {d}/check.sh; r=$?; ls $h/.bend/bendtt/*/bendtt >/dev/null || r=9; rm -rf "$h"; exit $r\n')
    try:
        raw=[dict(Name='kernel|bend|rebuild and check',Cmd=['/bin/bash',e],Dir=d,Env=['PATH=/usr/bin:/bin:/usr/sbin:/sbin','TMPDIR='+os.environ['TMPDIR']],Runs=3)]; bench(raw,S+'/kernel.json')
    finally: shutil.rmtree(f'{W}/perf-bend')
def q(v,p): v=sorted(v); return v[min(len(v)-1,-(-len(v)*p//100)-1)]
def report():
    for f in('run','proofs','kernel'):
        if os.path.exists(f'{S}/{f}.json'):
            for j in json.load(open(f'{S}/{f}.json')):
                v=j['NS'] or []; m=j['RSS'] or []; print(f"{j['Name']:48}",f"runs {len(v):3}  median {q(v,50)/1e6:9.1f} ms  p95 {q(v,95)/1e6:9.1f} ms  memory median {q(m,50)/2**20:7.1f} max {max(m)/2**20:7.1f} MB" if v else '',j['Note'])
if __name__=='__main__': dict(run=go,proofs=proofs,kernel=kernel,report=report)[sys.argv[1]]()
