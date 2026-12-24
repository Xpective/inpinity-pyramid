import copy
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
import tempfile
import unittest
from contract_community_library import create,publish,withdraw
from contract_community_intelligence import upgrade as v13
from contract_community_knowledge import upgrade as v14
from contract_developer_evolution import upgrade as v16
from contract_evolution_lab import (SCHEMA,upgrade,register_exam,submit_exam,grade_exam,schedule,assign,submit_compute,compare_branches)
from contract_bundle_worker import run_restricted_cases
from contract_code_merkle import archive,proof,verify_proof,verify_file,open_source,_leaf,_parent,_tree
from contract_harmony import digest
from test_contract_community_library import doc,approval


class LabTest(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory();self.addCleanup(self.tmp.cleanup);self.root=Path(self.tmp.name)
        self.db=self.root/'library.sqlite';create(self.db);v13(self.db);v14(self.db);v16(self.db);upgrade(self.db)
        self.source='def compute(x): return x + x\n';self.d=doc(1);self.d['scripts']={'craft.py':self.source,'README.md':'Grüße ∞\r\n','config.json':'{}\n'}
        self.p=publish(self.db,self.d,approval(self.d));self.roots=[self.root/'a',self.root/'b'];[r.mkdir() for r in self.roots]
        self.reg=[dict(inputs={'x':2},expected=4)];self.fix=[dict(inputs={'x':3},expected=9),dict(inputs={'x':4},expected=16)]
        self.good='def compute(x): return x*x\n'

    def test_exact_unicode_crlf_compact_proof(self):
        m=archive(self.db,self.p,self.roots);self.assertEqual(m['body']['count'],3)
        for name,source in self.d['scripts'].items():
            w=proof(m,m['manifest_pin'],name)
            self.assertTrue(verify_proof(m['body'],m['manifest_pin'],w,source.encode('utf-8')))
            self.assertEqual(open_source(self.db,m,m['manifest_pin'],w,self.roots),source)
        w=proof(m,m['manifest_pin'],'README.md');self.assertEqual(w['file']['bytes'],len(self.d['scripts']['README.md'].encode('utf-8')))

    def test_merkle_shape_for_all_counts(self):
        # Independent incremental peak construction, like existing AI accumulator.
        for n in range(1,33):
            peaks=[];nodes=[_leaf({'n':i}) for i in range(n)]
            for node in nodes:
                i=0
                while i<len(peaks) and peaks[i] is not None:
                    node=_parent(peaks[i],node);peaks[i]=None;i+=1
                if i==len(peaks):peaks.append(node)
                else:peaks[i]=node
            root=None
            for node in peaks:
                if node is not None:root=node if root is None else _parent(node,root)
            self.assertEqual(_tree(nodes),root)

    def test_merkle_tamper_and_replica(self):
        m=archive(self.db,self.p,self.roots);w=proof(m,m['manifest_pin'],'craft.py');raw=self.source.encode()
        for bad in [dict(w,index=True),dict(w,siblings=[]),dict(w,siblings=['a'*64]*len(w['siblings'])),dict(w,file=dict(w['file'],name='other.py'))]:
            with self.assertRaises(ValueError):verify_proof(m['body'],m['manifest_pin'],bad,raw)
        with self.assertRaises(ValueError):verify_file(m,m['manifest_pin'],w,raw+b' ')
        with self.assertRaises(ValueError):verify_proof(m['body'],digest('different'),w,raw)
        (self.roots[0]/w['file']['sha256']).write_bytes(b'tampered')
        self.assertEqual(open_source(self.db,m,m['manifest_pin'],w,self.roots),self.source)
        (self.roots[1]/w['file']['sha256']).unlink()
        with self.assertRaises(ValueError):open_source(self.db,m,m['manifest_pin'],w,self.roots)

    def test_withdrawal_and_duplicate_roots(self):
        with self.assertRaises(ValueError):archive(self.db,self.p,[self.roots[0]]*2)
        m=archive(self.db,self.p,self.roots);w=proof(m,m['manifest_pin'],'craft.py');withdraw(self.db,self.d['listing'],self.d['publisher'])
        with self.assertRaises(ValueError):open_source(self.db,m,m['manifest_pin'],w,self.roots)
        self.assertTrue(verify_proof(m['body'],m['manifest_pin'],w,self.source.encode())) # historical integrity not active access

    def exam(self):
        salt=digest('secret test salt');d=dict(nonce=digest('exam'),publication=self.p,filename='craft.py',actor='student',examiner='examiner',actor_group='a',examiner_group='b',challenge=digest([SCHEMA,'holdout',salt,self.fix]),expires=100)
        exam=register_exam(self.db,d,digest(d));submission=dict(exam=exam,actor='student',candidate_pin=digest(self.good))
        return d,exam,submission,salt

    def test_holdout_exam(self):
        d,e,s,salt=self.exam()
        with self.assertRaises(ValueError):grade_exam(self.db,e,digest(d),digest(s),self.good,salt,self.fix,1)
        submit_exam(self.db,e,digest(d),s,digest(s),1)
        with self.assertRaises(ValueError):grade_exam(self.db,e,digest(d),digest(s),self.source,salt,self.fix,2)
        with self.assertRaises(ValueError):grade_exam(self.db,e,digest(d),digest('bad submission'),self.good,salt,self.fix,2)
        with self.assertRaises(ValueError):grade_exam(self.db,e,digest(d),digest(s),self.good,salt,self.reg,2)
        r=grade_exam(self.db,e,digest(d),digest(s),self.good,salt,self.fix,2);self.assertTrue(r['body']['passed']);self.assertFalse(r['body']['competence_certified'])
        with self.assertRaises(ValueError):grade_exam(self.db,e,digest(d),digest(s),self.good,salt,self.fix,2)

    def test_exam_expiry_and_self_review(self):
        d,e,s,salt=self.exam()
        with self.assertRaises(ValueError):submit_exam(self.db,e,digest(d),s,digest(s),101)
        bad=dict(d,nonce=digest('other'),examiner_group='a')
        with self.assertRaises(ValueError):register_exam(self.db,bad,digest(bad))

    def task(self):
        d=dict(publication=self.p,filename='craft.py',cases_pin=digest(self.reg),capability='restricted-python',reviewer_group='review',expires=100,nonce=digest('job'))
        t=schedule(self.db,d,digest(d));return d,t

    def workers(self):
        return [dict(id=i,group=g,capability='restricted-python',available=True,reliability=r) for i,g,r in [('a','x',98),('b','x',97),('c','y',80),('d','review',100)]]

    def test_redundant_compute_and_replay(self):
        d,t=self.task();w=self.workers();self.assertEqual(assign(self.db,t,digest(d),w,digest(w),1),['a','c'])
        duplicate=dict(d,nonce=digest('another'))
        with self.assertRaises(ValueError):schedule(self.db,duplicate,digest(duplicate))
        results=run_restricted_cases(self.source,self.reg)
        for i,k in enumerate(['a','c']):
            c=dict(task=t,worker=k,results=results)
            if i==0:
                bad=dict(c,results=[])
                with self.assertRaises(ValueError):submit_compute(self.db,t,digest(d),bad,digest(bad),self.reg,2)
            r=submit_compute(self.db,t,digest(d),c,digest(c),self.reg,2);self.assertEqual(r['matching_claims'],i+1);self.assertFalse(r['remote_work_proven']);self.assertFalse(r['reward_authorized'])
            with self.assertRaises(ValueError):submit_compute(self.db,t,digest(d),c,digest(c),self.reg,2)
        self.assertTrue(r['redundancy_complete'])

    def test_scheduler_concurrent_assignment_and_expiry(self):
        d,t=self.task();w=self.workers()
        with self.assertRaises(ValueError):assign(self.db,t,digest(d),w[:2],digest(w[:2]),1)
        with self.assertRaises(ValueError):assign(self.db,t,digest(d),w,digest(w),101)
        def attempt(_):
            try:assign(self.db,t,digest(d),w,digest(w),1);return 1
            except ValueError:return 0
        with ThreadPoolExecutor(max_workers=4) as ex:self.assertEqual(sum(ex.map(attempt,range(8))),1)

    def test_branches_same_cases_no_auto_merge(self):
        branches={'square':self.good,'constant':'def compute(x): return 9\n','multiply':'def compute(x): return x * x\n'}
        expected=digest([SCHEMA,'branches',self.p,'craft.py',digest(self.source),{k:digest(v) for k,v in branches.items()},self.reg,self.fix])
        r=compare_branches(self.db,self.p,'craft.py',branches,self.reg,self.fix,expected)['body'];self.assertEqual(r['eligible'],['multiply','square']);self.assertIsNone(r['winner']);self.assertFalse(r['publication_authorized'])
        with self.assertRaises(ValueError):compare_branches(self.db,self.p,'craft.py',dict(branches,constant=self.good),self.reg,self.fix,expected)

if __name__=='__main__':unittest.main()
