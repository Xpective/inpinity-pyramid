"""Offline interop rehearsal. No packet submission, bank writes or finality claims."""
from dataclasses import dataclass, replace
from fractions import Fraction
from functools import lru_cache
import json
import re
import sqlite3

from block_evidence import NETWORK, ROOT, require
from genesis_guard import reference, vectors


def natural(n, minimum=0, maximum=2**64-1):
    require(type(n) is int and minimum <= n <= maximum, "invalid integer")
    return n


def label(value):
    require(isinstance(value, str) and re.fullmatch(r"[a-z0-9][a-z0-9._/-]{0,127}", value),
            "invalid identifier")


@dataclass(frozen=True)
class Origin:
    network: str
    root: str
    slots: int


PYRAMID = Origin(NETWORK, ROOT, 1_000_000)


@dataclass(frozen=True)
class Slot:
    origin: Origin
    version: int
    row: int
    position: int
    pi: int
    phi: int
    siblings: tuple[str, ...]


def verify(origin, slot):
    # Check types before memoization (True and 1 compare equal in Python).
    label(origin.network)
    require(slot.origin == origin and type(slot.origin.slots) is int, "foreign origin")
    natural(origin.slots, 1, 1_000_000)
    natural(slot.version, 1, 1)
    natural(slot.row, 1, 1000)
    natural(slot.position, 1, 2 * slot.row - 1)
    natural(slot.pi, 0, 9)
    natural(slot.phi, 0, 9)
    index = (slot.row - 1)**2 + slot.position - 1
    require(index < origin.slots and type(slot.siblings) is tuple and
            len(slot.siblings) == (origin.slots - 1).bit_length(), "invalid proof shape")
    for h in (origin.root, *slot.siblings):
        require(isinstance(h, str) and re.fullmatch("[0-9a-f]{64}", h), "invalid hash")
    return _membership(slot, index)


@lru_cache(maxsize=256)
def _membership(slot, index):
    node = reference.slot_leaf_hash(slot.row, slot.position, slot.pi, slot.phi)
    for sibling in slot.siblings:
        other = bytes.fromhex(sibling)
        node = reference.internal_hash(other, node) if index & 1 else reference.internal_hash(node, other)
        index >>= 1
    require(node.hex() == slot.origin.root, "invalid membership")
    return (slot.origin.network, slot.origin.root, slot.version, slot.row, slot.position)


@dataclass(frozen=True)
class Client:
    destination: str
    channel: str
    revision: int
    trusted_at: int
    period: int
    paused: bool = False

    def check(self, now):
        label(self.destination)
        label(self.channel)
        natural(self.revision, 1)
        natural(self.period, 1)
        require(self.paused is False and natural(self.trusted_at) <= natural(now)
                < self.trusted_at + self.period, "inactive client")

    def upgrade(self, now, revision, approved):
        self.check(now)
        require(approved is True and natural(revision) == self.revision + 1, "invalid upgrade")
        return replace(self, revision=revision, trusted_at=now)


def record(db, origin, client, now, sequence, slot):
    """One observation per packet and slot per route, across client revisions."""
    client.check(now)
    require(origin.network != client.destination, "loopback")
    proof = verify(origin, slot)
    route = (origin.network, client.destination, client.channel)
    packet = json.dumps((*route, natural(sequence, 1)))
    action = json.dumps((*route, *proof))
    with db:
        db.execute("""CREATE TABLE IF NOT EXISTS receipts
                    (packet TEXT PRIMARY KEY, action TEXT UNIQUE NOT NULL, revision TEXT NOT NULL)""")
        try:
            db.execute("INSERT INTO receipts VALUES (?, ?, ?)", (packet, action, str(client.revision)))
        except sqlite3.IntegrityError as exc:
            raise ValueError("duplicate packet or action") from exc


def health(samples):
    """Each probe is (round trip milliseconds or None for timeout, success)."""
    natural(len(samples), 1, 10000)
    delays = []
    errors = 0
    for ms, ok in samples:
        require(type(ok) is bool and (ms is not None or not ok), "invalid probe")
        if ms is not None:
            delays.append(natural(ms))
        errors += not ok
    return dict(reachability=str(Fraction(len(delays), len(samples))),
                error_rate=str(Fraction(errors, len(samples))),
                mean_ms=str(Fraction(sum(delays), len(delays))) if delays else None)


@dataclass(frozen=True)
class Asset:
    source: str
    denom: str
    decimals: int
    destination: str
    voucher: str
    precision: int
    minter: str
    burner: str


def registry(assets):
    result, local = {}, set()
    for a in assets:
        for name in (a.source, a.denom, a.destination, a.voucher, a.minter, a.burner):
            label(name)
        natural(a.decimals, 0, 36)
        natural(a.precision, 0, 36)
        key = (a.source, a.denom, a.destination)
        target = (a.destination, a.voucher)
        require(a.source != a.destination and key not in result and target not in local,
                "ambiguous mapping")
        result[key] = a
        local.add(target)
    return result


def creator_signals(project, source, at, *, launched, liquidity, inpi_decimals,
                    creator_units, supply):
    """Ideas 80–82. Explicit synthetic snapshot, never a score or sanction."""
    label(project)
    label(source)
    natural(at)
    natural(inpi_decimals, 0, 36)
    for value in (liquidity, creator_units, supply):
        if value is not None:
            natural(value, 0, 2**256-1)
    if launched is not None:
        natural(launched, 0, at)
    if creator_units is not None and supply is not None:
        require(creator_units <= supply, "Holding exceeds supply")
    checks = {
        "age_under_48h": None if launched is None else at-launched < 48*3600,
        "liquidity_under_100_inpi": None if liquidity is None else liquidity < 100*10**inpi_decimals,
        "creator_over_90pct": None if not supply or creator_units is None else
            10*creator_units > 9*supply,
    }
    return dict(schema="inpinity.creator.observation.v1", project=project, source=source,
                at=at, checks=checks, mode="offline_review_only")


def reconcile(assets, key, samples):
    """Hourly aligned snapshots (Unix second, total origin supply, locked, issued)."""
    require(key in assets, "unknown asset")
    a = assets[key]
    natural(len(samples), 1, 10000)
    previous = None
    reports = []
    for at, total, locked, issued in samples:
        natural(at)
        for units in (total, locked, issued):
            natural(units, 0, 2**256-1)
        require(locked <= total, "invalid escrow")
        delta = Fraction(issued, 10**a.precision) - Fraction(locked, 10**a.decimals)
        flags = ["backing_mismatch"] if delta else []
        if previous is not None:
            require(at == previous[0] + 3600, "missing or unordered hour")
            old = previous[1]
            if not old and total:
                flags.append("zero_baseline")
            elif 2 * abs(total-old) > old:
                flags.append("supply_change_over_half")
        reports.append(dict(at=at, excess=str(delta), flags=flags))
        previous = at, total
    return reports


if __name__ == "__main__":
    artifacts = reference.load_genesis_artifacts(reference.DEFAULT_GENESIS_DIR)
    batch = vectors(artifacts, [(1, 1), (500, 500), (1000, 1999)], ROOT)
    client = Client("fixture-1", "channel-0", 1, 0, 60)
    with sqlite3.connect(":memory:") as db:
        for i, vector in enumerate(batch, 1):
            slot = Slot(PYRAMID, 1, **{**vector, "siblings": tuple(vector["siblings"])})
            record(db, PYRAMID, client, 1, i, slot)
        print(json.dumps({"mode": "offline", "origin": NETWORK, "root": ROOT,
                          "receipts": db.execute("SELECT COUNT(*) FROM receipts").fetchone()[0]}))
