from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
import sqlite3
import tempfile
import unittest
from contextlib import closing
from contract_community_library import create,publish,withdraw,discover
from contract_community_intelligence import upgrade as v13
from contract_community_knowledge import upgrade as v14
from contract_bundle_archive import archive
from contract_developer_evolution import (SCHEMA,upgrade,review_compute,review_storage,review_improvement,skill_report)
from contract_harmony import digest
from test_contract_community_library import doc,approval


class EvolutionTest(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory();self.addCleanup(self.tmp.cleanup)
        self.root=Path(self.tmp.name);self.db=self.root/'library.sqlite';create(self.db);v13(self.db);v14(self.db);upgrade(self.db)
        self.d=doc(1);self.source='def compute(x): return x + x\n';self.d['scripts']['craft.py']=self.source
        self.p=publish(self.db,self.d,approval(self.d));self.case=[dict(inputs={'x':21},expected=42)]
    def request(self,kind,scope,nonce=1):
        return dict(kind=kind,nonce=digest(['task',nonce]),publication=self.p,actor='worker',reviewer='reviewer',actor_group='a',reviewer_group='b',scope=scope,identity_pin=digest('host-identity'))
    def compute_request(self,kind='skill-exam',nonce=1,cases=None):
        return self.request(kind,digest([SCHEMA,kind,'craft.py',digest(self.source),self.case if cases is None else cases]),nonce)
    def compute(self,q,cases=None):return review_compute(self.db,q,digest(q),'craft.py',self.case if cases is None else cases)
    def test_skill_evidence_and_unassessed_tracks(self):
        q=self.compute_request();r=self.compute(q);self.assertTrue(r['body']['evidence_relative_pass']);self.assertFalse(r['body']['competence_certified'])
        b=skill_report(self.db)['body'];self.assertEqual(len(b['nodes']),7);self.assertEqual(b['nodes'][0]['active_passes'],1);self.assertEqual(b['unlocked_skills'],0);self.assertTrue(all(n['status']=='assessment-not-implemented' for n in b['nodes'][1:]));self.assertFalse(b['model_authorship_verified'])
    def test_actor_scope(self):
        self.compute(self.compute_request())
        q=dict(self.compute_request(nonce=2),actor='another-worker',actor_group='c');self.compute(q)
        self.assertEqual(skill_report(self.db,'worker')['body']['nodes'][0]['active_passes'],1)
        self.assertEqual(skill_report(self.db,'unknown')['body']['nodes'][0]['active_passes'],0)
        self.assertEqual(skill_report(self.db)['body']['scope'],'catalogue-inventory')
    def test_failure_and_stale(self):
        cases=[dict(inputs={'x':2},expected=5)];q=self.compute_request(cases=cases);self.assertFalse(self.compute(q,cases)['body']['evidence_relative_pass']);self.compute(self.compute_request(nonce=2));withdraw(self.db,self.d['listing'],self.d['publisher']);b=skill_report(self.db)['body'];self.assertEqual(b['nodes'][0]['active_passes'],0);self.assertEqual(b['nodes'][0]['stale_passes'],1)
    def test_host_scope_and_identity(self):
        q=self.compute_request()
        for r in [dict(q,actor_group='b'),dict(q,reviewer='alice'),dict(q,scope=digest('bad'))]:
            with self.subTest(r=r),self.assertRaises(ValueError):self.compute(r)
        with self.assertRaises(ValueError):review_compute(self.db,q,digest('bad'),'craft.py',self.case)
        self.assertEqual(skill_report(self.db)['body']['evidence_count'],0)
    def test_storage_and_compute_services(self):
        roots=[self.root/'a',self.root/'b'];[r.mkdir() for r in roots];m=archive(self.db,self.p,roots);q=self.request('storage-service',digest([SCHEMA,'storage-service',m['manifest_pin']]))
        (roots[0]/m['body']['object_sha256']).write_bytes(b'bad')
        r=review_storage(self.db,q,digest(q),m,m['manifest_pin'],roots);self.assertTrue(r['body']['details']['local_read_verified']);self.assertFalse(r['body']['details']['remote_availability_proven']);self.assertFalse(r['body']['reward_authorized'])
        with self.assertRaises(ValueError):self.compute(self.compute_request('compute-service')) # globally unique nonce
        self.compute(self.compute_request('compute-service',2));b=skill_report(self.db)['body'];self.assertEqual(b['active_service_evidence'],{'compute-service':1,'storage-service':1,'improvement':0});self.assertFalse(b['payment_authorized'])
        (roots[1]/m['body']['object_sha256']).unlink();q=dict(q,nonce=digest('another'))
        with self.assertRaises(ValueError):review_storage(self.db,q,digest(q),m,m['manifest_pin'],roots)
    def improvement(self,replacement,nonce=1):
        regression=[dict(inputs={'x':2},expected=4)];fix=[dict(inputs={'x':3},expected=9)];q=self.request('improvement',digest([SCHEMA,'improvement','craft.py',digest(self.source),digest(replacement),regression,fix]),nonce)
        return review_improvement(self.db,q,digest(q),'craft.py',replacement,regression,fix)
    def test_improvement_draft_only(self):
        r=self.improvement('def compute(x): return x*x\n');self.assertTrue(r['body']['evidence_relative_pass']);self.assertFalse(r['body']['publication_authorized']);self.assertEqual(r['draft']['previous'],self.p);self.assertEqual(r['draft']['revision'],2);self.assertEqual(r['draft']['bundle'],self.d['bundle']);self.assertEqual(discover(self.db)['items'][0]['publication_pin'],self.p)
    def test_reject_regression_and_access(self):
        for i,s in enumerate(['def compute(x): return 9\n','def compute(x): return open("secret")\n','def compute(x): return x+x # cosmetic\n']):
            r=self.improvement(s,i+1);self.assertFalse(r['body']['evidence_relative_pass']);self.assertIsNone(r['draft'])
    def test_concurrent_replay(self):
        q=self.compute_request()
        def attempt(_):
            try:self.compute(q);return 1
            except ValueError:return 0
        with ThreadPoolExecutor(max_workers=4) as ex:self.assertEqual(sum(ex.map(attempt,range(8))),1)
        self.assertEqual(skill_report(self.db)['body']['evidence_count'],1)
    def test_tamper_and_upgrade(self):
        self.compute(self.compute_request())
        with self.assertRaises(sqlite3.OperationalError):upgrade(self.db)
        with closing(sqlite3.connect(self.db)) as c,c:c.execute("UPDATE developer_evidence SET report_pin=?",(digest('bad'),))
        with self.assertRaises(ValueError):skill_report(self.db)

if __name__=='__main__':unittest.main()
