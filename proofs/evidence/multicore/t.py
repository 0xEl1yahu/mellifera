import subprocess,time,resource,sys,json
B='/private/tmp/claude-501/s/026003281187/scratchpad/bendpar'; S=B.replace('bendpar','checkperf')
F={'random 5000':'11','real 9805':'17','clash 1200':'14'}
F={k:f'{S}/{v}.txt' for k,v in F.items()}
def heads(): 
    for k,f in F.items(): print(k,open(f).read(40))
heads()
def go(v,t,f,runs):
    w=[];cpu=[];o=set();mem=0
    for _ in range(runs):
        a=time.time();c=resource.getrusage(resource.RUSAGE_CHILDREN)
        try: p=subprocess.run([f'{B}/{v}/waves','+RTS','--threads',str(t),'--gpu','off','-RTS'],stdin=open(f),capture_output=True,timeout=30); o.add((p.returncode,p.stdout.decode().strip(),p.stderr.decode()[:80]))
        except subprocess.TimeoutExpired: o.add('timeout')
        d=resource.getrusage(resource.RUSAGE_CHILDREN);w.append(time.time()-a);cpu.append(d.ru_utime+d.ru_stime-c.ru_utime-c.ru_stime)
    return sorted(w)[runs//2]*1000,sorted(cpu)[runs//2]*1000,o
part=sys.argv[1]
if part=='sweep':
    for k,f in F.items():
        for v in('share4','share5','share6','clone4','clone5','clone6'):
            w,c,o=go(v,18,f,1); print(f'{k:12} {v} threads 18 wall {w:7.0f} cpu {c:7.0f}',o,flush=True)
else:
    for k,f in F.items():
        for t in(1,2,4,6,8,12,18):
            w,c,o=go(part,t,f,3); print(f'{k:12} {part} threads {t:2} wall {w:7.0f} cpu {c:7.0f}',o,flush=True)
