"""usage: manifest.py write|check   Records every hash the results depend on; check exits 1 if any has changed."""
import sys,os,json,hashlib,subprocess
T=os.path.dirname(os.path.abspath(__file__)); W=os.path.dirname(os.path.dirname(T)); R=os.path.dirname(W); H=os.path.expanduser('~')
def h(p):
    x=hashlib.sha256()
    with open(p,'rb') as f:
        while b:=f.read(1<<20): x.update(b)
    return x.hexdigest()
def tree(d,skip=()):
    fs=sorted(os.path.join(a,f) for a,ds,ns in os.walk(d) for f in ns if not any(('/'+s+'/') in os.path.join(a,f)[len(d):] for s in skip))
    return hashlib.sha256(''.join(h(f)+'  '+os.path.relpath(f,d)+'\n' for f in fs).encode()).hexdigest()
def out(*a): return subprocess.run(a,capture_output=True,text=True).stdout.strip()
def now():
    E=W+'/toolchains/elan/toolchains'; D=W+'/evals/evals/data'; leans={os.path.basename(p):h(f'{E}/{p}/bin/lean') for p in sorted(os.listdir(E))}
    return dict(
     tools=dict(rust=dict(program=h(T+'/bin/rust'),cli=h(T+'/bin/cli/mellifera'),cli_worker=h(T+'/bin/cli/mellifera-graph'),reported_commit='b28b4a64f6e0f3522ae8b5f901e3a1c81ca066f4',note='not rebuilt here: link to source unverified'),
      **{t:dict(program=h(f'{T}/bin/{t}'),commit=out('git','-C',f'{W}/{t}','rev-parse','HEAD'),uncommitted=out('git','-C',f'{W}/{t}','status','--short'),sources=tree(f'{W}/{t}/proofs/{t}',('build',))) for t in('lean','bend')}),
     toolchains=dict(lean=leans,bend=h(W+'/toolchains/bend/bend/bin/bend'),bend_library=h(W+'/toolchains/bend/bend/bend2/base.bend'),bend_kernel=tree(H+'/.bend/bendtt'),go=out('go','version'),clang=out('clang','--version').split('\n')[0],macos=out('sw_vers','-productVersion')+' '+out('sw_vers','-buildVersion'),python=sys.version.split()[0]),
     scripts={os.path.relpath(p,W):h(p) for p in[W+'/shared/'+x for x in('sandbox.sh','env.sh','gen.py')]+[T+'/'+x for x in('rules.py','trial.py','manifest.py','launch.go','launch','probe.sh','perf.py','rebuild.sh','blind.py','step3.sh','step6go.sh')]+[W+'/results/'+x for x in('mutate.sh','mutants.sh')]+[W+'/evals/evals/'+x for x in('get_data.py','run_blind.py')] if os.path.exists(p)},
     data=dict(cases=h(T+'/cases.jsonl'),negatives=h(T+'/negatives.jsonl'),heldout=tree(W+'/results/heldout'),wfinstances=tree(D+'/graphs/wfinstances'),**{f:h(os.path.join(a,f)) for d in('answers','prompts','graphs/psplib') for a,_,ns in os.walk(f'{D}/{d}') for f in ns if d!='prompts'},prompts={f:h(f'{D}/prompts/{f}') for f in sorted(os.listdir(D+'/prompts'))}))
if __name__=='__main__':
    n=json.loads(json.dumps(now())); p=T+'/manifest.json'
    if sys.argv[1]=='write': json.dump(n,open(p,'w'),indent=1,sort_keys=True); print('frozen; manifest',h(p))
    else:
        o=json.load(open(p)); f=lambda d,k='':{y:z for a,b in d.items() for y,z in(f(b,k+a+'/').items() if isinstance(b,dict) else [(k+a,b)])}; a,b=f(o),f(n); x=[k for k in sorted({*a,*b}) if a.get(k)!=b.get(k)]
        print('CHANGED' if x else 'unchanged',x or f'({len(a)} entries)'); sys.exit(bool(x))
