"""Read-only, bounded research review suggestions; no admission or execution."""
from knowledge import pyramid_controls as pc, pyramid_lab as lab
from knowledge import pyramid_patterns as pp, pyramid_relations as pr, research
from pyramid_language import commitment, load_genesis


def evidence(pi,phi,rows,target):
    """Same query identities as the control engine, with actual samples."""
    result={}
    for q in lab.examine(pi,phi,rows,lab.board(pi,phi,rows),target):
        meta=dict(target=target,family=q["mode"],operation="exact",source=q["source"],
                  reverse=q["reverse"],windows=q["windows"])
        result[commitment(meta)]=(q["hits"],q["sample"])
    for q in pr.arithmetic(pi,phi,target,rows)+pp.queries(pi,phi,target,rows):
        meta={k:v for k,v in q.items() if k not in ("hits","samples")}
        if meta["operation"]=="row_sum":
            meta["source"]=meta.pop("channels")[0]
        meta["target"]=target
        result[commitment(meta)]=(q["hits"],q["samples"])
    return result


STAT_FIELDS=("hits","control_hit_sum","controls_at_least_observed",
             "p_numerator","adjusted_numerator")


def query_identity(q):
    return {k:v for k,v in q.items() if k not in STAT_FIELDS}


def build(pi,phi,rows=30,trials=pc.TRIALS):
    controls=pc.build(pi,phi,rows=rows,trials=trials)
    questions=[]
    for target in controls["targets"]:
        matching=[q for q in controls["results"] if q["target"]==target]
        positive=[q for q in matching if q["hits"]>0]
        selected=min(positive,key=lambda q:(q["p_numerator"],commitment(query_identity(q)))) if positive else None
        context=dict(target=target,tested_queries=len(matching),positive_queries=len(positive),
                     corrected_positive_queries=sum(20*q["adjusted_numerator"]<=controls["p_denominator"]
                                                    for q in matching),
                     selection="lowest unadjusted p among positive queries; exploratory")
        samples=[]
        if selected is not None:
            identity=query_identity(selected)
            n,samples=evidence(pi,phi,rows,target)[commitment(identity)]
            if n!=selected["hits"] or not samples:
                raise ValueError("review evidence mismatch")
            context["statistic"]=selected
            context["control_mean"]={"numerator":selected["control_hit_sum"],"denominator":trials}
            context["p_denominator"]=controls["p_denominator"]
            question=(f"Wie lässt sich der Befund zur Zahl {target} im Pfadtyp "
                      f"{selected['family']} ({selected['operation']}) nachvollziehen? "
                      "Was erlaubt der korrigierte p-Wert unter diesem Vergleichsmodell "
                      "auszusagen, und was nicht?")
        else:
            context["statistic"]=None
            question=(f"Warum gibt es für {target} in den untersuchten Varianten keine Treffer? "
                      "Welche Grenzen haben die definierten Pfade und Operationen?")
        refs=dict(control_report_sha256=controls["report_sha256"],
                  query_sha256=commitment(query_identity(selected)) if selected is not None else None,
                  evidence_sha256=commitment(samples))
        questions.append(dict(id=commitment(["pyramid-research-review-v1",target,refs]),
                              kind="numeric_observation_review",question=question,
                              context=context,evidence=samples,references=refs,
                              estimated_review_minutes=10,requires_human_review=True))
    refs=dict(control_report_sha256=controls["report_sha256"])
    questions.append(dict(id=commitment(["pyramid-research-review-v1","method",refs]),
                          kind="method_review",
                          question="Welche Eigenschaften bleiben bei der Permutation intakter Pi/Phi-Paare erhalten, welche gehen verloren? Wie würde eine vorab festgelegte unabhängige Prüfung aussehen?",
                          context=dict(family_size=controls["family_size"],trials=trials,
                                       corrected_positive_queries=controls["adjusted_at_or_below_005"],
                                       selection=controls["selection"],null_model=controls["null_model"]),
                          evidence=[],references=refs,estimated_review_minutes=10,
                          requires_human_review=True))
    report=dict(schema=1,kind="inpinity-pyramid-research-review",
                controls=controls,questions=questions,
                budget=dict(max_tasks=4,estimated_minutes_selected=40),
                decision="review_suggestions",activated=False,executed=False,promoted=False,
                learning_mutated=False,consensus_mutated=False,reward_reserved=False,
                semantic_evidence=False,local_only=True)
    return dict(report,report_sha256=commitment(report))


def run(trials=pc.TRIALS):
    pi,phi=load_genesis()
    if commitment([pi[:30**2],phi[:30**2]])!=research.PREFIX:
        raise ValueError("genesis prefix mismatch")
    return build(pi,phi,trials=trials)
