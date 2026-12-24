import copy
import unittest
from contract_harmony import digest, fingerprint
from contract_product_studio import adapter_catalog, discover_connections, compile_template, TEMPLATES


def fixture(template):
    spec = TEMPLATES[template]
    c, p, d, b = {}, {}, {}, {}
    for i, (role, kinds) in enumerate(spec['roles'].items(), 1):
        b[role] = role
        c[role] = dict(network='base',kind=kinds[0],id=role,locator='0x'+format(i,'040x'),version='v1',artifact='a'*64,interface='b'*64)
        p[role] = dict(artifact_pin='a'*64,interface_pin='b'*64,code_sha256='c'*64,abi_sha256='d'*64,inputs={},outputs={})
    rules = {(r,o):(u,a) for r,o,u,a in spec['asset_rules']}
    for a,out,z,inp in spec['links']:
        d[z,a] = {'kind':'local'}
        u,asset = rules.get((a,out),('raw',''))
        v = dict(type='uint256',unit=u,asset=asset,decimals=18 if u=='token' else 0)
        p[a]['outputs'][out]=v
        p[z]['inputs'][inp]=copy.deepcopy(v)
    return c,d,p,b


class StudioTest(unittest.TestCase):
    def test_templates(self):
        for template in TEMPLATES:
            with self.subTest(template=template):
                c,d,p,b=fixture(template)
                r=compile_template(c,d,p,digest(p),template,b)
                self.assertEqual(len(r['body']['harmony']['body']['links']),len(TEMPLATES[template]['links']))
                self.assertFalse(r['body']['execution_authorized'])
                self.assertEqual(r['report_sha256'],digest(r['body']))
                self.assertEqual(r,compile_template(c,d,p,digest(p),template,dict(reversed(list(b.items())))))

    def test_discovery_ambiguity_and_determinism(self):
        c,d,p,b=fixture('staking')
        p['asset']['outputs']['second']=copy.deepcopy(p['asset']['outputs']['amount'])
        r=discover_connections(c,d,p,digest(p))
        g=r['body']['groups'][0]
        self.assertTrue(g['ambiguous']);self.assertTrue(g['requires_selection'])
        self.assertEqual(len(g['choices']),2)
        self.assertFalse(r['body']['auto_connected'])
        self.assertEqual(r,discover_connections(dict(reversed(list(c.items()))),d,dict(reversed(list(p.items()))),digest(p)))
        self.assertEqual(discover_connections(c,{},p,digest(p))['body']['groups'],[])
        p['vault']['inputs']['deposit_amount']['decimals']=6
        self.assertEqual(discover_connections(c,d,p,digest(p))['body']['groups'],[])

    def test_template_rejections(self):
        for case in ('missing-role','duplicate-role','missing-dependency','foreign-network','wrong-port','wrong-decimals','wrong-asset','signed-amount','raw-nft','wrong-kind','stale-pin'):
            with self.subTest(case=case):
                c,d,p,b=fixture('nft-marketplace')
                if case=='missing-role': del b['nft']
                if case=='duplicate-role': b['nft']=b['market']
                if case=='missing-dependency': d={}
                if case=='foreign-network': c['market']['network']='other'
                if case=='wrong-port': del p['market']['inputs']['price']
                if case=='wrong-decimals': p['market']['inputs']['price']['decimals']=6
                if case=='wrong-asset':
                    c['other']=dict(c['payment'],id='other',locator='0x'+'f'*40)
                    for port in (p['payment']['outputs']['amount'],p['market']['inputs']['price']):port['asset']='other'
                if case=='signed-amount':
                    for port in (p['payment']['outputs']['amount'],p['market']['inputs']['price']):port['type']='int256'
                if case=='raw-nft':
                    for port in (p['nft']['outputs']['item_id'],p['market']['inputs']['item_id']):port.update(unit='raw',asset='')
                if case=='wrong-kind': c['nft']['kind']='contract'
                with self.assertRaises(ValueError):
                    compile_template(c,d,p,'f'*64 if case=='stale-pin' else digest(p),'nft-marketplace',b)

    def test_adapter_hints_only(self):
        c,d,p,b=fixture('nft-marketplace')
        net={'base':{'family':'evm'}}
        self.assertEqual([x['id'] for x in adapter_catalog(net,c,'payment')],['erc20'])
        self.assertEqual([x['id'] for x in adapter_catalog(net,c,'nft')],['erc1155','erc721'])
        for family,kind,expected in [('solana','token','spl-token'),('cosmos','native','native-bank'),('cosmos','module','native-module')]:
            c['payment']['kind']=kind;net['base']['family']=family
            out=adapter_catalog(net,c,'payment')
            self.assertEqual([x['id'] for x in out],[expected]);self.assertFalse(out[0]['support_verified']);self.assertFalse(out[0]['execution_authorized'])

    def test_nft_identity_and_upgrade(self):
        c,d,p,b=fixture('nft-marketplace')
        old=fingerprint(c['market'],p['market'],c)
        c['nft']['locator']='0x'+'9'*40
        self.assertNotEqual(old,fingerprint(c['market'],p['market'],c))
        p['market']['inputs']['item_id']['decimals']=1
        with self.assertRaises(ValueError):fingerprint(c['market'],p['market'],c)

    def test_discovery_bounds(self):
        import contract_product_studio as studio
        from unittest.mock import patch
        c,d,p,b=fixture('staking')
        with patch.object(studio,'MAX_COMPARISONS',0),self.assertRaises(ValueError):discover_connections(c,d,p,digest(p))
        with patch.object(studio,'MAX_SUGGESTIONS',0),self.assertRaises(ValueError):discover_connections(c,d,p,digest(p))

if __name__=='__main__':unittest.main()
