"""Fixed exploratory paired-permutation controls for Pyramid Lab families."""
import random
from knowledge import pyramid_lab as lab, pyramid_patterns as pp, pyramid_relations as pr, research
from knowledge.alignment_numbers import SOURCES, masks, count
from knowledge.alignment_paths import allowed
from knowledge_search import paths
from pyramid_language import commitment, load_genesis

TARGETS = ("45","74","888")
TRIALS = 9999
SEED = 1
POLICY = "pyramid-controls-v1"


def prepare(rows, targets):
    """Fixed query definitions; no selection on observed hits."""
    plan=[]
    for mode in (*lab.PATHS,*pp.ZIGZAG):
        chains=list(pp.zigzag_paths(rows,mode) if mode in pp.ZIGZAG else paths(rows,mode))
        order, spans=[],[]
        for chain in chains:
            spans.append((len(order),len(chain)))
            order.extend(chain)
        if sorted(order)!=list(range(rows**2)):
            raise ValueError("invalid path partition")
        for target in targets:
            windows=sum(max(0,len(p)-len(target)+1) for p in chains)
            starts=allowed(spans,len(target))
            for reverse in (False,True):
                term=tuple(map(int,target[::-1] if reverse else target))
                for i,source in enumerate(SOURCES):
                    meta=dict(target=target,family=mode,operation="exact",source=source,
                              reverse=reverse,windows=windows)
                    plan.append((meta,("exact",mode,tuple(order),i,term,starts)))
    for family in pr.FAMILIES:
        edges=tuple((a-1,b-1) for a,b in pr.pairs(rows,family))
        for target in targets:
            for channels in pr.CHANNELS:
                a,b=(("pi","phi").index(c) for c in channels)
                for op in pr.OPERATIONS:
                    permitted=tuple((x,y) for x in range(10) for y in range(10)
                                    if pr.calculate(x,y,op)==target)
                    meta=dict(target=target,family=family,operation=op,channels=list(channels),
                              windows=len(edges))
                    plan.append((meta,("pair",family,edges,a,b,permitted)))
    for mode in ("row",*pp.AGGREGATES):
        chains=tuple(tuple(p) for p in paths(rows,mode) if mode=="row" or len(p)>=2)
        for target in targets:
            for i,source in enumerate(("pi","phi")):
                meta=dict(target=target,family=mode,operation="row_sum" if mode=="row" else "full_path_sum",
                          source=source,windows=len(chains))
                plan.append((meta,("sum",mode,chains,i,target)))
    return plan


def evaluate(board, plans):
    """Reuse bitsets per layout and endpoint; aggregate values once per family."""
    cache={}
    result=[]
    for p in plans:
        kind,mode,layout,*args=p
        if kind=="exact":
            key=(kind,mode)
            if key not in cache:
                cache[key]=masks(board[i] for i in layout)
            source,term,starts=args
            result.append(count(cache[key][source],term,starts))
        elif kind=="pair":
            a,b,permitted=args
            if not permitted:
                result.append(0)
                continue
            key=(kind,mode)
            if key not in cache:
                cache[key]=(masks(board[x] for x,y in layout),masks(board[y] for x,y in layout))
            left,right=cache[key]
            result.append(sum((left[a][x]&right[b][y]).bit_count() for x,y in permitted))
        else:
            source,target=args
            key=(kind,mode,source)
            if key not in cache:
                cache[key]=[str(sum(board[s][source] for s in chain)) for chain in layout]
            result.append(cache[key].count(target))
    return result


def build(pi,phi,rows=30,trials=TRIALS,targets=TARGETS):
    if type(rows) is not int or not 1<=rows<=30 or type(trials) is not int or not 1<=trials<=TRIALS:
        raise ValueError("invalid control budget")
    if (not isinstance(targets,(tuple,list)) or not 1<=len(targets)<=3
            or any(not isinstance(t,str) or not 1<=len(t)<=4 or not t.isascii()
                   or not t.isdigit() for t in targets) or len(set(targets))!=len(targets)):
        raise ValueError("invalid targets")
    if any(not isinstance(s,str) or len(s)<rows**2 or not s[:rows**2].isascii()
           or not s[:rows**2].isdigit() for s in (pi,phi)):
        raise ValueError("invalid board")
    targets=tuple(targets)
    plan=prepare(rows,targets)
    board=list(zip(map(int,pi[:rows**2]),map(int,phi[:rows**2])))
    observed=evaluate(board,[p for _,p in plan])
    # Cross-check every observed statistic against the accepted public engines.
    tables=lab.board(pi,phi,rows)
    expected={}
    for target in targets:
        for q in lab.examine(pi,phi,rows,tables,target,with_samples=False):
            meta=dict(target=target,family=q["mode"],operation="exact",source=q["source"],
                      reverse=q["reverse"],windows=q["windows"])
            expected[commitment(meta)]=q["hits"]
        for q in pr.arithmetic(pi,phi,target,rows)+pp.queries(pi,phi,target,rows):
            meta={k:v for k,v in q.items() if k not in ("hits","samples")}
            if meta["operation"]=="row_sum":
                meta["source"]=meta.pop("channels")[0]
            meta["target"]=target
            expected[commitment(meta)]=q["hits"]
    if len(plan)!=110*len(targets) or len(expected)!=len(plan) or any(
        expected.get(commitment(meta))!=n for (meta,_),n in zip(plan,observed)):
        raise ValueError("reference statistic mismatch")
    active=[i for i,n in enumerate(observed) if n]
    exceed=[0 if n else trials for n in observed]
    totals=[0]*len(plan)
    all_plans=[p for _,p in plan]
    rng=random.Random(SEED)
    for _ in range(trials):
        sample=board.copy()
        rng.shuffle(sample)
        # Zero observed counts have upper-tail p=1; means still computed for all.
        values=evaluate(sample,all_plans)
        for i,value in enumerate(values):
            totals[i]+=value
        for i in active:
            exceed[i]+=values[i]>=observed[i]
    size=len(plan)
    denominator=trials+1
    results=[dict(meta,hits=n,control_hit_sum=total,controls_at_least_observed=k,
                  p_numerator=k+1,adjusted_numerator=min(denominator,size*(k+1)))
             for (meta,_),n,total,k in zip(plan,observed,totals,exceed)]
    report=dict(schema=1,kind="inpinity-pyramid-controls",policy=POLICY,targets=list(targets),
                rows=rows,slots=rows**2,prefix_sha256=commitment([pi[:rows**2],phi[:rows**2]]),
                trials=trials,seed=SEED,family_size=size,p_denominator=denominator,
                correction="Bonferroni",null_model="uniform permutation of intact Pi/Phi slot pairs",
                selection="previously explored targets; not independent confirmation",
                adjusted_at_or_below_005=sum(20*q["adjusted_numerator"]<=denominator for q in results),
                results=results,learning_mutated=False,consensus_mutated=False,reward_reserved=False,
                local_only=True,semantic_evidence=False)
    return dict(report,report_sha256=commitment(report))


def run(trials=TRIALS):
    pi,phi=load_genesis()
    if commitment([pi[:30**2],phi[:30**2]])!=research.PREFIX:
        raise ValueError("genesis prefix mismatch")
    return build(pi,phi,trials=trials)
