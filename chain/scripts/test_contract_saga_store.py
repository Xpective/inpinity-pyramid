import copy
import sqlite3
import tempfile
import unittest
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from contract_harmony import digest
from contract_bridge_gateway import bridge_binding, review_bridge_inputs
from contract_saga_store import create_saga, read_saga, update_saga
from contract_product_health import product_health
import test_contract_workflow_router as router_tests


class SagaTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.path = Path(self.tmp.name)/'saga.db'
        self.w,self.p,self.o = router_tests.WorkflowRouterTest().fixture()
        self.bridges = {}
        for a,b in zip(self.w['steps'],self.w['steps'][1:]):
            row = bridge_binding(self.w['product'],a,b,self.o[a['id']],'verified-message','e'*64)
            b['bridge_pin'] = self.o[b['id']]['bridge_pin'] = digest(row)
            self.bridges[b['id']] = row
        self.head = create_saga(self.path,self.w,self.p,1)

    def snapshot(self, count=3, now=2):
        obs = {k:copy.deepcopy(v) for k,v in list(self.o.items())[:count]}
        bridges = {k:copy.deepcopy(v) for k,v in self.bridges.items() if k in obs}
        return {'now':now,'observations':obs,'bridges':bridges,
                'trusted_receipts':{k:v['receipt_pin'] for k,v in obs.items()},
                'trusted_bridges':{k:digest(v) for k,v in bridges.items()}}

    def update(self, snapshot, head=None):
        return update_saga(self.path,self.w,self.p,self.head if head is None else head,snapshot)

    def test_restart_and_health(self):
        head = self.update(self.snapshot())
        state,report,bridge = read_saga(self.path,self.w,self.p,head)
        self.assertEqual(len(state['observations']),3)
        self.assertEqual(bridge['matched_boundaries'],2)
        self.assertFalse(bridge['proof_verified'])
        self.assertFalse(report['atomicity_verified'])
        health = product_health(self.path,self.w,self.p,head)
        self.assertEqual(health['status'],'RECEIPTS_MATCHED')
        self.assertEqual(health['counts'],{'RECEIPT_MATCH':3})
        self.assertEqual(len(health['fee_observations']),3)
        self.assertTrue(all(x['observed_fee']==3 for x in health['fee_observations']))
        self.assertFalse(health['budget_balance_verified'])

    def test_unknown_resolution_and_no_retry(self):
        s = self.snapshot(2)
        s['observations']['step1'].update(state='unknown',receipt=None,receipt_pin='')
        del s['trusted_receipts']['step1']
        head = self.update(s)
        health = product_health(self.path,self.w,self.p,head)
        self.assertEqual(health['status'],'UNKNOWN_HOLD')
        self.assertEqual(health['counts']['BLOCKED'],1)
        self.assertEqual(health['compensation_review_pins'],[])
        self.assertRaises(ValueError,self.update,self.snapshot(1,3),head)
        head = self.update(self.snapshot(3,3),head)
        self.assertEqual(product_health(self.path,self.w,self.p,head)['status'],'RECEIPTS_MATCHED')

    def test_evidence_and_scope_fail_closed(self):
        for case in ('missing','forged','wrong protocol','receipt','unexpected'):
            with self.subTest(case=case):
                s=self.snapshot()
                if case=='missing': del s['bridges']['step1']
                elif case=='forged':
                    s['bridges']['step1']['source_receipt_pin']='9'*64
                    s['trusted_bridges']['step1']=digest(s['bridges']['step1'])
                elif case=='wrong protocol': s['bridges']['step1']['protocol']='ibc'
                elif case=='receipt': s['trusted_receipts']['step0']='9'*64
                else: s['bridges']['step0']=copy.deepcopy(s['bridges']['step1'])
                self.assertRaises(ValueError,self.update,s)
                self.assertEqual(product_health(self.path,self.w,self.p,self.head)['status'],'WAITING_EVIDENCE')

    def test_immutable_receipt_and_clock(self):
        head=self.update(self.snapshot(1,10))
        s=self.snapshot(1,11)
        s['observations']['step0']['receipt']['fee']=4
        s['observations']['step0']['receipt_pin']=s['trusted_receipts']['step0']=digest(s['observations']['step0']['receipt'])
        self.assertRaises(ValueError,self.update,s,head)
        self.assertRaises(ValueError,self.update,self.snapshot(1,9),head)
        self.assertRaises(ValueError,self.update,self.snapshot(1,10),head)
        self.assertEqual(product_health(self.path,self.w,self.p,head)['counts']['RECEIPT_MATCH'],1)

    def test_concurrent_compare_and_swap(self):
        def attempt(n):
            try: return self.update(self.snapshot(1,2+n))
            except ValueError: return None
        with ThreadPoolExecutor(max_workers=4) as pool:
            heads=list(pool.map(attempt,range(8)))
        self.assertEqual(sum(h is not None for h in heads),1)
        head=next(h for h in heads if h)
        self.assertEqual(head['sequence'],1)
        self.assertEqual(product_health(self.path,self.w,self.p,head)['counts']['RECEIPT_MATCH'],1)

    def test_rollback_and_missing_store(self):
        backup=self.path.read_bytes()
        head=self.update(self.snapshot(1))
        self.assertRaises(ValueError,read_saga,self.path,self.w,self.p,self.head)
        self.path.write_bytes(backup)
        self.assertRaises(ValueError,read_saga,self.path,self.w,self.p,head)
        self.path.unlink()
        self.assertRaises(sqlite3.OperationalError,read_saga,self.path,self.w,self.p,head)
        self.assertFalse(self.path.exists())

    def test_failed_and_overdue_health(self):
        self.assertEqual(product_health(self.path,self.w,self.p,self.head)['status'],'WAITING_EVIDENCE')
        head=self.update(self.snapshot(0,200))
        self.assertEqual(product_health(self.path,self.w,self.p,head)['status'],'OVERDUE_EVIDENCE')
        s=self.snapshot(2,201)
        r=s['observations']['step1']['receipt'];r.update(status='failed',effect_pin='')
        s['observations']['step1']['receipt_pin']=s['trusted_receipts']['step1']=digest(r)
        head=self.update(s,head)
        health=product_health(self.path,self.w,self.p,head)
        self.assertEqual(health['status'],'FAILURE_REVIEW_REQUIRED')
        self.assertEqual(health['compensation_review_pins'],['4'*64])

    def test_sqlite_write_failure_is_atomic(self):
        with sqlite3.connect(self.path) as db:
            db.execute("CREATE TRIGGER stop_write BEFORE INSERT ON journal BEGIN SELECT RAISE(ABORT,'test failure'); END")
        self.assertRaises(sqlite3.IntegrityError,self.update,self.snapshot(1))
        self.assertEqual(product_health(self.path,self.w,self.p,self.head)['status'],'WAITING_EVIDENCE')
        with sqlite3.connect(self.path) as db:
            db.execute('DROP TRIGGER stop_write')
        self.assertEqual(self.update(self.snapshot(1))['sequence'],1)

if __name__=='__main__': unittest.main()
