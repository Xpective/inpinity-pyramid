"""Bounded load for the disposable four-validator drill. No public RPC or key input."""
import base64
from concurrent.futures import ThreadPoolExecutor
from hashlib import sha256
import json
import subprocess
from time import monotonic_ns, sleep

from block_evidence import hash32, number, require
import subbatch_archive as archive
from subbatch_study import Context, build, verify

COUNT = 40


def prepare(binary, home, env, private):
    def command(*args):
        return subprocess.check_output(
            [binary, *args, "--keyring-backend", "test", "--home", home],
            env=env, cwd=home, stderr=private, timeout=30, text=True).strip()

    for i in range(COUNT):
        # Never pass key creation output to the job log.
        name = f"burst{i}"
        command("keys", "add", name)
        command("genesis", "add-genesis-account", name, "50stake")
    return command, command("keys", "show", "validator0", "-a")


def percentiles(values):
    ordered = sorted(values)
    require(ordered and all(type(v) is int and v >= 0 for v in ordered), "Bad timing")
    return {f"p{p}": ordered[(len(ordered)*p-1)//100] for p in (50, 95, 99, 100)}


def submit(wallet, network, port, rpc, *, count=COUNT, halted=True):
    require(1 <= count <= COUNT, "Invalid wave size")
    command, recipient = wallet

    def send(i):
        amount = "1stake" if i % 2 == 0 else "100stake"
        start = monotonic_ns()
        response = json.loads(command("tx", "bank", "send", f"burst{i}", recipient, amount,
                                      "--chain-id", network, "--node", f"tcp://127.0.0.1:{port}",
                                      "--gas", "250000", "--broadcast-mode", "sync",
                                      "--yes", "--output", "json"))
        require(number(response.get("code", 0)) == 0, "Burst CheckTx rejected")
        return hash32(response["txhash"]), (5 if i % 2 else 0, start, monotonic_ns())

    with ThreadPoolExecutor(max_workers=4) as pool:
        sent = dict(pool.map(send, range(count)))
    require(len(sent) == count, "Repeated TX")
    if not halted:
        return sent
    pending = number(rpc("num_unconfirmed_txs")["n_txs"])
    require(pending == COUNT, f"Unexpected queued count {pending}")
    print("PASS queued during halt", pending, flush=True)
    return sent


def observe(rpc, halted, sent, restart, *, observations=None):
    seen = {}
    height = halted
    deadline = restart + 120*10**9
    while len(seen) < len(sent):
        require(monotonic_ns() < deadline, "Queue drain timeout")
        latest = number(rpc("status")["sync_info"]["latest_block_height"])
        if height >= latest:
            sleep(0.05)
            continue
        height += 1
        require(height <= halted+100, "Queue did not drain within 100 heights")
        block = rpc("block", height=height)["block"]
        for encoded in block["data"]["txs"] or []:
            key = sha256(base64.b64decode(encoded, validate=True)).hexdigest()
            require(key in sent and key not in seen, "Unexpected or duplicate TX")
            seen[key] = monotonic_ns()
    if observations is not None:
        observations.update(seen)
    return height, dict(
        cli_check_ns=percentiles([end-start for _, start, end in sent.values()]),
        cli_to_observation_ns=percentiles([seen[k]-v[1] for k, v in sent.items()]),
        restart_to_drain_ns=max(seen.values())-restart)


def verify_window(tmp, nodes, network, fingerprint, records, sent, *, expected=COUNT):
    baseline = None
    gas = []
    for i, node in enumerate(nodes):
        rpc = node[-1]
        doc = archive.capture(rpc, network, fingerprint, records)
        raw = archive.serialize(doc)
        result = archive.publish(raw, tmp/f"burst-{i}.sqlite")
        used = []
        for b in doc["blocks"]:
            if b["txs"]:
                rows = rpc("block_results", height=b["height"])["txs_results"]
                require(len(rows) == len(b["txs"]), "Missing gas results")
                used.extend(number(row["gas_used"]) for row in rows)
        if i == 0:
            baseline, gas, pin = result, used, sha256(raw).digest()
        require(sha256(raw).digest() == pin and result == baseline and used == gas,
                "Validator archive or gas disagreement")

    receipts = baseline["transactions"]
    require(len(receipts) == len(sent) == len(gas) == expected and min(gas) > 0 and
            {r["txid"]: r["code"] for r in receipts} == {k: v[0] for k, v in sent.items()},
            "Wrong execution results")
    sizes = []
    for b in doc["blocks"]:
        txs = [base64.b64decode(t, validate=True) for t in b["txs"]]
        if not txs:
            continue
        sizes.append(len(txs))
        ctx = Context(network, fingerprint, b["height"], b["block"])
        root = build(ctx, txs)[0]
        for j, tx in enumerate(txs):
            verify(ctx, len(txs), j, tx, build(ctx, txs, j)[2], root)
    if expected == COUNT:
        require(max(sizes) > 16, "No multi-group block")
    else:
        require(len(sizes) > 1, "Expected several nonempty blocks")
    return dict(blocks=len(records), archive_bytes=len(raw),
                sqlite_bytes=(tmp/"burst-0.sqlite").stat().st_size, block_loads=sizes, occupied=baseline["occupied"], verified=len(receipts),
                failed=sum(r["code"] != 0 for r in receipts), gas_total=sum(gas),
                gas_used=percentiles(gas), index_sha256=baseline["index_sha256"])


def live_load(tmp, nodes, wallet, network, port, fingerprint, count, history, ready):
    """Reuse a sender only after the previous wave is included. No validator stops."""
    require(count in (100, 250), "Unknown load")
    rpc = nodes[0][-1]
    first = height = number(rpc("status")["sync_info"]["latest_block_height"])
    started = monotonic_ns()
    sent, seen = {}, {}
    while len(sent) < count:
        wave_start = monotonic_ns()
        wave = submit(wallet, network, port, rpc, count=min(COUNT, count-len(sent)), halted=False)
        require(not sent.keys() & wave.keys(), "Duplicate across waves")
        height, _ = observe(rpc, height, wave, wave_start, observations=seen)
        sent.update(wave)
    elapsed = max(seen.values()) - started
    require(elapsed > 0 and len(seen) == count, "Incomplete load")
    ready(nodes, network, height+1)
    records = history(rpc, network, height, first+1)
    folder = tmp/f"live-{count}"
    folder.mkdir()
    result = verify_window(folder, nodes, network, fingerprint, records, sent, expected=count)
    require(result["failed"] == count//2, "Unbalanced workload")
    return dict(result, elapsed_ns=elapsed,
                included_per_second_milli=count*10**12//elapsed,
                success_per_second_milli=(count-result["failed"])*10**12//elapsed,
                cli_check_ns=percentiles([end-start for _, start, end in sent.values()]),
                observation_upper_ns=percentiles([seen[k]-v[1] for k, v in sent.items()]))
