#!/usr/bin/env python3
"""Offline testnet readiness composition. No binary execution or deployment.

Use existing release_check.py reports from separately controlled builds.
A hash comparison cannot establish independent builders or operator approval.
"""
import argparse
import hashlib
import json
from pathlib import Path
import re
import tomllib

from block_evidence import ROOT, digest, require
from native_migration_inventory import unique
from upgrade_manifest_lab import binary_hash
import deployment_profile as deployment
from documentation_audit import production_gates, PRODUCTION_GATES as GATES

SCHEMA="inpinity.public-testnet-readiness.study.v1"
NETWORK=re.compile(r"inpinity-testnet-[a-z0-9][a-z0-9-]{0,30}")
SHA=re.compile(r"[a-f0-9]{64}")
REV=re.compile(r"[a-f0-9]{40}")
ROLES=("validator","rpc","archive")
MAX_DOC=4*1024*1024


def bounded(path,limit=MAX_DOC):
    with path.open("rb") as f:raw=f.read(limit+1)
    require(0<len(raw)<=limit,"input size")
    return raw


def load(path):
    return json.loads(bounded(path),object_pairs_hook=unique)


def release_pair(reports,pin,binaries,genesis,network,revision):
    require(type(network) is str and NETWORK.fullmatch(network),"separate testnet chain ID required")
    require(type(revision) is str and REV.fullmatch(revision),"release revision")
    require(type(pin) is str and SHA.fullmatch(pin),"release fingerprint required")
    require(len(reports)==len(binaries)==2 and binaries[0].resolve()!=binaries[1].resolve()
            and not binaries[0].samefile(binaries[1]),"two separate binary files required")
    raw=bounded(genesis,64*1024*1024)
    genesis_doc=json.loads(raw,object_pairs_hook=unique)
    require(genesis_doc["chain_id"]==network,"wrong genesis network")
    genesis_sha=hashlib.sha256(raw).hexdigest()
    from release_check import bank_summary
    bodies=[]
    for report,binary in zip(reports,binaries):
        b=report["release"];c=b["compiled"]
        require(report["fingerprint"]==pin==digest(b) and b["schema"]=="inpinity.release-check.v1",
                "release fingerprint mismatch")
        require(b["identity"]["chain_id"]==network and b["identity"]["genesis_slot_root"]==ROOT
                and b["genesis_sha256"]==genesis_sha and b["genesis_bytes"]==len(raw),"Genesis identity mismatch")
        require(b["source"]["checkout"]==revision==c["vcs.revision"] and c["vcs.modified"]=="false",
                "compiled source provenance mismatch")
        require(c["schema"]=="inpinity.compiled.v1" and c["block"]==11
                and all(type(v) is int and v>=0 for v in c["modules"].values()),"invalid compiled profile")
        require(b["denom"]==genesis_doc["app_state"]["staking"]["params"]["bond_denom"]
                ==genesis_doc["app_state"]["mint"]["params"]["mint_denom"],"denomination mismatch")
        require(type(genesis_doc["app_state"].get("bank")) is dict and type(b.get("bank")) is dict,
                "missing bank data in Genesis or release report")
        bank=bank_summary(genesis_doc["app_state"]["bank"],b["denom"])
        require(digest(bank)==digest(b["bank"]), "Genesis supply mismatch")
        sha,n=binary_hash(binary)
        require(sha==b["binary_sha256"] and n==b["binary_bytes"],"binary bytes mismatch")
        bodies.append(b)
    require(bodies[0]==bodies[1],"different release bodies")
    b=bodies[0]
    return {"fingerprint":pin,"revision":revision,"network":network,"genesis_sha256":genesis_sha,
            "genesis_root":ROOT,"binary_sha256":b["binary_sha256"],"denom":b["denom"],
            "bank":bank,"module_versions":b["compiled"]["modules"],"byte_identical_build_outputs":True,
            "independent_builders_authenticated":False,
            "native_module_and_denom_reported":b["denom"]=="uinpi" and b["compiled"]["modules"].get("inpinity_monetary",0)>0,
            # A reported module name and Genesis denom do not establish power
            # reduction, mint isolation, lifecycle wiring or a regular release.
            "regular_native_profile_observed":False,"native_policy_authorized":False}


def audit_configs(config,app,role,release):
    """Check selected explicit local bindings; not OS/network attestation."""
    require(role in ROLES,"unsupported role")
    rpc=config["rpc"];p2p=config["p2p"]
    def local(value,scheme):
        require(type(value) is str and re.fullmatch(re.escape(scheme)+r"127\.0\.0\.1:[1-9][0-9]{0,4}",value)
                and int(value.rsplit(":",1)[1])<=65535,"non-loopback service binding")
    local(rpc["laddr"],"tcp://")
    require(rpc["unsafe"] is False,"unsafe RPC")
    require(rpc["pprof_laddr"]=="","pprof must be disabled")
    require(p2p["allow_duplicate_ip"] is False and p2p["pex"] is False,"unsafe peer discovery profile")
    # Require explicit local addresses even if services disabled so that a
    # future config-only enablement does not expose a raw daemon interface.
    local(app["api"]["address"],"tcp://")
    local(app["grpc"]["address"],"")
    require(app["api"]["swagger"] is False and app["api"]["enabled-unsafe-cors"] is False,"unsafe REST settings")
    require(config["instrumentation"]["prometheus"] is False,"public metrics not reviewed")
    if role=="validator":
        require(app["api"]["enable"] is False and app["grpc"]["enable"] is False,"validator public API enabled")
        require(type(p2p["persistent_peers"]) is str and bool(p2p["persistent_peers"].strip()),"validator sentry peers required")
    if role=="archive":
        require(app["pruning"]=="nothing" and config["tx_index"]["indexer"]=="kv","archive retention profile")
    require(release["denom"] in ("stake","uinpi"),"unsupported testnet denomination")
    return {"role":role,"config_sha256":digest(config),"app_config_sha256":digest(app),
            "release_fingerprint":release["fingerprint"],"selected_local_bindings_checked":True,
            "expected_role":deployment.profile()["roles"][role],"actual_signer_keys_checked":False,
            "firewall_tls_rate_limits_verified":False,"live_service_verified":False}


def checklist(text):
    return production_gates(text)

REQUIRED_CI_WORKFLOWS=("repository-checks","go-ci","sc-reference")

def ci_observations(ci,revision):
    require(type(ci) is list and len(ci)<=len(REQUIRED_CI_WORKFLOWS),"CI inventory")
    rows={}
    run_ids=set()
    for row in ci:
        require(type(row) is dict and set(row)=={"name","head_sha","id","status","conclusion"} and
                row["name"] in REQUIRED_CI_WORKFLOWS and row["name"] not in rows
                and row["head_sha"]==revision and type(row["id"]) is int and row["id"]>0
                and row["id"] not in run_ids,"CI revision or run mismatch")
        require(row["status"] in ("queued","in_progress","completed") and
                (row["conclusion"] in ("success","failure","cancelled","skipped","timed_out","neutral","action_required","stale","startup_failure")
                 if row["status"]=="completed" else row["conclusion"] is None),"invalid CI status")
        rows[row["name"]]=dict(row)
        run_ids.add(row["id"])
    return [{"name":name,"reported":rows.get(name),"source_authenticated":False}
            for name in REQUIRED_CI_WORKFLOWS]


def ci_blockers(observations):
    """Classify supplied CI reports, never authenticate them."""
    blockers=[]
    for row in observations:
        report=row["reported"]
        if report is None:
            blockers.append(row["name"]+":missing")
        elif report["status"]!="completed":
            blockers.append(row["name"]+":"+report["status"])
        elif report["conclusion"]!="success":
            blockers.append(row["name"]+":"+report["conclusion"])
    # Even green detached reports do not prove the actual release.
    return blockers


def protocol_profile(release, scope, registry, capability):
    """Bind the existing release pair and H2.1 artifact, without executing a daemon."""
    blockers = []
    matches = [e for e in registry["entries"] if e["gate_id"] == "H2.1" and e["kind"] == "capability"]
    artifact = None
    if capability is None:
        blockers.append("capability:missing")
    else:
        sha = hashlib.sha256(capability).hexdigest()
        require(len(matches) == 1 and matches[0]["artifact_sha256"] == sha and
                matches[0]["result"] == "pass", "missing or conflicting capability evidence")
        doc = json.loads(capability, object_pairs_hook=unique)
        require(doc["status"] == "TYPED_SELECTOR_REVIEW_ONLY" and doc["production_authorized"] is False
                and type(doc["sites"]) is list and doc["sites"] and SHA.fullmatch(doc["capability_sha256"])
                and doc["capability_sha256"] != "0"*64, "invalid typed inventory")
        artifact = {"artifact_sha256": sha, "reported_capability_sha256": doc["capability_sha256"]}
    if not release["native_module_and_denom_reported"]:
        blockers.append("native_profile:missing")
    if not release["bank"]["declared"]:
        blockers.append("supply:undeclared")
    if not release["module_versions"].get("pyramid"):
        blockers.append("pyramid:missing")
    disabled = {"evm", "feemarket", "erc20", "vm", "cosmos_evm", "inpinity_evm"}
    for module in sorted(release["module_versions"]):
        if module.lower() in disabled:
            blockers.append("DEC-022:unexpected_module:" + module)
    profile = {"release": release, "scope": scope, "capability": artifact,
               "evidence_manifest_sha256": registry["manifest_sha256"],
               "native_decimals_target": 18, "native_decimals_verified": False,
               "blockers": blockers + ["DEC-002:open", "DEC-007:open", "DEC-008:activation_open",
                                       "module_permissions:unverified", "operator_approval:missing"],
               "source_authenticated": False, "deployment_authorized": False}
    return {"profile": profile, "profile_sha256": digest(profile)}


def build(release,configs,masterplan,ci,*,evidence=None,evidence_pin=None,capability=None,profile_pin=None):
    from mainnet_readiness import evidence_review, gate_diagnostics, release_scope
    require(len(configs)==3 and {c["role"] for c in configs}==set(ROLES)
            and all(c["release_fingerprint"]==release["fingerprint"] for c in configs),"role coverage mismatch")
    gates=checklist(masterplan)
    observations=ci_observations(ci,release["revision"])
    registry=evidence_review(evidence,evidence_pin,release["revision"],gates)
    scope=release_scope(bounded(Path(__file__).resolve().parents[2]/"docs/OPEN_DECISIONS.md").decode())
    dna=protocol_profile(release,scope,registry,capability)
    if profile_pin is not None:
        require(dna["profile_sha256"]==profile_pin, "protocol profile mismatch")
    body={"schema":SCHEMA,"protocol_dna":dna,"profile_pin_matched":profile_pin is not None,
          "gate_diagnostics":gate_diagnostics(gates,registry,observations),"status":"REVIEW_REQUIRED_NO_PUBLIC_LAUNCH",
          "release":release,"configuration_checks":sorted(configs,key=lambda c:c["role"]),
          "ci":observations,"reported_ci_blockers":ci_blockers(observations),
          "ci_source_authenticated":False,
          "wallet_signing_verified":False,"faucet_funding_and_limits_verified":False,
          "creator_amm_vertical_slice_verified":False,
          "independent_validator_recovery_verified":False,
          "masterplan_sha256":hashlib.sha256(masterplan.encode()).hexdigest(),
          "fundament_gates":gates[:24],"harmonized_gates":gates[24:],
          "document_open":sum(not r["document_checked"] for r in gates),
          "formal_acceptance_verified":0,
          "public_testnet_requirements":[
            "regular native daemon and separately approved testnet genesis",
            "four independently administered validators with unique keys and failure domains",
            "independently pinned release and signed historical AppHash comparison",
            "TLS read-only gateway with method allowlist, limits and no local AI write routes",
            "separate testnet wallet signing and prefunded rate-limited faucet with no production mint authority",
            "signed funded citizen/creator/tokenfactory/AMM vertical slice with proof and rollback checks",
            "verified snapshots, recovery and same-chain daemon upgrade drill",
            "proposed 30-day observation window, signed incident and capacity report",
            "explicit owner authorization before public launch or mainnet activation"],
          "public_gateway_deployed":False,"public_testnet_ready":False,
          "mainnet_ready":False,"deployment_authorized":False,"migration_authorized":False}
    return {"body":body,"report_sha256":digest(body)}


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--release",type=Path,action="append",required=True)
    parser.add_argument("--binary",type=Path,action="append",required=True)
    parser.add_argument("--expect-release",required=True)
    parser.add_argument("--genesis",type=Path,required=True)
    parser.add_argument("--network",required=True)
    parser.add_argument("--revision",required=True)
    parser.add_argument("--role-config",nargs=3,action="append",metavar=("ROLE","CONFIG_TOML","APP_TOML"),required=True)
    parser.add_argument("--ci",type=Path,required=True,help="Supplied workflow observation JSON; not authenticated")
    parser.add_argument("--masterplan",type=Path,default=Path(__file__).resolve().parents[2]/"docs/CRITICAL_PRODUCTION_MASTERPLAN_V1.md")
    parser.add_argument("--evidence",type=Path)
    parser.add_argument("--expect-evidence")
    parser.add_argument("--capabilities",type=Path)
    parser.add_argument("--expect-profile",help="Independently retained protocol profile SHA-256")
    args=parser.parse_args()
    release=release_pair([load(p) for p in args.release],args.expect_release,args.binary,
                         args.genesis,args.network,args.revision)
    profiles=[audit_configs(tomllib.loads(bounded(Path(c)).decode()),tomllib.loads(bounded(Path(a)).decode()),r,release)
              for r,c,a in args.role_config]
    print(json.dumps(build(release,profiles,bounded(args.masterplan).decode(),load(args.ci),
                           evidence=load(args.evidence) if args.evidence else None,
                           evidence_pin=args.expect_evidence,profile_pin=args.expect_profile,
                           capability=bounded(args.capabilities,16*1024*1024) if args.capabilities else None),indent=2,sort_keys=True))


if __name__=="__main__":
    main()
