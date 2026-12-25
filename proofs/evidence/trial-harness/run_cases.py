"""usage: run_cases.py CASEDIR -- COMMAND...   Compares stdout with each .out file."""
import sys,glob,subprocess,time
d=sys.argv[1]; cmd=sys.argv[sys.argv.index('--')+1:]; bad=0; n=0; slow=(0,'')
for f in sorted(glob.glob(d+'/*.in')):
    n+=1; t=time.time()
    try: p=subprocess.run(cmd,stdin=open(f),capture_output=True,text=True,timeout=120); got,rc=p.stdout.strip(),p.returncode
    except subprocess.TimeoutExpired: got,rc='TIMEOUT',-1
    slow=max(slow,(time.time()-t,f)); want=open(f[:-3]+'.out').read().strip()
    if [l.split() for l in got.split('\n')]!=[l.split() for l in want.split('\n')] or rc:
        bad+=1
        if bad<=5: print('FAIL',f,'rc',rc,'got',repr(got[:80]),'want',repr(want[:80]))
print(f'{n-bad}/{n} passed; slowest {slow[0]:.2f}s {slow[1]}'); sys.exit(bad>0)
