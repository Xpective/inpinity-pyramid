"""Fixed alternating diagonal paths and whole-path sums; descriptive only."""
from contextlib import closing
from pathlib import Path

from knowledge import numeric_index as ni, pyramid_lab as lab, research
from knowledge.alignment_numbers import SOURCES, masks, count
from knowledge.alignment_paths import allowed
from knowledge_search import paths
from pyramid_language import commitment, load_genesis

ZIGZAG = ("zigzag_plus", "zigzag_minus")
AGGREGATES = ("vertical", "left", "right")


def zigzag_paths(rows, mode):
    """Zero-based maximal paths; step alternates by absolute row parity."""
    if type(rows) is not int or not 1 <= rows <= 1000 or mode not in ZIGZAG:
        raise ValueError("invalid zigzag layout")
    sign = 1 if mode == "zigzag_plus" else -1

    def step(row):
        return sign if row % 2 else -sign

    for row in range(1, rows + 1):
        for col in range(1-row, row):
            if row > 1 and abs(col-step(row-1)) <= row-2:
                continue
            path = []
            c = col
            for r in range(row, rows+1):
                if abs(c) >= r:
                    break
                path.append((r-1)**2+r-1+c)
                c += step(r)
            yield tuple(path)


def exact_queries(pi, phi, target, rows):
    pairs = list(zip(map(int, pi[:rows**2]), map(int, phi[:rows**2])))
    result = []
    for mode in ZIGZAG:
        chains = list(zigzag_paths(rows, mode))
        order, spans = [], []
        for chain in chains:
            spans.append((len(order), len(chain)))
            order.extend(chain)
        if sorted(order) != list(range(rows**2)):
            raise ValueError("zigzag partition mismatch")
        tables = masks(pairs[i] for i in order)
        windows = sum(max(0,len(chain)-len(target)+1) for chain in chains)
        for reverse in (False, True):
            term = tuple(map(int, target[::-1] if reverse else target))
            for idx, source in enumerate(SOURCES):
                hits = count(tables[idx], term, allowed(spans,len(target)))
                samples = []
                if hits:
                    for chain in chains:
                        ordered = chain[::-1] if reverse else chain
                        for start in range(len(ordered)-len(target)+1):
                            section = ordered[start:start+len(target)]
                            chosen = []
                            for s,digit in zip(section,map(int,target)):
                                a = source != "phi" and pairs[s][0] == digit
                                b = source != "pi" and pairs[s][1] == digit
                                if not (a or b):
                                    break
                                chosen.append("both" if a and b else "pi" if a else "phi")
                            else:
                                samples.append(dict(slots=[s+1 for s in section],sources=chosen,
                                                    coordinates=[lab.coordinate(s+1) for s in section]))
                                if len(samples)==3:
                                    break
                        if len(samples)==3:
                            break
                if len(samples)!=min(3,hits):
                    raise ValueError("zigzag count and sample mismatch")
                result.append(dict(family=mode,operation="exact",source=source,
                                   reverse=reverse,windows=windows,hits=hits,samples=samples))
    return result


def aggregate_queries(pi, phi, target, rows):
    result=[]
    for mode in AGGREGATES:
        chains=[tuple(p) for p in paths(rows,mode) if len(p)>=2]
        for source,digits in (("pi",pi),("phi",phi)):
            hits=0
            samples=[]
            for chain in chains:
                values=[int(digits[s]) for s in chain]
                total=sum(values)
                if str(total)==target:
                    hits+=1
                    if len(samples)<3:
                        samples.append(dict(slots=[s+1 for s in chain],values=values,total=total,
                                            coordinates=[lab.coordinate(s+1) for s in chain]))
            result.append(dict(family=mode,operation="full_path_sum",source=source,
                               windows=len(chains),hits=hits,samples=samples))
    return result


def queries(pi,phi,target,rows=30):
    if type(rows) is not int or not 1<=rows<=30:
        raise ValueError("invalid row budget")
    if (not isinstance(target,str) or not 1<=len(target)<=384
            or not target.isascii() or not target.isdigit()):
        raise ValueError("invalid target")
    if any(not isinstance(s,str) or len(s)<rows**2 or not s[:rows**2].isascii()
           or not s[:rows**2].isdigit() for s in (pi,phi)):
        raise ValueError("invalid board")
    return exact_queries(pi,phi,target,rows)+aggregate_queries(pi,phi,target,rows)


def build(dictionary,index,info,pi,phi,target,rows=30):
    results=queries(pi,phi,target,rows)
    report=dict(info,schema=1,kind="inpinity-pyramid-patterns",target=target,
                rows=rows,slots=rows**2,prefix_sha256=commitment([pi[:rows**2],phi[:rows**2]]),
                index_progress=ni.progress(index,info),
                dictionary_matches=ni.lookup(dictionary,index,info,target),
                queries=results,query_count=len(results),
                positive_queries=sum(q["hits"]>0 for q in results),
                policy="alternating-absolute-row-parity-v1; maximal straight paths length>=2",
                statistical_control="not_run; descriptive screening only",
                local_only=True,learning_mutated=False,consensus_mutated=False,
                reward_reserved=False,source_verified=False)
    return dict(report,report_sha256=commitment(report))


def run(home,language,target,source=None):
    pi,phi=load_genesis()
    if commitment([pi[:30**2],phi[:30**2]])!=research.PREFIX:
        raise ValueError("genesis prefix mismatch")
    home=Path(home)
    with closing(ni.readonly(home/"dictionaries.sqlite")) as dictionary, \
         closing(ni.readonly(home/"numeric-index"/"index.sqlite")) as index:
        return build(dictionary,index,ni.source_info(dictionary,language,source),pi,phi,target)
