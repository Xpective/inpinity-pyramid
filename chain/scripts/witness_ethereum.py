"""Fail-closed Ethereum witness adapter contract, no installed Beacon verifier."""
from block_evidence import require
from witness_bitcoin import hexbytes

SCHEMA="inpinity.ethereum-witness.study.v1"
EVENT="CheckpointAnchored(bytes32)"
FUNCTION="anchor(bytes32)"

def inspect(proof,pin,*,chain_id,contract,beacon_trust_root):
    # All fields below are untrusted observations, even if individually shaped.
    require(type(chain_id) is int and chain_id>0 and type(proof["chain_id"]) is int and proof["chain_id"]==chain_id,"chain mismatch")
    hexbytes(contract,20)
    hexbytes(beacon_trust_root,32)
    require(proof["contract"]==contract and proof["checkpoint_sha256"]==pin,"witness target mismatch")
    hexbytes(pin,32)
    require(proof["schema"]==SCHEMA,"wrong proof format")
    for k in ("execution_block_hash","receipts_root","transaction_hash","beacon_block_root"):
        hexbytes(proof[k],32)
    require(type(proof["receipt_index"]) is int and 0<=proof["receipt_index"]<2**32,"bad receipt index")
    # Explicit future interface: SSZ update + execution branch + receipt trie
    # proof. Do not treat caller booleans or execution block counts as evidence.
    for k in ("light_client_update_ssz","execution_branch_ssz","receipt_trie_proof"):
        hexbytes(proof[k],maximum=1024*1024)
        require(bool(proof[k]),"missing proof component")
    return {"schema":SCHEMA,"status":"pending","chain_id":chain_id,
            "checkpoint_sha256":pin,"finalized":False,"receipt_verified":False,
            "blockers":["no fork-aware Beacon sync committee/BLS verifier installed",
                        "execution branch and finalized ancestry not verified",
                        "receipt trie, successful receipt and exact contract log not verified",
                        "trust-root freshness and contract identity not authenticated"],
            "trusted_beacon_root_requested":beacon_trust_root}

def specification():
    return {"schema":SCHEMA,"function":FUNCTION,"event":EVENT,
            "contract_status":"SPECIFICATION_ONLY_NOT_DEPLOYED",
            "required":["explicit chain_id and trusted contract address/code identity",
                        "trusted recent weak-subjectivity Beacon root, fork schedule and genesis validators root",
                        "verified sync committee transitions and aggregate signatures",
                        "finality branch and finalized execution payload inclusion",
                        "verified ancestry from finalized execution payload to receipt block",
                        "receipt MPT proof keyed by RLP(transaction index), successful receipt",
                        "exact contract address, event signature and checkpoint hash"],
            "finality_enabled":False}
