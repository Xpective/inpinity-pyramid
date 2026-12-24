import copy
import unittest
from contract_harmony import digest, review_links
from contract_product_studio import compile_template
from contract_product_controls import ACTIONS, security_passport, review_logic, review_governance
from test_contract_product_studio import fixture


class ControlsTest(unittest.TestCase):
    def test_passport_risk_and_stale(self):
        c,d,p,b=fixture('game-crafting')
        fps=review_links(c,d,p,digest(p),[])['body']['fingerprints']
        rows={k:dict(fingerprint=v,audit_pins=['a'*64],risks=[],roles=['owner'],previous='') for k,v in fps.items()}
        rows['forge']['risks']=['high']
        def run():return security_passport(c,d,p,digest(p),rows,digest(rows))['body']
        r=run();self.assertEqual(r['passports'][0]['status'],'BLOCKED_DECLARED_RISK');self.assertFalse(r['security_certified'])
        c['forge']['version']='v2'
        with self.assertRaises(ValueError):run()

    def test_passport_malformed(self):
        c,d,p,_=fixture('game-crafting');fps=review_links(c,d,p,digest(p),[])['body']['fingerprints']
        rows={k:dict(fingerprint=v,audit_pins=[],risks=[],roles=[],previous='') for k,v in fps.items()}
        for field,value in [('audit_pins',['0'*64]),('risks',['safe']),('roles',['owner','owner']),('previous','not-a-pin')]:
            with self.subTest(field=field):
                bad=copy.deepcopy(rows);bad['forge'][field]=value
                with self.assertRaises(ValueError):security_passport(c,d,p,digest(p),bad,digest(bad))
        with self.assertRaises(ValueError):security_passport(c,d,p,digest(p),rows,'f'*64)

    def logic(self):
        c,d,p,b=fixture('game-crafting');h=compile_template(c,d,p,digest(p),'game-crafting',b)['body']['harmony']
        links=[{k:v for k,v in r.items() if k!='link_pin'} for r in h['body']['links']]
        row=next(r for r in links if r['source']=='resources')
        plan=dict(harmony_pin=review_links(c,d,p,digest(p),links)['report_sha256'],nodes=sorted(b.values()),guards=[dict(target=row['target'],input=row['input'],operator='gte',value='10')])
        f=dict(plan_pin=digest(plan),outcomes={k:'ok' for k in b.values()},outputs={k:{} for k in b.values()});f['outputs']['resources'][row['output']]='10'
        return c,d,p,links,plan,f,row

    def test_logic_gate_and_parent(self):
        c,d,p,l,plan,f,row=self.logic()
        def run():return review_logic(c,d,p,digest(p),l,plan,digest(plan),f,digest(f))['body']
        self.assertTrue(run()['scenario_complete']);self.assertFalse(run()['vm_executed'])
        f['outputs']['resources'][row['output']]='9'
        self.assertEqual([x['status'] for x in run()['results']],['FIXTURE_OK','CONDITION_FALSE','BLOCKED_BY_PARENT'])
        f['outcomes']['resources']='revert';f['outputs']['resources']={}
        self.assertEqual([x['status'] for x in run()['results']],['FIXTURE_REVERT','BLOCKED_BY_PARENT','BLOCKED_BY_PARENT'])

    def test_logic_invalid(self):
        for value in ('-1','01',str(2**256),True):
            with self.subTest(value=value):
                c,d,p,l,plan,f,row=self.logic();f['outputs']['resources'][row['output']]=value
                with self.assertRaises(ValueError):review_logic(c,d,p,digest(p),l,plan,digest(plan),f,digest(f))
        c,d,p,l,plan,f,row=self.logic();plan['guards'][0]['input']='unknown';f['plan_pin']=digest(plan)
        with self.assertRaises(ValueError):review_logic(c,d,p,digest(p),l,plan,digest(plan),f,digest(f))

    def governance(self):
        p=dict(product_pin='a'*64,members=['alice','bob','carol'],rules={a:dict(threshold=2,delay=48*3600) for a in ACTIONS})
        q=dict(policy_pin=digest(p),product_pin=p['product_pin'],action='upgrade-contract',change_pin='b'*64,nonce='c'*64,created=100,expires=300000)
        e=[dict(member=m,proposal_pin=digest(q),at=at) for m,at in [('alice',110),('bob',120)]]
        return p,q,e

    def test_governance_threshold_and_delay(self):
        p,q,e=self.governance()
        def run(now,rows=e):return review_governance(p,digest(p),q,digest(q),rows,digest(rows),now)['body']
        self.assertEqual(run(120,e[:1])['status'],'INSUFFICIENT_DECLARATIONS')
        self.assertEqual(run(120+48*3600-1)['status'],'TIMELOCK_PENDING')
        r=run(120+48*3600);self.assertEqual(r['status'],'DECLARED_THRESHOLD_MET');self.assertFalse(r['execution_authorized']);self.assertFalse(r['signatures_verified'])
        self.assertEqual(run(300000)['status'],'EXPIRED')

    def test_governance_rejects_bad_endorsements(self):
        p,q,e=self.governance()
        for field,value in [('member','alice'),('member','mallory'),('proposal_pin','f'*64),('at',99),('at',121)]:
            with self.subTest(field=field,value=value):
                bad=copy.deepcopy(e);bad[1][field]=value
                with self.assertRaises(ValueError):review_governance(p,digest(p),q,digest(q),bad,digest(bad),120)
        q['change_pin']='d'*64
        with self.assertRaises(ValueError):review_governance(p,digest(p),q,digest(q),e,digest(e),120)

if __name__=='__main__':unittest.main()
