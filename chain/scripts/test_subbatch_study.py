from dataclasses import replace
import json
from pathlib import Path
from struct import pack
import unittest

import subbatch_study as s


class StudyTest(unittest.TestCase):
    ctx = s.Context("study-1", "11"*32, 42, "22"*32)

    def test_dense_go_vectors(self):
        path = Path(__file__).resolve().parents[1]/"x/subbatch/merkle/vectors.json"
        cases = json.loads(path.read_bytes())
        self.assertEqual([(v["count"], v["group"]) for v in cases],
                         [(0,16),(1,16),(17,16),(8191,1),(8192,1),(8192,16),(33,32),(5,4),(9,8)])
        for v in cases:
            ctx = replace(self.ctx, group=v["group"])
            txs = [pack(">I", i) for i in range(v["count"])]
            index = len(txs)-1 if txs else None
            root, leaves, path = s.build(ctx, txs, index)
            self.assertEqual(root.hex(), v["root"])
            self.assertEqual(len(leaves), s.occupancy(len(txs), ctx.group))
            if txs:
                self.assertTrue(s.verify(ctx, len(txs), index, txs[index], path, root))
            else:
                self.assertEqual(path, ())
                with self.assertRaises(ValueError):
                    s.build(ctx, txs, 0)

    def test_tampering(self):
        txs = [b"a", b"b"]*8 + [b"a"]
        root, _, path = s.build(self.ctx, txs, 16)
        self.assertEqual(len(path)*32, 544)
        for field, value in dict(height=43, fingerprint="ff"*32, chain="other",
                                 group=8, block_id="aa"*32).items():
            with self.assertRaises(ValueError):
                s.verify(replace(self.ctx, **{field:value}), 17, 16, b"a", path, root)
        for i in range(len(path)):
            with self.assertRaises(ValueError):
                s.verify(self.ctx, 17, 16, b"a", path[:i]+(bytes(32),)+path[i+1:], root)
        for count, index, tx, siblings, pin in [(18,16,b"a",path,root),(17,0,b"a",path,root),
                (17,16,b"b",path,root),(17,16,b"a",path[:-1],root),(17,16,b"a",path,bytes(32))]:
            with self.assertRaises(ValueError):
                s.verify(self.ctx, count, index, tx, siblings, pin)

    def test_order_and_duplicates(self):
        txs = [b"repeat", b"failed", b"repeat", b"last"]
        root = s.build(self.ctx, txs)[0]
        self.assertNotEqual(root, s.build(self.ctx, txs[::-1])[0])
        self.assertNotEqual(root, s.build(self.ctx, txs[1:])[0])
        for i, tx in enumerate(txs):
            rebuilt, _, path = s.build(self.ctx, txs, i)
            self.assertEqual(root, rebuilt)
            self.assertTrue(s.verify(self.ctx, len(txs), i, tx, path, root))

    def test_boundaries(self):
        for g in s.GROUPS:
            self.assertEqual(s.occupancy(8192*g, g), 8192)
            with self.assertRaisesRegex(ValueError, "UNSUPPORTED_PROFILE"):
                s.build(replace(self.ctx, group=g), [b"x"]*(8192*g+1))
        for g in (True, 1.0, 0, 3, 64):
            with self.assertRaises(ValueError):
                s.build(replace(self.ctx, group=g), [])

    def test_position(self):
        self.assertEqual(s.position(1, 20000, 4096)["global_index"], 163835904)
        self.assertEqual(s.position(10, 10, 0), dict(global_index=0, virtual_ns=0, digital_root=1))
        self.assertEqual(s.position(1, 1000001, 0)["global_index"], 8192000000)
        self.assertEqual(s.position(1, 2**51, 8191)["global_index"], s.MAX)
        for args in [(0,1,0),(2,1,0),(1,1,8192),(1,2**51+1,0),(1,1,True)]:
            with self.assertRaises(ValueError):
                s.position(*args)

    def test_storage(self):
        rows = list(s.scenarios())
        self.assertEqual(len(rows), 45)
        for v in rows:
            expected = {10:(5776344000000,5374260000000),500:(220825584000000,199917216000000),
                        8192:(3575131200000000,3253548096000000)}[v["tx_per_block"]]
            if v["group"] in (1,16):
                self.assertEqual(v["archive_bytes"]*250, expected[v["group"]==16]*v["years"])
            self.assertEqual(v["tx_bytes"], v["blocks"]*v["tx_per_block"]*300)

    def test_rpc_replay(self):
        row = dict(height=42, block_hash=self.ctx.block_id)
        block = dict(header=dict(height="42", chain_id="study-1"), data=dict(txs=["YQ==","Yg=="]))
        def rpc(method, height):
            self.assertEqual((method, height), ("block", 42))
            return dict(block=block, block_id=dict(hash=self.ctx.block_id))
        args = (rpc, "study-1", self.ctx.fingerprint, [row])
        first = s.replay(*args)
        self.assertEqual(first["transactions"], 2)
        block["data"]["txs"].reverse()
        self.assertNotEqual(first, s.replay(*args))
        block["data"]["txs"] = None
        self.assertEqual(s.replay(*args)["transactions"], 0)
        block["data"]["txs"] = ["!!!!"]
        with self.assertRaises(ValueError):
            s.replay(*args)
        row["block_hash"] = "33"*32
        with self.assertRaisesRegex(ValueError, "context"):
            s.replay(*args)

    def test_benchmark(self):
        from subbatch_benchmark import sample
        self.assertIsNone(sample(0, 4, 1)["verify_ns"])
        row = sample(10, 4, 1)
        self.assertEqual((row["occupied"], row["raw_bytes"], row["sibling_bytes"]), (3, 3000, 480))
        with self.assertRaises(ValueError):
            sample(10, 4, 0)

    def test_archive_recovery(self):
        import base64
        import tempfile
        import subbatch_archive as a
        txs = [bytes([i]) for i in range(17)]
        row = dict(height=42, block_hash=self.ctx.block_id, prior_app_hash="ab"*32)
        def rpc(method, height):
            if method == "block_results":
                return dict(height="42", txs_results=[{}]*16+[dict(code=5)])
            return dict(block_id=dict(hash=row["block_hash"]), block=dict(
                header=dict(chain_id="study-1", height=height, app_hash=row["prior_app_hash"],
                            data_hash=a.data_hash(txs).hex()),
                data=dict(txs=[base64.b64encode(t).decode() for t in txs])))
        doc = a.capture(rpc, "study-1", self.ctx.fingerprint, [row])
        a.compare_archive(rpc, "study-1", self.ctx.fingerprint, [row], a.sha(a.serialize(doc)).hex())
        doc["blocks"][0]["codes"][-1] = 0
        with self.assertRaisesRegex(ValueError, "result mismatch"):
            a.compare_archive(rpc, "study-1", self.ctx.fingerprint, [row], a.sha(a.serialize(doc)).hex())
        doc["blocks"][0]["codes"][-1] = 5
        with tempfile.TemporaryDirectory() as folder:
            root = Path(folder).resolve()
            source = root/"a.json"
            source.write_text(json.dumps(doc))
            pin = a.sha(source.read_bytes()).hex()
            first = a.rebuild(source, pin, root/"first")
            from subbatch_benchmark import measure
            report = measure(source, pin, 2)
            self.assertEqual(report["index_sha256"], first["index_sha256"])
            self.assertGreater(report["fallback_ns"], 0)
            self.assertEqual(report["archive_plus_index_bytes"],
                             source.stat().st_size + (root/"first").stat().st_size)
            self.assertEqual(report["rebuild_blocks_per_second"], 10**9 // report["rebuild_ns"])
            bad = root/"bad"
            bad.write_bytes(b"damaged")
            paths = [root/"missing", bad, source]
            alias = root/"alias"
            alias.hardlink_to(source)
            copy = root/"copy"
            copy.write_bytes(source.read_bytes())
            audit = a.audit_replicas([*paths, alias, copy], pin)
            self.assertEqual(audit["index_sha256"], first["index_sha256"])
            self.assertEqual((audit["unique_files"], audit["filesystems"]), (2, 1))
            self.assertEqual([r["status"] for r in audit["sources"]],
                             ["unavailable", "mismatch", "rebuilt", "alias", "rebuilt"])
            self.assertIsNone(a.audit_replicas(paths[:2], pin)["index_sha256"])
            with self.assertRaises(ValueError):
                a.audit_replicas([source]*17, pin)
            self.assertEqual(a.recover(paths, pin, root/"fallback"), (2, first))
            with self.assertRaises(FileExistsError):
                a.recover(paths, pin, root/"fallback")
            with self.assertRaisesRegex(ValueError, "No matching"):
                a.recover(paths[:2], pin, root/"never")
            self.assertFalse((root/"never").exists())
            self.assertEqual(first["occupied"], 2)
            self.assertEqual(first["transactions"][-1]["code"], 5)
            self.assertEqual(first, a.rebuild(source, pin, root/"second"))
            with self.assertRaises(FileExistsError):
                a.rebuild(source, pin, root/"first")
            doc["blocks"][0]["txs"].reverse()
            source.write_text(json.dumps(doc))
            with self.assertRaisesRegex(ValueError, "digest"):
                a.rebuild(source, pin, root/"third")
            with self.assertRaisesRegex(ValueError, "DataHash"):
                a.rebuild(source, a.sha(source.read_bytes()).hex(), root/"third")

            self.assertFalse((root/"third").exists())

    def test_comet_split(self):
        import subbatch_archive as a
        txs = [b"a", b"b", b"c"]
        x, y, z = (a.sha(b"\x00"+a.sha(tx)) for tx in txs)
        self.assertEqual(a.data_hash(txs), a.sha(b"\x01"+a.sha(b"\x01"+x+y)+z))
        self.assertEqual(a.data_hash([]), a.sha(b""))
