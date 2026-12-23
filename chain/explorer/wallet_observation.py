"""Read-only public account observation from fixed local RPC/SDK routes."""
import re

CHARSET="qpzry9x8gf2tvdw0s3jn54khce6mua7l"
NETWORK="inpinity-pyramid-1"


def valid_address(value):
    if not isinstance(value,str) or not re.fullmatch(r"inpi1[a-z0-9]{38}",value):
        return False
    if any(c not in CHARSET for c in value[5:]):
        return False
    hrp="inpi"
    data=[ord(c)>>5 for c in hrp]+[0]+[ord(c)&31 for c in hrp]+[CHARSET.index(c) for c in value[5:]]
    check=1
    for v in data:
        top=check>>25
        check=((check&0x1ffffff)<<5)^v
        for i,g in enumerate((0x3b6a57b2,0x26508e6d,0x1ea119fa,0x3d4233dd,0x2a1462b3)):
            if (top>>i)&1:check^=g
    return check==1


def status(reader):
    s=reader(26657,"/status")["result"]
    n=s["node_info"];sync=s["sync_info"]
    if n["network"]!=NETWORK or not isinstance(n["id"],str) or not re.fullmatch(r"[a-f0-9]{40}",n["id"]) or sync["catching_up"] is not False:
        raise ValueError("wrong network or node unavailable")
    height=sync["latest_block_height"]
    if not isinstance(height,str) or not re.fullmatch(r"[1-9][0-9]{0,18}",height) or int(height)>=2**63:
        raise ValueError("invalid height")
    return n["id"],height


def observe(reader,address):
    if not valid_address(address):raise ValueError("invalid public address")
    node,before=status(reader)
    data=reader(1317,"/cosmos/bank/v1beta1/balances/"+address+"?pagination.limit=100")
    coins=data["balances"]
    if not isinstance(coins,list) or len(coins)>100 or data["pagination"]["next_key"] not in (None,""):
        raise ValueError("incomplete balance inventory")
    seen=set();balances=[]
    for c in coins:
        denom,amount=c["denom"],c["amount"]
        if not isinstance(denom,str) or not re.fullmatch(r"[A-Za-z][A-Za-z0-9/:._-]{2,127}",denom) or denom in seen:
            raise ValueError("invalid balance denomination")
        if not isinstance(amount,str) or not re.fullmatch(r"0|[1-9][0-9]{0,77}",amount) or int(amount).bit_length()>256:
            raise ValueError("invalid balance amount")
        seen.add(denom);balances.append({"denom":denom,"amount":amount})
    last,after=status(reader)
    if last!=node or int(after)<int(before):raise ValueError("node changed")
    return {"schema":"inpinity.wallet-observation.v1","network":NETWORK,"address":address,
            "height_before":before,"height_after":after,"balances":sorted(balances,key=lambda c:c["denom"]),
            "proof_verified":False,"sdk_height_pinned":False,"signing_enabled":False}
