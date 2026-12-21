#!/usr/bin/env python3
"""Offline synthetic allocator/lifecycle study; no SDK, wallet or node access."""
import argparse
from dataclasses import asdict, dataclass, replace
import hashlib
import json
from math import isqrt
import re

from block_slot_study import coordinate, reference_range

VERSION = "inpinity.slot-lifecycle-study.v1"
ROOT = "ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"
MAX_HEIGHT = (1 << 64) - 1


def require(ok, message):
    if not ok:
        raise ValueError(message)


def digest(value):
    return hashlib.sha256(json.dumps(value, sort_keys=True, separators=(",", ":"),
                                     ensure_ascii=True).encode("ascii")).hexdigest()


@dataclass(frozen=True)
class Record:
    ticket: str
    slot_id: int  # one-based, not the zero-based geometry API index
    stage: str
    reserved_at: tuple
    activated_at: tuple | None = None
    used_at: tuple | None = None


class Study:
    """Sparse ephemeral state with monotonic lifecycle; not a claim implementation."""

    def __init__(self, rows=1000, strategy="first_free"):
        require(type(rows) is int and 1 <= rows <= 1000, "rows outside Genesis")
        require(strategy in ("first_free", "hash_probe"), "unknown study strategy")
        self.rows, self.capacity, self.strategy = rows, rows * rows, strategy
        self._reservations = {}
        self._active = {}
        self._tickets = {}
        self._cursor = 1
        self._last = (0, 0)
        self._collisions = 0
        self._failed = 0
        self._head = digest([VERSION, ROOT, rows, strategy, "synthetic"])

    def apply(self, height, tx, actions, *, failed=False):
        """Apply one ordered synthetic fixture; validate entire overlay before merge."""
        require(type(height) is int and 1 <= height <= MAX_HEIGHT
                and type(tx) is int and 0 <= tx <= MAX_HEIGHT
                and (height, tx) > self._last, "invalid or repeated transaction order")
        require(type(failed) is bool and isinstance(actions, (tuple, list))
                and len(actions) <= 64, "invalid transaction fixture")
        for action in actions:
            require(isinstance(action, (tuple, list)) and len(action) == 2
                    and action[0] in ("reserve", "activate", "use")
                    and isinstance(action[1], str)
                    and re.fullmatch(r"[A-Za-z0-9_-]{1,64}", action[1]) is not None,
                    "invalid action")
        # A failed included fixture affects audit ordering, never slot state.
        if failed:
            self._head = digest([self._head, height, tx, actions, "failed"])
            self._last = (height, tx)
            self._failed += 1
            return []
        staged, tickets, cursor, collisions, events = {}, {}, self._cursor, 0, []

        def occupied(slot):
            return slot in staged or slot in self._reservations or slot in self._active

        def lookup(slot):
            return staged.get(slot) or self._reservations.get(slot) or self._active.get(slot)

        for msg, (action, ticket) in enumerate(actions):
            order = (height, tx, msg)
            slot = tickets.get(ticket, self._tickets.get(ticket))
            if action == "reserve":
                require(slot is None, "duplicate ticket")
                while cursor <= self.capacity and occupied(cursor):
                    cursor += 1
                require(cursor <= self.capacity, "capacity exhausted")
                row = isqrt(cursor - 1) + 1
                first, width = (row - 1)**2 + 1, 2 * row - 1
                slot = cursor
                if self.strategy == "hash_probe":
                    # Counterfactual only: attacker-controlled ticket is grindable.
                    h = int(digest([VERSION, "candidate", ticket, row]), 16)
                    start = h % width
                    for offset in range(width):
                        candidate = first + (start + offset) % width
                        if not occupied(candidate):
                            slot = candidate
                            break
                        collisions += 1
                    else:
                        raise ValueError("unexpected full row")
                tickets[ticket] = slot
                record = Record(ticket, slot, "reserved", order)
            else:
                require(slot is not None, "unknown ticket")
                old = lookup(slot)
                if action == "activate":
                    require(old.stage == "reserved", "activation replay or invalid stage")
                    record = replace(old, stage="active", activated_at=order)
                else:
                    require(old.stage == "active", "use replay or invalid stage")
                    record = replace(old, stage="used", used_at=order)
            staged[slot] = record
            events.append(asdict(record))
        # No writes above this line. All changes become visible together.
        head = digest([self._head, height, tx, actions, events, "accepted"])
        for slot, record in staged.items():
            if record.stage == "reserved":
                self._reservations[slot] = record
            else:
                self._reservations.pop(slot, None)
                self._active[slot] = record
        self._tickets.update(tickets)
        self._cursor, self._last = cursor, (height, tx)
        self._collisions += collisions
        self._head = head
        return events

    def snapshot(self):
        records = sorted([*self._reservations.values(), *self._active.values()],
                         key=lambda r: r.slot_id)
        occupied = len(records)
        return {"schema": VERSION, "status": "SYNTHETIC_NOT_APPROVED",
                "production_root_reference": ROOT, "rows": self.rows,
                "capacity": self.capacity, "strategy": self.strategy,
                "free": self.capacity - occupied,
                "reservations": len(self._reservations),
                "active": sum(r.stage == "active" for r in records),
                "used": sum(r.stage == "used" for r in records),
                "mutable_slot_records": len(self._active),
                "axis_occupied": sum(coordinate(r.slot_id)["axis"] for r in records),
                "collisions": self._collisions, "failed_transactions": self._failed,
                "state_digest": digest([VERSION, ROOT, self.rows, self.strategy,
                                        [asdict(r) for r in records]]),
                "audit_head": self._head, "last_order": list(self._last),
                "consensus_mutated": False, "economic_rights": False}

    def record(self, slot_id):
        require(type(slot_id) is int and 1 <= slot_id <= self.capacity,
                "slot outside study capacity")
        record = self._reservations.get(slot_id) or self._active.get(slot_id)
        return None if record is None else asdict(record)


def compare(rows, requests):
    require(type(requests) is int and 1 <= requests <= 10000, "requests outside study limit")
    reports = []
    for strategy in ("first_free", "hash_probe"):
        model = Study(rows, strategy)
        for i in range(requests):
            ticket = f"synthetic-{i}"
            failed = i % 10 == 9
            if not failed and len(model._tickets) == model.capacity:
                break
            actions = [("reserve", ticket), ("activate", ticket)]
            if i % 3 == 0:
                actions.append(("use", ticket))
            model.apply(i + 1, 0, actions, failed=failed)
        reports.append(model.snapshot())
    return {"schema": VERSION, "status": "SYNTHETIC_NOT_APPROVED",
            "requested": requests, "allocators": reports,
            "reference_only": [dict(height=h, model_a=reference_range(h, 1, 1, 1),
                                    model_b=reference_range(h, 1, 1, 3))
                               for h in (1, 1000000, 1000001)],
            "axis_policy": "geometric only; no lottery, bonus or separate allocation",
            "limitations": ["synthetic tickets are grindable; not a fairness proof",
                            "hash probing wraps only within a candidate row, never Genesis capacity",
                            "no release, expiry, transfer, ownership or fee rule approved"]}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--rows", type=int, default=1000)
    parser.add_argument("--requests", type=int, default=1000)
    args = parser.parse_args()
    try:
        print(json.dumps(compare(args.rows, args.requests), indent=2, sort_keys=True))
    except ValueError as exc:
        parser.exit(1, f"FAIL: {exc}\n")


if __name__ == "__main__":
    main()
