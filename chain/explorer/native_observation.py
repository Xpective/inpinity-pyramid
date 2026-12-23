"""Validate a narrow local observation. No independent proof verification."""
from datetime import datetime, timezone
from math import isqrt
import re
ROOT="ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"
def inspect(doc,pin,now=None):
    if (doc["Schema"]!="inpinity.local-native-observation.v1" or doc["GenesisSHA256"]!=pin
            or not re.fullmatch(r"inpinity-local-[a-f0-9]{24}",doc["Network"])
            or doc["LocalSingleValidator"] is not True or doc["ProductionAuthorized"] is not False
            or doc["PublicRPCEnabled"] is not False):
        raise ValueError("native observation identity")
    observed=datetime.fromisoformat(doc["ObservedAt"].replace("Z","+00:00"))
    age=((now or datetime.now(timezone.utc))-observed).total_seconds()
    if not -2<=age<=15:raise ValueError("native observation stale")
    p=doc["Point"];a=p["Settlement"];h=p["Height"]
    if (type(h) is not int or not 2<=h<2**53 or a["Height"]!=h or a["Ordinal"]!=h-1
            or p["GenesisRoot"]!=ROOT or p["MonetaryMembershipsVerified"]!=3
            or not all(re.fullmatch(r"[a-f0-9]{64}",p[k]) for k in ("AppHash","BlockHash","FollowingBlockHash","ArchivePin"))):
        raise ValueError("native checkpoint identity")
    keys=("Gross","RegularBurned","ExternalBurned","Net","ActualSupply","RarityHeld","RarityReserve")
    vals={}
    for k in keys:
        v=a[k]
        if not isinstance(v,str) or not re.fullmatch(r"0|[1-9][0-9]{0,77}",v):raise ValueError("native amount")
        vals[k]=int(v)
    if (vals["Gross"]-vals["RegularBurned"]-vals["ExternalBurned"]!=vals["Net"] or vals["Net"]!=vals["ActualSupply"]
            or vals["RarityHeld"]>vals["RarityReserve"] or vals["Gross"]>100_000_000_000*10**18):
        raise ValueError("native accounting")
    ordinal=h-1;row=isqrt(ordinal-1)+1;pos=ordinal-(row-1)**2
    scope="genesis_reference" if ordinal<=1_000_000 else "extension_unverified"
    if (doc["CandidateRow"],doc["CandidatePosition"],doc["GeometryStatus"])!=(row,pos,scope):raise ValueError("native candidate geometry")
    return {"schema":"inpinity.explorer.native-local.v1","network":doc["Network"],"genesis_sha256":pin,
            "observed_at":doc["ObservedAt"],"height":h,"app_hash":p["AppHash"],"ordinal":ordinal,
            "amounts":{k:a[k] for k in keys},"row":row,"position":pos,"geometry_status":scope,
            "reported_memberships":3,"independently_verified":False,"production_authorized":False}
