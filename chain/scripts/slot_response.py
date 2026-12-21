"""Offline verifier for draft slot responses. Height is caller metadata, not signed."""
from block_evidence import require
from interop_review import Slot, natural, verify


def verify_response(origin, height, row, position, reply):
    natural(height, 1, 2**63-1)
    natural(row, 1, 1000)
    natural(position, 1, 2*row-1)
    fields = {"schema", "network", "height", "root", "slots", "version",
              "row", "position", "pi", "phi", "siblings"}
    require(type(reply) is dict and reply.keys() == fields and
            reply["schema"] == "inpinity.slot-proof.draft.v1", "Expected proof response")
    require(natural(reply["height"], 1) == height, "Unexpected proof height")
    require(reply["network"] == origin.network and reply["root"] == origin.root and
            natural(reply["slots"], 1) == origin.slots, "Wrong proof origin")
    require((reply["row"], reply["position"]) == (row, position), "Unexpected slot")
    siblings = reply["siblings"]
    require(type(siblings) is list and len(siblings) <= 20, "Invalid path")
    slot = Slot(origin, reply["version"], reply["row"], reply["position"],
                reply["pi"], reply["phi"], tuple(siblings))
    verify(origin, slot)
    return slot
