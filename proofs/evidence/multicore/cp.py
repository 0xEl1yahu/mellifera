import sys,json,subprocess
sys.path.insert(0,'/Users/elibelilty/Projects/go-harnesstool/.worktrees/results/trial')
sys.dont_write_bytecode=True
from perf import cells
from trial import *
S=sys.argv[1]; ENV=['PATH=/usr/bin:/bin']; jobs=[]
def chk(r,ws):
    C=as_schedule(r).split()  # 1 n m c E C P
    n,m,c=map(int,C[1:4]); body=C[4:4+2*(m+c)]
    return ' '.join(['0',str(n),str(m),str(c),str(len(ws))]+body+[x for w in ws for x in [str(len(w))]+w])+'\n',c
for k,(s,r) in enumerate(cells()):
    if r['n']<100: continue
    a=run('lean',as_schedule(r))[1]; ws=[l.split() for l in a.splitlines()]
    t,c=chk(r,ws); f=f'{S}/{k}.txt'; open(f,'w').write(t)
    big=max(map(len,ws))
    # negative control: swap to one merged wave / drop a task
    bad,_=chk(r,ws[:-1]); 
    out=[run(x,t)[1].strip() for x in CHECKERS]+[run(x,bad)[1].strip() for x in CHECKERS]
    print(s,r['n'],'E',len(r['E']),'C',c,'waves',len(ws),'widest',big,out,flush=True)
    for x in CHECKERS: jobs.append(dict(Name=f"{s}|{r['n']}|{x}",Cmd=cmd(x),Input=f,Dir='/',Env=ENV,Runs=15))
json.dump(jobs,open(S+'/jobs.json','w'))
