import json
from pathlib import Path
import sqlite3
import subprocess
import sys
import tempfile
import unittest
from contextlib import closing

from contract_community_library import create, publish, withdraw, set_epoch
from contract_community_intelligence import (upgrade as v13, set_dependencies,
    prove_contribution, record_lesson, configure_epoch, propose_royalty)
from contract_community_knowledge import upgrade, sync, retrieve, reputation, lab, lab_batch
from contract_harmony import digest
from test_contract_community_library import doc, approval

class KnowledgeTest(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory();self.addCleanup(self.tmp.cleanup)
        self.path=Path(self.tmp.name)/'library.sqlite';create(self.path);v13(self.path);upgrade(self.path)
    def add(self,i,author='alice',source=None):
        d=doc(i,author)
        if source is not None:d['scripts']['craft.py']=source
        return publish(self.path,d,approval(d)),d
    def deps(self,p,deps=()):
        x=dict(publication=p,dependencies=list(deps),review_evidence=digest(['review',p]));set_dependencies(self.path,x,digest(x))
    def proof(self,p,reviewer='reviewer'):
        x=dict(publication=p,reviewer=reviewer,test_evidence=digest(['test',p]),quality_evidence=digest(['quality',p]),outcome='substantive-reviewed');prove_contribution(self.path,x,digest(x))
    def policy(self):
        p=dict(epoch='epoch-1',source='community-pool-proposal',denom='uinpi',budget=100,per_use=10,per_author=30);set_epoch(self.path,p,digest(p))
        q=dict(epoch=p['epoch'],identities={'alice':'a','alice-alt':'a','reviewer':'r','reviewer-alt':'a','bob':'b'},max_consumer_uses=2,root_bps=4000,identity_evidence=digest('fixture'));configure_epoch(self.path,q,digest(q));return digest(q)
    def test_dynamic_index_and_synonyms(self):
        for i in range(120):last,_=self.add(i)
        self.assertEqual(sync(self.path)['added'],120)
        found=retrieve(self.path,'example 119',1)
        self.assertEqual(found['catalog_size'],120)
        self.assertEqual(found['contexts'][0]['source']['publication_pin'],last)
        self.assertGreater(retrieve(self.path,'Schmiede')['matched'],0)
        p,_=self.add(120,source='rareuniquetestword=5\n')
        with self.assertRaises(ValueError):retrieve(self.path,'rareuniquetestword')
        self.assertEqual(sync(self.path)['added'],1)
        self.assertEqual(retrieve(self.path,'rareuniquetestword',1)['contexts'][0]['source']['publication_pin'],p)
        self.assertEqual(sync(self.path)['added'],0)
    def test_revision_and_withdrawal(self):
        p,d=self.add(1);sync(self.path);d.update(revision=2,previous=p);d['scripts']['craft.py']='replacement=44\n';new=publish(self.path,d,approval(d))
        with self.assertRaises(ValueError):retrieve(self.path,'Schmiede')
        s=sync(self.path);self.assertEqual((s['added'],s['removed']),(1,1))
        self.assertEqual(retrieve(self.path,'Schmiede')['contexts'][0]['source']['publication_pin'],new)
        withdraw(self.path,d['listing'],d['publisher'])
        with self.assertRaises(ValueError):retrieve(self.path,'Schmiede')
        sync(self.path);self.assertEqual(retrieve(self.path,'Schmiede')['catalog_size'],0)
    def test_tamper_and_context_limit(self):
        p,_=self.add(1);sync(self.path)
        result=retrieve(self.path,'Schmiede',1,1024);self.assertEqual(result['omitted_for_budget'],[p]);self.assertEqual(result['contexts'],[])
        with closing(sqlite3.connect(self.path)) as c,c:c.execute('UPDATE knowledge_vectors SET vector=?',('[1]',))
        with self.assertRaises(ValueError):retrieve(self.path,'Schmiede')
    def test_reputation_aliases_and_independent_review(self):
        a,_=self.add(1);b,_=self.add(2,'alice-alt');self.proof(a);self.proof(b,'reviewer-alt');policy=self.policy()
        lesson=dict(publication=a,author='alice',reviewer='reviewer',finding='Typed outputs',test_evidence=digest('test'),outcome='verified-pattern');record_lesson(self.path,lesson,digest(lesson))
        out=reputation(self.path,'alice','epoch-1',policy)
        self.assertEqual(out,reputation(self.path,'alice-alt','epoch-1',policy));self.assertEqual(out['body']['counts'],dict(reviewed_contributions=1,reviewed_lessons=1,reviewed_reuse_proposals=0));self.assertFalse(out['body']['competence_certified'])
        with self.assertRaises(ValueError):reputation(self.path,'alice','epoch-1',digest('bad'))
        withdraw(self.path,'bundle-0001','alice');self.assertEqual(reputation(self.path,'alice','epoch-1',policy)['body']['counts']['reviewed_contributions'],0)
    def test_reputation_reuse_proposal_not_payment(self):
        a,_=self.add(1);self.proof(a);self.deps(a);policy=self.policy()
        use=dict(use_id=digest('use'),publication_pin=a,consumer='bob',product=digest('product'),product_controller='bob',epoch='epoch-1',outcome='verified-integration',evidence_pin=digest('evidence'))
        propose_royalty(self.path,use,digest(use));out=reputation(self.path,'alice','epoch-1',policy)['body']
        self.assertEqual(out['counts']['reviewed_reuse_proposals'],1);self.assertFalse(out['payment_authorized']);self.assertNotIn('amount',out['reuse_proposals'][0])
    def test_lab_unassessed_and_duplicate_json(self):
        d=doc(1);d['scripts'].update({'sample.js':'export const x = 1;','config.json':'{"x":1,"x":2}'})
        a=publish(self.path,d,approval(d));self.deps(a);result=lab(self.path,a)['body']
        self.assertEqual(result['decision'],'blocked-for-review');self.assertIn('sample.js',result['unassessed_files']);self.assertIn({'file':'config.json','issue':'parse-error'},result['findings'])
    def test_static_lab_never_executes(self):
        marker=Path(self.tmp.name)/'executed';p,_=self.add(1,source=f'import os\nopen({str(marker)!r}, "w").write("bad")\neval("1")\n');self.deps(p)
        body=lab(self.path,p)['body'];self.assertEqual(body['decision'],'blocked-for-review');self.assertFalse(marker.exists());self.assertFalse(body['source_executed']);self.assertFalse(body['reward_authorized']);self.assertIn('sensitive-import',[f['issue'] for f in body['findings']])
    def test_static_lab_missing_dependencies_and_parse(self):
        a,_=self.add(1,source='def invalid(:\n');body=lab(self.path,a)['body'];self.assertIn('parse-error',[x['issue'] for x in body['findings']]);self.assertFalse(body['dependency_complete'])
        b,_=self.add(2);self.deps(b);body=lab(self.path,b)['body'];self.assertEqual(body['decision'],'static-checks-only');self.assertFalse(body['security_certified'])
    def test_lab_queue_complete_and_pinned(self):
        for i in range(3):self.add(i)
        first=lab_batch(self.path,limit=2);self.assertEqual(len(first['results']),2)
        with self.assertRaises(ValueError):lab_batch(self.path,first['next_after'],2)
        last=lab_batch(self.path,first['next_after'],2,first['catalog_pin']);self.assertEqual(len(last['results']),1);self.assertIsNone(last['next_after'])
        self.add(4)
        with self.assertRaises(ValueError):lab_batch(self.path,first['next_after'],2,first['catalog_pin'])
    def test_ai_engine_entry(self):
        p,_=self.add(1);self.deps(p);sync(self.path)
        script=Path(__file__).resolve().parents[1]/'ai-engine'/'community_bundle_context.py'
        output=subprocess.check_output([sys.executable,str(script),str(self.path),'Schmiede'],text=True)
        result=json.loads(output);self.assertEqual(result['contexts'][0]['source']['publication_pin'],p);self.assertFalse(result['execution_authorized']);self.assertEqual(result['trust'],'untrusted-source-data')
    def test_upgrade_explicit_and_no_reward_changes(self):
        a,_=self.add(1);self.proof(a);self.policy();sync(self.path)
        with self.assertRaises(sqlite3.OperationalError):upgrade(self.path)
        with closing(sqlite3.connect(self.path)) as c:self.assertEqual(c.execute('SELECT COUNT(*) FROM rewards').fetchone()[0],0)

if __name__=='__main__':unittest.main()
