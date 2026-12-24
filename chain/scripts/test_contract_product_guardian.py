import copy
import unittest
from contract_harmony import digest
from contract_product_guardian import SCHEMA, product_history, review_automation
from test_event_finality_gateway import event, trust


class GuardianTest(unittest.TestCase):
    def test_identity_across_revisions(self):
        net,origin='a'*64,'b'*64
        p=digest([SCHEMA,'product',net,origin]);a=dict(product=p,revision=1,previous='',manifest_pin='c'*64,profiles_pin='d'*64)
        first=product_history(net,origin,[a],digest([a]));b=dict(a,revision=2,previous=first['head'],manifest_pin='e'*64)
        second=product_history(net,origin,[a,b],digest([a,b]));self.assertEqual(first['product'],second['product']);self.assertNotEqual(first['head'],second['head'])
        self.assertFalse(second['upgrade_authorized'])
        for rows in ([b],[a,dict(b,previous='f'*64)],[a,a]):
            with self.assertRaises(ValueError):product_history(net,origin,rows,digest(rows))
        with self.assertRaises(ValueError):product_history(net,'f'*64,[a],digest([a]))

    def fixture(self):
        e=event();e['topics']=['0x'+'b'*64];e['content_sha256']=digest({k:v for k,v in e.items() if k!='content_sha256'})
        p=dict(product='a'*64,revision_head='b'*64,chain=e['chain_id'],genesis=e['genesis_hash'],budget=10,rules=[dict(id='craft',emitter=e['address'],topic=e['topics'][0],target_fingerprint='c'*64,fee=6)])
        l=dict(product=p['product'],spent=0,consumed=[])
        o=dict(product=p['product'],revision_head=p['revision_head'],paused=False,target_fingerprints={'craft':'c'*64},divergence=False)
        return p,[e],{e['event_id']:trust(e)},l,o

    def run_review(self,p,e,v,l,o):
        return review_automation(p,digest(p),e,digest(e),v,digest(v),l,digest(l),o,digest(o))['body']

    def test_intent_and_replay_across_upgrade(self):
        p,e,v,l,o=self.fixture();r=self.run_review(p,e,v,l,o)
        self.assertEqual(len(r['intents']),1);self.assertEqual(r['candidate_ledger']['spent'],6);self.assertFalse(r['execution_authorized'])
        p['revision_head']=o['revision_head']='d'*64
        p['rules'][0]['target_fingerprint']=o['target_fingerprints']['craft']='e'*64
        next=self.run_review(p,e,v,r['candidate_ledger'],o)
        self.assertEqual(next['intents'],[]);self.assertEqual(next['candidate_ledger'],r['candidate_ledger'])

    def test_unfinalized_no_intent(self):
        p,e,v,l,o=self.fixture()
        for evidence in ({},{e[0]['event_id']:trust(e[0],'included')},{e[0]['event_id']:trust(e[0],'orphaned')}):
            self.assertEqual(self.run_review(p,e,evidence,l,o)['intents'],[])

    def test_guardian_atomic_rejection(self):
        for key,value,reason in [('paused',True,'PRODUCT_PAUSED'),('divergence',True,'EVENT_DIVERGENCE'),('revision_head','f'*64,'STALE_PRODUCT_REVISION'),('target_fingerprints',{'craft':'f'*64},'TARGET_CHANGED')]:
            with self.subTest(key=key):
                p,e,v,l,o=self.fixture();o[key]=value;r=self.run_review(p,e,v,l,o)
                self.assertIn(reason,r['reasons']);self.assertEqual(r['intents'],[]);self.assertEqual(r['candidate_ledger'],l)
        p,e,v,l,o=self.fixture();l['spent']=5;r=self.run_review(p,e,v,l,o)
        self.assertIn('BUDGET_EXCEEDED',r['reasons']);self.assertEqual(r['candidate_ledger'],l);self.assertEqual(r['intents'],[])

    def test_bad_evidence_and_duplicate(self):
        p,e,v,l,o=self.fixture()
        with self.assertRaises(ValueError):self.run_review(p,e+e,v,l,o)
        bad=copy.deepcopy(v);bad[e[0]['event_id']]['content_sha256']='f'*64
        with self.assertRaises(ValueError):self.run_review(p,e,bad,l,o)
        p['chain']='2'
        with self.assertRaises(ValueError):self.run_review(p,e,v,l,o)

    def test_distinct_topic_and_budget_scope(self):
        p,e,v,l,o=self.fixture();p['rules'][0]['topic']='0x'+'f'*64
        self.assertEqual(self.run_review(p,e,v,l,o)['intents'],[])
        p,e,v,l,o=self.fixture();p['rules'].append(dict(p['rules'][0],id='second'));o['target_fingerprints']['second']='c'*64
        r=self.run_review(p,e,v,l,o);self.assertEqual(r['status'],'BLOCKED');self.assertEqual(r['candidate_ledger'],l)


if __name__=='__main__':unittest.main()
