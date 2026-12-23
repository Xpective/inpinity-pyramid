"""Descriptive finite control census. Shared controls are not independent.
Ranks are not p-values or physical evidence."""
from fractions import Fraction
from pathlib import Path
from knowledge import mathematical_graph as graph, celestial_lab as celestial

def distance(value,lo,hi):
    return max(Fraction(0),lo-value,value-hi)

def census(focus,controls,lo,hi):
    if not controls or not 0<lo<hi:raise ValueError("control inventory or interval")
    target=distance(focus,lo,hi)
    errors=[distance(x,lo,hi) for x in controls]
    closer=sum(x<target for x in errors);equal=sum(x==target for x in errors)
    return {"focus_distance":graph.rational(target),"controls":len(errors),
            "strictly_closer":closer,"tied":equal,"farther":len(errors)-closer-equal,
            "rank_including_focus":[1+closer,1+closer+equal],
            "control_fraction_at_least_as_close":graph.rational(Fraction(closer+equal,len(errors)))}

def study(g,request,pin):
    p=graph._scripts();require=p.require
    require(g["graph_sha256"]==p.digest(g["body"]) and p.digest(request)==pin,"pattern evidence pins")
    require(type(request) is dict and set(request)=={"kind","catalogue","catalogue_pin","focus","slots"}
            and request["kind"]=="celestial-triangle-v1" and type(request["catalogue"]) is str and 0<len(request["catalogue"])<=4096
            and type(request["slots"]) is int and 1<=request["slots"]<=10**12,"pattern request")
    c=celestial.run(Path(request["catalogue"]),request["catalogue_pin"],request["focus"],request["slots"])
    def ratio(row):
        s=row["sides_arcsec"];return None if s[0]==0 else Fraction(s[-1],s[0])
    focus=ratio(c["focus"]);require(focus is not None,"degenerate focus")
    controls=[ratio(x) for x in c["controls"]];valid=[x for x in controls if x is not None]
    require(bool(valid),"no valid control triangles")
    rows=[]
    for node in g["body"]["nodes"]:
        if node["kind"]!="strict-interval":continue
        v=node["value"];lo,hi=(Fraction(*map(int,v[k])) for k in ("lower","upper"))
        rows.append({"node":node["id"],"constant":v["subject"],**census(focus,valid,lo,hi)})
    require(bool(rows),"no certified constant bounds")
    body={"schema":"inpinity.pattern-control-census.v1","request_sha256":pin,"graph_sha256":g["graph_sha256"],
          "catalog_sha256":c["catalog_sha256"],"celestial_report_sha256":c["report_sha256"],"focus":c["focus"]["ids"],
          "focus_ratio":graph.rational(focus),"total_controls":len(controls),"valid_controls":len(valid),
          "excluded_degenerate_controls":len(controls)-len(valid),"comparisons":rows,
          "method":"distance-to-closed-rational-interval-descriptive-rank-v1",
          "focus_predeclared_before_analysis_verified":False,"independent_controls":False,"p_value_computed":False,
          "source_authenticity_verified":False,"physical_inference":False,"automatic_learning":False,
          "economic_rights":False,"production_authorized":False}
    return {"body":body,"report_sha256":p.digest(body)}

def run(home,selection,selection_pin,request,request_pin):
    p=graph._scripts()
    return study(graph.run(home,selection,selection_pin),p.w.read(request,65536),request_pin)
