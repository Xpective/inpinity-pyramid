import unittest
from event_finality_gateway import classify, digest, interaction_graph, EVM_SCHEMA


def event(i=0, block='b', chain='1'):
    e = dict(schema=EVM_SCHEMA, chain_id=chain, genesis_hash='0x'+'a'*64,
             transaction_hash='0x'+'c'*64, block_hash='0x'+block*64,
             receipt_log_index=i, address='0x'+str(i+1)*40, data='0x')
    e['event_id'] = digest([EVM_SCHEMA, chain, e['genesis_hash'], e['transaction_hash'], i])
    e['content_sha256'] = digest(e)
    return e


def trust(e, verdict='finalized'):
    return {**{k:e[k] for k in ('event_id','content_sha256','block_hash')}, 'verdict': verdict}


class FinalityTest(unittest.TestCase):
    def test_statuses(self):
        e=event()
        self.assertEqual(classify(e)['status'], 'observed')
        for status in ('included','finalized','orphaned'):
            with self.subTest(status=status):
                out=classify(e, trust(e,status))
                self.assertEqual(out['status'],status)
                self.assertFalse(out['settlement_authorized'])

    def test_reorg_and_tamper(self):
        e=event(); other=event(block='d')
        self.assertEqual(e['event_id'],other['event_id'])
        self.assertNotEqual(e['content_sha256'],other['content_sha256'])
        with self.assertRaises(ValueError): classify(other,trust(e))
        e['data']='0x01'
        with self.assertRaises(ValueError): classify(e)

    def test_graph(self):
        a,b=event(),event(1)
        edge=dict(source=a['event_id'],target=b['event_id'],kind='call-trace')
        pin=digest(['inpinity.interaction-edge.v1',edge,a['content_sha256'],b['content_sha256']])
        ev={'events':{x['event_id']:trust(x) for x in (a,b)},'edge_pins':{pin}}
        out=interaction_graph([a,b],[edge],ev)
        self.assertEqual(len(out['edges']),1)
        self.assertEqual(out,interaction_graph([b,a],[edge],ev))
        self.assertEqual(interaction_graph([a,b],[],ev)['edges'],[])
        for name,rows,edges,evidence in [
            ('unattested',[a,b],[edge],dict(ev,edge_pins=set())),
            ('duplicate edge',[a,b],[edge,edge],ev),
            ('duplicate node',[a,a],[edge],ev),
            ('unfinalized',[a,b],[edge],dict(ev,events={a['event_id']:trust(a)})),
            ('unknown endpoint',[a],[edge],ev),
        ]:
            with self.subTest(name=name), self.assertRaises(ValueError): interaction_graph(rows,edges,evidence)

    def test_cross_chain_denied(self):
        a,b=event(),event(1,chain='2')
        edge=dict(source=a['event_id'],target=b['event_id'],kind='message-link')
        pin=digest(['inpinity.interaction-edge.v1',edge,a['content_sha256'],b['content_sha256']])
        ev={'events':{x['event_id']:trust(x) for x in (a,b)},'edge_pins':{pin}}
        with self.assertRaises(ValueError): interaction_graph([a,b],[edge],ev)


if __name__=='__main__': unittest.main()
