"""Four disposable signing nodes on loopback. Never accepts an operator home."""
import base64
import burst_drill
from hashlib import sha256
from contextlib import ExitStack
import json
import os
from pathlib import Path
import re
import secrets
import socket
import subprocess as sp
import sys
import tempfile
import time
import tomllib

from block_evidence import ROOT, block_record, hash32, number, require, rpc_client
from node_restore import CHAIN, configure, history, startup_error
from state_compare import compare_records
from validator_window import address, members, votes, summarize
import validator_release_evidence as release_evidence
from block_evidence import digest


def free_ports():
    with ExitStack() as stack:
        ports = []
        for _ in range(8):
            sock = stack.enter_context(socket.socket())
            sock.bind(("127.0.0.1", 0))
            ports.append(sock.getsockname()[1])
        return ports


def stop(proc):
    if proc.poll() is None:
        proc.terminate()
        try:
            proc.wait(timeout=20)
        except sp.TimeoutExpired:
            proc.kill()
            proc.wait()
            raise


def ready(nodes, network, minimum):
    deadline = time.monotonic() + 150
    while time.monotonic() < deadline:
        statuses = []
        for home, proc, log, rpc in nodes:
            if proc.poll() is not None:
                raise startup_error(home, proc.returncode, log, "Validator stopped")
            try:
                status = rpc("status")
            except OSError:
                continue
            require(status["node_info"]["network"] == network, "Wrong network")
            sync = status["sync_info"]
            if sync["catching_up"] is False and number(sync["latest_block_height"]) >= minimum:
                statuses.append(status)
        if len(statuses) == len(nodes):
            return statuses
        time.sleep(0.25)
    raise ValueError(f"Validator sync timeout at {minimum}")


def identities(statuses, weights):
    powers = {address(s["validator_info"]["address"]): number(s["validator_info"]["voting_power"])
              for s in statuses}
    require(len(statuses) == len(powers) == len({s["node_info"]["id"] for s in statuses}) == 4
            and list(powers.values()) == list(weights),
            "Expected four distinct validators with configured power")
    return powers


def participation(rpc, powers, start, end):
    counts = dict.fromkeys(powers, 0)
    for height in range(start, end+1):
        ordered = members(rpc, height)
        require(ordered == powers, "Validator set changed")
        record = rpc("commit", height=height)
        commit = record["signed_header"]["commit"]
        require(record["canonical"] is True and number(commit["height"]) == height, "Wrong commit")
        for key, vote in votes(ordered, commit["signatures"]).items():
            counts[key] += int(vote == "commit")
    return counts


def observe_halt(pair, network):
    """Allow in-flight commits to settle, then sample all surviving RPCs for six seconds."""
    require(len(pair) in (2, 3), "Expected two or three survivors")

    def tip(node):
        status = node[-1]("status")
        require(status["node_info"]["network"] == network, "Wrong network")
        sync = status["sync_info"]
        return number(sync["latest_block_height"]), hash32(sync["latest_block_hash"])

    time.sleep(2)
    anchor = tip(pair[0])
    for sample in range(13):
        if sample:
            time.sleep(0.5)
        require([tip(node) for node in pair] == [anchor] * len(pair), "Unstable halt")
    return anchor


def drill(tmp, weighted=False):
    weights = (80, 80, 80, 120) if weighted else (100,)*4
    binary = tmp/"chaind"
    sp.run(["go", "build", "-mod=readonly", "-o", binary, "./cmd/chaind"], cwd=CHAIN, check=True)
    env = dict(PATH=os.environ["PATH"], HOME=str(tmp), TMPDIR=str(tmp), GOMAXPROCS="2")
    network = "inpinity-four-" + secrets.token_hex(6)
    ports = free_ports()
    homes = [tmp/"nodes"/f"validator{i}" for i in range(4)]
    with ExitStack() as stack:
        private = stack.enter_context(tempfile.TemporaryFile(dir=tmp))
        sp.run([binary, "multi-node", "--v", "4", "--chain-id", network, "--output-dir", tmp/"nodes",
                "--validators-stake-amount", ",".join(str(w*10**6) for w in weights),
                "--starting-ip-address", "127.0.0.1", "--home", tmp/"bootstrap",
                "--list-ports", ",".join(map(str, ports[:4]))],
               env=env, cwd=tmp, stdout=private, stderr=private, check=True, timeout=90)
        if weighted:
            wallet = burst_drill.prepare(binary, homes[0], env, private)
        genesis = "config/genesis.json"
        draft = tmp/"production.json"
        sp.run([sys.executable, "-B", CHAIN.parent/"scripts/build_production_genesis.py",
                "--input", homes[0]/genesis, "--output", draft], check=True, stdout=private)
        raw = draft.read_bytes()
        doc = json.loads(raw)
        require(doc["chain_id"] == network and
                base64.b64decode(doc["app_state"]["pyramid"]["genesis_slot_root"]).hex() == ROOT,
                "Unexpected Genesis")
        config = tomllib.loads((homes[0]/"config/config.toml").read_text())
        ids = [p.split("@")[0] for p in config["p2p"]["persistent_peers"].split(",")]
        require(len(ids) == len(set(ids)) == 4 and all(re.fullmatch("[0-9a-f]{40}", i) for i in ids),
                "Missing local peer IDs")
        for home in homes:
            (home/genesis).write_bytes(raw)
            configure(home)
            path = home/"config/config.toml"
            text, n = re.subn(r"(?m)^prometheus\s*=.*$", "prometheus = false", path.read_text())
            require(n == 1 and tomllib.loads(text)["p2p"]["allow_duplicate_ip"], "Unsafe drill config")
            path.write_text(text)

        def start(i):
            home = homes[i]
            log = stack.enter_context(tempfile.TemporaryFile(dir=tmp))
            peers = ",".join(f"{key}@127.0.0.1:{ports[j+4]}" for j, key in enumerate(ids) if j != i)
            proc = sp.Popen([binary, "start", "--home", home, "--minimum-gas-prices", "0stake",
                             "--grpc.enable=false", "--api.enable=false",
                             "--rpc.laddr", f"tcp://127.0.0.1:{ports[i]}",
                             "--p2p.laddr", f"tcp://127.0.0.1:{ports[i+4]}",
                             "--p2p.persistent_peers", peers], env=env, cwd=home, stdout=log, stderr=log)
            stack.callback(stop, proc)
            return home, proc, log, rpc_client(ports[i])

        nodes = [start(i) for i in range(4)]
        statuses = ready(nodes, network, 15)
        powers = identities(statuses, weights)
        require([s["node_info"]["id"] for s in statuses] == ids, "Peer identity mismatch")
        identity=release_evidence.identity(network,release_evidence.fingerprint(binary,raw),statuses,ids,weights)
        identity_pin=digest(identity)
        outage_quorum=release_evidence.quorum(identity,[3])
        require(outage_quorum["quorum_possible"]== (not weighted),"outage quorum mismatch")
        offline = address(statuses[3]["validator_info"]["address"])
        primary = nodes[0][-1]
        print("Four signing validators ready", flush=True)
        stop(nodes[3][1])
        first = number(primary("status")["sync_info"]["latest_block_height"]) + 2
        if weighted:
            require(3 * (sum(weights)-powers[offline]) == 2 * sum(weights), "Expected exactly 2/3")
            halted, anchor = observe_halt(nodes[:3], network)
            require(halted >= first-2, "Height regression")
            sent = burst_drill.submit(wallet, network, ports[0], primary)
            require(number(primary("status")["sync_info"]["latest_block_height"]) == halted,
                    "Unexpected progress without quorum")
            evidence = dict(surviving_power=sum(weights[:3]), total_power=sum(weights))
        else:
            require(not release_evidence.quorum(identity,[2,3])["quorum_possible"],"two survivors must lack quorum")
            ready(nodes[:3], network, first+5)
            outage = participation(primary, powers, first, first+4)
            require(outage[offline] == 0 and sum(outage.values()) == 15, "Expected 3/4 during outage")
            stop(nodes[2][1])
            halted, anchor = observe_halt(nodes[:2], network)
            require(halted >= first+5, "Height regression")
            nodes[2] = start(2)
            ready(nodes[:3], network, halted+6)
            resumed = participation(primary, powers, halted+2, halted+5)
            require(resumed[offline] == 0 and sum(resumed.values()) == 12,
                    "Expected three signers after quorum restoration")
            evidence = dict(outage_heights=[first, first+4], outage_votes=sorted(outage.values()),
                            restored_votes=sorted(resumed.values()))
        restart = time.monotonic_ns()
        nodes[3] = start(3)
        if weighted:
            drained, timing = burst_drill.observe(primary, halted, sent, restart)
            ready(nodes, network, drained+1)
            rows = history(primary, network, drained, halted+1)
            evidence["burst"] = dict(timing, **burst_drill.verify_window(
                tmp, nodes, network, sha256(raw).hexdigest(), rows, sent))
            for count in (100, 250):
                result = burst_drill.live_load(tmp, nodes, wallet, network, ports[0],
                                               sha256(raw).hexdigest(), count, history, ready)
                print("PASS live load", json.dumps(result, sort_keys=True), flush=True)
        statuses = ready(nodes, network, max(102, halted+10))
        require(identities(statuses, weights) == powers and statuses[3]["node_info"]["id"] == ids[3],
                "Changed identity after restart")
        require(all((home/genesis).read_bytes()==raw for home in homes),"Genesis bytes changed")
        require(release_evidence.identity(network,release_evidence.fingerprint(binary,raw),statuses,ids,weights)==identity,
                "release or validator identity changed")
        last = max(number(s["sync_info"]["latest_block_height"]) for s in statuses)+15
        ready(nodes, network, last+1)
        counts = participation(primary, powers, last-14, last)
        require(min(counts.values()) > 0, "Not all validators resumed voting")
        baseline = history(primary, network, last, last-99)
        checks = []
        for _, _, _, rpc in nodes:
            require(block_record(rpc, halted, network=network)["block_hash"] == anchor,
                    "Halt block changed after recovery")
            checks.append(compare_records(baseline, history(rpc, network, last, last-99)))
            info = rpc("abci_info")["response"]
            height = number(info["last_block_height"])
            ready(nodes[:1], network, height+2)
            require(base64.b64decode(info["last_block_app_hash"], validate=True).hex() ==
                    block_record(primary, height+1, network=network)["prior_app_hash"], "ABCI mismatch")
        # Authenticate the historical halt anchor and a later resumed commit
        # using the existing CometBFT signature verifier against supplied sets.
        # This is not a light-client trust root.
        from recovery_checkpoint import capture,verify_headers
        signed_checks=[]
        from production_readiness import outage_matrix
        matrix=outage_matrix(weights)
        single_offline=next(x for x in matrix["scenarios"] if x["offline"]==[3])
        require(single_offline["quorum_possible"]== (not weighted),"outage study differs from configured drill")
        for h in (halted,last-1):
            proof=capture(primary,network,[block_record(primary,h,network=network)])
            verified=verify_headers(proof)
            require(verified["height"]==h and verified["total_power"]==sum(weights)
                    and 3*verified["signed_power"]>2*verified["total_power"],"signature quorum check failed")
            signed_checks.append({k:verified[k] for k in ("height","block","app_hash_after_h","signed_power","total_power")})
        require(signed_checks[0]["block"]==anchor,"signed halt anchor differs")
        verifier=tmp/"checkpointverify"
        sp.run(["go","build","-mod=readonly","-o",verifier,"./cmd/checkpointverify"],cwd=CHAIN,check=True,timeout=120)
        def verify_local(proof):
            from recovery_checkpoint import canonical,MAX_EVIDENCE
            payload=canonical(proof);require(len(payload)<=MAX_EVIDENCE,"peer proof too large")
            return json.loads(sp.check_output([verifier],input=payload,timeout=30))
        anchors={c["height"]:c["block"] for c in signed_checks}
        ready(nodes,network,max(anchors)+2)
        peer_reports=[release_evidence.verify_peer(node[-1],identity,i,h,block,verify_local)
                      for h,block in anchors.items() for i,node in enumerate(nodes)]
        agreement=release_evidence.agreement(identity,identity_pin,peer_reports,anchors)
        print("PASS four RPC signed checkpoint agreement",agreement["report_sha256"],flush=True)
        print("PASS cryptographic halt/resume commits",json.dumps(signed_checks),flush=True)
        return dict(network=network, validators=4, weights=weights, concentration=summarize(powers), signed_checks=signed_checks, **evidence,
                    halted_height=halted, halt_hash=anchor,
                    resumed_votes=sorted(counts.values()), compared=checks[0], abci_checks=len(checks),
                    release_identity=identity, release_identity_sha256=identity_pin,
                    outage_quorum=outage_quorum, peer_agreement=agreement)


if __name__ == "__main__":
    for weighted in (False, True):
        with tempfile.TemporaryDirectory(prefix="inpinity-four-") as directory:
            print(json.dumps(drill(Path(directory).resolve(), weighted), sort_keys=True), flush=True)
