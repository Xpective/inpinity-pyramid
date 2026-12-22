import unittest

import test_restart_evidence as fixtures
import validator_window as window

A, B = "A" * 40, "B" * 40


def vote(key, flag=2):
    if flag == 1:
        return dict(block_id_flag=1, validator_address="", signature=None)
    return dict(block_id_flag=flag, validator_address=key, signature="AQ==")


class ValidatorTest(unittest.TestCase):
    def setUp(self):
        self.node = fixtures.RestartTest()
        self.node.setUp()
        self.addCleanup(self.node.doCleanups)

    def rpc(self, method, **args):
        h = args.get("height", 0)
        if method == "validators":
            rows = [{"address": A, "voting_power": "4"}]
            if h >= 100:
                rows.append({"address": B, "voting_power": "1"})
            return dict(validators=rows, count=str(len(rows)), total=len(rows), block_height=h)
        data = self.node.rpc(method, **args)
        if method == "commit":
            sigs = [vote(A)]
            if h >= 100:
                sigs.append(vote(B, {100: 1, 101: 3}.get(h, 2)))
            data["signed_header"]["commit"]["signatures"] = sigs
        return data

    def test_membership_and_nil(self):
        result = window.observe(self.rpc, self.node.path)
        self.assertEqual(result["heights"], [50, 149])
        self.assertEqual(result["participation"][B], dict(active=50, commit=48, nil=1,
                                                         absent=1, commit_fraction="24/25"))
        self.assertEqual(result["changes_in_members_or_power"], 1)
        self.assertEqual(result["last_set"]["largest_share"], "4/5")
        self.assertEqual(result, window.observe(self.rpc, self.node.path, 50))

    def test_bad_votes(self):
        for sigs in ([vote(A)], [vote(B), vote(A)], [vote(A), vote(B, 4)],
                     [vote(A), dict(block_id_flag=1, signature="AQ==")],
                     [vote(A), dict(block_id_flag=2, validator_address=B, signature="!")]):
            with self.assertRaises(ValueError):
                window.votes({A: 4, B: 1}, sigs)

    def test_exact_thresholds(self):
        with self.assertRaisesRegex(ValueError, "Insufficient"):
            window.votes({A: 2, B: 1}, [vote(A), vote(B, 3)])
        self.assertEqual(window.summarize({A: 2, B: 1})["at_least_third"], [A, B])
        self.assertEqual(window.summarize(dict.fromkeys("abcd", 1))["minimum_for_one_third"], 2)

    def test_pagination(self):
        def rpc(method, height, page, per_page):
            rows = [dict(address=f"{i:040x}", voting_power="1")
                    for i in range((page-1)*per_page, min(101, page*per_page))]
            return dict(block_height=height, count=len(rows), validators=rows, total="101")
        self.assertEqual(len(window.members(rpc, 100)), 101)
        with self.assertRaises(ValueError):
            window.members(lambda *a, **k: dict(rpc(*a, **k), block_height=99), 100)
        with self.assertRaises(ValueError):
            window.members(lambda *a, **k: dict(rpc(*a, **k), total=200), 100)

    def test_changed_node(self):
        def rpc(method, **args):
            if method == "commit":
                self.node.node = "b" * 40
            return self.rpc(method, **args)
        with self.assertRaisesRegex(ValueError, "Node changed"):
            window.observe(rpc, self.node.path)


class ReleaseEvidenceTest(unittest.TestCase):
    def fixture(self):
        import base64,hashlib
        from block_evidence import ROOT
        import validator_release_evidence as v
        ids=[f"{i:040x}" for i in range(4)]
        weights=[80,80,80,120]
        statuses=[]
        for i,power in enumerate(weights):
            key=bytes([i+1])*32
            statuses.append({"node_info":{"id":ids[i],"network":"fixture"},
                             "validator_info":{"address":hashlib.sha256(key).digest()[:20].hex(),
                                               "voting_power":str(power),"pub_key":{"type":"tendermint/PubKeyEd25519",
                                               "value":base64.b64encode(key).decode()}}})
        release={"binary_sha256":"a"*64,"genesis_sha256":"b"*64,"genesis_root":ROOT}
        return v,ids,weights,statuses,release

    def test_release_identity_and_exact_quorum(self):
        from copy import deepcopy
        v,ids,weights,statuses,release=self.fixture()
        manifest=v.identity("fixture",release,statuses,ids,weights)
        self.assertFalse(manifest["independent_operators_authenticated"])
        self.assertEqual(v.quorum(manifest,[3])["active_power"],240)
        self.assertEqual(v.quorum(manifest,[3])["required_power"],241)
        self.assertFalse(v.quorum(manifest,[3])["quorum_possible"])
        self.assertTrue(v.quorum(manifest,[0])["quorum_possible"])
        for field,value in (("address","0"*40),("voting_power","81")):
            bad=deepcopy(statuses);bad[0]["validator_info"][field]=value
            with self.assertRaises(ValueError):v.identity("fixture",release,bad,ids,weights)
        bad=deepcopy(statuses);bad[1]["validator_info"]=dict(bad[0]["validator_info"])
        with self.assertRaises(ValueError):v.identity("fixture",release,bad,ids,weights)

    def test_peer_agreement_requires_complete_unique_checkpoints(self):
        from copy import deepcopy
        from block_evidence import digest
        v,ids,weights,statuses,release=self.fixture()
        manifest=v.identity("fixture",release,statuses,ids,weights)
        anchors={100:"1"*64,120:"2"*64}
        rows=[{"node_id":i,"height":h,"block":b,"following_block":"3"*64,
               "app_hash":"4"*64,"validator_set_hash":"5"*64,"following_validator_set_hash":"5"*64,
               "signed_power":360,"total_power":360,"evidence_sha256":"6"*64}
              for h,b in anchors.items() for i in ids]
        pin=digest(manifest)
        result=v.agreement(manifest,pin,rows,anchors)
        self.assertEqual(result,v.agreement(manifest,pin,rows[::-1],anchors))
        self.assertFalse(result["body"]["independent_operators_authenticated"])
        for key,value in (("app_hash","7"*64),("following_block","8"*64),("signed_power",240),("node_id",ids[1])):
            bad=deepcopy(rows);bad[0][key]=value
            with self.assertRaises(ValueError):v.agreement(manifest,pin,bad,anchors)
        with self.assertRaises(ValueError):v.agreement(manifest,pin,rows[:-1],anchors)
        with self.assertRaises(ValueError):v.agreement(manifest,"0"*64,rows,anchors)
