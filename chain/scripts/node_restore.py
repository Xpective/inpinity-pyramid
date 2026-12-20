"""Disposable single-validator cold restore. Never takes a home or key argument."""
import base64
import hashlib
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


def configure(home):
    config = home / "config/config.toml"
    data = config.read_text()
    for key, value in (("timeout_commit", '"150ms"'), ("pex", "false"),
                       ("persistent_peers", '""'), ("seeds", '""')):
        data, n = re.subn(r"(?m)^" + key + r"\s*=.*$", key + " = " + value, data)
        require(n == 1, "Missing or ambiguous config: " + key)
    config.write_text(data)


def history(rpc, network, last):
    rows = []
    for height in range(2, last + 1):
        row = block_record(rpc, height, network=network)
        if rows:
            require(row["previous_block_hash"] == rows[-1]["block_hash"], "Broken link")
        rows.append(row)
    return rows


def compare(before, after):
    require(len(before) == 100 and len(after) >= 110, "Insufficient history")
    require(before == after[:100], "Historical block or AppHash differs")
    require(after[100]["previous_block_hash"] == before[-1]["block_hash"], "Broken extension")


def observe(binary, home, env, network, last, log):
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        port = sock.getsockname()[1]
    rpc = rpc_client(port)
    args = [binary, "start", "--home", home, "--rpc.laddr", f"tcp://127.0.0.1:{port}",
            "--p2p.laddr", "tcp://127.0.0.1:0", "--grpc.enable=false", "--api.enable=false",
            "--minimum-gas-prices", "0stake"]
    proc = sp.Popen(args, env=env, cwd=home, stdout=log, stderr=log)
    try:
        deadline = time.monotonic() + 150
        while True:
            require(proc.poll() is None, "Node exited early")
            require(time.monotonic() < deadline, "Node timeout")
            time.sleep(0.25)
            try:
                status = rpc("status")
            except OSError:
                continue
            require(status["node_info"]["network"] == network, "Unexpected RPC chain")
            sync = status["sync_info"]
            if sync["catching_up"] is False and number(sync["latest_block_height"]) > last:
                break
        identity = (status["node_info"]["id"], status["validator_info"]["address"])
        require(all(identity) and number(status["validator_info"]["voting_power"]) > 0,
                "Validator unavailable")
        rows = history(rpc, network, last)
        require(proc.poll() is None, "Unexpected shutdown")
        return identity, rows
    finally:
        if proc.poll() is None:
            proc.send_signal(signal.SIGTERM)
            try:
                proc.wait(timeout=30)
            except sp.TimeoutExpired:
                proc.kill()
                proc.wait()
                raise
            require(proc.returncode == 0, "Unclean shutdown")


def drill(tmp):
    binary = tmp / "chaind"
    sp.run(["go", "build", "-mod=readonly", "-o", binary, "./cmd/chaind"],
           cwd=CHAIN, check=True, env=dict(os.environ, GOMAXPROCS="2"))
    env = {"HOME": str(tmp), "PATH": os.environ["PATH"], "TMPDIR": str(tmp)}
    network = "inpinity-drill-" + secrets.token_hex(6)
    source, image, target = (tmp / name for name in ("source", "image", "restored"))
    genesis = Path("config/genesis.json")
    with (tmp / "private.log").open("wb") as log:
        def cli(*args):
            sp.run([binary, *args, "--home", source], env=env, cwd=tmp, check=True,
                   stdout=log, stderr=log, timeout=60)

        cli("init", "drill", "--chain-id", network)
        key = ["--keyring-backend", "test"]
        cli("keys", "add", "drill", *key)
        cli("genesis", "add-genesis-account", "drill", "100000000stake", *key)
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
        configure(source)
        print("Starting disposable node", network, flush=True)
        identity, before = observe(binary, source, env, network, 101, log)
        signed = number(json.loads((source / "data/priv_validator_state.json").read_bytes())["height"])
        require(signed >= 102, "Signing state behind observed tip")
        expected = inventory(source)
        shutil.copytree(source, image)
        require(inventory(image) == expected, "Backup differs")
        shutil.rmtree(source)
        restore(image, target, expected)
        shutil.rmtree(image)
        print("Cold image verified, restarting at signing height", signed, flush=True)
        restored, after = observe(binary, target, env, network, signed + 10, log)
        require(restored == identity, "Node or validator changed")
        compare(before, after)
        return {"network": network, "matched_blocks": 100, "matched_heights": [2, 101],
                "history_sha256": digest(before), "signed_before": signed,
                "verified_through": after[-1]["height"], "pyramid_root": ROOT}


if __name__ == "__main__":
    with tempfile.TemporaryDirectory(prefix="inpinity-drill-") as directory:
        print(json.dumps(drill(Path(directory).resolve()), indent=2))
