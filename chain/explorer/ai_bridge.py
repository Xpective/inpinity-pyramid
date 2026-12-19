"""Bounded local read-only adapter for the existing AI console."""
import json
from pathlib import Path
import subprocess
import sys
import threading

MAX_BODY = 4096
MAX_OUTPUT = 2 * 1024 * 1024
LANGUAGES = frozenset(('de','en','el','grc','he','ru','la','arc','got','goh','gmh'))
BUSY = threading.BoundedSemaphore(1)


def arguments(operation, data=None):
    if operation in ('memory', 'audit', 'contextual-questions') and data is None:
        return [operation]
    if operation == 'curiosity' and data is None:
        return ['curiosity', '--limit', '10', '--minutes', '60']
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
    if not (engine / 'ai_core.py').is_file() or not (home / 'learning-core/lessons.sqlite').is_file():
        raise OSError('existing local AI engine or ledger unavailable')
    if operation == 'ask' and not (home / 'dictionaries.sqlite').is_file():
        raise OSError('local dictionary unavailable')
    if not BUSY.acquire(blocking=False):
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
        BUSY.release()
