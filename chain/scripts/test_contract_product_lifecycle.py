import copy
import unittest
from contract_harmony import digest
from contract_product_studio import compile_template
from contract_product_lifecycle import SCHEMA, review_catalog, rehearse_product, review_upgrade
from test_contract_product_studio import fixture


def listing():
    return dict(id='governor',publisher='alice',revision=1,previous='',artifact_pin='a'*64,interface_pin='b'*64,license='MIT',audit_pin='')


def snapshot():
    c,d,p,_=fixture('game-crafting')
    return dict(origin_pin='9'*64,components=c,networks={'base':{'family':'evm','runtime_version':'v1'}},
                dependencies=[dict(caller=a,target=b,kind='local',evidence_pin='') for a,b in d],profiles=p)


class LifecycleTest(unittest.TestCase):
    def test_catalog_history(self):
        a=listing(); b=dict(a,revision=2,previous=digest([SCHEMA,'listing',a]),artifact_pin='c'*64)
        rows=[a,b]; out=review_catalog(rows,digest(rows))['body']
        self.assertEqual(out['heads'][0]['revision'],2);self.assertEqual(out['revision_count'],2)
        self.assertFalse(out['audit_verified']);self.assertFalse(out['trade_authorized'])
        for name,value in [('publisher','bob'),('revision',3),('previous','f'*64),('license',''),('artifact_pin','0'*64)]:
            with self.subTest(name=name):
                bad=[a,dict(b,**{name:value})]
                with self.assertRaises(ValueError):review_catalog(bad,digest(bad))
        with self.assertRaises(ValueError):review_catalog(rows,'f'*64)

    def test_twin_all_templates(self):
        from contract_product_studio import TEMPLATES
        for template in TEMPLATES:
            with self.subTest(template=template):
                c,d,p,b=fixture(template); product=compile_template(c,d,p,digest(p),template,b)
                scenario=dict(product_pin=product['report_sha256'],outcomes={k:'ok' for k in b.values()})
                result=rehearse_product(c,d,p,digest(p),template,b,scenario,digest(scenario))['body']
                self.assertTrue(result['scenario_complete']);self.assertFalse(result['vm_executed'])
                self.assertFalse(result['deployment_authorized'])

    def test_twin_failure_and_stale(self):
        c,d,p,b=fixture('game-crafting'); template='game-crafting'
        product=compile_template(c,d,p,digest(p),template,b)
        scenario=dict(product_pin=product['report_sha256'],outcomes=dict(resources='revert',forge='ok',items='ok'))
        def run():return rehearse_product(c,d,p,digest(p),template,b,scenario,digest(scenario))['body']
        self.assertEqual([x['status'] for x in run()['results']],['FIXTURE_REVERT','BLOCKED_BY_PARENT','BLOCKED_BY_PARENT'])
        c['forge']['version']='v2'
        with self.assertRaises(ValueError):run()

    def test_upgrade_transitive_and_asset(self):
        a=snapshot();b=copy.deepcopy(a);b['components']['resources']['version']='v2'
        out=review_upgrade(a,b,digest(a),digest(b))['body']
        self.assertEqual(out['changed'],['resources']);self.assertEqual(out['affected'],['forge','items','resources'])
        self.assertFalse(out['upgrade_authorized'])
        b=copy.deepcopy(a);b['components']['items']['locator']='0x'+'9'*40
        out=review_upgrade(a,b,digest(a),digest(b))['body']
        self.assertIn('forge',out['changed']) # collection identity included in port pin

    def test_upgrade_edges_runtime_and_origin(self):
        a=snapshot();b=copy.deepcopy(a)
        self.assertFalse(review_upgrade(a,b,digest(a),digest(b))['body']['review_required'])
        b['dependencies'].pop();self.assertTrue(review_upgrade(a,b,digest(a),digest(b))['body']['review_required'])
        b=copy.deepcopy(a);b['networks']['base']['runtime_version']='v2'
        self.assertEqual(len(review_upgrade(a,b,digest(a),digest(b))['body']['affected']),3)
        b['origin_pin']='8'*64
        with self.assertRaises(ValueError):review_upgrade(a,b,digest(a),digest(b))
        with self.assertRaises(ValueError):review_upgrade(a,a,digest(a),'f'*64)

if __name__=='__main__':unittest.main()
