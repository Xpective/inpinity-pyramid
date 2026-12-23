"""Read-only dashboard binding existing verified components, not an atomic snapshot."""
from knowledge import mathematical_graph as graph, mathematical_geometry as geo, mathematical_genome as genome, mathematical_patterns as patterns, unified_genome as base

def build(home,selection,selection_pin,base_root,base_pin,requests,request_pin):
    p=graph._scripts();require=p.require
    require(type(requests) is list and len(requests)==3 and p.digest(requests)==request_pin,"dashboard request pin")
    require([x.get("kind") for x in requests]==["pyramid-row-v1","flower-distance-v1","celestial-triangle-v1"],"dashboard geometry inventory")
    g=graph.run(home,selection,selection_pin)
    companion=genome.bind(base.verify(base_root,base_pin),g,selection_pin,base_pin)
    reports=[]
    for request in requests:
        v=geo.study(home,selection,selection_pin,request,p.digest(request))
        require(v["body"]["graph_sha256"]==g["graph_sha256"],"graph changed during review")
        reports.append(v)
    control=patterns.study(g,requests[-1],p.digest(requests[-1]))
    require(control["body"]["celestial_report_sha256"]==reports[-1]["body"]["source"]["celestial_report_sha256"],"celestial evidence changed")
    body={"schema":"inpinity.unified-research-dashboard.v1","genesis_root":p.ROOT,"request_inventory_sha256":request_pin,
          "graph":g,"geometry":reports,"control_census":control,"genome":companion,
          "all_components_recomputed":True,"cross_store_atomic_capture":False,"physical_inference":False,
          "automatic_learning":False,"economic_rights":False,"production_authorized":False}
    require(len(p.w.canonical(body))<=8*1024*1024,"dashboard report budget")
    return {"body":body,"report_sha256":p.digest(body)}

def run(home,selection,selection_pin,base_root,base_pin,requests,request_pin):
    p=graph._scripts()
    return build(home,selection,selection_pin,base_root,base_pin,p.w.read(requests,65536),request_pin)
