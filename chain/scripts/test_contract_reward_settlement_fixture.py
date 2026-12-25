import unittest
from concurrent.futures import ThreadPoolExecutor
import test_contract_community_intelligence as fixture
from contract_community_library import set_epoch
from contract_community_intelligence import configure_epoch
from contract_community_reward_router import existing_snapshot,CHANNELS
from contract_reward_settlement_fixture import initialize,settle,inspect,SCHEMA
from contract_harmony import digest
from contract_bundle_reward_term import SCHEMA as TERM_SCHEMA, expires_at, REUSE, anniversary, reward_status, work_id, use_evidence, public_legacy_status

class SettlementTest(unittest.TestCase):
    def setUp(self):
        self.f=fixture.IntelligenceTest();self.f.setUp();self.addCleanup(self.f.doCleanups)
        self.f.epoch(budget=60,author=20);self.path=self.f.path
        self.root,_=self.f.add(1);self.start=1700000000;self.now=self.start+1;self.proofs={}
        self.head=existing_snapshot(self.path)['head']
        self.policy=dict(epoch='epoch-1',existing_head=self.head,legacy_actions={},channel_caps={ch:10 for ch in CHANNELS},budget_evidence=digest('budget'))
        funding=dict(schema=SCHEMA,denom='test-uinpi',amount=30,evidence=digest('test funding'))
        self.fp=digest(funding);self.s=initialize(self.path,funding,self.fp)
    def claim(self,i,ch='unique-reuse',a=None,n=5,used=None,product=None,receipt=None,consumer='bob',controller=None):
        a=a or ('alice' if ch=='public-reuse' else 'carol')
        if ch not in REUSE:
            return dict(work=digest(['work',i]),evidence=digest(['evidence',i]),channel=ch,beneficiary=a,reviewer='reviewer',amount=n)
        root=self.root if ch=='public-reuse' else digest('unique family')
        t=dict(root=root,publication=root,first_published=self.start,used_at=self.start if used is None else used,root_evidence=digest(['anchor',root]),active_use=dict(product=product or digest(['product',i]),receipt=receipt or digest(['receipt',i]),consumer=consumer,controller=controller or consumer,contributors=['alice'] if ch=='public-reuse' else [a],outcome='verified-integration'))
        w=work_id(root,t['active_use']['product']);t['reuse_evidence']=use_evidence(t,'reviewer');self.proofs[w]=t
        return dict(work=w,evidence=t['reuse_evidence'],channel=ch,beneficiary=a,reviewer='reviewer',amount=n)
    def pay(self,claims,s=None,policy=None,term=None):
        p=policy or self.policy;s=s or self.s
        t=term if term is not None else self.terms(claims)
        return settle(self.path,self.fp,s['checkpoint'],p['epoch'],self.head,p,digest(p),claims,digest(claims),t,digest(t))
    def terms(self,claims):
        import copy
        return dict(schema=TERM_SCHEMA,as_of=self.now,time_evidence=digest('test clock'),terms={q['work']:copy.deepcopy(self.proofs[q['work']]) for q in claims if q['channel'] in REUSE})
    def test_six_channels_and_conservation(self):
        claims=[self.claim(i,ch,'alice' if ch=='public-reuse' else 'carol' if i%2 else 'dave') for i,ch in enumerate(CHANNELS)]
        r=self.pay(claims);self.assertEqual(r['paid'],30);self.assertEqual(r['remaining'],0);self.assertEqual(r['balances'],{'alice':5,'carol':15,'dave':10});self.assertFalse(r['payment_authorized']);self.assertEqual(inspect(self.path,self.fp,r['checkpoint']),r)
        with self.assertRaises(ValueError):self.pay([self.claim(8)],r)
    def test_prior_channel_and_checkpoint(self):
        a=self.pay([self.claim(1,n=10)])
        for claims,s in [([self.claim(2)],a),([self.claim(3,'storage')],self.s),([dict(self.claim(1,'storage'),work=self.claim(1)['work'])],a)]:
            with self.assertRaises(ValueError):self.pay(claims,s)
        self.assertEqual(inspect(self.path,self.fp,a['checkpoint']),a)
    def test_cross_epoch_replay(self):
        a=self.pay([self.claim(1)])
        p=dict(epoch='epoch-2',source='community-pool-proposal',denom='uinpi',budget=60,per_use=10,per_author=20);set_epoch(self.path,p,digest(p))
        q=dict(epoch=p['epoch'],identities={'carol':'c','reviewer':'r','dave':'d'},max_consumer_uses=3,root_bps=4000,identity_evidence=digest('ids'));configure_epoch(self.path,q,digest(q))
        policy=dict(self.policy,epoch='epoch-2')
        for claim in (dict(self.claim(1,'storage'),work=self.claim(1)['work']),dict(self.claim(2,'storage'),evidence=self.claim(1)['evidence'])):
            with self.assertRaises(ValueError):self.pay([claim],a,policy)
        b=self.pay([self.claim(2,'storage')],a,policy);self.assertEqual(b['paid'],10)
    def test_concurrent_checkpoint(self):
        def attempt(i):
            try:self.pay([self.claim(i)]);return 1
            except ValueError:return 0
        with ThreadPoolExecutor(max_workers=4) as ex:self.assertEqual(sum(ex.map(attempt,range(8))),1)

    def test_ten_year_boundary_and_fork(self):
        self.now=expires_at(self.start)-1
        a=self.claim(1,'public-reuse',n=10,used=self.now);r=self.pay([a]);self.assertEqual(r['paid'],1)
        self.now+=1
        b=self.claim(2,'public-reuse');fork,_=self.f.add(2,'carol',self.root)
        t=self.terms([b]);t['terms'][b['work']]['publication']=fork
        with self.assertRaises(ValueError):self.pay([b],r,term=t)
        t['terms'][b['work']]['first_published']+=1;t['terms'][b['work']]['used_at']+=1
        with self.assertRaises(ValueError):self.pay([b],r,term=t)
        self.assertEqual(inspect(self.path,self.fp,r['checkpoint']),r)
        self.assertEqual(self.pay([self.claim(3,'storage')],r)['paid'],6)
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

    def test_all_anniversaries_and_legacy(self):
        for year in range(10):
            at=anniversary(self.start,year)
            self.assertEqual(reward_status(self.start,at)['reward_bps'],10000-year*1000)
            self.assertEqual(reward_status(self.start,anniversary(self.start,year+1)-1)['reward_bps'],10000-year*1000)
        legacy=reward_status(self.start,expires_at(self.start))
        self.assertEqual(legacy['status'],'LEGACY');self.assertEqual(legacy['reward_bps'],0);self.assertFalse(legacy['usage_expired'])
    def test_decay_audit_and_zero_rounding(self):
        self.now=anniversary(self.start,5)
        a=self.claim(1,n=10,used=self.now);r=self.pay([a]);self.assertEqual(r['paid'],5)
        self.assertEqual(r['entries'][0]['term']['decay_bps'],5000);self.assertEqual(r['entries'][0]['term']['nominal_amount'],10)
        self.assertEqual(r['remaining'],25)
        with self.assertRaises(ValueError):self.pay([self.claim(2,n=1,used=self.now)],r)
        with self.assertRaises(ValueError):self.pay([self.claim(3,n=11,used=self.now)],r)
    def test_product_and_receipt_replay(self):
        a=self.claim(1);r=self.pay([a]);proof=self.proofs[a['work']]['active_use']
        for b in (self.claim(2,product=proof['product']),self.claim(3,receipt=proof['receipt'])):
            with self.assertRaises(ValueError):self.pay([b],r)
        self.assertEqual(inspect(self.path,self.fp,r['checkpoint']),r)
    def test_independent_proof_and_controller(self):
        for q in (self.claim(1,consumer='carol'),self.claim(2,controller='dave'),self.claim(3,'public-reuse',a='carol')):
            with self.assertRaises(ValueError):self.pay([q])
        q=self.claim(4);t=self.terms([q]);t['terms'][q['work']]['active_use']['outcome']='downloaded'
        with self.assertRaises(ValueError):self.pay([q],term=t)
    def test_fork_cannot_reset_product_or_clock(self):
        a=self.claim(1,'public-reuse');r=self.pay([a]);fork,_=self.f.add(2,'carol',self.root)
        self.now+=1;q=self.claim(2,'public-reuse');t=self.terms([q]);v=t['terms'][q['work']];v['publication']=fork;v['active_use']['contributors']=['alice','carol'];v['first_published']+=1;v['used_at']+=1
        v['reuse_evidence']=use_evidence(v,q['reviewer']);q['evidence']=v['reuse_evidence']
        with self.assertRaises(ValueError):self.pay([q],r,term=t)

    def test_public_legacy_status_is_not_access(self):
        from contract_community_library import withdraw
        a=dict(publication=self.root,root=self.root,first_published=self.start,as_of=expires_at(self.start),root_evidence=digest('root'),time_evidence=digest('time'))
        v=public_legacy_status(self.path,a,digest(a));self.assertTrue(v['active']);self.assertEqual(v['status'],'LEGACY')
        withdraw(self.path,'bundle-0001','alice')
        v=public_legacy_status(self.path,a,digest(a));self.assertFalse(v['active']);self.assertFalse(v['payment_authorized'])
        a['root']=digest('wrong');self.assertRaises(ValueError,public_legacy_status,self.path,a,digest(a))

if __name__=='__main__':unittest.main()
