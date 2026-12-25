"""The plan rules, applied straight from the brief. Shares no code with any scheduler or checker.
broken(rec, waves) names every rule a schedule breaks."""
def cyclic(n,E):
    out={}; deg=[0]*n
    for d,t in set(map(tuple,E)): out.setdefault(d,[]).append(t); deg[t]+=1
    todo=[t for t in range(n) if not deg[t]]; seen=0
    while todo:
        x=todo.pop(); seen+=1
        for t in out.get(x,()):
            deg[t]-=1
            if not deg[t]: todo.append(t)
    return seen<n
def neighbours(n,G):
    near=[set() for _ in range(n)]
    for g in G:
        for a in g: near[a].update(g)
    for a in range(n): near[a].discard(a)
    return near
def broken(rec,W):
    n,E,P=rec['n'],rec['E'],rec['P']; near=neighbours(n,rec['G']); bad=set(); at={}
    for k,w in enumerate(W):
        if not w: bad.add('empty wave')
        for t in w:
            if not 0<=t<n: bad.add('unknown task')
            at.setdefault(t,[]).append(k)
    if any(t not in at for t in range(n)): bad.add('missing task')
    if any(len(v)>1 for v in at.values()): bad.add('duplicate task')
    # a pair is in order when some copy of d is in an earlier wave than some copy of t
    if any(d in at and t in at and not min(at[d])<max(at[t]) for d,t in E): bad.add('dependency order')
    if any(near[t]&set(w) for w in W for t in w if 0<=t<n): bad.add('overlapping areas')
    if cyclic(n,E): bad.add('cycle')
    if not bad:
        rank={t:i for i,t in enumerate(P)}; due=[0]*n
        for d,t in E: due[t]=max(due[t],at[d][0]+1)
        sets=[set(w) for w in W]
        for t in range(n):
            for j in range(due[t],at[t][0]):
                if not any(rank[x]<rank[t] for x in near[t]&sets[j]): bad.add('unjustified delay')
    return bad
