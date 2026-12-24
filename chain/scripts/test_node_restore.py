import base64
import copy
import gzip
import hashlib
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch
import json

import node_restore as drill
import test_block_evidence as fixtures


class RestoreTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.image = Path(temp.name) / "image"
        self.target = Path(temp.name) / "target"
        self.image.mkdir()
        (self.image / "config.json").write_bytes(b"{}")
        (self.image / "data").mkdir()
        self.state = self.image / "data/state"
        self.state.write_bytes(b"fixture")
        self.expected = drill.inventory(self.image)

    def test_roundtrip_and_existing_destination(self):
        drill.restore(self.image, self.target, self.expected)
        self.assertEqual(self.expected, drill.inventory(self.target))
        with self.assertRaises(FileExistsError):
            drill.restore(self.image, self.target, self.expected)

    def test_changed_missing_extra(self):
        for value in (b"drift", None, b"fixture"):
            if value is None:
                self.state.unlink()
            else:
                self.state.write_bytes(value)
            if value == b"fixture":
                (self.image / "extra").touch()
            with self.assertRaisesRegex(ValueError, "image differs"):
                drill.restore(self.image, self.target, self.expected)
            self.assertFalse(self.target.exists())

    def test_symlink(self):
        (self.image / "alias").symlink_to(self.state)
        with self.assertRaisesRegex(ValueError, "symlink"):
            drill.inventory(self.image)

    def test_isolated_config(self):
        (self.image / "config").mkdir()
        path = self.image / "config/config.toml"
        path.write_text('pprof_laddr = "localhost:6060"\npex = true\npersistent_peers = "peer"\n'
                        'seeds = "seed"\ntimeout_commit = "5s"\n')
        drill.configure(self.image)
        self.assertEqual(path.read_text(),
                         'pprof_laddr = ""\npex = false\npersistent_peers = ""\n'
                         'seeds = ""\ntimeout_commit = "150ms"\n')
        drill.configure(self.image)
        path.write_text(path.read_text() + 'pex = true\n')
        with self.assertRaisesRegex(ValueError, "ambiguous"):
            drill.configure(self.image)

    def test_explicit_knowledge_interval(self):
        (self.image / "config").mkdir()
        path = self.image / "config/config.toml"
        path.write_text('pprof_laddr = ""\npex = false\npersistent_peers = ""\n'
                        'seeds = ""\ntimeout_commit = "150ms"\n')
        drill.configure(self.image, commit_interval="1s")
        self.assertIn('timeout_commit = "1s"\n', path.read_text())
        previous = path.read_bytes()
        for invalid in ("0s", "2s", "1s\npex = true"):
            with self.assertRaisesRegex(ValueError, "unsupported disposable commit interval"):
                drill.configure(self.image, commit_interval=invalid)
            self.assertEqual(previous, path.read_bytes())
        drill.configure(self.image)
        self.assertIn('timeout_commit = "150ms"\n', path.read_text())

    def test_missing_profiler_setting(self):
        (self.image / "config").mkdir()
        path = self.image / "config/config.toml"
        original = 'timeout_commit = "5s"\npex = true\npersistent_peers = ""\nseeds = ""\n'
        path.write_text(original)
        with self.assertRaisesRegex(ValueError, "pprof_laddr"):
            drill.configure(self.image)
        self.assertEqual(path.read_text(), original)

    def test_exit_diagnostic(self):
        with tempfile.TemporaryFile() as log:
            log.write(b"private fixture\npprof HTTP server failed to listen: "
                      b"listen tcp 127.0.0.1:6060: bind: address already in use")
            failure = str(drill.startup_error(self.target, 1, log, "Node exited early"))
            for term in ("target", "exit=1", "localhost:6060", "address already in use", "pprof"):
                self.assertIn(term, failure)
            self.assertNotIn("private fixture", failure)

    def test_unknown_exit_does_not_dump_logs(self):
        with tempfile.TemporaryFile() as log:
            log.write(b"private fixture")
            failure = str(drill.startup_error(self.image, -9, log, "Node exited early"))
            self.assertIn("exit=-9", failure)
            self.assertIn("no known diagnostic", failure)
            self.assertNotIn("private fixture", failure)

    def test_history(self):
        node = fixtures.EvidenceTest()
        node.setUp()
        self.addCleanup(node.doCleanups)
        with self.assertRaisesRegex(ValueError, "Chain/height"):
            drill.history(node.rpc, "other", 101)
        before = drill.history(node.rpc, fixtures.e.NETWORK, 101)
        after = drill.history(node.rpc, fixtures.e.NETWORK, 111)
        drill.compare(before, after)
        with self.assertRaisesRegex(ValueError, "Insufficient"):
            drill.compare(before, after[:-1])
        for idx, key in ((0, "block_hash"), (99, "prior_app_hash"), (100, "previous_block_hash")):
            changed = copy.deepcopy(after)
            changed[idx][key] = "a" * 64
            with self.assertRaises(ValueError):
                drill.compare(before, changed)

    def pyramid(self, mtime, pi=b"1", size=1_000_000):
        data = {"schema_version": 1, "genesis_slot_root": "fixture"}
        for prefix, digit in (("pi", pi), ("phi", b"6")):
            raw = digit * size
            data[prefix + "_digits_gzip"] = base64.b64encode(gzip.compress(raw, mtime=mtime)).decode()
            data[prefix + "_digits_uncompressed_length"] = str(len(raw))
            data[prefix + "_digits_sha256"] = base64.b64encode(hashlib.sha256(raw).digest()).decode()
        return data

    def test_export_identity_and_height(self):
        pyramid = self.pyramid(1)
        doc = {"chain_id": "test", "initial_height": "111",
               "app_state": {"pyramid": self.pyramid(2, size=999999)}}
        self.assertNotEqual(doc["app_state"]["pyramid"], pyramid)
        self.assertEqual(drill.check_export(doc, "test", pyramid, 110), 111)
        for network, state, height in (("other", pyramid, 110), ("test", self.pyramid(2, b"2"), 110),
                                       ("test", pyramid, 111), ("test", dict(pyramid, schema_version=True), 110),
                                       ("test", dict(pyramid, genesis_slot_root="other"), 110)):
            with self.assertRaises(ValueError):
                drill.check_export(doc, network, state, height)

    def test_successor_export_signing_boundary(self):
        pyramid = self.pyramid(1)
        checkpoint = {"height": 110, "block_hash": "first"}
        later = {"height": 114, "block_hash": "later"}
        identity = ("node", "validator")
        key_state = self.image / "data/priv_validator_state.json"
        def run(heights, rows=None):
            heights = iter(heights)
            def cli(*args, home):
                self.assertEqual(home, self.image)
                initial, signed = next(heights)
                key_state.write_text(json.dumps({"height": str(signed)}))
                args[-1].write_text(json.dumps({"chain_id": "test", "initial_height": str(initial),
                    "app_state": {"pyramid": self.pyramid(2, size=999999)}}))
            with patch.object(drill, "observe", return_value=(identity, rows or [checkpoint, later])) as observe:
                result = drill.successor_export(self.image, None, {}, "test", self.image, cli,
                                                pyramid, identity, checkpoint)
                return result, observe.call_count
        result, calls = run([(111, 110)])
        self.assertEqual((result[1:], calls), ((110, 1), 0))
        result, calls = run([(111, 111), (115, 114)])
        self.assertEqual((result[1:], calls), ((114, 2), 1))
        with self.assertRaisesRegex(ValueError, "behind validator"):
            run([(111, 112)])
        with self.assertRaisesRegex(ValueError, "changed source"):
            run([(111, 111)], [{"height": 110, "block_hash": "changed"}, later])

    def test_archive_and_export_have_distinct_lengths(self):
        full = self.pyramid(1)
        exported = self.pyramid(2, size=999999)
        self.assertEqual(drill.canonical(full, archive=True), drill.canonical(exported))
        with self.assertRaises(ValueError):
            drill.canonical(full)
        with self.assertRaises(ValueError):
            drill.canonical(exported, archive=True)
        changed = b"1" * 999999 + b"2"
        full["pi_digits_gzip"] = base64.b64encode(gzip.compress(changed)).decode()
        with self.assertRaisesRegex(ValueError, "checksum"):
            drill.canonical(full, archive=True)

    def test_digit_corruption(self):
        pyramid = self.pyramid(1)
        for bad in (dict(pyramid, phi_digits_sha256=pyramid["pi_digits_sha256"]),
                    dict(pyramid, pi_digits_uncompressed_length="999999"),
                    self.pyramid(1, b"x")):
            with self.assertRaises(ValueError):
                drill.canonical(bad, archive=True)

    def peer_pair(self):
        node = fixtures.EvidenceTest()
        node.setUp()
        self.addCleanup(node.doCleanups)
        self.app = fixtures.h(-121)
        self.height = 120
        self.statuses = []

        def endpoint(name, power, tip):
            status = {"node_info": {"id": name, "network": fixtures.e.NETWORK},
                      "validator_info": {"address": name, "voting_power": power},
                      "sync_info": {"latest_block_height": tip, "catching_up": False}}
            self.statuses.append(status)

            def rpc(method, **params):
                if method == "status":
                    return status
                if method == "abci_info":
                    return {"response": {"last_block_height": str(self.height), "last_block_app_hash":
                                         base64.b64encode(bytes.fromhex(self.app)).decode()}}
                return node.rpc(method, **params)
            return rpc
        return endpoint("a", "100", 125), endpoint("b", "0", 120), fixtures.e.NETWORK

    def test_independent_application_and_window(self):
        pair = self.peer_pair()
        result = drill.compare_nodes(*pair, *self.statuses)
        self.assertEqual(result["header_heights"], [20, 119])
        self.assertEqual(result["state_heights"], [19, 118])
        self.assertEqual(result["follower_app_height"], 120)
        self.app = "00" * 32
        with self.assertRaisesRegex(ValueError, "application differs"):
            drill.compare_nodes(*pair, *self.statuses)

    def test_skip_genesis_header(self):
        pair = self.peer_pair()
        self.height = 101
        with self.assertRaisesRegex(ValueError, "Follower application behind"):
            drill.compare_nodes(*pair, *self.statuses)
        self.height = 102
        self.app = fixtures.h(-103)
        self.assertEqual(drill.compare_nodes(*pair, *self.statuses)["header_heights"], [2, 101])

    def test_peer_isolation(self):
        for field, key, value in (("node_info", "id", "a"),
                                  ("validator_info", "address", "a"),
                                  ("validator_info", "voting_power", "100"),
                                  ("sync_info", "catching_up", True)):
            pair = self.peer_pair()
            self.statuses[1][field][key] = value
            with self.assertRaises(ValueError):
                drill.compare_nodes(*pair, *self.statuses)

class BurstTest(unittest.TestCase):
    def test_nearest_rank(self):
        import burst_drill as burst
        self.assertEqual(burst.percentiles(list(range(40, 0, -1))),
                         dict(p50=20, p95=38, p99=40, p100=40))
        for bad in ([], [True], [-1]):
            with self.assertRaises(ValueError):
                burst.percentiles(bad)

    def test_duplicate_inclusion(self):
        import burst_drill as burst
        def rpc(method, **params):
            if method == "status":
                return dict(sync_info=dict(latest_block_height=6))
            return dict(block=dict(data=dict(txs=["YQ==", "YQ=="])))
        with self.assertRaisesRegex(ValueError, "duplicate"):
            burst.observe(rpc, 5, {hashlib.sha256(b"a").hexdigest(): None}, burst.monotonic_ns())

    def test_four_indices_and_gas_drift(self):
        import burst_drill as burst
        txs = [bytes([i]) for i in range(40)]
        sent = {hashlib.sha256(t).hexdigest(): (5 if i%2 else 0, 0, 1)
                for i, t in enumerate(txs)}
        block = dict(header=dict(height="2", chain_id="test", app_hash="ab"*32,
                                 data_hash=burst.archive.data_hash(txs).hex()),
                     data=dict(txs=[base64.b64encode(t).decode() for t in txs]))
        rows = [dict(height=2, block_hash="cc"*32, prior_app_hash="ab"*32)]
        def rpc(method, height, gas=3):
            if method == "block":
                return dict(block_id=dict(hash="cc"*32), block=block)
            return dict(height=height, txs_results=[dict(code=v[0], gas_used=gas) for v in sent.values()])

        def run(last):
            with tempfile.TemporaryDirectory() as tmp:
                return burst.verify_window(Path(tmp), [[rpc]]*3+[[last]], "test", "aa"*32, rows, sent)
        result = run(rpc)
        self.assertEqual((result["occupied"], result["gas_total"], result["failed"]), (3, 120, 20))
        with self.assertRaisesRegex(ValueError, "disagreement"):
            run(lambda method, height: rpc(method, height, gas=4))

    def test_quorum_concentration(self):
        from validator_window import summarize
        uniform = summarize(dict.fromkeys("abcd", 100))
        self.assertEqual((uniform["effective_count"], uniform["max_offline_power"]), ("4", 133))
        weighted = summarize(dict(zip("abcd", [80,80,80,120])))
        self.assertEqual((weighted["required_power"], weighted["max_offline_power"],
                          weighted["minimum_signers_by_power"]), (241,119,3))
        self.assertEqual(summarize({"a": 2, "b": 1})["minimum_signers_by_power"], 2)
        self.assertEqual(summarize({"a": 3, "b": 1})["minimum_signers_by_power"], 1)
        for bad in ({}, {"a": True}, {"a": 0}):
            with self.assertRaises(ValueError):
                summarize(bad)


class DrillTransactionBoundaryTest(unittest.TestCase):
    def test_waits_for_successor_and_actual_code(self):
        raw=b"fixture";txid=hashlib.sha256(raw).hexdigest()
        seq=iter([3,4])
        calls=[]
        def rpc(method,**params):
            calls.append(method)
            if method=="status":
                return {"sync_info":{"latest_block_height":4}}
            if method=="block":
                self.assertEqual(params["height"],3)
                return {"block":{"data":{"txs":[base64.b64encode(raw).decode()]}}}
            if method=="abci_info":
                return {"response":{"last_block_height":next(seq)}}
            self.assertEqual(method,"block_results")
            self.assertEqual(params["height"],3)
            return {"height":"3","txs_results":[{"code":5}]}
        with patch.object(drill.time,"sleep"):
            self.assertEqual(drill.wait_drill_transaction(rpc,txid,2,5),3)
        self.assertEqual(calls.count("abci_info"),2)
        self.assertEqual(calls[-1],"block_results")
        seq=iter([4])
        with self.assertRaisesRegex(ValueError,"delivery code 5, expected 0"):
            drill.wait_drill_transaction(rpc,txid,2,0)

    def test_no_extension_of_archive_window(self):
        with self.assertRaisesRegex(ValueError,"Missing committed"):
            drill.wait_drill_transaction(lambda *_: self.fail("unexpected RPC"),
                                         "a"*64,101,0)


class PrivateMigrationOverlayTest(unittest.TestCase):
    def test_private_guard_fails_closed(self):
        from p0_sdk_overlay import CHAIN, PRIVATE_APP_CONSTRUCTOR_ANCHOR, insert_private_app_guard
        source = (CHAIN / "app/app.go").read_text()
        anchor = PRIVATE_APP_CONSTRUCTOR_ANCHOR
        private = source.index("func newAppWithConfig(")
        self.assertGreater(source.count(") *App {"), 1)
        patched = insert_private_app_guard(source, "\n// test-only marker")
        self.assertEqual(patched[:private], source[:private])
        self.assertEqual(patched.count("// test-only marker"), 1)
        for bad in (source.replace(anchor, ""), source + anchor,
                    source.replace("func newAppWithConfig(", "func renamed("),
                    anchor + source.replace(anchor, "")):
            with self.subTest(case=bad[:80]):
                with self.assertRaises(ValueError):
                    insert_private_app_guard(bad, "\n// test-only marker")

    def test_migration_build_stages_guard_only_in_private_constructor(self):
        import native_migration_rehearsal as migration
        from p0_sdk_overlay import CHAIN, PRIVATE_APP_CONSTRUCTOR_ANCHOR
        src = CHAIN / "app/app.go"
        cfg = CHAIN / "app/config.go"
        before, config_before = src.read_bytes(), cfg.read_bytes()
        original = before.decode()
        with tempfile.TemporaryDirectory() as directory:
            tmp = Path(directory)
            home = tmp / "disposable-home"
            network = "migration-overlay-test"
            with patch.object(migration.sp, "run") as build:
                binary = migration.build(tmp, home, network)
            spec = tmp / "migration-overlay/overlay.json"
            files = json.loads(spec.read_text())["Replace"]
            self.assertEqual(set(files), {str(src), str(cfg)})
            staged = Path(files[str(src)]).read_text()
            wrapper = lambda s: s[s.index("func New("):s.index("func newAppWithConfig(")]
            self.assertEqual(wrapper(staged), wrapper(original))
            self.assertIn(PRIVATE_APP_CONSTRUCTOR_ANCHOR + "\n    rawHome", staged)
            self.assertEqual(staged.count("disposable migration home required"), 1)
            self.assertIn("clean!=" + json.dumps(str(home)), staged)
            self.assertIn("ctx.ChainID()!=" + json.dumps(network), staged)
            self.assertIn("disposable migration chain required", staged)
            self.assertIn('sdk.DefaultBondDenom = "uinpi"', Path(files[str(cfg)]).read_text())
            self.assertEqual(binary, tmp / "chaind-migration-fixture")
            build.assert_called_once_with(
                ["go", "build", "-mod=readonly", "-overlay=" + str(spec), "-o", binary, "./cmd/chaind"],
                cwd=CHAIN, check=True, timeout=180)
        self.assertEqual(src.read_bytes(), before)
        self.assertEqual(cfg.read_bytes(), config_before)
