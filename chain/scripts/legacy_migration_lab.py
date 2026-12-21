"""Offline provenance and funded migration accounting; no chain queries or transfers."""
from block_evidence import ROOT,require,digest
import re
import json

def identifier(v):
    require(type(v) is str and re.fullmatch(r"[a-zA-Z0-9][a-zA-Z0-9._:-]{0,127}",v),"identifier")
    return v

def hash_value(v):
    require(type(v) is str and re.fullmatch("[a-f0-9]{64}",v),"hash")
    return v

def replay(registry,expected,claims):
    require(digest(registry)==expected and set(registry)=={"schema","genesis_root","assets"}
            and registry["schema"]=="inpinity.legacy-migration.study.v1" and registry["genesis_root"]==ROOT,"registry pin")
    require(type(registry["assets"]) is list and 1<=len(registry["assets"])<=1000 and len(claims)<=10000,"bounds")
    balances={};origins=set()
    for a in registry["assets"]:
        require(set(a)=={"id","source_network","source_asset","reserve_units","evidence"},"asset fields")
        key=(identifier(a["source_network"]),identifier(a["source_asset"]))
        id=identifier(a["id"]);hash_value(a["evidence"])
        require(key not in origins and id not in balances and type(a["reserve_units"]) is int and 0<=a["reserve_units"]<2**256,"duplicate asset or reserve")
        origins.add(key);balances[id]=a["reserve_units"]
    used=set();head=expected;allocations={}
    for c in claims:
        require(set(c)=={"asset","source_tx","source_index","destination","units","evidence"} and c["asset"] in balances,"claim fields")
        tx=hash_value(c["source_tx"]);hash_value(c["evidence"]);dest=identifier(c["destination"])
        index=c["source_index"];units=c["units"];id=c["asset"]
        require(type(index) is int and 0<=index<2**32 and type(units) is int and 0<units<=balances[id],"claim bound")
        ref=(id,tx,index)
        require(ref not in used,"source claim replay")
        used.add(ref);balances[id]-=units
        key=(id,dest);allocations[key]=allocations.get(key,0)+units;head=digest([head,c])
    return {"schema":registry["schema"],"registry_pin":expected,"head":head,
            "remaining":{k:str(v) for k,v in sorted(balances.items())},
            "allocations":[{"asset":k[0],"destination":k[1],"units":str(v)} for k,v in sorted(allocations.items())],
            "ownership_authenticated":False,"source_finality_verified":False,"legacy_contracts_activated":False,
            "assets_transferred":False,"execution_enabled":False}

def demo():
    reg={"schema":"inpinity.legacy-migration.study.v1","genesis_root":ROOT,
         "assets":[{"id":"fixture","source_network":"fixture-chain","source_asset":"fixture-token","reserve_units":1000,"evidence":"a"*64}]}
    return replay(reg,digest(reg),[{"asset":"fixture","source_tx":"b"*64,"source_index":0,"destination":"fixture-owner","units":100,"evidence":"c"*64}])
if __name__=="__main__":print(json.dumps(demo(),indent=2))
