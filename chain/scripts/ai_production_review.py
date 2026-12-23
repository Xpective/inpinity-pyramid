#!/usr/bin/env python3
"""Read-only AI production review for the current candidate source profile.

This is a source inventory and capacity calculation, not a release certificate.
Unexpected source changes require review; no activation switch is provided.
"""
import argparse
import hashlib
import json
from pathlib import Path
import re

SCHEMA="inpinity.ai.production-review.v1"
ROOT=Path(__file__).resolve().parents[2]
FILES={
    "app":"chain/app/app_config.go",
    "module":"chain/x/ai/module.go",
    "public":"chain/x/ai/keeper/checkpoint.go",
    "private":"chain/x/ai/keeper/private_genome.go",
    "legacy":"chain/x/ai/keeper/knowledge_genesis.go",
    "public_archive":"chain/x/ai/keeper/checkpoint_archive.go",
    "private_archive":"chain/x/ai/keeper/private_genome_archive.go",
    "keeper":"chain/x/ai/keeper/keeper.go",
    "model":"chain/x/ai/keeper/model.go",
    "learning":"chain/x/ai/keeper/learning.go",
    "public_tx":"chain/x/ai/keeper/knowledge_tx.go",
    "private_tx":"chain/x/ai/keeper/private_genome_tx.go",
}
YEAR_SECONDS=365*24*3600
WINDOW=100


def require(ok,message):
    if not ok:raise ValueError(message)


def constant(source,name):
    matches=re.findall(r"(?m)^const\s+"+name+r"\s*=\s*([0-9]+)\s*$",source)
    require(len(matches)==1,"review changed constant: "+name)
    return int(matches[0])


def capacity(rows,seconds,years):
    require(type(rows) is int and rows>0 and type(seconds) is int and 1<=seconds<=60
            and type(years) is int and 1<=years<=1000,"capacity input")
    blocks=years*YEAR_SECONDS//seconds
    windows=blocks//WINDOW
    return {"record_limit":rows,"window_blocks":WINDOW,"assumed_block_seconds":seconds,
            "assumed_year_days":365,"horizon_years":years,"horizon_windows":windows,
            "full_cadence_limit_seconds":rows*WINDOW*seconds,
            "full_cadence_limit_days_floor":rows*WINDOW*seconds//86400,
            "first_window_exceeding_row_limit":(rows+1)*WINDOW,
            "horizon_excess_records":max(0,windows-rows),
            "byte_budget_may_bind_earlier":True,"forecast_not_measured":True}


def inspect(root=ROOT,seconds=6,years=95):
    raw={k:(root/p).read_bytes() for k,p in FILES.items()}
    text={k:v.decode("utf-8") for k,v in raw.items()}
    # Deliberately profile-specific: do not infer safety from absent strings
    # or silently approve a new architecture after a source refactor.
    require("/chain/x/ai" not in text["app"],"regular AI wiring changed; new review required")
    require(text["module"].startswith("//go:build ai_knowledge_app && ai_knowledge_tx"),"module build profile changed")
    for marker in ("m.k.ExportKnowledgeGenesis(ctx)","m.k.InitKnowledgeGenesis(ctx",
                   "m.k.ExportPrivateGenomeGenesis(ctx)","m.k.InitPrivateGenomeGenesis(ctx",
                   "authtypes.NewModuleAddress(types.GovModuleName)"):
        require(marker in text["module"],"module integration changed")
    for kind in ("public","private"):
        require("k.checkAuthority(r.Authority)" in text[kind],"historical authority policy changed")
        require("window%100" in text[kind],"window policy changed")
    require("k.rejectPrivateGenomeExport(ctx)" in text["legacy"] and
            "checkpoint export requires a versioned codec" in text["legacy"],"legacy export policy changed")
    for kind in ("model","learning"):
        require("k.checkAuthority(m.Authority)" in text[kind],"model admission changed")
    require("authority    []byte" in text["keeper"],"authority representation changed")
    require("uint64(ctx.BlockHeight())-window>100" in text["private"],"private expiry changed")
    public_rows=constant(text["public_archive"],"maxCheckpointGenesisRows")
    private_rows=constant(text["private_archive"],"maxPrivateGenesisRows")
    gates=[
        ("AI-P0-01","regular_registration","blocked","tagged adapter only; compiled regular profile and store upgrade required"),
        ("AI-P0-02","complete_app_genesis","blocked","tagged complete AppModule codec added; full daemon export/import and height-preserving upgrade acceptance required"),
        ("AI-P0-03","historical_authority","blocked","current authority validates historical records; rotation history and proof compatibility required"),
        ("AI-P0-04","long_horizon_storage","blocked","bounded complete archives; streaming migration and state growth policy required"),
        ("AI-P0-05","admission_budgets","open","measure actual worst-case gas, wall time and memory; public delayed admission policy differs"),
        ("AI-P0-06","governance_and_keys","open","review stable governance authority or restricted delegation, rotation and emergency stop"),
        ("AI-P0-07","independent_recovery","open","separate machines and operator-administered backup/restore acceptance"),
        ("AI-P0-08","runtime_isolation","open","prove regular chain liveness with unavailable or malicious off-chain worker"),
        ("AI-P0-09","upgrade_and_reconciliation","open","scheduled upgrade, versioned state proof, rollback via forward corrective transition"),
        ("AI-P0-10","production_acceptance","open","independent binary/genesis/validator evidence and F1-F6 approval"),
    ]
    return {"schema":SCHEMA,"scope":"candidate_source_inventory_not_compiled_or_live_evidence",
            "source_sha256":{FILES[k]:hashlib.sha256(v).hexdigest() for k,v in raw.items()},
            "gates":[dict(id=i,area=a,status=s,reason=r) for i,a,s,r in gates],
            "public_capacity":capacity(public_rows,seconds,years),
            "private_capacity":capacity(private_rows,seconds,years),
            "regular_ai_wiring_observed":False,"live_state_inspected":False,
            "production_authorized":False,"migration_authorized":False}


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--block-seconds",type=int,default=6)
    p.add_argument("--years",type=int,default=95)
    a=p.parse_args()
    try:print(json.dumps(inspect(seconds=a.block_seconds,years=a.years),indent=2,sort_keys=True))
    except (OSError,ValueError,UnicodeError) as exc:p.error(str(exc))


if __name__=="__main__":main()
