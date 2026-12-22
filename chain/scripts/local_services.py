"""Manage this user's existing INPinity local test node and Explorer only."""
from __future__ import annotations

import argparse
import base64
import fcntl
import http.client
import json
import os
from pathlib import Path
import re
import signal
import socket
import subprocess
import sys
import time

CHAIN = Path(__file__).resolve().parents[1]
HOME = Path.home() / "inpinity-genesis-validation-1"
RUN = Path.home() / ".inpinity-local"
BINARY = RUN / "bin" / "chaind"
NETWORK = "inpinity-pyramid-1"
ROOT = "ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"
HOST = "127.0.0.1"
PORTS = {"testchain": (26657, 26656, 1317, 9090), "explorer": (8001,)}
def explorer_url():
    return f"http://{HOST}:{PORTS['explorer'][0]}/explorer/"



def require(ok, message):
    if not ok:
        raise RuntimeError(message)


def validate_home():
    # Never initialize a missing validator, reset a signing state or read key contents.
    for rel in ("config/genesis.json", "config/config.toml", "config/app.toml",
                "config/priv_validator_key.json", "config/node_key.json",
                "data/priv_validator_state.json"):
        path = HOME / rel
        require(path.is_file() and path.stat().st_size, f"Fehlt oder leer: {path}")
    for db in ("blockstore.db", "state.db", "application.db"):
        path = HOME / "data" / db
        require(path.is_dir() and any(path.iterdir()), f"Bestehende Datenbank fehlt: {path}")
    genesis = json.loads((HOME / "config/genesis.json").read_text())
    require(genesis["chain_id"] == NETWORK, "Falsche Chain-ID.")
    p = genesis["app_state"]["pyramid"]
    require(int(p["genesis_complete_rows"]) == 1000 and int(p["genesis_slot_count"]) == 1000000
            and base64.b64decode(p["genesis_slot_root"], validate=True).hex() == ROOT,
            "Genesis stimmt nicht mit dem lokalen Millionenprofil überein.")
    state = json.loads((HOME / "data/priv_validator_state.json").read_text())
    require(int(state["height"]) > 0, "Kein fortgeschrittener Validatorzustand.")
    config = (HOME / "config/config.toml").read_text()
    for key in ("seeds", "persistent_peers", "priv_validator_laddr"):
        match = re.search(r'(?m)^\s*' + key + r'\s*=\s*"([^"]*)"', config)
        require(not match or not match[1].strip(), f"Abweichende Netzkonfiguration: {key}")


def build():
    # Always compile the current source on a stopped-node start. Go's build
    # cache already avoids redundant compilation. Never replace a live binary.
    BINARY.parent.mkdir(exist_ok=True)
    temp = BINARY.with_name(f"chaind.build-{os.getpid()}")
    print("Aktueller lokaler Build mit Go …", flush=True)
    try:
        subprocess.run(["go", "build", "-mod=readonly", "-o", str(temp), "./cmd/chaind"],
                       cwd=CHAIN, check=True)
        temp.replace(BINARY)
    finally:
        temp.unlink(missing_ok=True)


def command(service, visual=False):
    if service == "testchain":
        rpc, p2p, api, grpc = PORTS[service]
        return [str(BINARY), "start", "--home", str(HOME),
                "--rpc.laddr", f"tcp://{HOST}:{rpc}", "--api.enable=true",
                "--api.address", f"tcp://{HOST}:{api}", "--grpc.address", f"{HOST}:{grpc}",
                "--p2p.laddr", f"tcp://{HOST}:{p2p}"]
    venv = Path.home() / ".inpinity-ai/venv/bin/python"
    return [str(venv) if venv.is_file() else sys.executable, "-B",
            str(CHAIN / "explorer/server.py"), "--port", str(PORTS[service][0]), "--enable-word-coach",
            "--enable-research-review", "--enable-answer-inbox"] + (["--enable-visual-memory"] if visual else [])


def service_suffixes(service):
    # Recognize the original managed command and the explicit visual opt-in.
    # Do not broaden identity matching to arbitrary server flags.
    modes = (False, True) if service == "explorer" else (False,)
    return [" ".join(args if service == "testchain" else args[1:])
            for args in (command(service, visual) for visual in modes)]


def identity(pid, service):
    # Birth time and command guard against a stale PID after shutdown or reboot.
    require(type(pid) is int and pid > 1, "Ungültige PID.")
    result = subprocess.run(["ps", "-ww", "-p", str(pid), "-o", "uid=", "-o", "lstart=",
                             "-o", "command="], capture_output=True, text=True,
                            env=dict(os.environ, LC_ALL="C"))
    if result.returncode == 1 and not result.stdout.strip():
        return None
    result.check_returncode()
    line = result.stdout.strip()
    if not line or line.split()[0] != str(os.getuid()) or not any(line.endswith(" " + suffix) for suffix in service_suffixes(service)):
        return None
    return line


def same_identity(current, recorded, service):
    # ps can change the interpreter spelling after exec, or pad fields
    # differently. Both observations must still match the exact service
    # arguments, UID and process birth time. Old records remain readable.
    if not isinstance(current, str) or not isinstance(recorded, str):
        return False
    if not any(all(line.endswith(" " + suffix) for line in (current, recorded))
               for suffix in service_suffixes(service)):
        return False
    a, b = current.split(maxsplit=6), recorded.split(maxsplit=6)
    return (len(a) == len(b) == 7 and a[:6] == b[:6]
            and a[0] == str(os.getuid()))


def record(service):
    path = RUN / (service + ".json")
    if not path.exists():
        return None
    data = json.loads(path.read_text())
    if same_identity(identity(data["pid"], service), data["identity"], service):
        return data
    print(f"{service}: veralteter Prozesseintrag, kein Signal gesendet.")
    return None


def listeners(port):
    result = subprocess.run(["lsof", "-nP", "-t", f"-iTCP:{port}", "-sTCP:LISTEN"],
                            capture_output=True, text=True)
    require(result.returncode == 0 or (result.returncode == 1 and not result.stderr),
            f"lsof konnte Port {port} nicht prüfen.")
    return {int(i) for i in result.stdout.split()}


def probe(service, visual=False):
    port = PORTS[service][0]
    conn = http.client.HTTPConnection(HOST, port, timeout=1)
    try:
        route = "/status" if service == "testchain" else "/api/v1/ai/studio"
        conn.request("GET", route, headers={"X-Inpinity-AI": "1"})
        response = conn.getresponse()
        if response.status != 200:
            return None
        obj = json.loads(response.read(1024 * 1024))
        if service == "explorer":
            if not all(obj[k] is True for k in ("coach", "research", "inbox")) or (visual and obj.get("visual") is not True):
                return None
            return explorer_url() + (" · Bildgedächtnis aktiv" if obj.get("visual") is True else " · Bildgedächtnis aus")
        node = obj["result"]
        require(node["node_info"]["network"] == NETWORK, "Unerwartetes RPC-Netzwerk.")
        sync = node["sync_info"]
        return (f"{NETWORK} · Höhe {int(sync['latest_block_height'])} · "
                f"Synchronisiert: {sync['catching_up'] is False}")
    except (OSError, http.client.HTTPException, ValueError, TypeError, KeyError):
        return None
    finally:
        conn.close()


def status(service):
    data = record(service)
    owners = listeners(PORTS[service][0])
    if not data:
        if owners:
            print(f"{service}: Port anderweitig belegt, PID {sorted(owners)}")
        else:
            print(f"{service}: gestoppt (kein verwalteter Prozess, Port frei)")
        return
    pid = data["pid"]
    detail = probe(service) if owners == {pid} else None
    print(f"{service}: PID {pid} · {detail or 'Dienst noch nicht bereit oder Port abweichend'}")


def ensure_free(service):
    if service == "testchain":
        processes = subprocess.check_output(["ps", "-axww", "-o", "command="], text=True)
        require(not any(re.search(r'(?:^|/)chaind\s+start(?:\s|$)', line.strip()) and
                        str(HOME) in line for line in processes.splitlines()),
                "Ein chaind-Prozess nutzt bereits dieses Home.")
    for port in PORTS[service]:
        require(not listeners(port), f"Port {port} bereits belegt.")
        with socket.socket() as sock:
            sock.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
            try:
                sock.bind((HOST, port))
            except OSError as exc:
                raise RuntimeError(f"Port {port} nicht verfügbar: {exc}") from exc


def start(service, visual=False):
    existing = record(service)
    if existing:
        if service == "explorer" and visual:
            require(existing["identity"].endswith(" --enable-visual-memory"),
                    "Explorer läuft ohne Bildgedächtnis. Zuerst stop_explorer.sh, dann start_explorer.sh --enable-visual-memory.")
        status(service)
        return
    ensure_free(service)
    if service == "testchain":
        validate_home()
        build()
        ensure_free(service)
    log = RUN / (service + ".log")
    print(f"{service} · Log: {log}", flush=True)
    with log.open("ab") as output:
        child = subprocess.Popen(command(service, visual), cwd=CHAIN, start_new_session=True,
                                 stdin=subprocess.DEVNULL, stdout=output, stderr=output)
    path = RUN / (service + ".json")
    try:
        for _ in range(50):
            signature = identity(child.pid, service)
            if signature or child.poll() is not None:
                break
            time.sleep(.1)
        require(signature, f"Prozessidentität nicht bestätigt. Siehe {log}")
        temp = path.with_suffix(".tmp")
        temp.write_text(json.dumps({"pid": child.pid, "identity": signature}))
        temp.replace(path)
    except BaseException:
        if child.poll() is None:
            child.send_signal(signal.SIGINT)
        raise
    deadline = time.monotonic() + 120
    while time.monotonic() < deadline:
        if child.poll() is not None:
            path.unlink(missing_ok=True)
            raise RuntimeError(f"Start fehlgeschlagen. Siehe {log}")
        info = probe(service, visual)
        if info and listeners(PORTS[service][0]) == {child.pid}:
            settled = identity(child.pid, service)
            require(same_identity(settled, signature, service),
                    f"Prozessidentität nach Start abweichend. Siehe {log}")
            temp = path.with_suffix(".tmp")
            temp.write_text(json.dumps({"pid": child.pid, "identity": settled}))
            temp.replace(path)
            print(f"{service}: PID {child.pid} · {info}")
            return
        time.sleep(.5)
    raise RuntimeError(f"PID {child.pid} noch nicht bereit. Status und Log prüfen: {log}")


def stop(service):
    data = record(service)
    port = PORTS[service][0]
    owners = listeners(port)
    if not data:
        require(not owners, f"Port {port} ist nicht verwaltet. Kein Signal gesendet.")
        print(f"{service}: bereits gestoppt.")
        return
    pid = data["pid"]
    require(not owners or owners == {pid}, "Abweichender Portinhaber. Kein Signal gesendet.")
    require(same_identity(identity(pid, service), data["identity"], service), "Prozess hat gewechselt.")
    os.kill(pid, signal.SIGINT)
    for _ in range(120):
        time.sleep(.25)
        if not same_identity(identity(pid, service), data["identity"], service):
            require(not listeners(port), f"Port {port} weiterhin belegt.")
            (RUN / (service + ".json")).unlink(missing_ok=True)
            print(f"{service}: beendet · Port {port} frei.")
            return
    raise RuntimeError(f"PID {pid} nach 30 Sekunden noch aktiv. Kein erzwungener Abbruch.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=["start_testchain", "stop_testchain", "status_testchain",
                                           "start_explorer", "stop_explorer"])
    parser.add_argument("--enable-visual-memory", action="store_true",
                        help="explicit local opt-in: persist image descriptors and reviewed notes, not original image files")
    args = parser.parse_args()
    action, service = args.action.split("_")
    if args.enable_visual_memory and args.action != "start_explorer":
        parser.error("--enable-visual-memory requires start_explorer")
    os.umask(0o077)
    RUN.mkdir(mode=0o700, exist_ok=True)
    require(not RUN.is_symlink() and RUN.stat().st_uid == os.getuid()
            and RUN.stat().st_mode & 0o077 == 0, f"Privates Verzeichnis erforderlich: {RUN}")
    with (RUN / "services.lock").open("a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        if action == "status":
            print(f"Lokales Testprofil · {HOME}")
            for name in PORTS:
                status(name)
        elif action == "start":
            start(service, args.enable_visual_memory)
        else:
            stop(service)


if __name__ == "__main__":
    try:
        main()
    except KeyboardInterrupt:
        sys.exit("Prüfung unterbrochen. Prozessstatus mit status_testchain.sh prüfen.")
    except BlockingIOError:
        sys.exit("Ein anderer Verwaltungsvorgang läuft.")
    except (RuntimeError, OSError, subprocess.SubprocessError, KeyError, TypeError, ValueError) as err:
        sys.exit(f"Abbruch: {err}")
