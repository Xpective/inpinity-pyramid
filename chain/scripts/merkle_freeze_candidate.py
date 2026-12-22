"""Offline Merkle descriptor and corpus verification; never a freeze authorization."""
import hashlib
import json
from pathlib import Path
import struct
from block_evidence import ROOT, digest, require
import genesis_guard as guard

CORPUS = Path(__file__).resolve().parents[1] / "x/pyramid/merkle/testdata/freeze_candidate_v1.json"
PIN = "657b30fcd1bcf7c0984663a1964253c59f70d4f4c6f5d2812b0a63854cff0a2f"
DESCRIPTOR = {
    "schema": "inpinity.merkle.freeze-candidate.v1",
    "root": "ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356",
    "count": 1000000,
    "capacity": 1048576,
    "hash": "sha256",
    "leaf_encoding_version": 1,
    "single_proof_version": 1,
    "compact_proof_version": 1,
    "padding": "repeat_padding_hash_to_next_power_of_two",
    "ordering": "row_major_left_right",
    "status": "DRAFT_NOT_FROZEN"
}

def unique(pairs):
    out = {}
    for key, value in pairs:
        require(key not in out, "duplicate JSON key")
        out[key] = value
    return out


def verify_descriptor(doc, expected_pin):
    require(type(expected_pin) is str and expected_pin == PIN, "unsupported external descriptor pin")
    require(digest(doc) == expected_pin == digest(DESCRIPTOR)
            and doc["root"] == ROOT, "Merkle descriptor mismatch")
    return expected_pin


def validate_corpus(raw, expected_pin):
    require(len(raw) <= 32768, "proof corpus size")
    doc = json.loads(raw, object_pairs_hook=unique)
    require(set(doc) == {"descriptor", "descriptor_sha256", "leaves", "padding", "internal", "roots"},
            "proof corpus fields")
    pin = verify_descriptor(doc["descriptor"], expected_pin)
    require(doc["descriptor_sha256"] == pin, "corpus descriptor pin")
    ref = guard.reference
    require(len(doc["leaves"]) == 6 and len(doc["internal"]) == 2 and len(doc["roots"]) == 5,
            "proof corpus counts")
    def check(v, preimage, actual):
        require(v["preimage"] == preimage.hex() and v["sha256"] == actual.hex()
                and hashlib.sha256(preimage).digest() == actual, "preimage/hash mismatch")
    leaves = []
    for v in doc["leaves"]:
        row, pos = int(v["row"]), int(v["position"])
        require(str(row) == v["row"] and str(pos) == v["position"], "noncanonical coordinate")
        pi, phi = v["pi"], v["phi"]
        actual = ref.slot_leaf_hash(row, pos, pi, phi)
        check(v, ref.SLOT_DOMAIN + struct.pack(">QQBB", row, pos, pi, phi), actual)
        leaves.append(actual)
    check(doc["padding"], ref.PADDING_DOMAIN, ref.PADDING_HASH)
    for v, (a,b) in zip(doc["internal"], ((leaves[0], leaves[1]), (leaves[1], leaves[0]))):
        check(v, ref.INTERNAL_DOMAIN + a + b, ref.internal_hash(a,b))
    require(doc["internal"][0]["sha256"] != doc["internal"][1]["sha256"], "child order")
    for count, root in enumerate(doc["roots"], 1):
        require(ref.merkle_root(leaves[:count], expected_leaf_count=count).hex() == root, "tree vector")
    return {"descriptor_sha256": pin, "corpus_sha256": hashlib.sha256(raw).hexdigest(),
            "format_frozen": False, "independent_review": False}


def inspect(expected_pin):
    with CORPUS.open("rb") as stream:
        return validate_corpus(stream.read(32769), expected_pin)
