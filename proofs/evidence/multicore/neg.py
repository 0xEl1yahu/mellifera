import subprocess,time,json,random
B='/private/tmp/claude-501/s/026003281187/scratchpad'; T='/Users/elibelilty/Projects/go-harnesstool/.worktrees/results/trial'
L=lambda f,cmd: subprocess.run(cmd,stdin=open(f),capture_output=True,cwd='/',timeout=60).stdout.decode().strip()
for n,k in(('random 5000',11),('real 9805',17),('clash 1200',14)):
    f=f'{B}/checkperf/{k}.txt'; w=[]
    for _ in range(9):
        a=time.time(); o=L(f,[T+'/bin/lean']); w.append(time.time()-a)
    print('lean, no sandbox',n,round(sorted(w)[4]*1000,1),'ms',o)
rows=[json.loads(l) for l in open(T+'/negatives.jsonl')]; print('negative keys',list(rows[0])[:12])
