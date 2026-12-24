import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from contract_community_library import create,publish,withdraw
from contract_community_intelligence import upgrade as v13,record_lesson
from contract_community_knowledge import upgrade,sync
from contract_bundle_archive import archive,recover
from contract_bundle_worker import run_bundle_tests,SCHEMA
from contract_harmony import digest
from test_contract_community_library import doc,approval


class InfrastructureTest(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory();self.addCleanup(self.tmp.cleanup)
        self.root=Path(self.tmp.name);self.db=self.root/'library.sqlite';create(self.db);v13(self.db);upgrade(self.db)
        self.a=self.root/'a';self.b=self.root/'b';self.a.mkdir();self.b.mkdir()
    def add(self,source='def compute(x):\n    return x * 2\n'):
        d=doc(1);d['scripts']['craft.py']=source;return publish(self.db,d,approval(d)),d
    def run_worker(self,p,cases):
        return run_bundle_tests(self.db,p,'craft.py',cases,digest([SCHEMA,p,'craft.py',cases]))['body']
    def test_replica_recovery(self):
        p,d=self.add();m=archive(self.db,p,[self.a,self.b]);k=m['body']['object_sha256'];self.assertEqual((self.a/k).read_bytes(),(self.b/k).read_bytes())
        (self.a/k).write_bytes(b'corrupt');self.assertEqual(recover(self.db,m,m['manifest_pin'],[self.a,self.b])['document'],d)
        (self.b/k).unlink()
        with self.assertRaises(ValueError):recover(self.db,m,m['manifest_pin'],[self.a,self.b])
    def test_manifest_and_duplicate_root(self):
        p,_=self.add()
        with self.assertRaises(ValueError):archive(self.db,p,[self.a,self.a])
        m=archive(self.db,p,[self.a,self.b]);m['body']['bytes']+=1
        with self.assertRaises(ValueError):recover(self.db,m,m['manifest_pin'],[self.a,self.b])
    def test_withdrawal(self):
        p,d=self.add();m=archive(self.db,p,[self.a,self.b]);withdraw(self.db,d['listing'],d['publisher'])
        with self.assertRaises(ValueError):recover(self.db,m,m['manifest_pin'],[self.a,self.b])
        with self.assertRaises(ValueError):archive(self.db,p,[self.a,self.b])
        self.assertTrue((self.a/m['body']['object_sha256']).exists())
    def test_symlink_object(self):
        p,_=self.add();m=archive(self.db,p,[self.a,self.b]);k=m['body']['object_sha256'];(self.a/k).unlink();(self.a/k).symlink_to(self.b/k)
        with self.assertRaises(ValueError):recover(self.db,m,m['manifest_pin'],[self.a])
    def test_memory_view(self):
        p,_=self.add();l=dict(publication=p,author='alice',reviewer='reviewer',finding='Checked formula',test_evidence=digest('test'),outcome='verified-pattern');record_lesson(self.db,l,digest(l));sync(self.db)
        cli=Path(__file__).resolve().parents[1]/'ai-engine'/'community_bundle_context.py'
        r=json.loads(subprocess.check_output([sys.executable,str(cli),str(self.db),'Schmiede','--pyramid']))
        self.assertEqual(digest(r['body']),r['report_pin']);self.assertEqual(set(r['body']['layers']),{'raw_sources','experiences','long_term_memory','insights','dna'});self.assertEqual(r['body']['layers']['insights']['count'],1);self.assertFalse(r['body']['truth_promoted'])
    def test_worker_actual_results(self):
        p,_=self.add();r=self.run_worker(p,[dict(inputs={'x':21},expected=42),dict(inputs={'x':3},expected=7)])
        self.assertEqual([x['status'] for x in r['results']],['passed','failed']);self.assertFalse(r['arbitrary_source_executed']);self.assertFalse(r['reward_authorized'])
    def test_worker_rejects_access(self):
        marker=self.root/'bad';p,_=self.add(f'def compute(x):\n    return open({str(marker)!r}, "w")\n');r=self.run_worker(p,[dict(inputs={'x':1},expected=1)])
        self.assertEqual(r['results'][0]['status'],'unsupported');self.assertFalse(marker.exists())
    def test_worker_overflow_and_pin(self):
        p,_=self.add();r=self.run_worker(p,[dict(inputs={'x':2**254},expected=0)])
        self.assertEqual(r['results'][0]['status'],'unsupported')
        with self.assertRaises(ValueError):run_bundle_tests(self.db,p,'craft.py',[dict(inputs={'x':1},expected=2)],digest('wrong'))
    def test_worker_rejects_imports_calls_and_attributes(self):
        from contract_restricted_worker import evaluate
        for source in ['import os\ndef compute(x): return x','def compute(x): return x.__class__','def compute(x): return pow(x,2)','def compute(x): return x**1000','def compute(x): return x//0','def compute(x=True): return x','def compute(x): return True']:
            with self.subTest(source=source),self.assertRaises((ValueError,ArithmeticError)):evaluate(source,{'x':1})

if __name__=='__main__':unittest.main()
