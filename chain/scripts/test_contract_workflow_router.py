import copy
import unittest
from contract_harmony import digest
from contract_workflow_router import route_plan, review_workflow, ADAPTERS
import test_contract_transaction_bridge as bridge_test


class WorkflowRouterTest(unittest.TestCase):
    def fixture(self):
        rows=[]; policies={}; observations={}
        for i,family in enumerate(('cosmos','evm','solana')):
            p,r=bridge_test.TransactionBridgeTest().fixture(family);p['id']=str(i+1)*64
            sid='step'+str(i);bridge='a'*64 if i else ''
            rows.append(dict(id=sid,plan=p,deadline=100+i,bridge_pin=bridge,compensation=str(i+4)*64))
            policies[sid]={k:copy.deepcopy(p[k]) for k in ('product','network','target','target_fingerprint','fee_asset')}
            policies[sid].update(calls=[p['call_pin']],fee_cap=10,enabled=True)
            observations[sid]=dict(state='resolved',receipt=r,receipt_pin=digest(r),bridge_pin=bridge)
        return {'product':rows[0]['plan']['product'],'steps':rows},policies,observations

    def review(self,w,p,o,now=1):
        return review_workflow(w,digest(w),p,digest(p),o,digest(o),now)

    def test_select_and_restrict(self):
        w,p,_=self.fixture()
        for step in w['steps']:
            plan=step['plan']; policy=p[step['id']]
            self.assertEqual(route_plan(plan,digest(plan),policy,digest(policy))['adapter'],ADAPTERS[plan['network']['family']])
            for k,v in [('enabled',False),('fee_cap',9),('target_fingerprint','f'*64),('calls',['f'*64]),('fee_asset','f'*64)]:
                bad=dict(policy,**{k:v});self.assertRaises(ValueError,route_plan,plan,digest(plan),bad,digest(bad))

    def test_success_and_cross_boundary(self):
        w,p,o=self.fixture();out=self.review(w,p,o)
        self.assertEqual([r['status'] for r in out['results']],['RECEIPT_MATCH']*3);self.assertFalse(out['atomicity_verified']);self.assertFalse(out['execution_authorized'])
        w['steps'][1]['bridge_pin']='';self.assertRaises(ValueError,self.review,w,p,o)

    def test_unknown_deadline_and_failure(self):
        w,p,o=self.fixture();o.pop('step2');o['step1'].update(state='unknown',receipt=None,receipt_pin='')
        out=self.review(w,p,o,999);self.assertEqual([r['status'] for r in out['results']],['RECEIPT_MATCH','UNKNOWN_HOLD','BLOCKED']);self.assertEqual(out['compensation_review_pins'],[])
        w,p,o=self.fixture();o.pop('step2');r=o['step1']['receipt'];r.update(status='failed',effect_pin='');o['step1']['receipt_pin']=digest(r)
        self.assertEqual(self.review(w,p,o)['compensation_review_pins'],['4'*64])
        self.assertEqual(self.review(w,p,{},999)['results'][0]['status'],'DEADLINE_EXCEEDED_AWAITING_EVIDENCE')
        w,p,o=self.fixture();o.pop('step1');self.assertRaises(ValueError,self.review,w,p,o)

    def test_bridge_and_duplicate(self):
        w,p,o=self.fixture();o['step1']['bridge_pin']='b'*64;self.assertRaises(ValueError,self.review,w,p,o)
        w,p,o=self.fixture();w['steps'][1]['plan']['id']=w['steps'][0]['plan']['id'];self.assertRaises(ValueError,self.review,w,p,o)
        w,p,o=self.fixture();w['steps'][1]['plan']=copy.deepcopy(w['steps'][0]['plan']);w['steps'][1]['plan']['id']='9'*64;p['step1']=p['step0'];w['steps'][1]['bridge_pin']='';self.assertRaises(ValueError,self.review,w,p,o)

if __name__=='__main__':unittest.main()
