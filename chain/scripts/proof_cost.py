"""Count shared siblings in verified draft paths. No new proof wire format."""
import json
import math
from block_evidence import ROOT, require
from genesis_guard import reference, vectors
from interop_review import Slot, PYRAMID, verify


def measure(origin, batch):
    require(1 <= len(batch) <= 64, "Expected 1..64 adjacent slots")
    indices = []
    for v in batch:
        slot = Slot(origin, 1, **{**v, "siblings": tuple(v["siblings"])})
        verify(origin, slot)
        indices.append((slot.row-1)**2 + slot.position-1)
    first = indices[0]
    require(indices == list(range(first, first+len(batch))), "Not an ordered range")
    active = set(indices)
    depth = (origin.slots-1).bit_length()
    external = 0
    parents = 0
    for _ in range(depth):
        external += sum((i ^ 1) not in active for i in active)
        active = {i >> 1 for i in active}
        parents += len(active)
    return dict(first_slot=first+1, count=len(batch), separate_hashes=depth*len(batch),
                external_hashes=external, shared_parent_computations=parents,
                potential_bytes_saved=32*(depth*len(batch)-external))


if __name__ == "__main__":
    artifacts = reference.load_genesis_artifacts(reference.DEFAULT_GENESIS_DIR)
    coords = [(math.isqrt(i)+1, i-math.isqrt(i)**2+1) for i in range(999936, 1000000)]
    result = measure(PYRAMID, vectors(artifacts, coords, ROOT))
    require(result["external_hashes"] == 14, "Unexpected aligned subtree cost")
    print(json.dumps(result, sort_keys=True))
