"""Exact rational comparisons with existing geometry, never physical inference."""
from fractions import Fraction
from pathlib import Path
from knowledge import mathematical_graph as graph, flower_symmetry as flower, celestial_lab as celestial

def compare(bounds,ratio,squared=False):
    out=[]
    for node in bounds:
        v=node["value"]
        lo,hi=(Fraction(*map(int,v[k])) for k in ("lower","upper"))
        if squared:lo,hi=lo*lo,hi*hi
        verdict="below" if ratio<=lo else "above" if ratio>=hi else "inside-certified-interval"
        out.append({"node":node["id"],"constant":v["subject"],"comparison":verdict})
    return out

def study(home,selection,selection_pin,request,request_pin):
    p=graph._scripts();require=p.require
    require(type(request) is dict and p.digest(request)==request_pin,"geometry request pin")
    kind=request.get("kind")
    if kind=="pyramid-row-v1":
        require(set(request)=={"kind","slot"} and type(request["slot"]) is int and 1<=request["slot"]<=10**12,"candidate slot budget")
        from native_row_economy import coordinate
        c=coordinate(request["slot"])
        require((c["row"]-1)**2+c["position"]==request["slot"] and c["mirror"]+c["position"]==2*c["row"],"pyramid geometry invariant")
        ratio=Fraction(c["width"],c["row"])
        source={"slot":str(request["slot"]),"coordinate":c,"address_space":"candidate-pyramid-slot","consensus_slot_verified":False}
        metric="row-width-over-row";squared=False
    elif kind=="flower-distance-v1":
        require(set(request)=={"kind","points"},"Flower geometry request")
        f=flower.analyze(request["points"]);ds=list(map(int,f["squared_distances"]))
        require(ds and ds[0]>0,"at least two distinct Flower cells")
        ratio=Fraction(ds[-1],ds[0]);metric="longest-over-shortest-distance-squared";squared=True
        source={"pattern_sha256":f["pattern_sha256"],"orbit_size":f["orbit_size"],"stabilizer_size":f["stabilizer_size"],
                "address_space":f["address_space"],"squared_distances":f["squared_distances"]}
    elif kind=="celestial-triangle-v1":
        require(set(request)=={"kind","catalogue","catalogue_pin","focus","slots"} and type(request["catalogue"]) is str and 0<len(request["catalogue"])<=4096
                and type(request["slots"]) is int and 1<=request["slots"]<=10**12,"celestial request")
        c=celestial.run(Path(request["catalogue"]),request["catalogue_pin"],request["focus"],request["slots"])
        sides=c["focus"]["sides_arcsec"];require(sides[0]>0,"degenerate celestial ratio")
        ratio=Fraction(sides[-1],sides[0]);metric="rounded-arcsecond-longest-over-shortest";squared=False
        source={"catalog_sha256":c["catalog_sha256"],"celestial_report_sha256":c["report_sha256"],"focus":c["focus"]["ids"],
                "sides_arcsec":sides,"source_evidence":c["source_evidence"],"limitations":c["limitations"]}
    else:raise ValueError("unsupported geometry research")
    g=graph.run(home,selection,selection_pin)
    bounds=[n for n in g["body"]["nodes"] if n["kind"]=="strict-interval"]
    require(bool(bounds),"certified constant bounds required")
    body={"schema":"inpinity.mathematical-geometry-review.v1","request_sha256":request_pin,"graph_sha256":g["graph_sha256"],
          "kind":kind,"metric":metric,"ratio":graph.rational(ratio),"compare_squared_bounds":squared,
          "source":source,"comparisons":compare(bounds,ratio,squared),
          "inside_interval_is_not_equality":True,"physical_inference":False,"consensus_mutated":False,
          "automatic_learning":False,"economic_rights":False,"production_authorized":False}
    return {"body":body,"report_sha256":p.digest(body)}

def run(home,selection,selection_pin,request,request_pin):
    p=graph._scripts()
    return study(home,selection,selection_pin,p.w.read(request,65536),request_pin)
