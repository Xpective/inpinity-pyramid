import unittest
import test_contract_community_intelligence as fixture
from contract_community_reward_router import review,existing_snapshot,CHANNELS
from contract_harmony import digest

class RouterTest(unittest.TestCase):
    def setUp(self):
        self.f=fixture.IntelligenceTest();self.f.setUp();self.addCleanup(self.f.doCleanups)
        self.p,_=self.f.add(1);self.f.deps(self.p);self.f.proof(self.p);self.f.epoch(budget=60,author=20)
        self.u=self.f.use(self.p,1);self.f.claim(self.u)
        s=existing_snapshot(self.f.path);self.head=s['head'];self.work=digest('existing integration')
        self.policy=dict(epoch='epoch-1',existing_head=self.head,legacy_actions={self.u['use_id']:self.work},channel_caps={ch:10 for ch in CHANNELS},budget_evidence=digest('synthetic budget'))
    def claim(self,i,ch='unique-reuse',a='carol',r='reviewer',n=10):
        return dict(work=digest(['work',i]),evidence=digest(['proof',i]),channel=ch,beneficiary=a,reviewer=r,amount=n)
    def run_review(self,claims,policy=None):
        p=self.policy if policy is None else policy
        return review(self.f.path,'epoch-1',self.head,p,digest(p),claims,digest(claims))
    def test_all_channels_no_write(self):
        before=existing_snapshot(self.f.path);out=self.run_review([self.claim(i,ch,a='carol' if i%2 else 'dave',n=5) for i,ch in enumerate(CHANNELS[1:])])['body']
        self.assertEqual(out['total_proposed'],35);self.assertEqual(out['remaining'],25);self.assertFalse(out['reservation_authorized']);self.assertEqual(before,existing_snapshot(self.f.path))
    def test_cross_channel_replay(self):
        a=self.claim(1)
        for claims in ([dict(a,work=self.work)],[dict(a,evidence=self.u['evidence_pin'])],[a,dict(a,channel='storage',evidence=digest('different proof'))]):
            with self.assertRaises(ValueError):self.run_review(claims)
    def test_caps_and_identity(self):
        for claims in ([self.claim(1,a='alice',r='alice-alt')],[self.claim(1,n=11)],[self.claim(1),self.claim(2)],[self.claim(1,a='alice'),self.claim(2,'storage',a='alice')]):
            with self.assertRaises(ValueError):self.run_review(claims)
    def test_incomplete_mapping_and_stale(self):
        with self.assertRaises(ValueError):self.run_review([],dict(self.policy,legacy_actions={}))
        self.f.claim(self.f.use(self.p,2,consumer='carol'))
        with self.assertRaises(ValueError):self.run_review([])

if __name__=='__main__':unittest.main()
