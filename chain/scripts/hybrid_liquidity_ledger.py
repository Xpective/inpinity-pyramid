"""Bounded local journal rehearsal, not a chain keeper or custody service.

V1 fixed policy/ordinal; V2 projected ordinal advancement and split fees.
All routes share one budget. SQLite serializes writers; external head pin detects rollback of
the local journal. No signature, authenticated observations or consensus.
"""
from dataclasses import asdict
import hashlib
import json
from pathlib import Path
import sqlite3

from hybrid_liquidity_policy import (Controller, GlobalBudget, WINDOW, CONFIRMATIONS,
                                    LEVELS, MAX_DEPEG_BPS, MAX_DEPTH_LOSS_BPS)
from hybrid_liquidity_study import RATES, PPM
from liquidity_study import FEE_BPS
from liquidity_study import Pool, check
import hybrid_liquidity_profile as profile

MAX_ENTRIES = 256
DOMAIN = b"inpinity.hybrid.offline-journal.v1\x00"


def canonical(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":"), allow_nan=False)


def digest(value):
    return hashlib.sha256(DOMAIN + canonical(value).encode("utf-8")).hexdigest()


def config(pools, budget, controller, ordinal, *, approved=False):
    check(ordinal)
    if type(approved) is not bool or not pools or len(pools) > 4:
        raise ValueError("invalid fixture configuration")
    if any(type(k) is not str or not k or len(k) > 64 for k in pools):
        raise ValueError("invalid route")
    return dict(schema="inpinity.hybrid.offline-journal.v1",
                policy=dict(version=1, window=WINDOW, confirmations=CONFIRMATIONS,
                            levels=[list(row) for row in LEVELS], rates=list(RATES),
                            ppm=PPM, fee_bps=FEE_BPS, max_depeg_bps=MAX_DEPEG_BPS,
                            max_depth_loss_bps=MAX_DEPTH_LOSS_BPS),
                pools={k: asdict(v) for k, v in pools.items()},
                budget=asdict(budget), controller=asdict(controller),
                ordinal=ordinal, approved=approved)


def apply(cfg, pools, budget, command):
    if cfg.get("schema") == profile.SCHEMA:
        return profile.apply(cfg, pools, budget, command)
    if set(command) != {"id", "route", "amount", "minimum"}:
        raise ValueError("invalid command")
    op = command["id"]
    if type(op) is not str or not op or len(op) > 64:
        raise ValueError("invalid operation id")
    route = command["route"]
    if type(route) is not str or route not in pools:
        raise ValueError("unknown route")
    result, updated = budget.spend(
        pools[route], command["amount"], command["minimum"],
        Controller(**cfg["controller"]), cfg["ordinal"],
        approved=cfg["approved"], reference_ok=cfg["approved"],
        depth_gate=cfg["approved"])
    new_pools = dict(pools)
    new_pools[route] = result.pool
    receipt = dict(rate=result.rate, output=result.reference,
                   vault=result.vault, amm=result.amm,
                   budget=asdict(updated), pool=asdict(result.pool))
    return new_pools, updated, receipt


def starting_state(cfg):
    if cfg.get("schema") == profile.SCHEMA:
        return profile.initial(cfg)
    pools = {k: Pool(**v) for k, v in cfg["pools"].items()}
    budget = GlobalBudget(**cfg["budget"])
    if config(pools, budget, Controller(**cfg["controller"]), cfg["ordinal"],
              approved=cfg["approved"]) != cfg:
        raise ValueError("policy or genesis configuration mismatch")
    return pools, budget


def initialize(path, cfg):
    """Exclusive fresh local fixture; return separately retained genesis pin."""
    path = Path(path)
    starting_state(cfg)
    with path.open("xb"):
        pass
    db = sqlite3.connect(path)
    try:
        with db:
            db.execute("CREATE TABLE genesis (body TEXT NOT NULL)")
            db.execute("INSERT INTO genesis VALUES (?)", (canonical(cfg),))
            db.execute("CREATE TABLE journal (seq INTEGER PRIMARY KEY, op TEXT UNIQUE NOT NULL, "
                       "command TEXT NOT NULL, receipt TEXT NOT NULL, head TEXT NOT NULL)")
    finally:
        db.close()
    return digest(cfg)


def replay(db, genesis_pin):
    rows = db.execute("SELECT body FROM genesis LIMIT 2").fetchall()
    if len(rows) != 1:
        raise ValueError("genesis row count")
    cfg = json.loads(rows[0][0])
    if digest(cfg) != genesis_pin:
        raise ValueError("genesis pin mismatch")
    pools, budget = starting_state(cfg)
    head = genesis_pin
    seen = set()
    rows = db.execute("SELECT seq, op, command, receipt, head FROM journal "
                      "ORDER BY seq LIMIT ?", (MAX_ENTRIES + 1,)).fetchall()
    if len(rows) > MAX_ENTRIES:
        raise ValueError("journal bound")
    for index, (seq, op, raw, receipt, stored_head) in enumerate(rows, 1):
        command = json.loads(raw)
        if seq != index or command.get("id") != op or op in seen:
            raise ValueError("invalid sequence")
        pools, budget, expected = apply(cfg, pools, budget, command)
        head = digest(dict(previous=head, seq=seq, command=command, receipt=expected))
        if canonical(expected) != receipt or head != stored_head:
            raise ValueError("journal mismatch")
        seen.add(op)
    return cfg, pools, budget, head, seen


def execute(path, genesis_pin, expected_head, command):
    """One transactional append. Caller must retain new head independently."""
    db = sqlite3.connect(Path(path).resolve().as_uri() + "?mode=rw", uri=True)
    try:
        db.execute("BEGIN IMMEDIATE")
        cfg, pools, budget, head, seen = replay(db, genesis_pin)
        if head != expected_head:
            raise ValueError("stale head")
        if len(seen) >= MAX_ENTRIES or command.get("id") in seen:
            raise ValueError("duplicate or full journal")
        _, _, receipt = apply(cfg, pools, budget, command)
        seq = len(seen) + 1
        new_head = digest(dict(previous=head, seq=seq, command=command, receipt=receipt))
        db.execute("INSERT INTO journal VALUES (?, ?, ?, ?, ?)",
                   (seq, command["id"], canonical(command), canonical(receipt), new_head))
        db.commit()
        return new_head, receipt
    except Exception:
        db.rollback()
        raise
    finally:
        db.close()


def recover(path, genesis_pin, expected_head):
    db = sqlite3.connect(Path(path).resolve().as_uri() + "?mode=ro", uri=True)
    try:
        db.execute("BEGIN")
        _, pools, budget, head, seen = replay(db, genesis_pin)
        if head != expected_head:
            raise ValueError("recovery head mismatch")
        return pools, budget, len(seen)
    finally:
        db.close()
