import copy
import unittest
from contract_harmony import fingerprint, review_links, replay_window, digest, propose_link
from test_event_finality_gateway import event, trust


class HarmonyTest(unittest.TestCase):
    def fixture(self):
        cs = {k:dict(network='base',kind='token' if k=='token' else 'contract',id=k,locator='0x'+str(i)*40,version='v1',artifact='a'*64,interface='b'*64) for i,k in enumerate(('token','forge','shop'),1)}
        dep = {('shop','forge'):{'kind':'local'}}
        port = dict(type='uint256',unit='token',decimals=18,asset='token')
        def p(inputs,outputs):
            return dict(artifact_pin='a'*64,interface_pin='b'*64,code_sha256='c'*64,abi_sha256='d'*64,inputs=inputs,outputs=outputs)
        profiles = {'forge':p({}, {'amount':port}), 'shop':p({'price':copy.deepcopy(port)}, {})}
        link = dict(source='forge',output='amount',target='shop',input='price',source_fingerprint=fingerprint(cs['forge'],profiles['forge'],cs),target_fingerprint=fingerprint(cs['shop'],profiles['shop'],cs))
        return cs,dep,profiles,link

    def test_connection(self):
        c,d,p,l = self.fixture()
        out = review_links(c,d,p,digest(p),[l])
        self.assertTrue(out['body']['declarations_match'])
        self.assertFalse(out['body']['execution_authorized'])
        self.assertEqual(out['report_sha256'],digest(out['body']))

    def test_simple_proposal(self):
        c,d,p,l = self.fixture()
        self.assertEqual(propose_link(c,d,p,digest(p),'forge','amount','shop','price'), l)
        with self.assertRaises(ValueError):
            propose_link(c,d,p,digest(p),'forge','unknown','shop','price')

    def test_incompatible(self):
        for case in ('decimals','unit','asset','type','version','code','abi','network','dependency','duplicate','profile-pin','asset-upgrade'):
            with self.subTest(case=case):
                c,d,p,l = self.fixture()
                if case in ('decimals','unit','asset','type'):
                    if case=='asset': c['other-token']=dict(c['token'], id='other-token', locator='0x'+'9'*40)
                    port=p['shop']['inputs']['price']
                    port[case]={'decimals':6,'unit':'raw','asset':'other-token','type':'int256'}[case]
                    if case=='unit': port['asset']=''
                    l['target_fingerprint']=fingerprint(c['shop'],p['shop'],c)
                if case=='version': c['shop']['version']='v2'
                if case=='code': p['shop']['code_sha256']='e'*64
                if case=='abi': p['shop']['abi_sha256']='e'*64
                if case=='network':
                    c['shop']['network']='other' # stale and foreign token
                if case=='asset-upgrade': c['token']['locator']='0x'+'8'*40
                if case=='dependency': d={}
                with self.assertRaises(ValueError):
                    review_links(c,d,p,'f'*64 if case=='profile-pin' else digest(p),[l,l] if case=='duplicate' else [l])

    def test_replay(self):
        a,b=event(),event(1)
        for e in (a,b):
            e['height']='12';e['transaction_index']=0
            del e['content_sha256'];e['content_sha256']=digest(e)
        ev={e['event_id']:trust(e) for e in (a,b)}
        rows=[a,b]; prior='1'*64
        full=replay_window(rows,ev,digest(rows),prior)
        first=replay_window([a],ev,digest([a]),prior)
        second=replay_window([b],ev,digest([b]),first['head'])
        self.assertEqual(full['head'],second['head'])
        self.assertFalse(full['completeness_proven'])
        for case, r, proof, expected in [('duplicate',[a,a],ev,digest([a,a])),('order',[b,a],ev,digest([b,a])),('unfinalized',rows,{a['event_id']:trust(a)},digest(rows)),('missing', [a],ev,digest(rows))]:
            with self.subTest(case=case),self.assertRaises(ValueError): replay_window(r,proof,expected,prior)

if __name__=='__main__': unittest.main()
