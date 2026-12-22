"""Integration checks with a temporary HOME, a fake RPC and the real Explorer."""
import base64
from contextlib import ExitStack
import json
import os
from pathlib import Path
import socket
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

import local_services as svc


class LocalServicesTest(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name) / "Test Home"
        self.run_dir = self.root / ".inpinity-local"
        self.run_dir.mkdir(parents=True, mode=0o700)
        self.home = self.root / "inpinity-genesis-validation-1"
        self.env = dict(os.environ, HOME=str(self.root))
        self.env["PATH"] = str(Path(sys.executable).parent) + os.pathsep + os.environ["PATH"]
        # Reserve distinct ephemeral ports together, never the live service ports.
        # Release before child startup; a subsequent bind race fails closed.
        with ExitStack() as stack:
            ports = []
            while len(ports) < 5:
                sock = stack.enter_context(socket.socket())
                sock.bind(("127.0.0.1", 0))
                port = sock.getsockname()[1]
                if port not in {p for group in svc.PORTS.values() for p in group}:
                    ports.append(port)
        self.ports = {"testchain": ports[:4], "explorer": ports[4:]}
        self.explorer_port = ports[4]

    def invoke(self, action, success=True, extra=()):
        # Override ports only inside this test subprocess. Production shell
        # wrappers and their fixed ports remain unchanged.
        harness = (
            "import json,sys; import local_services as svc; "
            "svc.PORTS=json.loads(sys.argv.pop(1)); "
            "svc.build=lambda: None; svc.main()"
        )
        result = subprocess.run([sys.executable, "-B", "-c", harness,
                                 json.dumps(self.ports), action, *extra],
                                cwd=Path(__file__).resolve().parent,
                                env=self.env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                                text=True, timeout=20)
        if (result.returncode == 0) != success:
            diagnostics = []
            for service in ("explorer", "testchain"):
                state = self.run_dir / (service + ".json")
                if state.exists():
                    saved = json.loads(state.read_text())
                    observed = subprocess.run(
                        ["ps", "-ww", "-p", str(saved["pid"]), "-o", "uid=", "-o", "lstart=", "-o", "command="],
                        env=dict(self.env, LC_ALL="C"), capture_output=True, text=True)
                    diagnostics.append(f"{service}: saved={saved!r}; observed={observed.stdout!r}")
            self.fail(result.stdout + "\n" + "\n".join(diagnostics))
        return result.stdout

    def fixture(self):
        for path in ["config/app.toml", "config/config.toml", "config/priv_validator_key.json",
                     "config/node_key.json", "data/blockstore.db/test", "data/state.db/test",
                     "data/application.db/test"]:
            item = self.home / path
            item.parent.mkdir(parents=True, exist_ok=True)
            item.write_text("# fake")
        (self.home / "data/priv_validator_state.json").write_text('{"height":"9250"}')
        pyramid = dict(genesis_slot_root=base64.b64encode(bytes.fromhex(svc.ROOT)).decode(),
                       genesis_complete_rows="1000", genesis_slot_count="1000000")
        genesis = dict(chain_id=svc.NETWORK, app_state=dict(pyramid=pyramid))
        (self.home / "config/genesis.json").write_text(json.dumps(genesis))
        fake = self.run_dir / "bin/chaind"
        fake.parent.mkdir()
        fake.write_text("""#!/usr/bin/env python3
from http.server import BaseHTTPRequestHandler, HTTPServer
import sys
class Status(BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b'{"result":{"node_info":{"network":"inpinity-pyramid-1"},"sync_info":{"latest_block_height":"9251","catching_up":false}}}')
try:
    address = sys.argv[sys.argv.index("--rpc.laddr") + 1]
    HTTPServer(("127.0.0.1", int(address.rsplit(":", 1)[1])), Status).serve_forever()
except KeyboardInterrupt:
    pass
""")
        fake.chmod(0o700)

    def test_build_replaces_existing_binary_only_on_success(self):
        target = self.run_dir / "bin/chaind"
        target.parent.mkdir()
        target.write_bytes(b"old")
        target.chmod(0o700)

        def compile_new(args, **kwargs):
            self.assertEqual(args[:3], ["go", "build", "-mod=readonly"])
            self.assertTrue(kwargs["check"])
            path = Path(args[args.index("-o") + 1])
            path.write_bytes(b"new")
            path.chmod(0o700)

        with patch.object(svc, "BINARY", target):
            with patch.object(svc.subprocess, "run", side_effect=compile_new) as run:
                svc.build()
                self.assertEqual(run.call_count, 1)
            self.assertEqual(target.read_bytes(), b"new")
            with patch.object(svc.subprocess, "run",
                              side_effect=subprocess.CalledProcessError(1, ["go"])):
                with self.assertRaises(subprocess.CalledProcessError):
                    svc.build()
            self.assertEqual(target.read_bytes(), b"new")
            self.assertEqual(list(target.parent.iterdir()), [target])

    def test_missing_and_wrong_home(self):
        self.assertIn("Fehlt", self.invoke("start_testchain", False))
        self.assertFalse(self.home.exists())
        self.fixture()
        genesis = self.home / "config/genesis.json"
        original = genesis.read_text()
        genesis.write_text(original.replace(svc.NETWORK, "wrong"))
        self.assertIn("Chain-ID", self.invoke("start_testchain", False))
        genesis.write_text(original.replace("1000000", "4"))
        self.assertIn("Millionenprofil", self.invoke("start_testchain", False))
        genesis.write_text(original)
        (self.home / "data/priv_validator_state.json").write_text('{"height":"0"}')
        self.assertIn("Validatorzustand", self.invoke("start_testchain", False))

    def test_busy_port(self):
        with socket.socket() as sock:
            sock.bind(("127.0.0.1", self.explorer_port))
            sock.listen()
            self.assertIn("bereits belegt", self.invoke("start_explorer", False))
            self.assertIn("Kein Signal", self.invoke("stop_explorer", False))
            self.assertEqual(sock.getsockname()[1], self.explorer_port)

    def test_unknown_process(self):
        with subprocess.Popen(["sleep", "30"]) as other:
            try:
                (self.run_dir / "testchain.json").write_text(json.dumps(
                    {"pid": other.pid, "identity": "stale"}))
                self.assertIn("veraltet", self.invoke("stop_testchain"))
                self.assertIsNone(other.poll())
            finally:
                other.terminate()

    def test_identity_normalizes_interpreter_only(self):
        uid = str(os.getuid())
        args = " ".join(svc.command("explorer")[1:])
        before = f"{uid} Sun Dec 20 10:00:00 2026 /usr/bin/python3 {args}"
        after = f"{uid}  Sun Dec  20 10:00:00 2026 /opt/python3 {args}"
        self.assertTrue(svc.same_identity(after, before, "explorer"))
        self.assertFalse(svc.same_identity(after.replace("10:00:00", "10:00:01"),
                                           before, "explorer"))
        self.assertFalse(svc.same_identity(after + " --different", before, "explorer"))
        self.assertFalse(svc.same_identity(None, before, "explorer"))

    def test_visual_memory_explicit_opt_in(self):
        self.addCleanup(self.invoke, "stop_explorer")
        self.assertIn("Bildgedächtnis aus", self.invoke("start_explorer"))
        self.assertIn("Zuerst stop_explorer.sh", self.invoke("start_explorer", False,
                                                           ("--enable-visual-memory",)))
        self.invoke("stop_explorer")
        self.assertIn("Bildgedächtnis aktiv", self.invoke("start_explorer", True,
                                                        ("--enable-visual-memory",)))
        self.assertIn("Bildgedächtnis aktiv", self.invoke("status_testchain"))
        self.assertIn("beendet", self.invoke("stop_explorer"))
        self.assertIn("requires start_explorer", self.invoke("status_testchain", False,
                                                            ("--enable-visual-memory",)))

    def test_lifecycle(self):
        self.fixture()
        self.addCleanup(self.invoke, "stop_testchain")
        self.addCleanup(self.invoke, "stop_explorer")
        self.assertIn(str(self.explorer_port), self.invoke("start_explorer"))
        self.assertIn("9251", self.invoke("start_testchain"))
        for service in ("explorer", "testchain"):
            state = self.run_dir / (service + ".json")
            original = state.read_bytes()
            self.invoke("start_" + service)
            self.assertEqual(state.read_bytes(), original)
        status = self.invoke("status_testchain")
        self.assertIn("9251", status)
        self.assertIn(str(self.explorer_port), status)
        self.assertIn("beendet", self.invoke("stop_testchain"))
        self.assertIn("bereits gestoppt", self.invoke("stop_testchain"))
        self.assertIn(str(self.explorer_port), self.invoke("status_testchain"))
        self.assertIn("beendet", self.invoke("stop_explorer"))
        self.assertEqual(self.invoke("status_testchain").count("gestoppt"), 2)


if __name__ == "__main__":
    unittest.main()
