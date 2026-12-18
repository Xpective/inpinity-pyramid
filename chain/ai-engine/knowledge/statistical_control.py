"""Bounded paired-digit permutation test, preserving Pi/Phi pair frequencies."""
import random
from knowledge_search import paths

def count_matches(pi,phi,target,rows,mode,source):
    if not 1<=rows<=100 or min(len(pi),len(phi))<rows*rows or not 1<=len(target)<=384 or not target.isascii() or not target.isdigit() or source not in ("pi","phi","hybrid"):
        raise ValueError("invalid control input")
    count=0
    for path in paths(rows,mode):
        for start in range(len(path)-len(target)+1):
            if all((source!="phi" and pi[slot]==digit) or (source!="pi" and phi[slot]==digit) for slot,digit in zip(path[start:start+len(target)],target)):
                count+=1
    return count

def experiment(pi,phi,target,rows=30,mode="row",source="hybrid",trials=99,seed=1):
    if not 1<=trials<=199 or not 1<=rows<=100:
        raise ValueError("control budget")
    observed=count_matches(pi,phi,target,rows,mode,source)
    pairs=list(zip(pi[:rows*rows],phi[:rows*rows]))
    rng=random.Random(seed)
    controls=[]
    for _ in range(trials):
        shuffled=pairs.copy()
        rng.shuffle(shuffled)
        a,b=map("".join,zip(*shuffled))
        controls.append(count_matches(a,b,target,rows,mode,source))
    return {"schema":1,"target":target,"rows":rows,"mode":mode,"source":source,"seed":seed,"trials":trials,"observed":observed,"controls":controls,"p_upper":(1+sum(x>=observed for x in controls))/(trials+1),"status":"exploratory; no linguistic inference"}
