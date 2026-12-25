"""Disposable single-validator cold restore. Never takes a home or key argument."""
import argparse
import base64
from contextlib import contextmanager
import state_compare
import subbatch_study
import subbatch_archive
import recovery_witness as witness
import hashlib
import http.client
import gzip
import io
import json
import os
from pathlib import Path
import re
import secrets
import shutil
import signal
import socket
import subprocess as sp
import sys
import tempfile
import time

from block_evidence import ROOT, block_record, digest, number, require, rpc_client

CHAIN = Path(__file__).resolve().parents[1]


def inventory(home):
    files = {}
    for path in sorted(home.rglob("*")):
        require(not path.is_symlink(), "Unexpected symlink")
        if path.is_dir():
            continue
        require(path.is_file(), "Unexpected special file")
        h = hashlib.sha256()
        with path.open("rb") as stream:
            for chunk in iter(lambda: stream.read(1024 * 1024), b""):
                h.update(chunk)
        files[str(path.relative_to(home))] = h.hexdigest()
    require(files, "Empty image")
    return files


def restore(image, destination, expected):
    require(inventory(image) == expected, "Cold image differs")
    shutil.copytree(image, destination)
    require(inventory(destination) == expected, "Restore differs")


def configure(home, *, commit_interval="150ms"):
    require(commit_interval in ("150ms","400ms","1s"),"unsupported disposable commit interval")
    config = home / "config/config.toml"
    data = config.read_text()
    # SDK v0.55.2 writes localhost:6060 on init. A second node may own it.
    for key, value in (("timeout_commit", json.dumps(commit_interval)), ("pprof_laddr", '""'), ("pex", "false"),
                       ("persistent_peers", '""'), ("seeds", '""')):
        data, n = re.subn(r"(?m)^" + key + r"\s*=.*$", key + " = " + value, data)
        require(n == 1, "Missing or ambiguous config: " + key)
    config.write_text(data)


def history(rpc, network, last, first=2):
    rows = []
    for height in range(first, last + 1):
        row = block_record(rpc, height, network=network)
        if rows:
            require(row["previous_block_hash"] == rows[-1]["block_hash"], "Broken link")
        rows.append(row)
    return rows


def compare(before, after):
    require(len(before) == 100 and len(after) >= 110, "Insufficient history")
    require(before == after[:100], "Historical block or AppHash differs")
    require(after[100]["previous_block_hash"] == before[-1]["block_hash"], "Broken extension")


def startup_error(home, code, log, reason):
    # Only classify known diagnostics. Never forward the key-generation log
    # or untrusted daemon output to the terminal or CI.
    log.flush()
    offset = max(0, os.fstat(log.fileno()).st_size - 65536)
    tail = os.pread(log.fileno(), 65536, offset).lower()
    hints = []
    for marker in ("pprof http server failed to listen", "address already in use",
                   "too many open files", "permission denied", "no space left on device",
                   "failed to initialize", "invalid genesis", "panic:", "fatal error",
                   "starting state sync", "discovering snapshots", "no suitable snapshots",
                   "snapshot accepted", "snapshot restored", "snapshot rejected",
                   "failed to fetch", "failed to verify", "failed to restore",
                   "failed to obtain", "no peers", "chunk request", "apphash",
                   "failed to create snapshot", "verification failed",
                   "duplicate ip", "duplicate connection", "failed to dial",
                   "error dialing", "failed to add peer", "received snapshot",
                   "failed to fetch snapshots", "requesting snapshots from peer"):
        if marker.encode() in tail:
            hints.append(marker)
    match = re.search(rb"listen tcp[46]? (?:127\.0\.0\.1|localhost|\[::1\]):([0-9]{1,5})\b", tail)
    if match:
        hints.append("localhost:" + match[1].decode())
    return ValueError(f"{home.name}: {reason}, exit={code}, "
                      + (", ".join(hints) or "no known diagnostic"))


def ports():
    with socket.socket() as a, socket.socket() as b:
        for sock in (a, b):
            sock.bind(("127.0.0.1", 0))
        return a.getsockname()[1], b.getsockname()[1]


def observe(binary, home, env, network, last, first=2, *, study=None, checkpoint=None):
    with running(binary, home, env, network, last) as (rpc, status, _, _):
        identity = (status["node_info"]["id"], status["validator_info"]["address"])
        require(all(identity) and number(status["validator_info"]["voting_power"]) > 0,
                "Validator unavailable")
        rows = history(rpc, network, last, first)
        if study is not None:
            fingerprint, expected, pin = study
            raw=subbatch_archive.compare_archive(rpc, network, fingerprint, rows[:100], pin)
            require(subbatch_study.replay(rpc, network, fingerprint, rows[:100]) == expected,
                    "Restored ISBP window differs")
            print("PASS ISBP validator, follower and cold restore", json.dumps(expected), flush=True)
            if checkpoint is not None:
                from recovery_checkpoint import capture as capture_checkpoint, verify as verify_checkpoint
                evidence=capture_checkpoint(rpc,network,rows[:100])
                verify_checkpoint(checkpoint,evidence,raw,checkpoint["checkpoint_sha256"])
                print("PASS checkpoint reverified after cold restore", checkpoint["checkpoint_sha256"], flush=True)
        return identity, rows


def probe_pyramid_http(port,network):
    """Actual daemon HTTP checks, with bounded startup retry and independent proof."""
    from verify_slot_proof import verify
    from pyramid_origin import origin

    def get(path):
        deadline = time.monotonic() + 30
        while True:
            conn = http.client.HTTPConnection("127.0.0.1", port, timeout=20)
            try:
                conn.request("GET", "/inpinity/pyramid/v1/" + path)
                response = conn.getresponse()
                raw = response.read(512 * 1024 + 1)
                require(len(raw) <= 512 * 1024, "HTTP response exceeds bound")
                if response.status == 200:
                    return json.loads(raw)
                require(response.status == 503 and time.monotonic() < deadline,
                        f"HTTP {response.status} for {path}: {raw[:200]!r}")
            except OSError:
                require(time.monotonic() < deadline, f"HTTP endpoint unavailable: {path}")
            finally:
                conn.close()
            time.sleep(.25)

    geometry = get("geometry?index=999999")
    require(geometry["genesis_root"] == ROOT and geometry["within_genesis"] is True,
            "Live geometry identity mismatch")
    for index in (0, 999999):
        proof=get(f"slot/proof?index={index}")
        verify(proof, ROOT, 1000000, index)
        descriptor=origin(proof,index,network)
        require(descriptor["slot_id"]==str(index+1) and descriptor["proof_verified"]
                and not descriptor["ownership_verified"] and not descriptor["nft_minted"],
                "Origin descriptor mismatch")
        print("PASS Genesis origin membership",json.dumps(descriptor),flush=True)
    symmetry = get("symmetry?row=2")
    require(symmetry["genesis_root"] == ROOT and symmetry["result"]["pi"] == "141"
            and symmetry["result"]["phi"] == "618", "Live symmetry mismatch")
    rarity = get("rarity?index=0")
    require(rarity["genesis_root"] == ROOT and rarity["policy"] == "v1.0-axis-neutral"
            and rarity["result"]["score"] == 0 and rarity["result"]["legacy_score"] == 10,
            "Live rarity policy mismatch")
    census = get("rarity/census")
    result = census["result"]
    require(census["genesis_root"] == ROOT and result["slots"] == 1000000
            and result["changed_scores"] == 1000 and sum(result["tiers"].values()) == 1000000,
            "Live rarity census mismatch")
    from rarity_lab import compare, BASE
    candidate=list(BASE);candidate[3]=10500
    lab=compare(census,candidate)
    require(lab["baseline_above_190"]==378 and not lab["policy_activated"]
            and sum(lab["candidate_tiers"].values())==1000000,"Rarity candidate census mismatch")
    print("PASS daemon Rarity laboratory",json.dumps(lab),flush=True)
    print("PASS daemon Geometry, Slot Proofs, Symmetry and Rarity HTTP", json.dumps(result["tiers"]), flush=True)


@contextmanager
def running(binary, home, env, network, last, peer=None, *, probe_http=False):
    with tempfile.TemporaryFile(dir=home.parent) as log:
        with run_node(binary, home, env, network, last, log, peer, probe_http=probe_http) as ready:
            yield ready


@contextmanager
def run_node(binary, home, env, network, last, log, peer=None, *, probe_http=False, denom="stake", native_probe=None, snapshot_provider=False, snapshot_keep_recent=5):
    require(denom in ("stake", "inpi", "uinpi"), "Unsupported disposable native denomination")
    require(native_probe is None or probe_http, "Native probe requires API listeners")
    require(type(snapshot_keep_recent) is int and 0<=snapshot_keep_recent<=100,
            "Unsupported disposable snapshot retention")
    if probe_http:
        # Distinct ephemeral listeners; never use the operator's fixed local ports.
        from contextlib import ExitStack
        with ExitStack() as stack:
            sockets = [stack.enter_context(socket.socket()) for _ in range(4)]
            for sock in sockets:
                sock.bind(("127.0.0.1", 0))
            port, p2p, api_port, grpc_port = [sock.getsockname()[1] for sock in sockets]
    else:
        port, p2p = ports()
    rpc = rpc_client(port)
    args = [binary, "start", "--home", home, "--rpc.laddr", f"tcp://127.0.0.1:{port}",
            "--p2p.laddr", f"tcp://127.0.0.1:{p2p}", "--minimum-gas-prices", "0"+denom]
    if probe_http:
        args += ["--grpc.enable=true", "--grpc.address", f"127.0.0.1:{grpc_port}",
                 "--api.enable=true", "--api.address", f"tcp://127.0.0.1:{api_port}"]
    else:
        args += ["--grpc.enable=false", "--api.enable=false"]
    if peer:
        args += ["--p2p.persistent_peers", peer]
    if snapshot_provider:
        args += ["--state-sync.snapshot-interval", "10", "--state-sync.snapshot-keep-recent", str(snapshot_keep_recent)]
    proc = sp.Popen(args, env=env, cwd=home, stdout=log, stderr=log)
    try:
        deadline = time.monotonic() + 150
        while True:
            if proc.poll() is not None:
                raise startup_error(home, proc.returncode, log, "Node exited early")
            if time.monotonic() >= deadline:
                raise startup_error(home, "running", log, "Node timeout")
            time.sleep(0.25)
            try:
                status = rpc("status")
            except OSError:
                continue
            require(status["node_info"]["network"] == network, "Unexpected RPC chain")
            sync = status["sync_info"]
            if sync["catching_up"] is False and number(sync["latest_block_height"]) > last:
                break
        yield rpc, status, p2p, port
        # The signed-transfer drill must retain its original first-100-block
        # window. Run read-only HTTP checks after that window has been captured.
        if probe_http:
            probe_pyramid_http(api_port,network)
            if native_probe is not None:
                native_probe(api_port, rpc)
        if proc.poll() is not None:
            raise startup_error(home, proc.returncode, log, "Unexpected shutdown")
    finally:
        if proc.poll() is None:
            proc.send_signal(signal.SIGTERM)
            try:
                proc.wait(timeout=30)
            except sp.TimeoutExpired:
                proc.kill()
                proc.wait()
                raise
            if proc.returncode != 0:
                raise startup_error(home, proc.returncode, log, "Unclean shutdown")


def compare_nodes(primary, follower, network, first, second):
    ids = [node["node_info"]["id"] for node in (first, second)]
    require(all(ids) and ids[0] != ids[1], "Node IDs must differ")
    require(number(first["validator_info"]["voting_power"]) > 0 and
            number(second["validator_info"].get("voting_power", 0)) == 0 and
            first["validator_info"]["address"] != second["validator_info"]["address"],
            "Expected one validator and one separate follower")
    info = follower("abci_info")["response"]
    height = number(info["last_block_height"])
    require(height >= 102, "Follower application behind")
    local = base64.b64decode(info["last_block_app_hash"], validate=True).hex()
    deadline = time.monotonic() + 30
    while number(primary("status")["sync_info"]["latest_block_height"]) <= height + 1:
        require(time.monotonic() < deadline, "Missing app commitment")
        time.sleep(0.2)
    require(local == block_record(primary, height + 1, network=network)["prior_app_hash"],
            "Follower application differs from validator header")
    last = height - 1
    rows = [history(rpc, network, last, last - 99) for rpc in (primary, follower)]
    for rpc, expected in zip((primary, follower), ids):
        status = rpc("status")
        require(status["node_info"]["id"] == expected and
                status["node_info"]["network"] == network and
                status["sync_info"]["catching_up"] is False and
                number(status["sync_info"]["latest_block_height"]) >= height,
                "Unstable peer")
    checkpoints = witness.agreement([(name, witness.checkpoint(network, window[-2], window[-1]))
                                     for name, window in zip(ids, rows)])
    return dict(state_compare.compare_records(*rows), mode="validator_and_follower",
                witnesses=checkpoints,
                follower_app_height=height, follower_app_hash=local)


def canonical(pyramid, *, archive=False):
    fields = dict(pyramid)
    for prefix in ("pi", "phi"):
        compressed = base64.b64decode(fields.pop(prefix + "_digits_gzip"), validate=True)
        size = number(fields[prefix + "_digits_uncompressed_length"])
        require(size == (1_000_000 if archive else 999_999), f"Unexpected {prefix} length: {size}")
        with gzip.GzipFile(fileobj=io.BytesIO(compressed)) as stream:
            digits = stream.read(size + 1)
        require(len(digits) == size and digits.isdigit(), "Invalid decimal payload")
        expected = base64.b64decode(fields[prefix + "_digits_sha256"], validate=True)
        require(hashlib.sha256(digits).digest() == expected, "Digit checksum mismatch")
        # Mirror types.ValidateGenesisState: authenticate the full input first.
        # The integer pair occupies slot one, so only slots-1 decimals persist.
        used = digits[:999_999]
        fields[prefix + "_digits_gzip"] = used.decode("ascii")
        fields[prefix + "_digits_uncompressed_length"] = len(used)
        fields[prefix + "_digits_sha256"] = hashlib.sha256(used).hexdigest()
    return fields


def check_export(doc, network, pyramid, previous):
    require(doc["chain_id"] == network, "Export network changed")
    require(digest(canonical(doc["app_state"]["pyramid"])) == digest(canonical(pyramid, archive=True)),
            "Pyramid export drift")
    initial = number(doc["initial_height"])
    require(initial > previous, "Export height did not advance")
    return initial


def successor_export(tmp, binary, env, network, stopped, cli, pyramid, identity, checkpoint):
    """Retry only the disposable source chain if its signing state leads its commit."""
    for attempt in range(1, 5):
        path = tmp / f"export-{attempt}.json"
        cli("export", "--output-document", path, home=stopped)
        raw = path.read_bytes()
        signed = number(json.loads((stopped / "data/priv_validator_state.json").read_bytes())["height"])
        initial = check_export(json.loads(raw), network, pyramid, checkpoint["height"])
        if initial > signed:
            return raw, signed, attempt
        # The validator may have signed the next proposal/vote before shutdown.
        # Never reset the signing state or reuse its height on the successor.
        require(initial == signed, "Export is behind validator signing state")
        require(attempt < 4, "No safe successor export boundary after four attempts")
        print(f"Retrying disposable source: export={initial}, signed={signed}", flush=True)
        current, rows = observe(binary, stopped, env, network, signed + 2, checkpoint["height"])
        require(current == identity and rows[0] == checkpoint, "Retry changed source identity/history")
        checkpoint = rows[-1]
    raise AssertionError("unreachable successor export retry")


def roundtrip(tmp, binary, env, network, stopped, cli, pyramid, identity, checkpoint):
    print("Exporting stopped restored node", flush=True)
    raw, signed, attempts = successor_export(
        tmp, binary, env, network, stopped, cli, pyramid, identity, checkpoint)
    from native_migration_inventory import inspect
    inventory = inspect(json.loads(raw))
    require(inventory["bond_denom"] == inventory["mint_denom"] == "stake",
            "Unexpected legacy denomination in disposable export")
    require(inventory["existing_inpi_units"] == "0", "Existing INPI collision")
    print("PASS read-only native migration inventory on SDK export", json.dumps(inventory), flush=True)
    from native_migration_plan import plan as conversion_plan
    for factor in (1,10**18):
        projection=conversion_plan(json.loads(raw),factor,18)
        require(not projection["upgrade_ready"], "Projection must not authorize upgrade")
        print("PASS bank conversion projection (not migration)", json.dumps(projection), flush=True)
    from native_migration_modules import project as module_projection
    for factor in (1,10**18):
        modules=module_projection(json.loads(raw),factor,18)
        require(not modules["upgrade_ready"], "Module projection must not authorize upgrade")
        print("PASS read-only module projection (not migration)", json.dumps(modules), flush=True)
    from native_migration_draft import draft as conversion_draft
    for factor in (10**12,10**18):
        candidate,report=conversion_draft(json.loads(raw),factor)
        require(report["body"]["bank_owner_reconciled"] and candidate["app_state"]["pyramid"]==json.loads(raw)["app_state"]["pyramid"],
                "draft conversion mismatch")
        require(not report["body"]["sdk_import_verified"] and not report["body"]["upgrade_authorized"],"draft authority")
        print("PASS materialized native migration draft on actual disposable export",json.dumps(report),flush=True)
    from native_migration_rehearsal import exercise as import_native
    print("PASS isolated native SDK export/import and signed block rehearsal",
          json.dumps(import_native(tmp,json.loads(raw),env,network,stopped,cli,pyramid,signed)),flush=True)
    from production_readiness import build as readiness
    compiled=json.loads(sp.check_output([binary,"architecture-profile"],cwd=tmp,env=env,timeout=60))
    review=readiness(compiled,json.loads(raw))
    require(not review["upgrade_ready"] and not review["state_written"],"readiness cannot authorize migration")
    print("PASS compiled architecture and actual SDK export review",json.dumps(review),flush=True)
    from master_integration import build as master_review,verify as verify_master
    master=master_review(compiled,json.loads(raw),network)
    require(verify_master(master,master["report_sha256"])["state_review"]["state_sha256"]==review["state_review"]["state_sha256"],"master review state drift")
    print("PASS master integration on actual disposable SDK export",master["report_sha256"],flush=True)
    origin = witness.sha(raw)
    archives = [tmp / "archive-a", tmp / "archive-b"]
    trusted = witness.archive(raw, archives[0])
    # Existing compiled architecture review already validates module coverage
    # (including the known stateless/export omissions).
    from sdk_recovery_manifest import build as module_manifest, pin as module_pin, recover as module_recover
    exported_modules=sorted(set(review["default_genesis_modules"])-set(review["state_review"]["omitted_stateless_default_modules"]))
    if review["state_review"]["consensus_parameters_external_to_app_state"]:
        exported_modules.remove("consensus")
    module_body=module_manifest(raw,trusted,network,signed,exported_modules)
    shutil.copytree(*archives)
    _, healthy = witness.availability(archives, trusted)
    require(all(healthy), "Missing initial archive")
    # Simulate a lost chunk in a disposable copy. Rebuild only from the other archive.
    (archives[0] / "0000.part").unlink()
    recovered, flags = witness.availability(archives, trusted)
    require(flags == [False, True] and recovered == raw, "Archive recovery failed")
    from archive_network import reconstruct
    combined, fragment_report = reconstruct(archives, trusted)
    require(combined == recovered == raw, "Fragment reconstruction drift")
    print("PASS actual SDK export fragment reconstruction",json.dumps(fragment_report),flush=True)
    # No pinned manifest copy on the first partial replica; the second
    # replica supplies the manifest and both supply authenticated fragments.
    (archives[0]/"manifest.json").unlink()
    restored_export=tmp/"verified-sdk-export.json"
    module_report=module_recover(archives,module_body,module_pin(module_body),restored_export)
    require(restored_export.read_bytes()==raw,"module recovery bytes differ")
    print("PASS atomic SDK module export recovery",json.dumps(module_report),flush=True)
    doc = json.loads(combined)
    require(number(json.loads((stopped / "data/priv_validator_state.json").read_bytes())["height"]) == signed,
            "Stopped signing state changed during archival")
    initial = check_export(doc, network, pyramid, signed)
    # A new isolated chain uses the full exported state, no previous block DB.
    new_id = network + "-new"
    fresh = tmp / "imported"
    cli("init", "imported", "--chain-id", new_id, home=fresh)
    configure(fresh)
    doc, lineage = witness.successor(recovered, network, new_id, origin)
    (tmp / "lineage.json").write_text(json.dumps(lineage))
    (fresh / "config/genesis.json").write_text(json.dumps(doc))
    require(digest(json.loads((fresh / "config/genesis.json").read_bytes())) == lineage["genesis_sha256"],
            "Imported Genesis differs")
    cli("genesis", "validate", home=fresh)
    # Move only the disposable validator identity and its matching signing state.
    for name in ("config/priv_validator_key.json", "data/priv_validator_state.json"):
        (stopped / name).replace(fresh / name)
    print("Starting CLI import", new_id, initial, flush=True)
    current, rows = observe(binary, fresh, env, new_id, initial + 10, initial + 1)
    require(current[0] != identity[0] and current[1] == identity[1], "Wrong imported identity")
    second = tmp / "reexport.json"
    cli("export", "--output-document", second, home=fresh)
    next_height = check_export(json.loads(second.read_bytes()), new_id, pyramid, rows[-1]["height"])
    return {"network": new_id, "initial_height": initial, "reexport_height": next_height,
            "source_signed_height": signed, "source_export_attempts": attempts,
            "lineage": lineage, "manifest_sha256": trusted, "availability": [healthy, flags],
            "verified_headers": len(rows), "pyramid_sha256": digest(canonical(pyramid, archive=True))}


def wait_drill_transaction(rpc, txid, start, expected_code, *, timeout=30):
    """Wait for actual execution AND a committed successor before next signing.
    Block visibility alone does not establish that the SDK has committed.
    The original bounded 2..101 transaction window remains mandatory."""
    deadline = time.monotonic() + timeout
    height = start + 1
    while True:
        require(height <= 101 and time.monotonic() < deadline, "Missing committed drill TX")
        if number(rpc("status")["sync_info"]["latest_block_height"]) < height:
            time.sleep(0.1)
            continue
        txs = rpc("block", height=height)["block"]["data"]["txs"] or []
        matches = [i for i,t in enumerate(txs) if hashlib.sha256(base64.b64decode(t, validate=True)).hexdigest() == txid]
        if not matches:
            height += 1
            continue
        require(len(matches)==1,"Duplicate drill TX")
        # A later ABCI commit proves the prior application's committed state
        # is available; do not immediately sign with a potentially stale
        # sequence while the prior block is being committed/rechecked.
        while (number(rpc("abci_info")["response"]["last_block_height"]) <= height or
               number(rpc("status")["sync_info"]["latest_block_height"]) <= height):
            require(time.monotonic() < deadline,"Drill successor commit timeout")
            time.sleep(0.1)
        result=rpc("block_results",height=height)
        require(number(result["height"])==height and len(result["txs_results"])==len(txs),"Drill result count/height mismatch")
        code=number(result["txs_results"][matches[0]].get("code",0))
        require(code==expected_code,f"Drill delivery code {code}, expected {expected_code}")
        return height


def drill_transfers(binary, home, env, network, rpc, port, log):
    """Only invoked with the ephemeral drill keyring and isolated RPC port."""
    def command(*args):
        return sp.check_output([binary, *args, "--keyring-backend", "test", "--home", home],
                               cwd=home, env=env, stderr=log, timeout=30, text=True).strip()

    recipient = command("keys", "show", "drill", "-a")
    ids = []
    for amount in ("1stake", "100stake") * 10:
        start = number(rpc("status")["sync_info"]["latest_block_height"])
        result = json.loads(command("tx", "bank", "send", "sender", recipient, amount,
                                    "--chain-id", network, "--node", f"tcp://127.0.0.1:{port}",
                                    "--gas", "250000", "--broadcast-mode", "sync", "--yes", "--output", "json"))
        code=number(result.get("code", 0))
        require(code==0,f"Drill CheckTx rejected: tx={len(ids)+1} code={code}")
        txid = result["txhash"].lower()
        require(txid not in ids,"duplicate broadcast identity")
        wait_drill_transaction(rpc,txid,start,0 if amount=="1stake" else 5)
        ids.append(txid)
    return ids


def drill(tmp, study_dir=None):
    binary = tmp / "chaind"
    sp.run(["go", "build", "-mod=readonly", "-o", binary, "./cmd/chaind"],
           cwd=CHAIN, check=True, env=dict(os.environ, GOMAXPROCS="2"))
    env = {"HOME": str(tmp), "PATH": os.environ["PATH"], "TMPDIR": str(tmp)}
    network = "inpinity-drill-" + secrets.token_hex(6)
    source, image, target = (tmp / name for name in ("source", "image", "restored"))
    genesis = Path("config/genesis.json")
    with (tmp / "private.log").open("wb") as log:
        def cli(*args, home=source):
            sp.run([binary, *args, "--home", home], env=env, cwd=tmp, check=True,
                   stdout=log, stderr=log, timeout=60)

        cli("init", "drill", "--chain-id", network)
        key = ["--keyring-backend", "test"]
        cli("keys", "add", "drill", *key)
        cli("genesis", "add-genesis-account", "drill", "100000000stake", *key)
        if os.environ.get("INPINITY_RELEASE_CHECK") == "1":
            cli("keys", "add", "sender", *key)
            cli("genesis", "add-genesis-account", "sender", "10stake", *key)
        cli("genesis", "gentx", "drill", "100000000stake", "--chain-id", network, *key)
        cli("genesis", "collect-gentxs")
        draft = tmp / "production.json"
        sp.run([sys.executable, "-B", CHAIN.parent / "scripts/build_production_genesis.py",
                "--input", source / genesis, "--output", draft], check=True, stdout=log)
        draft.replace(source / genesis)
        doc = json.loads((source / genesis).read_bytes())
        pyramid = doc["app_state"]["pyramid"]
        require(doc["chain_id"] == network and number(pyramid["genesis_slot_count"]) == 1000000
                and base64.b64decode(pyramid["genesis_slot_root"], validate=True).hex() == ROOT,
                "Unexpected Genesis")
        cli("genesis", "validate")
        study = None
        checkpoint_bundle = None
        fingerprint = None
        if os.environ.get("INPINITY_RELEASE_CHECK") == "1":
            from release_check import inspect
            args = (source / genesis, binary, network, "stake")
            first = inspect(*args)
            pin = first["fingerprint"]
            fingerprint = first["release"]["identity"]["fingerprint"]
            require(inspect(*args, pin)["status"] == "MATCH", "Unstable release fingerprint")
            print("PASS offline release profile and SDK Genesis validation", pin, flush=True)
        # A slightly slower disposable release-check chain leaves room for
        # sequential signatures and successor commits within the same
        # 100-block archive. No live timing parameter is changed.
        interval="400ms" if fingerprint is not None else "150ms"
        configure(source,commit_interval=interval)
        print("Starting disposable node", network, flush=True)
        follower = tmp / "follower"
        cli("init", "follower", "--chain-id", network, home=follower)
        configure(follower,commit_interval=interval)
        shutil.copyfile(source / genesis, follower / genesis)
        with running(binary, source, env, network, 2,
                     probe_http=os.environ.get("INPINITY_RELEASE_CHECK") == "1") as (rpc, status, port, rpc_port):
            identity = (status["node_info"]["id"], status["validator_info"]["address"])
            if fingerprint is not None:
                ids = drill_transfers(binary, source, env, network, rpc, rpc_port, log)
            peer = f"{identity[0]}@127.0.0.1:{port}"
            with running(binary, follower, env, network, 102, peer) as (other, second, _, _):
                peers = compare_nodes(rpc, other, network, status, second)
                before = history(rpc, network, 101)
                if fingerprint is not None:
                    window = subbatch_study.replay(rpc, network, fingerprint, before)
                    require(subbatch_study.replay(other, network, fingerprint, before) == window,
                            "Follower ISBP window differs")
                    index = subbatch_archive.exercise(study_dir or tmp, rpc, network, fingerprint, before, ids, window)
                    print("PASS indexed drill TX", json.dumps(index), flush=True)
                    replica = (study_dir or tmp) / "follower-archive"
                    replica.mkdir(mode=0o700)
                    pin = index["archive_sha256"]
                    raw = subbatch_archive.compare_archive(other, network, fingerprint, before, pin)
                    with (replica/"isbp.json").open("xb") as output:
                        output.write(raw)
                    selected, rebuilt = subbatch_archive.recover(
                        [replica/"unavailable", replica/"isbp.json"], pin, replica/"index.sqlite")
                    require(selected == 1 and rebuilt["index_sha256"] == index["index_sha256"]
                            and rebuilt["roots_sha256"] == index["roots_sha256"], "Follower restore failed")
                    print("PASS follower archive fallback", rebuilt["index_sha256"], flush=True)
                    # A second filesystem on Linux CI, never copy a node home or keys.
                    mount = Path("/dev/shm")
                    if (mount.is_dir() and os.access(mount, os.W_OK) and
                            mount.stat().st_dev != replica.stat().st_dev):
                        with tempfile.TemporaryDirectory(dir=mount) as folder:
                            mirror = Path(folder)/"archive.json"
                            mirror.write_bytes(raw)
                            broken = replica/"truncated.json"
                            broken.write_bytes(raw[:-1])
                            selected, restored = subbatch_archive.recover(
                                [broken, mirror], pin, replica/"cross-device.sqlite")
                            require(selected == 1 and restored == rebuilt, "Cross-device drift")
                            audit = subbatch_archive.audit_replicas(
                                [broken, replica/"isbp.json", mirror], pin)
                            require(audit["filesystems"] == 2 and
                                    audit["index_sha256"] == rebuilt["index_sha256"],
                                    "Replica audit failed")
                            print("PASS cross-device ISBP recovery", json.dumps(audit), flush=True)
                    else:
                        print("SKIP second filesystem unavailable", flush=True)
                    from recovery_checkpoint import exercise as checkpoint_exercise
                    checkpoint_bundle=checkpoint_exercise(rpc,other,network,fingerprint,before,raw)
                    from transaction_order_lab import compare as compare_order
                    order_report=compare_order(json.loads(raw))
                    require(not order_report["consensus_changed"] and not order_report["execution_replayed"]
                            and sum(r["transactions"] for r in order_report["rows"])==len(ids),"order observation mismatch")
                    print("PASS signed archive order study",order_report["report_sha256"],flush=True)
                    study = (fingerprint, window, index["archive_sha256"])
                print("Peer comparison", json.dumps(peers), flush=True)
        signed = number(json.loads((source / "data/priv_validator_state.json").read_bytes())["height"])
        require(signed >= 102, "Signing state behind observed tip")
        expected = inventory(source)
        shutil.copytree(source, image)
        require(inventory(image) == expected, "Backup differs")
        shutil.rmtree(source)
        restore(image, target, expected)
        shutil.rmtree(image)
        print("Cold image verified, restarting at signing height", signed, flush=True)
        restored, after = observe(binary, target, env, network, signed + 10, study=study, checkpoint=checkpoint_bundle)
        require(restored == identity, "Node or validator changed")
        compare(before, after)
        imported = roundtrip(tmp, binary, env, network, target, cli, pyramid, identity, after[-1])
        report = {"peer_comparison": peers, "cli_roundtrip": imported,
                  "network": network, "matched_blocks": 100, "matched_heights": [2, 101],
                  "history_sha256": digest(before), "signed_before": signed,
                  "verified_through": after[-1]["height"], "pyramid_root": ROOT}
        if study is not None:
            report["subbatch"] = index
            report["checkpoint"] = checkpoint_bundle
        report["incident"] = json.loads(log_command(["seal"], timeline(report)))
        verify_report(report, report["incident"]["public"], report["incident"]["head"])
        return report


def timeline(report):
    imported = report["cli_roundtrip"]
    return [digest(report["peer_comparison"]), report["history_sha256"], imported["manifest_sha256"],
            digest(imported["lineage"]), digest({k: v for k, v in report.items() if k != "incident"})]


def log_command(args, payload):
    return sp.run(["go", "run", "-mod=readonly", "./cmd/recoverylog", *args],
                  input=json.dumps(payload, separators=(",", ":")), text=True, stdout=sp.PIPE,
                  check=True, cwd=CHAIN).stdout


def verify_report(report, public, head):
    book = report["incident"]
    require([e["Evidence"] for e in book["entries"]] == timeline(report), "Incident evidence mismatch")
    log_command(["verify", public, head], book)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--report", type=Path, help="Create a new JSON file with public drill evidence")
    mode.add_argument("--verify", nargs=3, metavar=("REPORT", "PUBLIC", "HEAD"))
    parser.add_argument("--study-dir", type=Path, help="New directory for the disposable ISBP archive and indexes")
    args = parser.parse_args()
    if args.study_dir:
        if args.verify or os.environ.get("INPINITY_RELEASE_CHECK") != "1":
            parser.error("--study-dir requires a new drill with INPINITY_RELEASE_CHECK=1")
        args.study_dir = args.study_dir.resolve()
        args.study_dir.mkdir(mode=0o700)
    if args.verify:
        path, public, head = args.verify
        verify_report(json.loads(Path(path).read_bytes()), public, head)
        print("Verified drill transcript")
    else:
        with tempfile.TemporaryDirectory(prefix="inpinity-drill-") as directory:
            result = json.dumps(drill(Path(directory).resolve(), args.study_dir), indent=2)
            if args.report:
                with args.report.open("x", encoding="utf-8") as output:
                    print(result, file=output)
            print(result)
