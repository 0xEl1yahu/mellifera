import sys,json,subprocess,os,time,resource
sys.path.insert(0,'/Users/elibelilty/Projects/go-harnesstool/.worktrees/results/trial'); sys.dont_write_bytecode=True
from trial import PROF,T
S=sys.argv[1]; n=os.cpu_count()
names={}
for j in json.load(open(S+'/jobs.json')):
    if j['Name'].endswith('|bend'): names[j['Name'][:-5]]=j['Input']
for k,f in names.items():
    if not any(x in k for x in('|5000','9805','clashes|1200')): continue
    if 'random' in k and '1200' in k: continue
    for t in sorted({1,2,4,8,n}):
        v=[]; cpu=[]; ok=set()
        for _ in range(3):
            a=time.time(); c0=resource.getrusage(resource.RUSAGE_CHILDREN)
            p=subprocess.run(['/usr/bin/sandbox-exec','-p',PROF['bend'],T+'/bin/bend','+RTS','--threads',str(t),'-RTS'],stdin=open(f),capture_output=True,cwd='/',env={'PATH':'/usr/bin:/bin'},timeout=120)
            c1=resource.getrusage(resource.RUSAGE_CHILDREN); v.append(time.time()-a); cpu.append(c1.ru_utime+c1.ru_stime-c0.ru_utime-c0.ru_stime); ok.add((p.returncode,p.stdout.decode().strip(),p.stderr.decode().strip()[:150]))
        print(f"{k:32} threads {t:2} wall {sorted(v)[1]*1000:8.0f} ms  cpu {sorted(cpu)[1]*1000:8.0f} ms",ok,flush=True)
