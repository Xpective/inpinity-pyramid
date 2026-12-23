"""Read-only joint DEC-002/007/008 candidate, not an activation or proof."""
import native_row_economy as n

SCHEMA = "inpinity.protocol.candidate.v1"
MAX_HEIGHT = (1 << 63) - 1


def protocol_at(height, initial, start, genesis):
    for value in (height, initial, start):
        n.e.integer(value, 1, MAX_HEIGHT, "SDK height")
    n.d.amount(genesis)
    if start < initial or start - initial > 1:
        raise ValueError("invalid candidate start")
    out = dict(status="before_chain", ordinal=0, row=0, position=0,
               epoch=0, scheduled=0, issued=0)
    if height < initial:
        return out
    if height < start:
        return dict(out, status="before_start")
    ordinal = height - start + 1
    coordinate = n.coordinate(ordinal)
    scheduled = n.reward(ordinal)
    remaining = n.CAP - n.project(ordinal - 1, genesis)["gross"]
    return dict(status="genesis_reference" if ordinal <= 1_000_000 else
                "extension_unverified", ordinal=ordinal,
                row=coordinate["row"], position=coordinate["position"],
                epoch=n.epoch(ordinal), scheduled=scheduled,
                issued=min(scheduled, remaining))

MAX_WINDOW = 4096


def protocol_window(first, last, initial, start, genesis):
    """Bounded inclusive height projection; no proof, state writes or payout."""
    for value in (first, last, initial, start):
        n.e.integer(value, 1, MAX_HEIGHT, "SDK height")
    if last < first or first < initial or last - first >= MAX_WINDOW:
        raise ValueError("invalid protocol window")
    begin = protocol_at(first, initial, start, genesis)
    before = n.project(max(0, begin["ordinal"] - 1), genesis)["gross"]
    out = dict(blocks=0, genesis_references=0, extension_references=0,
               reward_blocks=0, gross_before=before, issued=0)
    for height in range(first, last + 1):
        p = protocol_at(height, initial, start, genesis)
        out["blocks"] += 1
        out["genesis_references"] += int(p["status"] == "genesis_reference")
        out["extension_references"] += int(p["status"] == "extension_unverified")
        out["reward_blocks"] += int(p["issued"] > 0)
        out["issued"] += p["issued"]
    out["gross_after"] = n.project(p["ordinal"], genesis)["gross"]
    if out["gross_after"] - before != out["issued"]:
        raise ValueError("protocol window gross delta mismatch")
    return out
