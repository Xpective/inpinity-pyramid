"""Read-only comparison of a disposable daemon's actual AI module export.

No source trust is inferred from embedded hashes. The caller retains
previous authenticated record bytes from the signed network drill.
"""
import base64
import hashlib
import json

from block_evidence import require, number

SCHEMA="inpinity.ai.app-genesis.candidate.v1"
PRIVATE="inpinity.ai.private-genome-genesis.candidate.v1"
PUBLIC="inpinity.ai.checkpoint-genesis.candidate.v1"


def canonical(value):
    # Go struct field order is preserved by JSON parsing. Records in this
    # fixture use ASCII strings; do not sort keys or rewrite field order.
    return json.dumps(value,ensure_ascii=True,separators=(",",":")).encode("ascii")


def pin(domain,value):
    return hashlib.sha256(domain.encode()+b"\x00"+canonical(value)).hexdigest()


def validate(doc,network,genesis,authority,public,private):
    require(doc["chain_id"]==network and set(doc["app_state"])=={"ai"},"selected daemon export")
    initial=number(doc["initial_height"]);require(initial>1,"preserved initial height")
    wrap=doc["app_state"]["ai"]
    require(set(wrap)=={"Schema","Archive","ArchiveSHA256"} and wrap["Schema"]==SCHEMA,
            "complete daemon module export")
    a=wrap["Archive"];b=a["PublicArchive"]
    require(a["Schema"]==PRIVATE and b["Schema"]==PUBLIC and
            a["Authority"]==authority and wrap["ArchiveSHA256"]==pin(PRIVATE,a) and
            a["PublicArchiveSHA256"]==pin(PUBLIC,b),"archive identity or pin")
    for sub,expected in ((b,public),(a,private)):
        require(sub["ChainID"]==network and sub["GenesisRoot"]==genesis and
                sub["ExportHeight"]==initial-1 and len(sub["Records"])==len(expected) and bool(expected),
                "archive context or record count")
        for record,(window,encoded) in zip(sub["Records"],expected):
            require(record["WindowEnd"]==window and record["IncludedHeight"]<initial and
                    canonical(record)==base64.b64decode(encoded,validate=True),"original record bytes differ")
        require(sub["HeadSHA256"]==sub["Records"][-1]["RecordSHA256"],"archive head")
    require(bool(base64.b64decode(b["LegacyProto"],validate=True)),"legacy registry missing")
    return {"export_height":initial-1,"initial_height":initial,"archive_sha256":wrap["ArchiveSHA256"],
            "public_records":len(public),"private_records":len(private),
            "record_bytes_match":True,"module_only_export":True,"genesis_import_verified":False,
            "production_authorized":False}
