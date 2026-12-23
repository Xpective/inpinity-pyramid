"""Bounded portable Pi/Phi source inventory. No private keys or arbitrary paths."""
from pathlib import Path
from knowledge import mathematical_graph as graph

MAX_BYTES=32*1024*1024
def collect(source_file,task):
    p=graph._scripts();w=p.w
    source=w.read(Path(source_file),65536)
    p.require(type(source) is dict and set(source)=={"job","roster","assignment","archive","history"},"portable source inventory")
    paths={k:Path(v).absolute() for k,v in source.items()}
    pins=task["parameters"]
    job,reg,assignment=p.history.inputs(paths["job"],pins["plan_sha256"],paths["roster"],pins["roster_sha256"],paths["assignment"],pins["assignment_sha256"])
    context=p.history.context(job,reg,assignment,paths["archive"],paths["history"],pins["history_head"])
    p.require(context["body"]["review"]["all_intervals_covered"],"portable work incomplete")
    n=len(job["ranges"]);count=context["body"]["checkpoints"]
    total=0
    def bounded(path,limit):
        nonlocal total
        obj=w.read(path,limit);total+=len(w.canonical(obj))
        p.require(total<=MAX_BYTES,"portable source budget")
        return obj
    contributions=[bounded(paths["archive"]/p.c.name(i),w.MAX_PART) for i in range(n)]
    reviews=[bounded(p.history.history_path(paths["history"],i),p.history.MAX_REPORT) for i in range(1,count+1)]
    return {"plan":job,"roster":reg,"assignment":assignment,"contributions":contributions,"history":reviews}

def materialize(data,task,root):
    p=graph._scripts();w=p.w
    p.require(type(data) is dict and set(data)=={"plan","roster","assignment","contributions","history"},"portable fields")
    p.require(len(w.canonical(data))<=MAX_BYTES,"portable source budget")
    pins=task["parameters"];job=data["plan"];reg=data["roster"];assignment=data["assignment"]
    p.require(job==w.plan(job["digits"],job["batch"]) and p.digest(job)==pins["plan_sha256"],"portable plan pin")
    p.require(reg==p.c.roster(pins["plan_sha256"],reg["keys"]) and p.digest(reg)==pins["roster_sha256"],"portable roster pin")
    p.require(assignment==p.history.assignment(job,reg) and p.digest(assignment)==pins["assignment_sha256"],"portable assignment pin")
    parts=data["contributions"];history=data["history"]
    p.require(type(parts) is list and len(parts)==len(job["ranges"]) and type(history) is list and 1<=len(history)<=p.history.MAX_HISTORY,"portable inventory count")
    root=Path(root).absolute();root.mkdir(mode=0o700)
    for name in ("job","archive","history"):(root/name).mkdir(mode=0o700)
    w.write_new(root/"job/plan.json",job);w.write_new(root/"roster.json",reg);w.write_new(root/"assignment.json",assignment)
    for i,entry in enumerate(parts):
        checked=p.c.verify(job,reg,entry)
        p.require(checked["index"]==i and checked["worker_public_key"]==assignment["assignments"][i]["worker_public_key"],"portable contribution order or assignment")
        w.write_new(root/"job"/w.part_name(i),entry["part"])
        w.write_new(root/"archive"/p.c.name(i),entry)
    for i,entry in enumerate(history,1):
        p.require(len(w.canonical(entry))<=p.history.MAX_REPORT,"portable review budget")
        w.write_new(p.history.history_path(root/"history",i),entry)
    return paths_at(root)

def paths_at(root):
    root=Path(root)
    return {k:str(root/v) for k,v in {"job":"job","roster":"roster.json","assignment":"assignment.json","archive":"archive","history":"history"}.items()}
