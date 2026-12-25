"""Step 8. usage: blind.py freeze|check RUN   Hashes the saved plans, then has Lean and Bend check Mellifera's waves for each."""
import sys; from trial import *
run_=W+'/evals/evals/runs/'+sys.argv[2]; F=sorted(glob.glob(run_+'/*.json')); lock=T+f'/{sys.argv[2]}.sha.json'; H={os.path.basename(f):sha(open(f,'rb').read()) for f in F}
if sys.argv[1]=='freeze': json.dump(H,open(lock,'w'),indent=1); print(len(H),'plans frozen',sha(json.dumps(H)))
else:
    assert json.load(open(lock))==H,'a saved plan has changed'
    def go(f):
        d=json.load(open(f)); m=d.get('mellifera') or {}
        if not d['ok']: return f,None
        ts=[dict(t,depends_on=t.get('depends_on') or []) for t in d['draft']['tasks']]; r=from_tasks(ts,[x['id'] for x in d['draft']['milestones']]); at={t['id']:i for i,t in enumerate(ts)}
        V=[[at[x] for x in w] for w in m['waves']]; bad=[]
        if [at[t['id']] for t in sorted(m['tasks'],key=lambda t:t['priority'])]!=r['P']: bad.append('priority differs from spec')
        if rules.broken(r,V): bad.append('rules: '+str(rules.broken(r,V)))
        for t in CHECKERS:
            if run(t,as_check(r,V))[1]!='valid\n': bad.append(t+': checker')
            if waves(run(t,as_schedule(r))[1])!=V: bad.append(t+': second test')
        return f,(r['n'],len(V),len(r['G']),bad)
    Q=pool(go,F); ok=[q for _,q in Q if q]; print(f"{len(F)} plans; {len(ok)} accepted by Mellifera; tasks {min(q[0] for q in ok)}-{max(q[0] for q in ok)}; waves up to {max(q[1] for q in ok)}; with shared areas {sum(q[2]>0 for q in ok)}; PROBLEMS {dict(c.Counter(b for q in ok for b in q[3]))}")
