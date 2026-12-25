import unittest
import test_contract_reward_settlement_fixture as fixture
from contract_production_guardian import attribution,sustainability
from contract_harmony import digest

class GuardianTest(unittest.TestCase):
    def setUp(self):
        self.f=fixture.SettlementTest();self.f.setUp();self.addCleanup(self.f.doCleanups)
    def test_attribution_earlier_family_without_override(self):
        f=self.f;p,_=f.f.add(2,'carol',source='# comment\namount=1\n')
        def origin(h):return dict(height=h,network=digest('network'),genesis=digest('genesis'),receipt=digest(['receipt',h]))
        a=dict(publication=f.root,origins={f.root:origin(3),p:origin(4)},review_evidence=digest('review'))
        r=attribution(f.path,f.root,a,digest(a))['body'];self.assertEqual(r['priority_family'],f.root);self.assertFalse(r['reward_override_authorized'])
        with self.assertRaises(ValueError):f.pay([f.claim(1,'public-reuse')])
        a['origins'][p]['height']=3
        self.assertIsNone(attribution(f.path,f.root,a,digest(a))['body']['priority_family'])
        del a['origins'][p]
        with self.assertRaises(ValueError):attribution(f.path,f.root,a,digest(a))
    def test_guardian_reserve_and_adaptive_budget(self):
        f=self.f;a=dict(epoch='epoch-1',existing_head=f.head,reserve=8,other_commitments=2,max_new_budget=18,forecast_uses=4,budget_evidence=digest('budget'))
        r=sustainability(f.path,f.fp,f.s['checkpoint'],a,digest(a))['body'];self.assertEqual((r['proposed_budget'],r['proposed_base_per_use']),(18,4));self.assertFalse(r['payment_authorized'])
        paid=f.pay([f.claim(1,n=10)])
        r=sustainability(f.path,f.fp,paid['checkpoint'],a,digest(a))['body'];self.assertEqual((r['proposed_budget'],r['proposed_base_per_use']),(10,2))
        a['reserve']=25
        r=sustainability(f.path,f.fp,paid['checkpoint'],a,digest(a))['body'];self.assertEqual((r['proposed_budget'],r['shortfall']),(0,7));self.assertEqual(r['status'],'PAUSE_NEW_REWARDS')
        with self.assertRaises(ValueError):sustainability(f.path,f.fp,f.s['checkpoint'],a,digest(a))
    def test_legacy_proposals_reduce_available_budget(self):
        f=self.f;f.f.deps(f.root);f.f.proof(f.root);f.f.claim(f.f.use(f.root,42))
        from contract_community_reward_router import existing_snapshot
        head=existing_snapshot(f.path)['head'];a=dict(epoch='epoch-1',existing_head=head,reserve=10,other_commitments=0,max_new_budget=30,forecast_uses=2,budget_evidence=digest('budget'))
        r=sustainability(f.path,f.fp,f.s['checkpoint'],a,digest(a))['body'];self.assertEqual((r['proposed_budget'],r['proposed_base_per_use']),(10,5))
        a['existing_head']=f.head
        with self.assertRaises(ValueError):sustainability(f.path,f.fp,f.s['checkpoint'],a,digest(a))

if __name__=='__main__':unittest.main()
