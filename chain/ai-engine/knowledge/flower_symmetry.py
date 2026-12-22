"""Exact, read-only D6 Flower lattice research; never a consensus rule."""
import itertools
from pyramid_language import commitment

MAX_RING = (1 << 31) - 1
POLICY = "inpinity.flower.d6-clockwise-v1"


def point(q, t):
    if type(q) is not int or type(t) is not int or max(abs(q), abs(t), abs(q+t)) > MAX_RING:
        raise ValueError("axial bounds")
    return q, t


def transform(p, rotation, reflected=False):
    """Reflection across x axis, then clockwise multiples of 60 degrees."""
    q, t = point(*p)
    if type(rotation) is not int or not 0 <= rotation < 6 or type(reflected) is not bool:
        raise ValueError("D6 operation")
    if reflected:
        q, t = q+t, -t
    for _ in range(rotation):
        q, t = q+t, -q
    return point(q,t)


def norm(p):
    q,t = point(*p)
    return q*q+q*t+t*t


def distance(a,b):
    # Differences may exceed the single-cell ring bound.
    q,t = a[0]-b[0],a[1]-b[1]
    return q*q+q*t+t*t


def cell(p):
    q,t = point(*p)
    k = max(abs(q),abs(t),abs(q+t))
    if not k:
        return 0
    if q==k and -k<t<=0:
        side,step=0,-t
    elif t==-k and q>0:
        side,step=1,k-q
    elif q+t==-k and -k<q<=0:
        side,step=2,-q
    elif q==-k and 0<=t<k:
        side,step=3,t
    elif t==k and q<0:
        side,step=4,q+k
    elif q+t==k and 0<=q<k:
        side,step=5,q
    else:
        raise ValueError("axial ring")
    return 1+3*(k-1)*k+side*k+step


def analyze(points):
    if not isinstance(points,(tuple,list)) or not 1<=len(points)<=32:
        raise ValueError("pattern size")
    if any(not isinstance(p,(tuple,list)) or len(p)!=2 for p in points):
        raise ValueError("axial point shape")
    original=tuple(sorted(point(*p) for p in points))
    if len(set(original))!=len(original):
        raise ValueError("duplicate cell")
    images=[]
    for reflected in (False,True):
        for rotation in range(6):
            image=tuple(sorted(transform(p,rotation,reflected) for p in original))
            images.append(image)
    unique=sorted(set(images))
    stabilizer=sum(x==original for x in images)
    distances=sorted(distance(a,b) for a,b in itertools.combinations(original,2))
    norms=sorted(norm(p) for p in original)
    for image in unique:
        if sorted(distance(a,b) for a,b in itertools.combinations(image,2))!=distances or sorted(norm(p) for p in image)!=norms:
            raise ValueError("invariant mismatch")
    if len(unique)*stabilizer!=12:
        raise ValueError("orbit-stabilizer mismatch")
    def encode(shape):
        return [[str(q),str(t)] for q,t in shape]
    canonical=encode(unique[0])
    pattern_pin=commitment({"profile":POLICY,"canonical":canonical})
    report={"schema":1,"kind":"inpinity-flower-symmetry-study","profile":POLICY,
            "input":encode(original),"canonical":canonical,"pattern_sha256":pattern_pin,
            "orbit_size":len(unique),"stabilizer_size":stabilizer,
            "cell_indices":[str(cell(p)) for p in original],
            "squared_distances":[str(d) for d in distances],
            "squared_origin_norms":[str(d) for d in norms],
            "address_space":"flower-axial-not-pyramid-slot",
            "decision":"deterministic_geometry_only","learning_mutated":False,
            "consensus_mutated":False,"reward_reserved":False}
    return dict(report,report_sha256=commitment(report))


def run(values):
    if not 1<=len(values)<=32:
        raise ValueError("pattern size")
    import re
    points=[]
    for v in values:
        if not re.fullmatch(r"(?:0|-?[1-9][0-9]{0,9}),(?:0|-?[1-9][0-9]{0,9})",v):
            raise ValueError("expected q,t")
        points.append(tuple(map(int,v.split(","))))
    return analyze(points)
