import copy
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from contract_bundle_sdk import starter, review, simulate, compare
from contract_product_studio import TEMPLATES
from contract_harmony import digest
from contract_signing_preflight import preflight
from contract_dispatch_outbox import SCHEMA as DRAFT_SCHEMA, build_draft
import test_contract_dispatch_outbox as dispatch_fixture

class BundleTest(unittest.TestCase):
    def test_all_templates_real_manifest(self):
        for template in TEMPLATES:
            with self.subTest(template=template):
                b=starter(template);r=review(b)
                self.assertEqual(r,review(copy.deepcopy(b)))
                self.assertEqual(r['report_sha256'],digest(r['body']))
                self.assertFalse(r['body']['signing_authorized'])
                self.assertTrue(simulate(b)['simulation']['body']['scenario_complete'])
    def test_edit_upgrade_stable_identity(self):
        a=starter('game-crafting');b=copy.deepcopy(a)
        b['manifest']['components'][0].update(locator='0x'+'b'*40,version='v2')
        self.assertNotEqual(review(a)['body']['bundle_pin'],review(b)['body']['bundle_pin'])
        self.assertEqual(review(a)['body']['product'],review(b)['body']['product'])
        self.assertEqual(len(compare(a,b)['body']['affected']),3)
    def test_failures_propagate(self):
        b=starter('game-crafting');r=simulate(b,{'resources':'revert'})['simulation']['body']
        self.assertEqual([x['status'] for x in r['results']],['FIXTURE_REVERT','BLOCKED_BY_PARENT','BLOCKED_BY_PARENT'])
        with self.assertRaises(ValueError):simulate(b,{'other':'revert'})
    def test_manifest_and_bundle_rejections(self):
        for case in ('address','duplicate','mode','profile','edge','asset','origin'):
            with self.subTest(case=case):
                b=starter('nft-marketplace');m=b['manifest']
                if case=='address':m['components'][0]['locator']='0x123'
                elif case=='duplicate':m['components'][1]['locator']=m['components'][0]['locator']
                elif case=='mode':b['mode']='live'
                elif case=='profile':m['components'][0]['interface']='1'*64
                elif case=='edge':m['dependencies'].pop()
                elif case=='asset':b['profiles'][b['bindings']['market']]['inputs']['price']['decimals']=6
                else:m['origin_network']='a'*64
                with self.assertRaises(ValueError):review(b)
    def test_cli_no_overwrite_duplicate_json(self):
        with tempfile.TemporaryDirectory() as d:
            p=Path(d)/'product.json';cli=Path(__file__).with_name('contract_bundle_sdk.py')
            def run(*args):return subprocess.run([sys.executable,str(cli),*map(str,args)],capture_output=True,text=True)
            self.assertEqual(run('init','staking',p).returncode,0)
            original=p.read_bytes();self.assertEqual(run('init','staking',p).returncode,2)
            self.assertEqual(p.read_bytes(),original)
            self.assertFalse(json.loads(run('review',p).stdout)['body']['execution_authorized'])
            p.write_text('{"mode":"offline-draft","mode":"live"}')
            self.assertEqual(run('review',p).returncode,2)

class PreflightTest(unittest.TestCase):
    def fixture(self):
        x=dispatch_fixture.DispatchOutboxTest().inputs('evm')
        for row in (x['source'],x['receipt'],x['template'],x['policy']):row['network']=dict(row['network'],reference='31337')
        t=x['template'];method={'selector':'0x12345678','input_type':'uint256','mutability':'nonpayable','target_fingerprint':t['target_fingerprint']}
        t.update(function=digest(method),fee_limit=1000000);x['policy'].update(functions=[t['function']],fee_cap=1000000)
        for key in ('source','receipt','template','policy'):x[key+'_pin']=digest(x[key])
        d=build_draft(**x)
        context={'network':t['network'],'from':'0x'+'7'*40,'nonce':2,'fee_asset':t['fee_asset'],'fee_model':'eip1559-only-fixture','target_fingerprint':t['target_fingerprint'],'draft_pin':digest(d)}
        tx={'type':2,'chain_id':'31337','from':context['from'],'to':t['target'],'nonce':2,'value':0,'data':method['selector']+format(42,'064x'),'gas_limit':50000,'max_fee_per_gas':10,'max_priority_fee_per_gas':2,'access_list':[]}
        return d,method,context,tx
    def run_review(self,d,m,c,t):return preflight(d,digest(d),m,digest(m),c,digest(c),t)
    def test_exact_calldata_fee(self):
        d,m,c,t=self.fixture();r=self.run_review(d,m,c,t)
        self.assertEqual(r['body']['maximum_fee'],500000);self.assertFalse(r['body']['signing_authorized'])
        self.assertEqual(r['body']['calldata'],t['data'])
    def test_mutated_unsigned_envelope(self):
        for k,v in [('chain_id','8453'),('from','0x'+'8'*40),('to','0x'+'8'*40),('nonce',3),('value',1),('data','0x1234'),('gas_limit',100001),('max_priority_fee_per_gas',11),('access_list',[{}]),('type',0)]:
            with self.subTest(k=k):
                d,m,c,t=self.fixture();t[k]=v
                with self.assertRaises(ValueError):self.run_review(d,m,c,t)
    def test_stale_context_and_method(self):
        d,m,c,t=self.fixture();c['network']=dict(c['network'],genesis='f'*64)
        with self.assertRaises(ValueError):self.run_review(d,m,c,t)
        d,m,c,t=self.fixture();m['selector']='0x87654321'
        with self.assertRaises(ValueError):self.run_review(d,m,c,t)
        d,m,c,t=self.fixture();old=digest(d);d['output']['value']=43
        with self.assertRaises(ValueError):preflight(d,old,m,digest(m),c,digest(c),t)

if __name__=='__main__':unittest.main()
