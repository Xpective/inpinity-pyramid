"""Bounded read-only local transaction observation; NOT an inclusion proof."""
import base64
import hashlib
import re

from wallet_observation import NETWORK, status

MAX_TX_BYTES=1024*1024


def valid_hash(value):
    return isinstance(value,str) and re.fullmatch(r"[0-9a-f]{64}",value) is not None


def unsigned(value,maximum):
    if type(value) not in (str,int) or not re.fullmatch(r"0|[1-9][0-9]{0,19}",str(value)):
        raise ValueError("invalid unsigned integer")
    n=int(value)
    if n>maximum:
        raise ValueError("integer out of bounds")
    return n


def observe(reader,txid):
    if not valid_hash(txid):
        raise ValueError("invalid transaction hash")
    node,before=status(reader)
    # Fixed local endpoint and canonical hash only. No submitted URLs,
    # credentials, signatures, raw bytes or transaction broadcasting.
    result=reader(26657,"/tx?hash=0x"+txid+"&prove=false")["result"]
    returned=result["hash"]
    if not isinstance(returned,str) or not re.fullmatch(r"[0-9a-fA-F]{64}",returned) or returned.lower()!=txid:
        raise ValueError("transaction identity mismatch")
    raw=result["tx"]
    if not isinstance(raw,str) or not 1<=len(raw)<=4*((MAX_TX_BYTES+2)//3):
        raise ValueError("transaction size")
    data=base64.b64decode(raw,validate=True)
    if not 1<=len(data)<=MAX_TX_BYTES or base64.b64encode(data).decode("ascii")!=raw or hashlib.sha256(data).hexdigest()!=txid:
        raise ValueError("transaction byte hash mismatch")
    height=unsigned(result["height"],2**63-1)
    index=unsigned(result["index"],2**32-1)
    code=unsigned(result["tx_result"]["code"],2**32-1)
    last,after=status(reader)
    if last!=node or int(after)<int(before) or not 0<height<=int(before):
        raise ValueError("transaction outside stable observation")
    return {"schema":"inpinity.transaction-observation.v1","network":NETWORK,
            "txid":txid,"height":str(height),"index":index,"code":code,
            "execution_reported":"success" if code==0 else "failure",
            "height_before":before,"height_after":after,
            "bytes_hash_verified":True,"inclusion_proof_verified":False,
            "execution_proof_verified":False,"chain_finality_proven":False,
            "broadcast_enabled":False}
