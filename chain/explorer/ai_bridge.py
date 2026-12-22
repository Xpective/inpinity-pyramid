"""Bounded local AI adapter; research review writes require server opt-in."""
import json
import re
from pathlib import Path
import subprocess
import sys
import threading

MAX_BODY = 4096
MAX_OUTPUT = 2 * 1024 * 1024
LANGUAGES = frozenset(('de','en','el','grc','he','ru','la','arc','got','goh','gmh'))
BUSY = threading.BoundedSemaphore(1)
READING_BUSY = threading.BoundedSemaphore(2)
VISUAL_BUSY = threading.BoundedSemaphore(2)


def coach_arguments(operation, data):
    if not isinstance(data, dict):
        raise ValueError("expected coach request")
    lang = data.get("language")
    if not isinstance(lang, str) or lang not in LANGUAGES:
        raise ValueError("invalid language")
    if operation == "coach-reading":
        word = data.get("word")
        if (set(data) != {"word","language"} or not isinstance(word,str) or not word.isprintable()
                or not word.strip() or len(word)>64):
            raise ValueError("invalid reading")
        return ["coach-reading", "--language="+lang, "--word="+word]
    if operation == "coach-discover":
        if set(data) != {"language"} or lang not in ("de","en","el","grc","he","ru","la"):
            raise ValueError("invalid discovery")
        return ["coach-discover", "--language="+lang]
    args = ["coach", "--language="+lang]
    fields = {"language", "word", "sentence"}
    limits = {"word": 64, "sentence": 512}
    if operation == "coach-confirm":
        selected = "choice" if "choice" in data else "experience"
        if data.get("confirm") is not True:
            raise ValueError("confirmation missing")
        fields.update(("confirm", "preview", selected))
        limits.update({"preview":64, selected:64 if selected=="choice" else 120})
        args.append("--confirm")
    if set(data) != fields:
        raise ValueError("unexpected coach fields")
    for field, size in limits.items():
        value = data[field]
        if (not isinstance(value, str) or not 1 <= len(value) <= size or
                not value.isprintable() or value.strip() != value or
                (field in ("choice","preview") and not re.fullmatch("[0-9a-f]{64}", value))):
            raise ValueError("invalid coach field")
        args.append("--"+field+"="+value)
    return args


def arguments(operation, data=None):
    if operation == "celestial-lab":
        if not isinstance(data, dict) or set(data) != {"catalogue_pin", "stars", "slots"}:
            raise ValueError("invalid celestial fields")
        pin, stars, slots = data["catalogue_pin"], data["stars"], data["slots"]
        if (not isinstance(pin, str) or not re.fullmatch("[0-9a-f]{64}", pin)
                or not isinstance(stars, list) or len(stars) != 3
                or any(not isinstance(s, str) or s not in ("hip:102098", "hip:11767", "hip:91262", "hip:97649") for s in stars)
                or len(set(stars)) != 3 or not isinstance(slots, str)
                or slots not in ("1000000", "52560000", "525600000", "5256000000")):
            raise ValueError("invalid celestial study")
        return ["celestial-lab", "--catalogue-pin="+pin, "--slots="+slots, *("--star="+s for s in sorted(stars))]
    if operation == "coach-archive":
        if not isinstance(data, dict) or data.get("op") not in ("search","open","save"):
            raise ValueError("invalid archive request")
        return ["coach-archive"]
    if operation == "visual-memory":
        if not isinstance(data, dict) or data.get("op") not in ("observe","review","forget","status","word","motif"):
            raise ValueError("invalid visual request")
        return ["visual-memory"]
    if operation in ("coach","coach-confirm","coach-discover","coach-reading"):
        return coach_arguments(operation, data)
    if operation in ('memory', 'audit', 'integrate', 'contextual-questions') and data is None:
        return [operation]
    if operation == 'curiosity' and data is None:
        return ['curiosity', '--limit', '10', '--minutes', '60']
    if operation == 'research-status' and data is None:
        return ['pyramid-archive','status']
    if operation in ('research-register-status','research-register-next','research-register-show','research-register-catalog'):
        action=operation.rsplit('-',1)[-1]
        fields={'language'}
        if action in ('next','show'):
            fields|={'after_code','snapshot'}
        elif action=='catalog':
            fields.add('snapshot')
        if not isinstance(data,dict) or set(data)!=fields:
            raise ValueError('invalid register request')
        language=data['language']
        if language not in ('de','en','la','he','el','grc','ru'):
            raise ValueError('invalid register language')
        args=['pyramid-register',action,'--language='+language]
        if 'snapshot' in fields:
            digest=data['snapshot']
            if not isinstance(digest,str) or not re.fullmatch('[a-f0-9]{64}',digest):
                raise ValueError('invalid register snapshot')
            args+=['--snapshot='+digest]
        if 'after_code' in fields:
            cursor=data['after_code']
            if not isinstance(cursor,str) or (cursor!='' and not re.fullmatch('[0-9]{4,128}',cursor)):
                raise ValueError('invalid register cursor')
            args+=['--after-code='+cursor]
        return args
    if operation == 'research-decoder':
        if not isinstance(data,dict) or set(data)!={'slots','source_mode','languages'}:
            raise ValueError('invalid decoder request')
        slots,mode,languages=data['slots'],data['source_mode'],data['languages']
        if (not isinstance(slots,list) or not 1<=len(slots)<=32 or
                any(type(s) is not int or not 1<=s<=1000000 for s in slots) or len(set(slots))!=len(slots)):
            raise ValueError('invalid decoder slots')
        if mode not in ('pi','phi','hybrid'):
            raise ValueError('invalid decoder mode')
        if (not isinstance(languages,list) or not 1<=len(languages)<=3 or
                any(not isinstance(l,str) or l not in ('de','en','la','he','el','grc','ru') for l in languages)
                or len(set(languages))!=len(languages)):
            raise ValueError('invalid decoder languages')
        return ['pyramid-decoder','--slots='+','.join(map(str,slots)),'--source-mode='+mode,'--languages',*languages]
    if operation == 'research-control':
        if data != {}:
            raise ValueError('invalid research control request')
        return ['research-control']
    if operation == 'research-word-reward-status':
        if data != {}:
            raise ValueError('invalid simulation status request')
        return ['pyramid-word-reward','status']
    if operation in ('research-word-lesson-preview','research-word-reward-preview'):
        required={'question_id','answer_id','review_id','language','word','sentence'}
        if not isinstance(data,dict) or set(data) not in (required,required|{'related','related_language'}):
            raise ValueError('invalid research preview fields')
        rid=data['review_id']
        sentence=data['sentence']
        if not isinstance(rid,str) or not re.fullmatch('[a-f0-9]{64}',rid):
            raise ValueError('invalid review ID')
        if not isinstance(sentence,str) or not 1<=len(sentence)<=600 or not sentence.strip() or not sentence.isprintable():
            raise ValueError('invalid example sentence')
        query={k:data[k] for k in ('question_id','answer_id','language','word','related','related_language') if k in data}
        command='pyramid-word-lesson' if operation=='research-word-lesson-preview' else 'pyramid-word-reward'
        return [command,'preview','--review-id='+rid,'--sentence='+sentence,
                *arguments('research-word-preflight',query)[1:]]
    if operation in ('research-word-review-status','research-word-review-decide'):
        if not isinstance(data,dict):
            raise ValueError('invalid review request')
        for key in ('question_id','answer_id'):
            if not isinstance(data.get(key),str) or not re.fullmatch('[a-f0-9]{64}',data[key]):
                raise ValueError('invalid review ID')
        if operation=='research-word-review-status':
            if set(data)!={'question_id','answer_id'}:
                raise ValueError('unexpected review status fields')
            return ['pyramid-word-review','status','--question-id='+data['question_id'],'--answer-id='+data['answer_id']]
        required={'question_id','answer_id','preflight_id','decision','note','confirm','language','word'}
        if set(data) not in (required,required|{'related','related_language'}):
            raise ValueError('invalid review decision fields')
        pid=data['preflight_id']
        if not isinstance(pid,str) or not re.fullmatch('[a-f0-9]{64}',pid) or data['confirm'] is not True:
            raise ValueError('invalid preflight or confirmation')
        if data['decision'] not in ('accepted_proposal','needs_revision','rejected'):
            raise ValueError('invalid decision')
        note=data['note']
        if not isinstance(note,str) or not 1<=len(note)<=600 or not note.strip() or any(not c.isprintable() and c not in '\n\t' for c in note):
            raise ValueError('invalid review note')
        query={k:data[k] for k in ('question_id','answer_id','language','word','related','related_language') if k in data}
        return ['pyramid-word-review','decide','--preflight-id='+pid,'--decision='+data['decision'],
                '--note='+note,'--confirm',*arguments('research-word-preflight',query)[1:]]
    if operation == 'research-word-preflight':
        required={'question_id','answer_id','language','word'}
        if not isinstance(data,dict) or set(data) not in (required,required|{'related','related_language'}):
            raise ValueError('invalid preflight request')
        for key in ('question_id','answer_id'):
            if not isinstance(data[key],str) or not re.fullmatch('[a-f0-9]{64}',data[key]):
                raise ValueError('invalid preflight ID')
        query={k:data[k] for k in ('language','word','related','related_language') if k in data}
        return ['pyramid-word-preflight','--question-id='+data['question_id'],
                '--answer-id='+data['answer_id'],*arguments('research-word-dna',query)[1:]]
    if operation in ('research-word-answer-status','research-word-answer-submit'):
        if not isinstance(data,dict):
            raise ValueError('invalid word answer request')
        qid=data.get('question_id')
        if not isinstance(qid,str) or not re.fullmatch('[a-f0-9]{64}',qid):
            raise ValueError('invalid word question ID')
        if operation=='research-word-answer-status':
            if set(data)!={'question_id'}:
                raise ValueError('unexpected status fields')
            return ['pyramid-word-answers','status','--question-id='+qid]
        required={'question_id','report_id','answer','source','confirm','language','word'}
        if set(data) not in (required,required|{'related','related_language'}):
            raise ValueError('invalid word answer fields')
        rid=data['report_id']
        if not isinstance(rid,str) or not re.fullmatch('[a-f0-9]{64}',rid) or data['confirm'] is not True:
            raise ValueError('invalid report or confirmation')
        for key,limit in (('answer',600),('source',200)):
            value=data[key]
            if not isinstance(value,str) or not 1<=len(value)<=limit or not value.strip() or any(not c.isprintable() and c not in '\n\t' for c in value):
                raise ValueError('invalid answer text')
        query={k:data[k] for k in ('language','word','related','related_language') if k in data}
        dna_args=arguments('research-word-dna',query)
        return ['pyramid-word-answers','submit','--question-id='+qid,'--report-id='+rid,
                '--answer='+data['answer'],'--source='+data['source'],'--confirm',*dna_args[1:]]
    if operation == 'research-word-dna':
        if not isinstance(data,dict) or set(data) not in (
                {'language','word'},{'language','word','related','related_language'}):
            raise ValueError('invalid DNA request')
        for key in ('language','related_language'):
            if key in data and data[key] not in ('de','en','la','he','el','grc','ru'):
                raise ValueError('invalid DNA language')
        for key in ('word','related'):
            if key in data:
                value=data[key]
                if not isinstance(value,str) or not 1<=len(value)<=64 or not value.strip() or not value.isprintable():
                    raise ValueError('invalid DNA word')
        args=['pyramid-word-dna','--language='+data['language'],'--word='+data['word']]
        if 'related' in data:
            args+=['--related='+data['related'],'--related-language='+data['related_language']]
        return args
    if operation == 'research-word-network':
        if not isinstance(data,dict) or set(data) not in ({'languages'},{'languages','word'}):
            raise ValueError('invalid network request')
        languages=data['languages']
        if (not isinstance(languages,list) or not 1<=len(languages)<=3
                or any(not isinstance(l,str) or l not in ('de','en','la','he','el','grc','ru') for l in languages)
                or len(set(languages))!=len(languages)):
            raise ValueError('invalid network languages')
        args=['pyramid-word-network','--languages',*languages]
        if 'word' in data:
            word=data['word']
            if not isinstance(word,str) or not 1<=len(word)<=64 or not word.isprintable() or not word.strip():
                raise ValueError('invalid network word')
            args+=['--word='+word]
        return args
    if operation == 'research-discover':
        if not isinstance(data,dict) or set(data) not in ({'language'},{'language','after_code','snapshot'}):
            raise ValueError('invalid discovery request')
        language=data['language']
        if language not in ('de','en','la','he','el','grc','ru'):
            raise ValueError('invalid discovery language')
        args=['pyramid-discovery','--language='+language]
        if 'after_code' in data:
            cursor,digest=data['after_code'],data['snapshot']
            if (not isinstance(cursor,str) or not re.fullmatch('[0-9]{4,128}',cursor)
                    or not isinstance(digest,str) or not re.fullmatch('[a-f0-9]{64}',digest)):
                raise ValueError('invalid discovery cursor')
            args+=['--after-code='+cursor,'--snapshot='+digest]
        return args
    if operation == 'research-scan':
        if not isinstance(data,dict) or set(data)!={'digits'}:
            raise ValueError('invalid scan request')
        digits=data['digits']
        if not isinstance(digits,str) or not 1<=len(digits)<=128 or not digits.isascii() or not digits.isdigit():
            raise ValueError('invalid scan digits')
        return ['pyramid-scan','--digits='+digits]
    if operation == 'research-words':
        if not isinstance(data,dict) or set(data)!={'digits'}:
            raise ValueError('invalid word context request')
        digits=data['digits']
        if not isinstance(digits,str) or not 1<=len(digits)<=384 or not digits.isascii() or not digits.isdigit():
            raise ValueError('invalid digits')
        return ['pyramid-word-context','--digits='+digits]
    if operation in ('research-show','research-review'):
        fields = {'report_id'} if operation == 'research-show' else {
            'report_id','question_id','decision','note','confirm'}
        if not isinstance(data,dict) or set(data)!=fields:
            raise ValueError('invalid research request')
        for key in ('report_id',) if operation == 'research-show' else ('report_id','question_id'):
            value=data[key]
            if not isinstance(value,str) or not re.fullmatch('[a-f0-9]{64}',value):
                raise ValueError('invalid research identifier')
        args=['pyramid-archive','show' if operation == 'research-show' else 'review',
              '--report-id='+data['report_id']]
        if operation == 'research-review':
            note=data['note']
            if (data['confirm'] is not True or data['decision'] not in
                    ('confirmed_observation','needs_revision','rejected')
                    or not isinstance(note,str) or not 1<=len(note)<=1000 or not note.strip()
                    or any(not c.isprintable() and c not in '\n\t' for c in note)):
                raise ValueError('invalid review decision')
            args += ['--question-id='+data['question_id'],'--decision='+data['decision'],
                     '--note='+note,'--confirm']
        return args
    if operation == 'pyramid-lab':
        if data == {}:
            return ['pyramid-lab']
        if not isinstance(data, dict):
            raise ValueError('invalid pyramid request')
        if set(data) == {'digits'}:
            digits = data['digits']
            if not isinstance(digits,str) or not 1<=len(digits)<=384 or not digits.isascii() or not digits.isdigit():
                raise ValueError('invalid digits')
            return ['pyramid-lab','--digits='+digits]
        if set(data) == {'word','system'}:
            word, system = data['word'],data['system']
            if not isinstance(word,str) or not 1<=len(word)<=64 or not word.isprintable() or system not in ('latin-ordinal','russian-ordinal','he','gr'):
                raise ValueError('invalid word or system')
            return ['pyramid-lab','--word='+word,'--system='+system]
        raise ValueError('invalid pyramid request')
    if operation != 'ask' or not isinstance(data, dict) or set(data) != {'language','word','sentence'}:
        raise ValueError('unsupported AI request')
    lang, word, sentence = (data[k] for k in ('language','word','sentence'))
    if not all(isinstance(v, str) for v in (lang,word,sentence)) or lang not in LANGUAGES:
        raise ValueError('invalid language or input type')
    if not (1 <= len(word.strip()) <= 128 and 1 <= len(sentence.strip()) <= 1000):
        raise ValueError('word or sentence length out of range')
    if any(ord(c) < 32 or ord(c) == 127 for c in word + sentence):
        raise ValueError('control characters not allowed')
    return ['ask','--task','sense','--dictionary','--language='+lang,
            '--word='+word.strip(),'--sentence='+sentence.strip()]


def run(root, operation, data=None):
    args = arguments(operation, data)
    engine = root / 'chain/ai-engine'
    home = Path.home() / '.inpinity-ai'
    if not (engine / 'ai_core.py').is_file() or (not operation.startswith(('research-', 'coach', 'visual-memory', 'celestial-lab')) and not (home / 'learning-core/lessons.sqlite').is_file()):
        raise OSError('existing local AI engine or ledger unavailable')
    if operation == 'ask' and not (home / 'dictionaries.sqlite').is_file():
        raise OSError('local dictionary unavailable')
    if operation in ("visual-memory", "coach-archive"):
        # Separate SQLite transactions. Never put private labels or notes in argv.
        payload = json.dumps(data, ensure_ascii=False).encode("utf-8")
        if len(payload) > MAX_BODY:
            raise ValueError("visual request too large")
        if not VISUAL_BUSY.acquire(blocking=False):
            raise RuntimeError("visual memory busy")
        try:
            completed = subprocess.run([sys.executable, "-E", "-s", "-B", str(engine/"ai_core.py"),
                                        "--home", str(home), *args], cwd=engine, input=payload,
                                       capture_output=True, timeout=20, check=False)
            if completed.returncode == 2:
                raise ValueError("invalid visual request")
            if completed.returncode or len(completed.stdout) > MAX_OUTPUT:
                raise OSError("visual request failed")
            return json.loads(completed.stdout)
        finally:
            VISUAL_BUSY.release()
    gate = READING_BUSY if operation == "coach-reading" else BUSY
    if not gate.acquire(blocking=False):
        raise RuntimeError('AI busy')
    try:
        completed = subprocess.run([sys.executable,'-E','-s','-B',str(engine/'ai_core.py'),
                                    '--home',str(home),*args], cwd=engine,
                                   stdin=subprocess.DEVNULL, capture_output=True,
                                   timeout=40, check=False)
        if completed.returncode != 0 or len(completed.stdout) > MAX_OUTPUT:
            raise OSError('AI console failed or exceeded response limit')
        result = json.loads(completed.stdout)
        if not isinstance(result, dict):
            raise ValueError('invalid AI result')
        return result
    finally:
        gate.release()
