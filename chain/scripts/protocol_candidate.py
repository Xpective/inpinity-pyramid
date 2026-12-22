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
