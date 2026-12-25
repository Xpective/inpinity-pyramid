import unittest
from concurrent.futures import ThreadPoolExecutor
import test_contract_community_intelligence as fixture
from contract_community_library import set_epoch
from contract_community_intelligence import configure_epoch
from contract_community_reward_router import existing_snapshot,CHANNELS
from contract_reward_settlement_fixture import initialize,settle,inspect,SCHEMA
from contract_harmony import digest
from contract_bundle_reward_term import SCHEMA as TERM_SCHEMA, expires_at, REUSE

class SettlementTest(unittest.TestCase):
    def setUp(self):
        self.f=fixture.IntelligenceTest();self.f.setUp();self.addCleanup(self.f.doCleanups)
        self.f.epoch(budget=60,author=20);self.path=self.f.path
        self.root,_=self.f.add(1);self.start=1700000000;self.now=self.start+1
        self.head=existing_snapshot(self.path)['head']
        self.policy=dict(epoch='epoch-1',existing_head=self.head,legacy_actions={},channel_caps={ch:10 for ch in CHANNELS},budget_evidence=digest('budget'))
        funding=dict(schema=SCHEMA,denom='test-uinpi',amount=30,evidence=digest('test funding'))
        self.fp=digest(funding);self.s=initialize(self.path,funding,self.fp)
    def claim(self,i,ch='unique-reuse',a='carol',n=5):
        return dict(work=digest(['work',i]),evidence=digest(['evidence',i]),channel=ch,beneficiary=a,reviewer='reviewer',amount=n)
    def pay(self,claims,s=None,policy=None,term=None):
        p=policy or self.policy;s=s or self.s
        t=term if term is not None else self.terms(claims)
        return settle(self.path,self.fp,s['checkpoint'],p['epoch'],self.head,p,digest(p),claims,digest(claims),t,digest(t))
    def terms(self,claims):
        rows={}
        for q in claims:
            if q['channel'] in REUSE:
                root=self.root if q['channel']=='public-reuse' else digest('unique family')
                rows[q['work']]=dict(root=root,publication=root,first_published=self.start,used_at=self.start,root_evidence=digest(['anchor',root]),reuse_evidence=q['evidence'])
        return dict(schema=TERM_SCHEMA,as_of=self.now,time_evidence=digest('test clock'),terms=rows)
    def test_six_channels_and_conservation(self):
        claims=[self.claim(i,ch,'carol' if i%2 else 'dave') for i,ch in enumerate(CHANNELS)]
        r=self.pay(claims);self.assertEqual(r['paid'],30);self.assertEqual(r['remaining'],0);self.assertEqual(r['balances'],{'carol':15,'dave':15});self.assertFalse(r['payment_authorized']);self.assertEqual(inspect(self.path,self.fp,r['checkpoint']),r)
        with self.assertRaises(ValueError):self.pay([self.claim(8)],r)
    def test_prior_channel_and_checkpoint(self):
        a=self.pay([self.claim(1,n=10)])
        for claims,s in [([self.claim(2)],a),([self.claim(3,'storage')],self.s),([self.claim(1,'storage')],a)]:
            with self.assertRaises(ValueError):self.pay(claims,s)
        self.assertEqual(inspect(self.path,self.fp,a['checkpoint']),a)
    def test_cross_epoch_replay(self):
        a=self.pay([self.claim(1)])
        p=dict(epoch='epoch-2',source='community-pool-proposal',denom='uinpi',budget=60,per_use=10,per_author=20);set_epoch(self.path,p,digest(p))
        q=dict(epoch=p['epoch'],identities={'carol':'c','reviewer':'r','dave':'d'},max_consumer_uses=3,root_bps=4000,identity_evidence=digest('ids'));configure_epoch(self.path,q,digest(q))
        policy=dict(self.policy,epoch='epoch-2')
        for claim in (self.claim(1,'storage'),dict(self.claim(2,'storage'),evidence=self.claim(1)['evidence'])):
            with self.assertRaises(ValueError):self.pay([claim],a,policy)
        b=self.pay([self.claim(2,'storage')],a,policy);self.assertEqual(b['paid'],10)
    def test_concurrent_checkpoint(self):
        def attempt(i):
            try:self.pay([self.claim(i)]);return 1
            except ValueError:return 0
        with ThreadPoolExecutor(max_workers=4) as ex:self.assertEqual(sum(ex.map(attempt,range(8))),1)

    def test_ten_year_boundary_and_fork(self):
        self.now=expires_at(self.start)-1
        a=self.claim(1,'public-reuse');r=self.pay([a]);self.assertEqual(r['paid'],5)
        self.now+=1
        b=self.claim(2,'public-reuse');fork,_=self.f.add(2,'carol',self.root)
        t=self.terms([b]);t['terms'][b['work']]['publication']=fork
        with self.assertRaises(ValueError):self.pay([b],r,term=t)
        t['terms'][b['work']]['first_published']+=1;t['terms'][b['work']]['used_at']+=1
        with self.assertRaises(ValueError):self.pay([b],r,term=t)
        self.assertEqual(inspect(self.path,self.fp,r['checkpoint']),r)
        self.assertEqual(self.pay([self.claim(3,'storage')],r)['paid'],10)
    def test_missing_and_forged_term(self):
        a=self.claim(1,'public-reuse');t=self.terms([a]);t['terms']={}
        with self.assertRaises(ValueError):self.pay([a],term=t)
        t=self.terms([a]);t['terms'][a['work']]['root']=digest('fake')
        with self.assertRaises(ValueError):self.pay([a],term=t)
        t=self.terms([a]);t['terms'][a['work']]['reuse_evidence']=digest('fake')
        with self.assertRaises(ValueError):self.pay([a],term=t)
    def test_leap_year_and_unique_expiry(self):
        from datetime import datetime,timezone
        start=int(datetime(2024,2,29,12,tzinfo=timezone.utc).timestamp())
        self.assertEqual(expires_at(start),int(datetime(2034,2,28,12,tzinfo=timezone.utc).timestamp()))
        self.now=expires_at(self.start);a=self.claim(1)
        with self.assertRaises(ValueError):self.pay([a])

if __name__=='__main__':unittest.main()
