"""Offline universal evidence references; no proof, RPC, execution or settlement."""
import re
from contract_event_reader import digest, require, review_receipt
from project_multichain import network_id, BASE58

SCHEMA = "inpinity.transaction-evidence.study.v1"
IDENTITY_DOMAIN = "inpinity.transaction-position.study.v1"
ADAPTERS = {
    "cosmos-message-v1": ("cosmos", "message"),
    "evm-receipt-log-v1": ("evm", "receipt-log"),
    "solana-instruction-v1": ("solana", "instruction"),
    "ibc-source-packet-v1": ("cosmos", "packet"),
}


def _hex(value, size=32):
    return type(value) is str and re.fullmatch(r"[a-f0-9]{%d}" % (size*2), value) is not None and value != "0"*(size*2)


def _uint(value, minimum=0, maximum=2**64-1):
    return type(value) is int and minimum <= value <= maximum


def _solana_signature(value):
    require(type(value) is str and 64 <= len(value) <= 88 and all(c in BASE58 for c in value), "invalid solana signature")
    n = 0
    for c in value:
        n = n*58 + BASE58.index(c)
    raw = b"\x00"*(len(value)-len(value.lstrip("1"))) + n.to_bytes((n.bit_length()+7)//8,"big")
    require(len(raw)==64 and any(raw), "invalid solana signature bytes")
    return raw.hex()


def adapter_profile(network, adapter):
    key = network_id(network)
    require(type(adapter) is str and adapter in ADAPTERS, "unsupported adapter version")
    family, kind = ADAPTERS[adapter]
    require(network["family"] == family, "adapter network mismatch")
    needed = {"message":"event-read", "receipt-log":"event-read", "instruction":"instruction-read", "packet":"ibc-route"}[kind]
    require(needed in network["capabilities"], "missing declared capability")
    return {"network":key,"adapter":adapter,"kind":kind,
            "runtime_version":network["runtime_version"],"capability_pin":network["capability_pin"]}


def normalize_observation(network, adapter, observation, expected_pin):
    """Normalize a detached exact observation relative to an external pin.

    The common envelope deliberately has no caller-provided verified flags.
    Stable identity excludes block placement, adapter version, interpretation
    and payload so divergent observations of one position are detectable.
    IBC packet identity is source network/port/channel/sequence, not relay tx.
    """
    profile = adapter_profile(network,adapter)
    require(type(observation) is dict and set(observation) == {"tx","height","block_hash","position","payload_pin"}, "observation fields")
    require(_hex(expected_pin) and digest(observation)==expected_pin, "observation pin mismatch")
    require(_uint(observation["height"]) and _hex(observation["block_hash"]) and _hex(observation["payload_pin"]), "observation context")
    pos = observation["position"]
    kind = profile["kind"]
    require(type(pos) is dict, "observation position")
    tx = observation["tx"]
    if kind=="instruction":
        tx=_solana_signature(tx)
        require(set(pos)=={"outer","inner"} and _uint(pos["outer"],0,2**32-1)
                and (pos["inner"] is None or _uint(pos["inner"],0,2**32-1)), "instruction position")
    elif kind=="message":
        require(_hex(tx) and observation["height"]>0 and set(pos)=={"message","event"}
                and _uint(pos["message"],0,2**32-1) and _uint(pos["event"],0,2**32-1), "native message position")
    elif kind=="receipt-log":
        require(_hex(tx) and set(pos)=={"receipt_log"} and _uint(pos["receipt_log"],0,4095), "receipt log position")
    else:
        require(_hex(tx) and observation["height"]>0 and set(pos)=={"port","channel","sequence"}, "packet position")
        require(type(pos["port"]) is str and re.fullmatch(r"[a-zA-Z0-9._+\-#\[\]<>]{2,128}",pos["port"]) is not None
                and type(pos["channel"]) is str and re.fullmatch(r"channel-(0|[1-9][0-9]{0,19})",pos["channel"]) is not None
                and int(pos["channel"][8:])<=2**64-1 and _uint(pos["sequence"],1), "invalid packet identity")
    identity = [IDENTITY_DOMAIN,profile["network"],kind,pos] if kind=="packet" else [IDENTITY_DOMAIN,profile["network"],kind,tx,pos]
    body={"schema":SCHEMA,"evidence_id":digest(identity),"profile":profile,
          "observation_pin":expected_pin,"transaction":tx,"position":dict(pos),"height":observation["height"],
          "block_hash":observation["block_hash"],"payload_pin":observation["payload_pin"],
          "network_authenticated":False,"inclusion_verified":False,"execution_verified":False,
          "finality_verified":False,"settlement_authorized":False}
    return {"body":body,"report_sha256":digest(body)}


def observe_evm_receipt(network, receipt, expected):
    """Reuse existing full receipt validation; no RPC or finality proof."""
    adapter_profile(network,"evm-receipt-log-v1")
    review=review_receipt(receipt,expected)
    require(network["reference"]==str(int(expected["chain_id"],16))
            and network["genesis_hash"]==expected["genesis_hash"][2:],"receipt network mismatch")
    rows=[]
    for event in review["events"]:
        observation={"tx":event["transaction_hash"][2:],"height":int(event["height"]),
                     "block_hash":event["block_hash"][2:],"position":{"receipt_log":event["receipt_log_index"]},
                     "payload_pin":event["content_sha256"]}
        row=normalize_observation(network,"evm-receipt-log-v1",observation,digest(observation))
        rows.append({"legacy_event_id":event["event_id"],"evidence":row})
    return rows
