import http.client
import json
from pathlib import Path
import tempfile
import threading
import unittest
from unittest.mock import patch
import subprocess
import ai_bridge
from server import Server


class AIStudioTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.calls = []
        def reader(root, op, data):
            self.calls.append((op,data))
            if op == 'audit': raise OSError()
            return {'operation':op}
        self.server = Server(0, Path(self.temp.name), ai_reader=reader)
        thread = threading.Thread(target=self.server.serve_forever, daemon=True)
        thread.start()
        self.addCleanup(self.temp.cleanup)
        self.addCleanup(self.server.server_close)
        self.addCleanup(thread.join)
        self.addCleanup(self.server.shutdown)
        self.headers = {'X-Inpinity-AI':'1','Origin':f'http://127.0.0.1:{self.server.server_port}','Content-Type':'application/json'}
        self.data = {'language':'de','word':'Maus','sentence':'Die Maus frisst Käse.'}

    def request(self, path, method='GET', data=None, headers=None):
        c=http.client.HTTPConnection('127.0.0.1',self.server.server_port,timeout=5)
        try:
            c.request(method,path,body=None if data is None else json.dumps(data),headers=headers or {})
            r=c.getresponse(); return r.status,json.loads(r.read())
        finally: c.close()

    def test_celestial_lab_read_only(self):
        import hashlib
        path = "/api/v1/ai/celestial-lab"
        self.server.root = Path(__file__).resolve().parents[2]
        raw = (self.server.root/"chain/x/pyramid/celestial/testdata/bright_stars_v1.json").read_bytes()
        pin = hashlib.sha256(b"inpinity.celestial.catalog.v1\x00"+raw).hexdigest()
        data = {"catalogue_pin":pin,"stars":["hip:102098","hip:91262","hip:97649"],"slots":"1000000"}
        self.assertEqual(self.request(path,"POST",data)[0],403)
        self.assertEqual(self.request(path,"POST",data,dict(self.headers,Origin="https://invalid.test"))[0],403)
        for bad in [dict(data,home="/tmp"),dict(data,stars=["hip:102098"]*3),
                    dict(data,stars=[[], "hip:91262","hip:97649"]),dict(data,slots=1000000),
                    dict(data,slots="18446744073709551615"),dict(data,catalogue_pin="bad")]:
            self.assertEqual(self.request(path,"POST",bad,self.headers)[0],400)
        self.assertEqual(self.calls,[])
        self.server.ai_reader = ai_bridge.run
        with patch.dict("os.environ",HOME=self.temp.name):
            status, report = self.request(path,"POST",data,self.headers)
            self.assertEqual(status,200)
            self.assertEqual(report["focus"]["sides_arcsec"],[85850,123103,136850])
            self.assertFalse(report["learning_mutated"])
            self.assertFalse(report["promoted"])
            self.assertFalse((Path(self.temp.name)/".inpinity-ai").exists())
            self.assertEqual(self.request(path,"POST",dict(data,catalogue_pin="0"*64),self.headers)[0],503)

    def test_private_visual_service(self):
        path = "/api/v1/ai/visual-memory"
        data = {"op": "status"}
        self.assertEqual(self.request(path, "POST", data, self.headers)[0], 405)
        self.server.visual_memory_enabled = True
        bad = dict(self.headers, Origin="https://invalid.test")
        self.assertEqual(self.request(path, "POST", data, bad)[0], 403)
        self.server.root = Path(__file__).resolve().parents[2]
        self.server.ai_reader = ai_bridge.run
        with patch.dict("os.environ", HOME=self.temp.name):
            status, result = self.request(path, "POST", data, self.headers)
            self.assertEqual(status, 200)
            self.assertEqual(result["stats"]["images"], 0)
            self.assertEqual(self.request(path, "POST", dict(data, file="x"), self.headers)[0], 400)

    def test_studio_capabilities_and_integration(self):
        for op in ("studio", "chain-check", "integrate"):
            self.assertEqual(self.request("/api/v1/ai/"+op)[0], 403)
        fetch = lambda op: self.request("/api/v1/ai/"+op, headers=self.headers)
        self.assertEqual(fetch("studio"), (200, dict(coach=False, visual=False, research=False, inbox=False)))
        self.server.word_coach_enabled = True
        self.assertTrue(fetch("studio")[1]["coach"])
        self.assertEqual(fetch("integrate")[0], 200)
        self.assertEqual(ai_bridge.arguments("integrate"), ["integrate"])
        with self.assertRaises(ValueError):
            ai_bridge.arguments("integrate", {"candidate": "/tmp/x"})
        self.assertEqual(fetch("integrate?scenario=x")[0], 400)

    def test_studio_uses_live_chain_checks(self):
        from test_local_check import fixture
        from server import ROUTES
        data = fixture()
        routes = {route: name.split("/", 3)[-1] for name, route in ROUTES.items()}
        self.server.reader = lambda port, path: data[routes[port, path]]
        check = lambda: self.request("/api/v1/ai/chain-check", headers=self.headers)
        with patch("server.reference", return_value=data["reference"]):
            self.assertEqual(check(), (200, dict(height="2154", validators=1, slots=1000000)))
            data["genesis"]["slot_count"] = 10
            self.assertEqual(check()[0], 409)
            del data["genesis"]
            self.assertEqual(check()[0], 503)

    def test_coach_requires_opt_in_and_explicit_confirmation(self):
        path = '/api/v1/ai/coach'
        self.assertEqual(self.request(path,'POST',self.data,self.headers)[0],405)
        self.server.word_coach_enabled = True
        self.assertEqual(self.request(path,'POST',self.data,self.headers)[0],200)
        self.assertEqual(self.request(path,'POST',self.data,dict(self.headers,Origin='https://invalid.test'))[0],403)
        self.assertEqual(self.request(path,'POST',dict(self.data,file='/tmp/a'),self.headers)[0],400)
        data = dict(self.data,preview='a'*64,experience='Tier',confirm=True)
        for invalid in [dict(data,confirm=1),dict(data,experience=''),dict(data,preview='x'),
                        dict(data,experience='a'*121),dict(data,choice='b'*64)]:
            self.assertEqual(self.request(path+'-confirm','POST',invalid,self.headers)[0],400)
        self.assertEqual(self.request(path+'-confirm','POST',data,self.headers)[0],200)
        self.assertEqual(self.request(path+'-discover','POST',{'language':'de'},self.headers)[0],200)
        self.assertEqual(self.request(path+'-index','POST',data,self.headers)[0],405)

    def test_register_needs_local_opt_in(self):
        path = "/api/v1/ai/coach-archive"
        data = {"op":"search","query":"Zug"}
        self.assertEqual(self.request(path,"POST",data,self.headers)[0],405)
        self.server.word_coach_enabled = True
        self.assertEqual(self.request(path,"POST",data,dict(self.headers,Origin="https://invalid.test"))[0],403)
        self.assertEqual(self.request(path,"POST",data,self.headers)[0],200)

    def test_coach_real_roundtrip(self):
        self.server.word_coach_enabled = True
        self.server.root = Path(__file__).resolve().parents[2]
        self.server.ai_reader = ai_bridge.run
        path = '/api/v1/ai/coach'
        with patch.dict('os.environ', HOME=self.temp.name):
            code, before = self.request(path,'POST',self.data,self.headers)
            self.assertEqual(code,200)
            self.assertFalse(before['learning_mutated'])
            data = dict(self.data,preview=before['preview'],experience='Tier',confirm=True)
            code, result = self.request(path+'-confirm','POST',data,self.headers)
            self.assertEqual(code,200)
            self.assertTrue(result['learning_mutated'])
            self.assertFalse(result['main_ledger_changed'])
            self.assertEqual(self.request(path,'POST',self.data,self.headers)[1]['local'],'Tier')
            self.assertFalse((Path(self.temp.name)/'.inpinity-ai/learning-core/lessons.sqlite').exists())

    def test_reads_and_offline(self):
        self.assertEqual(self.request('/api/v1/ai/memory',headers=self.headers)[0],200)
        self.assertEqual(self.request('/api/v1/ai/audit',headers=self.headers)[0],503)
        self.assertEqual(self.request('/api/v1/ai/memory')[0],403)
        self.assertEqual(self.request('/api/v1/ai/memory?home=/tmp',headers=self.headers)[0],400)
        self.assertEqual(self.calls,[('memory',None),('audit',None)])

    def test_query_and_write_rejection(self):
        self.assertEqual(self.request('/api/v1/ai/ask','POST',self.data,self.headers)[0],200)
        self.assertEqual(self.request('/api/v1/ai/learn','POST',self.data,self.headers)[0],405)
        self.assertEqual(self.request('/api/v1/ai/ask','PUT',self.data,self.headers)[0],405)
        self.assertEqual(self.request('/api/v1/ai/ask','POST',dict(self.data,home='/tmp'),self.headers)[0],400)
        self.assertEqual(self.request('/api/v1/ai/ask','POST',dict(self.data,sentence='x'*1001),self.headers)[0],400)
        self.assertEqual(self.request('/api/v1/ai/ask','POST',self.data,dict(self.headers,Origin='https://evil.test'))[0],403)
        self.assertEqual(self.calls,[('ask',self.data)])

    def test_fixed_cli_arguments(self):
        args=ai_bridge.arguments('ask',dict(self.data,word='--home=/tmp'))
        self.assertIn('--word=--home=/tmp',args)
        self.assertNotIn('--home=/tmp',args)
        with self.assertRaises(ValueError): ai_bridge.arguments('train',self.data)
        with self.assertRaises(ValueError): ai_bridge.arguments('ask',dict(self.data,language='--home'))

    def test_curiosity_read_only_route(self):
        path = '/api/v1/ai/curiosity'
        self.assertEqual(self.request(path, headers=self.headers), (200, {'operation':'curiosity'}))
        self.assertEqual(self.request(path)[0],403)
        self.assertEqual(self.request(path+'?limit=50', headers=self.headers)[0],400)
        self.assertEqual(self.request(path,'POST',{},self.headers)[0],405)
        self.assertEqual(self.calls,[('curiosity',None)])

    def test_curiosity_fixed_budget(self):
        self.assertEqual(ai_bridge.arguments('curiosity'), ['curiosity','--limit','10','--minutes','60'])
        with self.assertRaises(ValueError):
            ai_bridge.arguments('curiosity', {'limit':50})
        with self.assertRaises(ValueError):
            ai_bridge.arguments('curiosity', {'demo':True})

    def test_contextual_questions_route(self):
        path = '/api/v1/ai/contextual-questions'
        self.assertEqual(ai_bridge.arguments('contextual-questions'), ['contextual-questions'])
        self.assertEqual(self.request(path,headers=self.headers)[0],200)
        self.assertEqual(self.request(path)[0],403)
        self.assertEqual(self.request(path,'POST',{},self.headers)[0],405)
        self.assertEqual(self.request(path+'?home=/tmp',headers=self.headers)[0],400)
        self.assertEqual(self.calls,[('contextual-questions',None)])

    def test_answer_inbox_opt_in(self):
        path = '/api/v1/ai/answer-inbox'
        self.assertEqual(self.request(path,headers=self.headers),(200,{'enabled':False,'answers':[]}))
        self.assertEqual(self.request(path)[0],403)
        self.assertEqual(self.request(path,'POST',{},self.headers)[0],405)

    def test_answer_inbox_submission(self):
        from answer_inbox import Inbox
        from test_answer_inbox import fixture
        self.server.answer_inbox = Inbox(Path(self.temp.name)/'private'/'inbox.sqlite')
        self.server.ai_reader = lambda root,op,data: fixture()
        path = '/api/v1/ai/answer-inbox'
        report = self.request('/api/v1/ai/contextual-questions',headers=self.headers)[1]
        data = {'task_id':'a'*64,'snapshot_sha256':report['questions'][0]['snapshot_sha256'],
                'answer':'Sitzplatz','source':'Beispiel'}
        self.assertEqual(self.request(path,'POST',data,dict(self.headers,Origin='https://evil.test'))[0],403)
        status,rec=self.request(path,'POST',data,self.headers)
        self.assertEqual(status,200)
        self.assertEqual(rec['status'],'pending_review')
        self.assertEqual(self.request(path,headers=self.headers)[1]['answers'],[rec])
        self.assertEqual(self.request(path,'POST',dict(data,answer='Other'),self.headers)[0],409)

    def test_answer_review_read_only(self):
        from answer_inbox import Inbox
        from test_answer_review import fixture
        from answer_inbox import snapshot
        self.server.answer_inbox = Inbox(Path(self.temp.name)/'private'/'inbox.sqlite')
        _,report = fixture()
        self.server.ai_reader = lambda root,op,data: report
        q=report['questions'][0]
        record=self.server.answer_inbox.submit({'task_id':q['id'],'snapshot_sha256':snapshot(report,q),
            'answer':'Manual section 4','source':'Manual'},report)
        before=self.server.answer_inbox.list()
        path='/api/v1/ai/answer-review'
        data={'answer_id':record['id']}
        self.assertEqual(self.request(path,'POST',data,dict(self.headers,Origin='https://evil.test'))[0],403)
        status,result=self.request(path,'POST',data,self.headers)
        self.assertEqual(status,200)
        self.assertIn('existing_reference_mentioned',result['flags'])
        self.assertFalse(result['admitted'])
        self.assertEqual(self.request(path,'POST',{'answer_id':'b'*64},self.headers)[0],404)
        self.assertEqual(self.request(path,'POST',dict(data,approve=True),self.headers)[0],400)
        self.assertEqual(self.server.answer_inbox.list(),before)
        self.server.answer_inbox=None
        self.assertEqual(self.request(path,'POST',data,self.headers)[0],405)

    def test_followup_dialogue_route(self):
        from answer_inbox import Inbox, snapshot
        from test_answer_review import fixture
        self.server.answer_inbox=Inbox(Path(self.temp.name)/'private'/'inbox.sqlite')
        _,report=fixture()
        self.server.ai_reader=lambda root,op,data: report
        q=report['questions'][0]
        record=self.server.answer_inbox.submit({'task_id':q['id'],'snapshot_sha256':snapshot(report,q),
            'answer':'Manual section 4','source':'Manual'},report)
        review=self.request('/api/v1/ai/answer-review','POST',{'answer_id':record['id']},self.headers)[1]
        data={'answer_id':record['id'],'review_sha256':review['review_sha256'],'index':0,
              'answer':'Specific passage','source':'Manual'}
        path='/api/v1/ai/followup-reply'
        self.assertEqual(self.request(path,'POST',data,dict(self.headers,Origin='https://evil.test'))[0],403)
        status,row=self.request(path,'POST',data,self.headers)
        self.assertEqual(status,200)
        self.assertFalse(row['learning_mutated'])
        self.assertEqual(self.request('/api/v1/ai/answer-review','POST',{'answer_id':record['id']},self.headers)[1]['replies'],[row])
        self.assertEqual(self.request(path,'POST',dict(data,answer='Changed'),self.headers)[0],400)
        self.assertEqual(self.server.answer_inbox.list(),[record])
        self.server.answer_inbox=None
        self.assertEqual(self.request(path,'POST',data,self.headers)[0],405)

    def test_pyramid_lab_route(self):
        path='/api/v1/ai/pyramid-lab'
        data={'digits':'00888'}
        self.assertEqual(ai_bridge.arguments('pyramid-lab',data),['pyramid-lab','--digits=00888'])
        self.assertEqual(ai_bridge.arguments('pyramid-lab',{}),['pyramid-lab'])
        self.assertEqual(self.request(path,'POST',data,self.headers)[0],200)
        self.assertEqual(self.request(path,'POST',data,dict(self.headers,Origin='https://evil.test'))[0],403)
        self.assertEqual(self.request(path,'POST',dict(data,home='/tmp'),self.headers)[0],400)
        self.assertEqual(self.calls,[('pyramid-lab',data)])

    def test_research_archive_opt_in(self):
        base='/api/v1/ai/'
        data={'report_id':'a'*64}
        self.assertEqual(self.request(base+'research-status',headers=self.headers)[0],403)
        self.assertEqual(self.request(base+'research-show','POST',data,self.headers)[0],405)
        self.server.research_review_enabled=True
        self.assertEqual(self.request(base+'research-status')[0],403)
        self.assertEqual(self.request(base+'research-status',headers=self.headers)[0],200)
        self.assertEqual(self.request(base+'research-show','POST',data,self.headers)[0],200)
        self.assertEqual(self.request(base+'research-show','POST',data,dict(self.headers,Origin='https://evil.test'))[0],403)
        self.assertEqual(self.request(base+'research-show','POST',dict(data,home='/tmp'),self.headers)[0],400)
        self.assertEqual(self.request(base+'research-prepare','POST',{},self.headers)[0],405)
        self.assertEqual(self.calls,[('research-status',None),('research-show',data)])

    def test_word_transfer_and_simulation_read_routes(self):
        operations=('research-word-lesson-preview','research-word-reward-preview','research-word-reward-status')
        data=dict(question_id='a'*64,answer_id='b'*64,review_id='c'*64,
                  language='de',word='Japan',sentence='Japan ist ein Land.')
        for op in operations:
            body={} if op.endswith('-status') else data
            self.assertEqual(self.request('/api/v1/ai/'+op,'POST',body,self.headers)[0],405)
        self.server.research_review_enabled=True
        for op in operations:
            path='/api/v1/ai/'+op
            body={} if op.endswith('-status') else data
            self.assertEqual(self.request(path,'POST',body,self.headers)[0],200)
            self.assertEqual(self.request(path,'POST',body,dict(self.headers,Origin='https://evil.test'))[0],403)
            self.assertEqual(self.request(path,'POST',dict(body,confirm=True),self.headers)[0],400)
            self.assertEqual(self.request(path,'PUT',body,self.headers)[0],405)
        for op in operations[:2]:
            for bad in (dict(data,review_id='bad'),dict(data,sentence=''),dict(data,sentence='x'*601),
                        dict(data,home='/tmp'),dict(data,preview_id='d'*64),dict(data,related='Japans')):
                self.assertEqual(self.request('/api/v1/ai/'+op,'POST',bad,self.headers)[0],400)
            command='pyramid-word-lesson' if op==operations[0] else 'pyramid-word-reward'
            self.assertEqual(ai_bridge.arguments(op,data),
                [command,'preview','--review-id='+'c'*64,'--sentence=Japan ist ein Land.',
                 '--question-id='+'a'*64,'--answer-id='+'b'*64,'--language=de','--word=Japan'])
        self.assertEqual(ai_bridge.arguments(operations[2],{}),['pyramid-word-reward','status'])
        for op in ('research-word-lesson-apply','research-word-reward-record'):
            self.assertEqual(self.request('/api/v1/ai/'+op,'POST',data,self.headers)[0],405)
            with self.assertRaises(ValueError):
                ai_bridge.arguments(op,data)
        self.assertEqual(self.calls,[(operations[0],data),(operations[1],data),(operations[2],{})])

    def test_research_control_read_only(self):
        path='/api/v1/ai/research-control'
        self.assertEqual(self.request(path,'POST',{},self.headers)[0],405)
        self.server.research_review_enabled=True
        self.assertEqual(self.request(path,'POST',{},self.headers)[0],200)
        self.assertEqual(self.request(path,'POST',{},dict(self.headers,Origin='https://evil.test'))[0],403)
        for bad in (dict(confirm=True),dict(home='/tmp'),dict(action='apply'),[]):
            self.assertEqual(self.request(path,'POST',bad,self.headers)[0],400)
        self.assertEqual(self.request(path,'PUT',{},self.headers)[0],405)
        self.assertEqual(self.calls,[('research-control',{})])
        self.assertEqual(ai_bridge.arguments('research-control',{}),['research-control'])

    def test_word_review_routes(self):
        status='/api/v1/ai/research-word-review-status'
        decide='/api/v1/ai/research-word-review-decide'
        ids=dict(question_id='a'*64,answer_id='b'*64)
        data=dict(ids,preflight_id='c'*64,decision='accepted_proposal',note='Quelle geprüft',
                  confirm=True,language='de',word='Japan')
        self.assertEqual(self.request(decide,'POST',data,self.headers)[0],405)
        self.server.research_review_enabled=True
        for path,body in ((status,ids),(decide,data)):
            self.assertEqual(self.request(path,'POST',body,self.headers)[0],200)
            self.assertEqual(self.request(path,'POST',body,dict(self.headers,Origin='https://evil.test'))[0],403)
        for bad in (dict(data,confirm=False),dict(data,decision='admit'),dict(data,note=''),
                    dict(data,preflight_id='bad'),dict(data,home='/tmp'),dict(data,related='Japans')):
            self.assertEqual(self.request(decide,'POST',bad,self.headers)[0],400)
        self.assertEqual(self.request(status,'POST',dict(ids,note='x'),self.headers)[0],400)
        self.assertEqual(self.calls,[('research-word-review-status',ids),('research-word-review-decide',data)])
        self.assertEqual(ai_bridge.arguments('research-word-review-decide',data),
                         ['pyramid-word-review','decide','--preflight-id='+'c'*64,
                          '--decision=accepted_proposal','--note=Quelle geprüft','--confirm',
                          '--question-id='+'a'*64,'--answer-id='+'b'*64,'--language=de','--word=Japan'])

    def test_word_preflight_route(self):
        path='/api/v1/ai/research-word-preflight'
        data=dict(question_id='a'*64,answer_id='b'*64,language='de',word='Japan')
        self.assertEqual(self.request(path,'POST',data,self.headers)[0],405)
        self.server.research_review_enabled=True
        self.assertEqual(self.request(path,'POST',data,self.headers)[0],200)
        self.assertEqual(self.request(path,'POST',data,dict(self.headers,Origin='https://evil.test'))[0],403)
        for bad in (dict(data,answer_id='bad'),dict(data,question_id=[]),dict(data,confirm=True),
                    dict(data,home='/tmp'),dict(data,related='Japans'),dict(data,word='')):
            self.assertEqual(self.request(path,'POST',bad,self.headers)[0],400)
        self.assertEqual(self.calls,[('research-word-preflight',data)])
        self.assertEqual(ai_bridge.arguments('research-word-preflight',data),
                         ['pyramid-word-preflight','--question-id='+'a'*64,'--answer-id='+'b'*64,
                          '--language=de','--word=Japan'])

    def test_word_answer_routes(self):
        status='/api/v1/ai/research-word-answer-status'
        submit='/api/v1/ai/research-word-answer-submit'
        q={'question_id':'a'*64}
        data=dict(q,report_id='b'*64,answer='Land',source='fixture',confirm=True,language='de',word='Japan')
        self.assertEqual(self.request(submit,'POST',data,self.headers)[0],405)
        self.server.research_review_enabled=True
        for path,body in ((status,q),(submit,data)):
            self.assertEqual(self.request(path,'POST',body,self.headers)[0],200)
            self.assertEqual(self.request(path,'POST',body,dict(self.headers,Origin='https://evil.test'))[0],403)
        for bad in (dict(data,confirm=False),dict(data,answer=''),dict(data,source='x'*201),
                    dict(data,question_id='bad'),dict(data,report_id='bad'),dict(data,home='/tmp'),
                    dict(data,related='Japans')):
            self.assertEqual(self.request(submit,'POST',bad,self.headers)[0],400)
        self.assertEqual(self.request(status,'POST',dict(q,answer='x'),self.headers)[0],400)
        self.assertEqual(self.calls,[('research-word-answer-status',q),('research-word-answer-submit',data)])
        self.assertEqual(ai_bridge.arguments('research-word-answer-submit',data),
                         ['pyramid-word-answers','submit','--question-id='+'a'*64,'--report-id='+'b'*64,
                          '--answer=Land','--source=fixture','--confirm','--language=de','--word=Japan'])

    def test_research_word_dna_read_only(self):
        path='/api/v1/ai/research-word-dna'
        single={'language':'de','word':'Japan'}
        pair=dict(single,related='Japans',related_language='de')
        self.assertEqual(self.request(path,'POST',single,self.headers)[0],405)
        self.server.research_review_enabled=True
        for data in (single,pair):
            self.assertEqual(self.request(path,'POST',data,self.headers)[0],200)
            self.assertEqual(self.request(path,'POST',data,dict(self.headers,Origin='https://evil.test'))[0],403)
        for bad in (dict(single,related='Japans'),dict(single,word=' '),
                    dict(single,word='x'*65),dict(single,language='arc'),
                    dict(single,word=[]),dict(pair,related_language=[]),
                    dict(pair,home='/tmp'),dict(pair,related='a\nb')):
            self.assertEqual(self.request(path,'POST',bad,self.headers)[0],400)
        self.assertEqual(self.calls,[('research-word-dna',single),('research-word-dna',pair)])
        self.assertEqual(ai_bridge.arguments('research-word-dna',single),
                         ['pyramid-word-dna','--language=de','--word=Japan'])
        self.assertEqual(ai_bridge.arguments('research-word-dna',pair),
                         ['pyramid-word-dna','--language=de','--word=Japan','--related=Japans','--related-language=de'])

    def test_research_decoder_read_only(self):
        path='/api/v1/ai/research-decoder'
        data={'slots':[75,92,111,132,155,180],'source_mode':'hybrid','languages':['de','grc','he']}
        self.assertEqual(self.request(path,'POST',data,self.headers)[0],405)
        self.server.research_review_enabled=True
        self.assertEqual(self.request(path,'POST',data,self.headers)[0],200)
        for bad in (dict(data,slots=[]),dict(data,slots=[1,1]),dict(data,slots=[True]),
                    dict(data,slots=[1000001]),dict(data,slots=list(range(1,34))),
                    dict(data,source_mode='both'),dict(data,languages=[[]]),dict(data,home='/tmp')):
            self.assertEqual(self.request(path,'POST',bad,self.headers)[0],400)
        self.assertEqual(self.request(path,'POST',data,dict(self.headers,Origin='https://evil.test'))[0],403)
        self.assertEqual(self.calls,[('research-decoder',data)])
        self.assertEqual(ai_bridge.arguments('research-decoder',data),
                         ['pyramid-decoder','--slots=75,92,111,132,155,180','--source-mode=hybrid','--languages','de','grc','he'])

    def test_research_word_network_read_only(self):
        path='/api/v1/ai/research-word-network'
        data={'languages':['de','grc','he'],'word':'Japan'}
        self.assertEqual(self.request(path,'POST',data,self.headers)[0],405)
        self.server.research_review_enabled=True
        self.assertEqual(self.request(path,'POST',data,self.headers)[0],200)
        for bad in ({'languages':[]},{'languages':['de','de']},{'languages':['de','arc']},
                    {'languages':'de'},{'languages':[[]]},dict(data,word='x'*65),
                    dict(data,word=' '),dict(data,home='/tmp')):
            self.assertEqual(self.request(path,'POST',bad,self.headers)[0],400)
        self.assertEqual(self.request(path,'POST',data,dict(self.headers,Origin='https://evil.test'))[0],403)
        self.assertEqual(self.calls,[('research-word-network',data)])
        self.assertEqual(ai_bridge.arguments('research-word-network',data),
                         ['pyramid-word-network','--languages','de','grc','he','--word=Japan'])
        self.assertEqual(ai_bridge.arguments('research-word-network',{'languages':['he']}),
                         ['pyramid-word-network','--languages','he'])

    def test_research_register_routes(self):
        base='/api/v1/ai/research-register-'
        data={'language':'de'}
        page=dict(data,snapshot='a'*64,after_code='')
        catalog=dict(data,snapshot='a'*64)
        self.assertEqual(self.request(base+'next','POST',page,self.headers)[0],405)
        self.server.research_review_enabled=True
        for action,payload in (('status',data),('next',page),('show',page),('catalog',catalog)):
            self.assertEqual(self.request(base+action,'POST',payload,self.headers)[0],200)
            self.assertEqual(self.request(base+action,'POST',payload,dict(self.headers,Origin='https://evil.test'))[0],403)
        for bad in (data,dict(page,after_code=None),dict(page,snapshot='bad'),dict(page,home='/tmp')):
            self.assertEqual(self.request(base+'next','POST',bad,self.headers)[0],400)
        self.assertEqual(self.calls,[('research-register-status',data),('research-register-next',page),
                                    ('research-register-show',page),('research-register-catalog',catalog)])
        self.assertEqual(ai_bridge.arguments('research-register-next',page),
                         ['pyramid-register','next','--language=de','--snapshot='+'a'*64,'--after-code='])

    def test_research_discovery_read_only(self):
        path='/api/v1/ai/research-discover'
        data={'language':'de'}
        continuation=dict(data,after_code='1234',snapshot='a'*64)
        self.assertEqual(self.request(path,'POST',data,self.headers)[0],405)
        self.server.research_review_enabled=True
        self.assertEqual(self.request(path,'POST',data,self.headers)[0],200)
        self.assertEqual(self.request(path,'POST',continuation,self.headers)[0],200)
        for invalid in (dict(data,after_code='1234'),dict(data,language='arc'),
                        dict(continuation,snapshot='invalid'),dict(data,home='/tmp')):
            self.assertEqual(self.request(path,'POST',invalid,self.headers)[0],400)
        self.assertEqual(self.request(path,'POST',data,dict(self.headers,Origin='https://evil.test'))[0],403)
        self.assertEqual(self.calls,[('research-discover',data),('research-discover',continuation)])
        self.assertEqual(ai_bridge.arguments('research-discover',continuation),
                         ['pyramid-discovery','--language=de','--after-code=1234','--snapshot='+'a'*64])

    def test_research_scan_read_only(self):
        path='/api/v1/ai/research-scan'
        data={'digits':'10820070400200'}
        self.assertEqual(self.request(path,'POST',data,self.headers)[0],405)
        self.server.research_review_enabled=True
        self.assertEqual(self.request(path,'POST',data,self.headers)[0],200)
        for invalid in ({'digits':'x'},{'digits':'1'*129},dict(data,rows=1000)):
            self.assertEqual(self.request(path,'POST',invalid,self.headers)[0],400)
        self.assertEqual(self.request(path,'POST',data,dict(self.headers,Origin='https://evil.test'))[0],403)
        self.assertEqual(self.calls,[('research-scan',data)])
        self.assertEqual(ai_bridge.arguments('research-scan',data),['pyramid-scan','--digits=10820070400200'])

    def test_research_words_read_only(self):
        path='/api/v1/ai/research-words'
        data={'digits':'888'}
        self.assertEqual(self.request(path,'POST',data,self.headers)[0],405)
        self.server.research_review_enabled=True
        self.assertEqual(self.request(path,'POST',data,self.headers)[0],200)
        self.assertEqual(self.request(path,'POST',{'digits':'888','home':'/tmp'},self.headers)[0],400)
        self.assertEqual(self.request(path,'POST',{'digits':'x'},self.headers)[0],400)
        self.assertEqual(self.request(path,'POST',data,dict(self.headers,Origin='https://evil.test'))[0],403)
        self.assertEqual(self.calls,[('research-words',data)])
        self.assertEqual(ai_bridge.arguments('research-words',data),['pyramid-word-context','--digits=888'])

    def test_research_review_explicit(self):
        path='/api/v1/ai/research-review'
        data=dict(report_id='a'*64,question_id='b'*64,decision='confirmed_observation',note='Geprüft',confirm=True)
        self.assertEqual(self.request(path,'POST',data,self.headers)[0],405)
        self.server.research_review_enabled=True
        for invalid in (dict(data,confirm=False),dict(data,confirm=1),dict(data,question_id='b'),
                        dict(data,decision='approve'),dict(data,note=' '),dict(data,extra='x')):
            self.assertEqual(self.request(path,'POST',invalid,self.headers)[0],400)
        self.assertEqual(self.request(path,'POST',data,dict(self.headers,Origin='https://evil.test'))[0],403)
        self.assertEqual(self.request(path,'POST',data,self.headers)[0],200)
        self.assertEqual(self.calls,[('research-review',data)])
        self.assertEqual(ai_bridge.arguments('research-review',data),
                         ['pyramid-archive','review','--report-id='+'a'*64,'--question-id='+'b'*64,
                          '--decision=confirmed_observation','--note=Geprüft','--confirm'])
        self.assertEqual(self.request(path,headers=self.headers)[0],404)
        self.assertEqual(self.request(path,'PUT',data,self.headers)[0],405)

    def test_vault_demo_only(self):
        path = '/api/v1/ai/vault-demo'
        status, result = self.request(path, headers=self.headers)
        self.assertEqual(status, 200)
        self.assertEqual((result["available"], result["reserved"], result["paid"]), (99,0,1))
        self.assertFalse(result["real_payment"])
        self.assertEqual(self.request(path)[0],403)
        self.assertEqual(self.request(path,'POST',{},self.headers)[0],405)
        self.assertEqual(self.request(path+'?amount=500',headers=self.headers)[0],400)
        self.assertEqual(self.calls, [])

    def test_subprocess_contract(self):
        root=Path(self.temp.name); engine=root/'chain/ai-engine'; engine.mkdir(parents=True)
        (engine/'ai_core.py').touch(); home=root/'home'; folder=home/'.inpinity-ai/learning-core'; folder.mkdir(parents=True)
        (folder/'lessons.sqlite').touch(); (folder.parent/'dictionaries.sqlite').touch()
        with patch.object(ai_bridge.Path,'home',return_value=home), patch.object(ai_bridge.subprocess,'run',return_value=subprocess.CompletedProcess([],0,b'{"answer":null}',b'')) as run:
            self.assertEqual(ai_bridge.run(root,'ask',self.data),{'answer':None})
            args,kw=run.call_args; self.assertIn('--home',args[0]); self.assertIn('--word=Maus',args[0]); self.assertNotIn('shell',kw); self.assertEqual(kw['timeout'],40)
