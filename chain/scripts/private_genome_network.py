"""Private commitment extension of the disposable four-validator drill.

Synthetic knowledge fixtures only: first opening uses a real encrypted
archive; later openings remain synthetic random fixtures. No owner data.
The actual SDK transactions and IAVL/CometBFT verification are real.
"""
import base64
from datetime import datetime, timezone
import json
import secrets
import subprocess as sp

from block_evidence import ROOT, block_record, require, number
import recovery_checkpoint as cp
import knowledge_observation as obs
from knowledge import private_genome_commitment as opening


def capture(source,network,start,last,empty):
    require(0<start<last and last-start<=128,"private adjacent budget")
    status=source("status")
    require(status["node_info"]["network"]==network and
            status["sync_info"]["catching_up"] is False and
            number(status["sync_info"]["latest_block_height"])>last,
            "private observation must be historical")
    entries=[];total=0
    for height in range(start,last+1):
        row={"commit":source("commit",height=height),"validators":cp.validators(source,height)}
        total+=len(cp.canonical(row))
        require(total<=cp.MAX_EVIDENCE,"private header evidence budget")
        entries.append(row)
    if empty:
        head=obs.state_query(source,b"\x08",last-1,allow_absence=True)
        record=None
    else:
        head=obs.state_query(source,b"\x08"+bytes(8),last-1)
        raw=base64.b64decode(head["Value"],validate=True)
        require(len(raw)==8 and 0<int.from_bytes(raw,"big")<last-1 and
                int.from_bytes(raw,"big")%100==0,"private head pointer")
        record=obs.state_query(source,b"\x08"+raw,last-1)
    result={"entries":entries,"head":head,"record":record}
    require(len(cp.canonical(result))<=cp.MAX_EVIDENCE,"private evidence budget")
    return result


class PrivateDrill:
    def __init__(self,*,network,actor,recipient,nodes,anchor,verify,verifier,submit,wait,encrypted_fixture):
        self.network=network;self.actor=actor;self.recipient=recipient
        self.nodes=nodes;self.verify=verify;self.verifier=verifier
        self.submit=submit;self.wait=wait
        self.height=101;self.anchor=anchor;self.records=[]
        self.head=None;self.empty_evidence=None;self.empty_args=None
        self.segments=[]
        self.encrypted_fixture=encrypted_fixture;self.last_report=None

    def reject(self,mode,evidence,*args):
        result=sp.run([self.verifier,mode,*map(str,args)],input=cp.canonical(evidence),
                      capture_output=True,timeout=40)
        require(result.returncode!=0 and not result.stdout,"invalid private proof accepted")

    def observe(self,last,empty=False):
        self.wait(last+1)
        require(0<last-self.height<=128,"private rolling anchor budget")
        args=(self.anchor,self.network,ROOT,self.actor,datetime.now(timezone.utc).isoformat(),86400,last)
        pair=[capture(n[-1],self.network,self.height,last,empty) for n in self.nodes[:2]]
        reports=[self.verify("--private-genome-head",e,*args) for e in pair]
        require(reports[0]==reports[1],"private peer head disagreement")
        r=reports[0]
        require(r["header_lineage_verified_relative_to_anchor"] is True and
                r["private_prefix_empty_verified_relative_to_anchor"] is empty and
                r["nonempty_head_verified_relative_to_anchor"] is (not empty) and
                r["record"]==self.head and
                r["private_opening_verified"] is False and
                r["backup_availability_verified"] is False and
                r["independent_anchor_authenticated"] is False,"private proof profile")
        if empty:
            self.empty_evidence=pair[0];self.empty_args=args
            self.reject("--private-genome-head",pair[0],"0"*64,*args[1:])
        self.segments.append((self.height,last,r["last_block"]))
        self.last_report=dict(r,anchor_height=self.height)
        self.height=last;self.anchor=r["last_block"]
        return r

    def state(self,source,window,at,successor,opaque,record_pin):
        key=b"\x08"+window.to_bytes(8,"big")
        e={"following":{"commit":source("commit",height=at+1),"validators":cp.validators(source,at+1)},
           "state":obs.state_query(source,key,at)}
        args=(successor,self.network,ROOT,self.actor,opaque,record_pin,window,at)
        r=self.verify("--private-genome-state",e,*args)
        require(r["private_record_verified_relative_to_anchor"] is True and
                r["private_opening_verified"] is False and
                r["backup_availability_verified"] is False and
                r["transaction_inclusion_verified"] is False,"private membership proof profile")
        return r,e,args

    def admit(self,window):
        previous=self.head["RecordSHA256"] if self.head else ""
        previous_window=self.head["WindowEnd"] if self.head else 0
        if window==100:
            msg=self.encrypted_fixture.prepare(self.last_report)
            opaque=msg["commitment_sha256"]
        else:
            # Other windows exercise lineage/gaps, not new archive captures.
            fields=[opening.SCHEMA,self.network,ROOT,self.actor,str(window),previous,
                    *[secrets.token_hex(32) for _ in range(4)]]
            opaque=opening.commitment(fields)
            msg={"@type":"/inpinity.ai.v1.MsgSubmitPrivateGenome","authority":self.actor,
                 "window_end":str(window),"expected_previous_record_sha256":previous,
                 "commitment_sha256":opaque}
        if self.head:
            self.submit(0,"knowledge-fixture",dict(msg,expected_previous_record_sha256=""),False)
        at,successor,tx=self.submit(0,"knowledge-fixture",msg,True)
        require(window<at<=window+100 and at+1-self.height<=128,"private admission window")
        key=b"\x08"+window.to_bytes(8,"big")
        stored=obs.state_query(self.nodes[0][-1],key,at)
        record=json.loads(base64.b64decode(stored["Value"],validate=True))
        require(record["WindowEnd"]==window and record["IncludedHeight"]==at and
                record["CommitmentSHA256"]==opaque and record["PreviousWindow"]==previous_window and
                record["PreviousRecordSHA256"]==previous and
                record["MissingWindows"]==(window-previous_window)//100-1 and
                len(record)==11,"private record lineage")
        r,e,args=self.state(self.nodes[0][-1],window,at,successor,opaque,record["RecordSHA256"])
        second,_,_=self.state(self.nodes[1][-1],window,at,successor,opaque,record["RecordSHA256"])
        require(r==second and r["record"]==record,"private membership differs by peer")
        if not self.records:
            self.reject("--private-genome-state",e,*args[:4],"0"*64,*args[5:])
            self.reject("--private-genome-state",e,"0"*64,*args[1:])
            # A bare key may be absent despite populated prefix. Reuse
            # actual adjacent headers but supply this misleading proof.
            populated=capture(self.nodes[0][-1],self.network,self.height,at+1,False)
            populated["head"]=obs.state_query(self.nodes[0][-1],b"\x08",at,allow_absence=True)
            populated["record"]=None
            self.reject("--private-genome-head",populated,self.anchor,self.network,ROOT,self.actor,
                        datetime.now(timezone.utc).isoformat(),86400,at+1)
        self.head=record
        observed=self.observe(at+1)
        require(observed["last_block"]==successor,"private successor mismatch")
        self.records.append((window,at,successor,record,stored["Value"],tx["tx_hash"]))
        if window==100:
            self.encrypted_fixture.admitted(self.last_report)
            self.submit(0,"knowledge-fixture",msg,False)
            self.submit(1,"validator1",dict(msg,authority=self.recipient),False)
        print("PASS private genome epoch",window,"included",at,"missing",record["MissingWindows"],flush=True)

    def finish(self,final_height):
        self.wait(final_height+1)
        require([r[0] for r in self.records]==[100,200,400],"private fixture coverage")
        comparisons=0
        for window,at,successor,record,value,txid in self.records:
            key=b"\x08"+window.to_bytes(8,"big")
            for node in self.nodes:
                require(obs.state_query(node[-1],key,final_height)["Value"]==value,"private record changed")
                comparisons+=1
            r,_,_=self.state(self.nodes[3][-1],window,at,successor,record["CommitmentSHA256"],record["RecordSHA256"])
            require(r["record"]==record,"private historical proof after restart")
        source=self.nodes[3][-1]
        last=int(self.empty_args[-1])
        historical=capture(source,self.network,101,last,True)
        empty=self.verify("--private-genome-head",historical,*self.empty_args)
        require(empty["private_prefix_empty_verified_relative_to_anchor"],"historical private absence after restart")
        # A skipped window must remain absent. A single-key absence here
        # is NOT treated as an empty namespace certificate.
        for node in self.nodes:
            obs.state_query(node[-1],b"\x08"+(300).to_bytes(8,"big"),final_height,allow_absence=True)
        final=self.observe(final_height+1)
        require(final["record"]==self.head,"private final head")
        recovery=self.encrypted_fixture.recover(self.records[0][3])
        print("PASS encrypted fixture to signed network and private recovery",json.dumps(recovery,sort_keys=True),flush=True)
        print("PASS four-validator private genome continuity",json.dumps({
            "windows":[r[0] for r in self.records],"inclusion_heights":[r[1] for r in self.records],
            "record_pins":[r[3]["RecordSHA256"] for r in self.records],"transaction_hashes":[r[5] for r in self.records],
            "missing_windows":[300],"validator_record_comparisons":comparisons,
            "restarted_validator_historical_proofs":len(self.records)+1,
            "header_segments":self.segments,"synthetic_fixture_data":True,"random_opening_windows":[200,400],
            "encrypted_fixture_window":100,"private_archive_replay_verified":True,"independent_chain_trust":False,
            "production_authorized":False},sort_keys=True),flush=True)
