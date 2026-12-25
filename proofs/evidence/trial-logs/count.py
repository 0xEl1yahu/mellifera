import sys,glob,os,collections as c,re
def rd(p): return list(map(int,open(p).read().split()))
seen={}
for name,d in(("visible","shared/cases"),("held-out","results/heldout")):
    fs=sorted(glob.glob(d+"/**/*.in",recursive=True)); m=c.Counter(); ns=[];E=[];C=[];uniq=set();out=c.Counter()
    for f in fs:
        v=rd(f); m[["check","schedule"][v[0]]]+=1; ns.append(v[1]);E.append(v[2]);C.append(v[3]);uniq.add(tuple(v))
        exp=[g for g in glob.glob(f[:-3]+".*") if g!=f]
        if exp:
            t=open(exp[0]).read().strip(); out[(["check","schedule"][v[0]], t if t in("valid","invalid","stuck","bad") else "waves")]+=1
    seen[name]=uniq
    b=c.Counter("0" if n==0 else "1-10" if n<=10 else "11-50" if n<=50 else "51-200" if n<=200 else "201-1199" if n<1200 else "1200+" for n in ns)
    print(name,len(fs),"unique",len(uniq),dict(m),"\n  answers",dict(out),"\n  tasks",dict(b),"max n",max(ns),"median",sorted(ns)[len(ns)//2],"max deps",max(E),"max clashes",max(C),"bytes",sum(map(os.path.getsize,fs)))
print("in both sets",len(seen["visible"]&seen["held-out"]))
