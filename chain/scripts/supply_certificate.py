#!/usr/bin/env python3
"""Bind actual CI fixture summaries and source inventory, not a release approval.

Hashes authenticate bytes relative to retained pins. They do not authenticate
the runner, prove execution, resolve lexical call sites, or reverify raw
Comet/ICS23 proofs (these summaries do not contain the raw proofs).
"""
import argparse
from collections import Counter
import hashlib
import json
from pathlib import Path
import re
import tempfile

import relay_journal as journal
import relay_ci_import as relay_import
import relay_fixture_journal as relay_fixture
import supply_inventory_integrity as inventory_integrity
from block_evidence import ROOT, digest, require

SCHEMA="inpinity.supply-certificate-review.v1"
MAX=relay_import.REPORT_LIMIT
KINDS=("registry","ibc","migration")
SOURCE="inpinity-native-release-review"
DEST="inpinity-ibc-review-destination-1"

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def unique(pairs):
    out=dict(pairs)
    require(len(out)==len(pairs),"duplicate JSON key")
    return out

def decode(raw):
    require(type(raw) is bytes and 0<len(raw)<=MAX,"artifact size")
    obj=json.loads(raw,object_pairs_hook=unique)
    require(type(obj) is dict,"artifact object")
    return obj

def pin(v):
    require(type(v) is str and re.fullmatch("[a-f0-9]{64}",v),"artifact hash")
    return v

def uint(v):
    require(type(v) is int and 0<=v<2**63,"invalid integer")
    return v

def amount(v):
    require(type(v) is str and re.fullmatch("0|[1-9][0-9]{0,77}",v),"invalid amount")
    n=int(v)
    require(n.bit_length()<=256,"amount overflow")
    return n

def flags(obj,yes=(),no=()):
    for k in yes:require(obj[k] is True,"missing positive flag: "+k)
    for k in no:require(obj[k] is False,"unsafe flag: "+k)

def registry(r):
    require(r["Schema"]=="inpinity.supply-path-inventory.study.v1","inventory schema")
    c=r["Coverage"]
    require(c["Schema"]=="inpinity.supply-coverage-review.v1","coverage schema")
    flags(r,no=("RuntimeCoverageVerified","ProductionAuthorized","ReleaseReady"))
    flags(c,no=("RuntimeCoverageVerified","ProductionAuthorized","ReleaseReady"))
    require(pin(c["SourceSHA256"])==pin(r["SourceSHA256"]),"source hash mismatch")
    sites,entries=r["Sites"],c["Entries"]
    require(0<len(sites)<=20000 and len(sites)==len(entries)==uint(c["Total"])==uint(c["Pending"]),"coverage count")
    ids=set();groups=Counter()
    for i,(site,entry) in enumerate(zip(sites,entries)):
        identity=pin(entry["ID"])
        require(identity not in ids and uint(entry["SiteIndex"])==i and entry["Category"]==site["Review"]
                and entry["Status"]=="OPEN_SITE_REVIEW","site coverage identity")
        ids.add(identity);groups[site["Review"]]+=1
    require(groups["UNCLASSIFIED_MANUAL_REVIEW"]==uint(c["Unclassified"])
            and groups["IBC_NATIVE_ESCROW_VOUCHER_SEPARATION_REVIEW"]>0,"review groups")
    result={"source_sha256":pin(r["SourceSHA256"]),"registry_sha256":pin(c["RegistrySHA256"]),
            "open_sites":len(sites),"unclassified":c["Unclassified"],"groups":dict(groups)}
    # Historical v1 summaries remain reproducible. New import-aware reports
    # must pass independent canonical ID and summary-digest checks.
    if "DependencyReview" in r:
        result["inventory_integrity"]=inventory_integrity.verify(r)
    return result

def receipts(rows,expected,networks,seen):
    require(len(rows)==len(expected),"receipt count")
    for row,(kind,network) in zip(rows,expected):
        require(row["Transition"]==kind and row["Network"]==networks[network] and uint(row["Height"])>1,"receipt identity")
        tx=pin(row["TxSHA256"]);pin(row["FollowingBlockHash"])
        require(tx not in seen,"duplicate transaction receipt");seen.add(tx)

def ibc(r):
    require(r["schema"]=="inpinity.native-bilateral-client-review.v1" and r["genesis_root"]==ROOT,"IBC schema/root")
    flags(r,("separate_consensus_engines","packet_relay_completed"),
          ("separate_os_processes","independent_operators_authenticated","production_authorized"))
    require(len(r["directions"])==2,"IBC directions")
    networks=(SOURCE,DEST);seen=set()
    for i,p in enumerate(r["directions"]):
        require((p["Source"],p["Destination"])==(networks[i],networks[1-i]) and p["ClientID"]=="07-tendermint-0"
                and uint(p["SourceHeight"])==2 and uint(p["DestinationHeight"])>1 and uint(p["MembershipsVerified"])==3,"client review")
        flags(p,("InvalidUpdateRejected","ClientCommitted","DestinationMembershipVerified"))
        for k in ("CreateTx","UpdateTx"):
            tx=pin(p[k]);require(tx not in seen,"duplicate client transaction");seen.add(tx)
        pin(p["SourceAppHash"]);pin(p["DestinationAppHash"])
    h=r["handshake"];t=h["Transfers"]
    flags(h,("BothConnectionsOpen","BothChannelsOpen","WrongConnectionPathRejected","WrongChannelVersionRejected","ReplayRejected","PacketRelayCompleted"),("ProductionAuthorized",))
    require((h["ConnectionA"],h["ConnectionB"],h["ChannelA"],h["ChannelB"])==("connection-0","connection-0","channel-0","channel-0"),"channel identity")
    require((uint(h["ClientUpdates"]),uint(h["StateMemberships"]),uint(h["NonMemberships"]))==(8,8,0),"handshake counters")
    receipts(h["Receipts"],[(prefix+"_"+suffix,i%2) for prefix in ("connection","channel") for i,suffix in enumerate(("init","try","ack","confirm"))],networks,seen)
    flags(t,("ForgedSuccessAckRejected","DuplicateErrorAckConserved","PrematureTimeoutRejected","DuplicateTimeoutConserved",
             "BadPayloadRejected","DuplicateReceiveConserved","DuplicateAckConserved","NativeLedgerConserved","TimeoutTested"),("ProductionAuthorized",))
    require(tuple(uint(t[k]) for k in ("PacketsSettled","TimeoutsSettled","ErrorAcksSettled","ClientUpdates","StateMemberships","NonMemberships"))==(3,2,2,14,10,4),"packet counters")
    expected=[]
    for src,kind in ((0,"packet"),(1,"packet"),(0,"timeout"),(1,"timeout"),(0,"error_ack"),(1,"error_ack"),(1,"packet")):
        expected.append((kind+"_send",src))
        if kind=="timeout":expected.append(("timeout_refund",src))
        else:
            expected.append((kind+"_recv",1-src))
            expected.append((kind+("_ack" if kind=="packet" else "_refund"),src))
    receipts(t["Receipts"],expected,networks,seen)
    require(re.fullmatch("ibc/[A-F0-9]{64}",t["VoucherDenom"]) is not None,"voucher denom")
    points=t["Points"]
    require(2<=len(points)<=128 and points[0]["Stage"]=="initial" and points[-1]["Stage"]=="fully_returned","transfer timeline")
    for p in points:
        require(uint(p["HeightA"])>1 and uint(p["HeightB"])>1 and amount(p["Escrow"])>=amount(p["VoucherSupply"]),"escrow undercoverage")
    require(all(amount(p[k])==0 for p in (points[0],points[-1]) for k in ("Escrow","VoucherSupply")),"open escrow")
    result={"test_binary_sha256":pin(r["test_binary_sha256"]),"directions":2,"handshake_receipts":8,"packet_receipts":19,
            "successful_packets":3,"timeouts":2,"error_ack_refunds":2,"final_escrow":"0","final_vouchers":"0"}
    # Keep historical v1 summary verification reproducible. New reports
    # must describe the full transport triplet; do not infer an external
    # relayer or public RPC from the mere existence of an HTTP listener.
    fields={"relay_transport","public_rpc_enabled","external_relayer"}
    if fields.intersection(r):
        require(fields.issubset(r) and r["relay_transport"]=="loopback_http_jsonrpc","relay transport")
        flags(r,no=("public_rpc_enabled","external_relayer"))
        result["relay_transport"]=r["relay_transport"]
    return result

def migration(r):
    require(r["schema"]=="inpinity.regular-native-upgrade-review.v1","migration schema")
    flags(r,("actual_cometbft","controlled_source_stop"),("go_overlay_used","automatic_upgrade_authorized","independent_operators_authenticated","production_authorized"))
    source,target=pin(r["source_binary_sha256"]),pin(r["successor_binary_sha256"])
    require(source!=target and len(r["reports"])==3,"migration binaries")
    a,b,c=r["reports"]
    require([p["Role"] for p in (a,b,c)]==["source-v1","successor-v2","successor-v2"]
            and [p["BinarySHA256"] for p in (a,b,c)]==[source,target,target]
            and len({uint(p["PID"]) for p in (a,b,c)})==3,"migration process identity")
    for k in ("GenesisPin","NodeID","ValidatorAddress"):require(a[k]==b[k]==c[k],"migration identity drift")
    pin(a["GenesisPin"])
    require([uint(p["DoneHeight"]) for p in (a,b,c)]==[0,6,6] and uint(a["Height"])==5<uint(b["Height"])<uint(c["Height"]),"migration boundary")
    want=dict(a["Versions"])
    require(uint(want["inpinity_monetary"])==1,"source version")
    want["inpinity_monetary"]=2
    require(b["Versions"]==c["Versions"]==want,"module version drift")
    for p in (a,b,c):
        require(uint(p["SigningHeight"])>=uint(p["Height"]) and p["Point"]["GenesisRoot"]==ROOT
                and uint(p["Point"]["MonetaryMembershipsVerified"])==3,"migration historical point")
        pin(p["AppHash"])
        s=p["Settlement"]
        require(uint(s["Height"])==p["Height"] and amount(s["ActualSupply"])==amount(s["Net"])
                and amount(s["Gross"])==amount(s["Net"])+amount(s["RegularBurned"])+amount(s["ExternalBurned"]),"native supply reconciliation")
    for p,q in ((a,b),(b,c)):
        delta=q["Height"]-p["Height"];x,y=p["Settlement"],q["Settlement"]
        for k,n in (("Gross",100),("Net",90),("RegularBurned",10),("RarityReserve",2),("ExternalBurned",0)):
            require(amount(y[k])-amount(x[k])==n*10**18*delta,"migration monetary delta: "+k)
    return {"source_binary_sha256":source,"successor_binary_sha256":target,"upgrade_height":6,
            "reopened_height":c["Height"],"genesis_sha256":a["GenesisPin"]}

def process_relay(raw,reference):
    """Rebuild fixture journals and bind interruption claims to receipts.

    The report pin binds the supplied bytes, not independent chain trust.
    Signatures and proof bytes were verified in the Go fixture, not here.
    """
    r=decode(raw)
    require(r["schema"]=="inpinity.native-ibc-process-review.v1" and r["genesis_root"]==ROOT,"process schema/root")
    flags(r,("separate_os_processes","packet_relay_completed"),
          ("public_rpc_enabled","external_relayer","independent_operators_authenticated","production_authorized"))
    require(r["relay_transport"]=="loopback_http_jsonrpc","process transport")
    nets=(SOURCE,DEST);seen=set()
    require(len(r["directions"])==2 and len(r["genesis_sha256"])==2,"process route")
    require(len({pin(x) for x in r["genesis_sha256"]})==2,"process genesis identity")
    for i,p in enumerate(r["directions"]):
        require((p["Source"],p["Destination"])==(nets[i],nets[1-i]) and uint(p["SourceHeight"])==2
                and uint(p["DestinationHeight"])>1 and uint(p["MembershipsVerified"])==3,"process client")
        flags(p,("InvalidUpdateRejected","CommittedClientProofVerified"))
        for k in ("CreateTx","UpdateTx"):
            tx=pin(p[k]);require(tx not in seen,"duplicate process client transaction");seen.add(tx)
        pin(p["SourceAppHash"]);pin(p["DestinationAppHash"])
    h=r["handshake"];t=h["Transfers"]
    flags(h,("BothConnectionsOpen","BothChannelsOpen","WrongConnectionPathRejected","WrongChannelVersionRejected",
             "ReplayRejected","PacketRelayCompleted","NativeLedgerConserved","InitialSendSequencesVerified"),("ProductionAuthorized",))
    require((h["ConnectionA"],h["ConnectionB"],h["ChannelA"],h["ChannelB"])==("connection-0","connection-0","channel-0","channel-0"),"process path")
    require(tuple(uint(h[k]) for k in ("ClientUpdates","StateMemberships","NonMemberships","ClientConsensusMemberships","MonetaryMemberships"))==(8,8,0,16,12),"process handshake counters")
    refh=reference["handshake"]
    receipts(h["Receipts"],[(x["Transition"],nets.index(x["Network"])) for x in refh["Receipts"]],nets,seen)
    receipts(t["Receipts"],[(x["Transition"],nets.index(x["Network"])) for x in refh["Transfers"]["Receipts"]],nets,seen)
    flags(t,("BadPayloadRejected","DuplicateReceiveConserved","DuplicateAckConserved","NativeLedgerConserved",
             "DenomTraceVerified","TimeoutTested","ErrorAckTested","PrematureTimeoutRejected",
             "DuplicateTimeoutConserved","ForgedSuccessAckRejected","DuplicateErrorAckConserved"),("ProductionAuthorized",))
    require(tuple(uint(t[k]) for k in ("PacketsSettled","TimeoutsSettled","ErrorAcksSettled","ClientUpdates","StateMemberships",
             "NonMemberships","ClientConsensusMemberships","BalanceProofs","MonetaryMemberships"))==(3,2,2,14,10,4,28,216,216),"process packet counters")
    require(t["VoucherDenom"]==refh["Transfers"]["VoucherDenom"],"voucher identity")
    points=t["Points"]
    require(len(points)==36 and points[0]["Stage"]=="initial" and points[-1]["Stage"]=="fully_returned","process timeline")
    previous=(0,0)
    for p in points:
        heights=(uint(p["HeightA"]),uint(p["HeightB"]))
        require(all(a>=b and a>1 for a,b in zip(heights,previous)),"process height regression")
        previous=heights
        require(amount(p["Escrow"])==amount(p["VoucherSupply"])+amount(p["Pending"]),"process coverage")
    require(all(amount(p[k])==0 for p in (points[0],points[-1]) for k in ("Escrow","VoucherSupply","Pending")),"process open escrow")
    crashes=r["broadcast_interruptions"]
    require(len(crashes)==2 and len(r["worker_pids"])==2,"interruption count")
    pids=[uint(x) for x in r["worker_pids"]+[r["controller_pid"]]+[c["WorkerPID"] for c in crashes]]
    require(len(set(pids))==5 and min(pids)>0,"process identity")
    for c,phase,code,label in zip(crashes,("before","after"),(71,72),("packet_recv","packet_ack")):
        require(c["Phase"]==phase and uint(c["ExitCode"])==code,"interruption phase")
        flags(c,("InclusionVerified","ResultVerified"),("AutomaticRetry",))
        tx=pin(c["TxSHA256"]);height=uint(c["Height"])
        require(height>1 and sum(q["TxSHA256"]==tx and q["Network"]==c["Network"] and q["Height"]==height and
                q["Transition"]==label for q in t["Receipts"])==1,"interruption receipt")
    require(crashes[0]["TxSHA256"]!=crashes[1]["TxSHA256"],"duplicate interruption")
    # Use existing import/replay boundaries; only fresh temporary files,
    # no live DB access. Reconstruct the observed and prepared archives
    # directly from the exact process report instead of trusting summaries.
    with tempfile.TemporaryDirectory() as tmp:
        root=Path(tmp);report=root/"report.json";report.write_bytes(raw)
        observed=root/"observed.sqlite";archive=root/"observed.json"
        imported=relay_import.import_report(report,sha(raw),observed)
        journal.export_archive(observed,imported["head"],archive)
        prepared=root/"prepared.sqlite"
        reviewed=relay_fixture.verify(report,archive,prepared)
        state=journal.status(prepared,reviewed["head"])
        require(reviewed["intent_binding_verified"] is True and state["records"]==31 and
                len(state["packets"])==7 and all(p["stage"] in journal.TERMINAL and not p["intent"] and
                not p["conflicts"] for p in state["packets"]),"prepared journal not settled")
    return {"test_binary_sha256":pin(r["test_binary_sha256"]),"genesis_sha256":r["genesis_sha256"],
            "handshake_receipts":8,"packet_receipts":19,"successful_packets":3,"timeouts":2,"error_ack_refunds":2,
            "economic_points":36,"final_escrow":"0","final_vouchers":"0","final_pending":"0",
            "observed_journal_head":pin(imported["head"]),"prepared_journal_head":pin(reviewed["head"]),
            "prepared_archive_sha256":pin(reviewed["archive_sha256"]),"prepared_records":31,"prepared_intents":12,
            "interruption_receipts_bound":2,"intent_binding_reviewed":True,
            "external_relayer":False,"automatic_retry_enabled":False,"independent_proof_verification":False,
            "production_authorized":False}

def build(raw,revision,run,attempt):
    require(type(revision) is str and re.fullmatch("[a-f0-9]{40}",revision),"revision")
    require(all(type(v) is str and re.fullmatch("[1-9][0-9]{0,19}",v) for v in (run,attempt)),"CI run identity")
    require(set(raw) in (set(KINDS),set(KINDS)|{"process"}),"artifact inventory")
    observations={k:fn(decode(raw[k])) for k,fn in zip(KINDS,(registry,ibc,migration))}
    if "process" in raw:
        observations["process"]=process_relay(raw["process"],decode(raw["ibc"]))
    body={"schema":SCHEMA,"revision":revision,"ci_run":run,"ci_attempt":attempt,"genesis_root":ROOT,
          "artifacts_sha256":{k:sha(raw[k]) for k in raw},"observations":observations,
          "status":"FIXTURE_SUMMARIES_RECONCILED_REVIEW_REQUIRED",
          "scope":"supplied CI summaries; not authenticated execution or raw cryptographic proof replay",
          "remaining":["resolve all lexical supply references and runtime dispatch","independent operator and relayer acceptance",
                       "verify selected production binary and live migration plan","complete F1-F6 and H1-H10 authorization"],
          "ci_execution_authenticated":False,"raw_proofs_reverified":False,"runtime_coverage_verified":False,
          "all_ci_passed":False,"production_authorized":False,"release_ready":False}
    return {"body":body,"certificate_sha256":digest(body)}

def load(path):
    with path.open("rb") as f:raw=f.read(MAX+1)
    require(0<len(raw)<=MAX,"artifact size")
    return raw

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for k in KINDS:p.add_argument("--"+k,type=Path,required=True)
    p.add_argument("--process",type=Path,help="Separate-process packet and prepared journal report")
    for k in ("revision","run","attempt"):p.add_argument("--"+k,required=True)
    p.add_argument("--expect",help="Previously retained certificate pin; recompute from exact input artifacts")
    args=p.parse_args()
    raw={k:load(getattr(args,k)) for k in KINDS}
    if args.process is not None:raw["process"]=load(args.process)
    result=build(raw,args.revision,args.run,args.attempt)
    if args.expect is not None:require(pin(args.expect)==result["certificate_sha256"],"certificate pin mismatch")
    print(json.dumps(result,sort_keys=True,indent=2))

if __name__=="__main__":main()
