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
