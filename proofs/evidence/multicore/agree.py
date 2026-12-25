import sys,json,subprocess,collections as c
sys.path.insert(0,'/Users/elibelilty/Projects/go-harnesstool/.worktrees/results/trial'); sys.dont_write_bytecode=True
from trial import *
P='/private/tmp/claude-501/s/026003281187/scratchpad/bendpar/share6/waves'
def par(i): return subprocess.run([P,'+RTS','--threads','4','--gpu','off','-RTS'],input=i.encode(),capture_output=True,timeout=60).stdout.decode().strip()
N=[json.loads(l) for l in open(T+'/negatives.jsonl')]; by={r['id']:r for r in load()}
J=[(z['kind'],as_check(z['rec'],z['W'])) for z in N]+[('good',as_check(by[i],by[i]['expect'])) for i in sorted({z['base'] for z in N})]
import trial; trial.JOBS=4
R=trial.pool(lambda j:(j[0],par(j[1]),run('bend',j[1])[1].strip()),J)
print(len(J),'cases; differ from proved Bend checker:',sum(a!=b for _,a,b in R)); print(c.Counter((k,a) for k,a,_ in R))
