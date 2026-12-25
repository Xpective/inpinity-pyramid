import unittest
import test_contract_reward_settlement_fixture as fixture
from contract_community_library import withdraw
from contract_knowledge_legacy import review_public,legacy_hall
from contract_bundle_reward_term import expires_at
from contract_harmony import digest

class LegacyTest(unittest.TestCase):
    def setUp(self):
        self.f=fixture.SettlementTest();self.f.setUp();self.addCleanup(self.f.doCleanups)
    def test_cosmetic_copy_blocks_reward(self):
        f=self.f;p,_=f.f.add(2,'carol',source='# renamed listing\namount=1\n')
        self.assertEqual(review_public(f.path,p)['conflicts'][0]['root'],f.root)
        withdraw(f.path,'bundle-0002','carol')
        self.assertFalse(review_public(f.path,f.root)['reward_review_allowed'])
        with self.assertRaises(ValueError):f.pay([f.claim(1,'public-reuse')])
    def test_real_fork_not_collision(self):
        f=self.f;p,_=f.f.add(2,'carol',f.root,source='# cosmetic fork\namount=1\n')
        self.assertTrue(review_public(f.path,p)['reward_review_allowed'])
        self.assertTrue(review_public(f.path,f.root)['reward_review_allowed'])
    def test_legacy_hall_and_withdraw(self):
        f=self.f;a=dict(as_of=expires_at(f.start),time_evidence=digest('clock'),entries=[dict(publication=f.root,root=f.root,first_published=f.start,root_evidence=digest('root'))])
        r=legacy_hall(f.path,a,digest(a));self.assertEqual(r['body']['items'][0]['reward_bps'],0);self.assertFalse(r['body']['payment_authorized']);self.assertNotIn('scripts',r['body']['items'][0])
        for bad in (dict(a,as_of=a['as_of']-1),dict(a,entries=a['entries']*2)):
            with self.assertRaises(ValueError):legacy_hall(f.path,bad,digest(bad))
        withdraw(f.path,'bundle-0001','alice')
        with self.assertRaises(ValueError):legacy_hall(f.path,a,digest(a))

if __name__=='__main__':unittest.main()
