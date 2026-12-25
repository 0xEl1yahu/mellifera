import sys,os; sys.path.insert(0,os.path.dirname(__file__)); import gen
a=list(map(int,sys.stdin.read().split())); it=iter(a); nx=lambda:next(it); pr=lambda k:[(nx(),nx()) for _ in range(k)]
if nx()==0:
    n,m,c,k=nx(),nx(),nx(),nx(); E=pr(m);C=pr(c); print('valid' if gen.valid(n,E,C,[[nx() for _ in range(nx())] for _ in range(k)]) else 'invalid')
else:
    n,m,c=nx(),nx(),nx(); E=pr(m);C=pr(c); w=gen.sched(n,E,C,[nx() for _ in range(n)]); print('stuck' if w is None else '\n'.join(' '.join(map(str,x)) for x in w))
