"""Run bounded semantic tests against the restricted interpreter, never raw scripts."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
from contract_community_library import _connection,_json
from contract_community_intelligence import _revision
from contract_harmony import digest,require,pin
from contract_restricted_worker import integer

SCHEMA='inpinity.bundle-worker.study.v1'


def run_bundle_tests(database,publication,filename,cases,expected_pin):
    require(type(filename) is str and filename.endswith('.py') and type(cases) is list and 1<=len(cases)<=16,'worker test bounds')
    require(pin(expected_pin) and digest([SCHEMA,publication,filename,cases])==expected_pin,'test specification pin')
    with _connection(database) as c:
        _,d=_revision(c,publication,True);require(filename in d['scripts'],'script missing');source=d['scripts'][filename]
    results=run_restricted_cases(source,cases)
    # Re-check active head to avoid promoting stale test evidence.
    with _connection(database) as c:_revision(c,publication,True)
    body=dict(schema=SCHEMA,publication=publication,script_pin=digest(source),test_pin=expected_pin,results=results,
              all_passed=all(r['status']=='passed' for r in results),restricted_semantics_only=True,
              arbitrary_source_executed=False,os_sandbox_verified=False,security_certified=False,reward_authorized=False)
    return dict(body=body,report_pin=digest(body))


def run_restricted_cases(source,cases):
    """Trusted worker only; candidate source is never imported or compiled."""
    require(type(source) is str and type(cases) is list and 1<=len(cases)<=16,'worker test bounds')
    require(len(source.encode('utf-8'))<=8192,'source budget')
    require(os.name=='posix','resource-limited worker unavailable')
    results=[];worker=Path(__file__).with_name('contract_restricted_worker.py').resolve()
    for i,case in enumerate(cases):
        require(type(case) is dict and set(case)=={'inputs','expected'} and type(case['inputs']) is dict and len(case['inputs'])<=16,'case fields')
        integer(case['expected'])
        for k,v in case['inputs'].items():require(type(k) is str and len(k)<=128,'input name');integer(v)
        raw=_json(dict(source=source,inputs=case['inputs']))
        with tempfile.TemporaryDirectory() as cwd:
            try:
                proc=subprocess.run([sys.executable,'-I','-S',str(worker)],input=raw,text=True,cwd=cwd,env={'PATH':'/usr/bin:/bin','LANG':'C'},capture_output=True,timeout=3,check=True)
                out=json.loads(proc.stdout);ok=out.get('ok') is True
                results.append(dict(case=i,status='passed' if ok and out.get('output')==case['expected'] else 'failed' if ok else 'unsupported',output=out.get('output') if ok else None))
            except (subprocess.SubprocessError,ValueError,OSError):results.append(dict(case=i,status='worker-error',output=None))
    return results
