"""Replay selected existing character-model reports against retained sources.

Both model generations use the original training and evaluation code.
The separate dictionary source package is mandatory; no current live
dictionary, arbitrary model loader, or pickle execution is permitted.
"""
from contextlib import closing
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import tempfile

import evolution_engine
import learning_cycle
from knowledge import active_snapshot as local, continuity as c, dictionary_snapshot as dictionary
from pyramid_language import commitment

SCHEMA="inpinity.active-character-model.snapshot.v1"
MAX_REPORTS=64
MAX_REPORT_BYTES=16*1024*1024
MAX_BYTES=local.MAX_BYTES
FILES=("learning_baseline.py","learning_cycle.py","evolution_engine.py",
       "dictionaries/normalization.py","pyramid_language.py")


def require(ok,message):
    if not ok:
        raise ValueError(message)


def runtime():
    r=local.runtime()
    r["sources"]={p:hashlib.sha256((local.ROOT/p).read_bytes()).hexdigest() for p in FILES}
    return r


def load_report(path):
    path=Path(path)
    require(path.is_file() and not path.is_symlink() and path.suffix==".json"
            and c.hash_ok(path.stem),"explicit content-addressed model report required")
    with path.open("rb") as stream:
        raw=stream.read(MAX_REPORT_BYTES+1)
    require(0<len(raw)<=MAX_REPORT_BYTES,"report size")
    report=json.loads(raw,object_pairs_hook=local.unique)
    require(isinstance(report,dict) and commitment(report)==path.stem,"original report pin mismatch")
    return path.stem,report


def replay(db,reports):
    require(isinstance(reports,dict) and 1<=len(reports)<=MAX_REPORTS
            and len(c.canonical(reports))<=MAX_BYTES,"selected report budget")
    baseline={};evolved={};inventory=[]
    for pin,r in sorted(reports.items()):
        require(c.hash_ok(pin) and isinstance(r,dict) and len(c.canonical(r))<=MAX_REPORT_BYTES
                and commitment(r)==pin and isinstance(r.get("artifact"),dict)
                and commitment(r["artifact"])==r.get("model_sha256")
                and isinstance(r.get("language"),str) and 0<len(r["language"])<=16
                and c.hash_ok(r.get("words_sha256")),"model artifact identity")
        a=r["artifact"]
        if type(a.get("schema")) is int and a["schema"]==1:
            require(type(r.get("word_limit")) is int and 100<=r["word_limit"]<=200000
                    and "parent_report" not in r,"baseline selection")
            baseline[pin]=r
        elif type(a.get("schema")) is int and a["schema"]==2:
            require(type(a.get("order")) is int and a["order"] in (2,3,4)
                    and c.hash_ok(r.get("parent_report")),"evolved selection")
            evolved[pin]=r
        else:
            raise ValueError("unsupported model artifact schema")
    require(baseline,"baseline reports required")
    # Verify baselines first regardless of content-address sorting.
    # Cache only the replayed report pins, not large word lists.
    for pin,r in baseline.items():
        rebuilt=learning_cycle.run(db,r["language"],r["word_limit"])
        require(c.canonical(rebuilt)==c.canonical(r),"baseline replay mismatch")
    for pin,r in evolved.items():
        parent=baseline.get(r["parent_report"])
        require(parent is not None and parent["language"]==r["language"]
                and parent["words_sha256"]==r["words_sha256"],"missing or incompatible baseline dependency")
        words=[row[0] for row in db.execute(
            "SELECT DISTINCT e.normalized FROM dictionary_entries e JOIN dictionary_sources s "
            "ON s.id=e.source WHERE s.language=? ORDER BY e.normalized LIMIT ?",
            (parent["language"],parent["word_limit"]))]
        rebuilt=evolution_engine.evolve(words,parent,r["artifact"]["order"])
        require(c.canonical(rebuilt)==c.canonical(r),"evolved model or evaluation replay mismatch")
    for pin,r in sorted(reports.items()):
        inventory.append({"report":pin,"language":r["language"],"model":r["model_sha256"],
                          "parent":r.get("parent_report")})
    return inventory


def build(db,reports,dictionary_pin):
    require(c.hash_ok(dictionary_pin),"external dictionary pin required")
    inventory=replay(db,reports)
    body={"schema":SCHEMA,"classification":"private-local-selected-models",
          "runtime":runtime(),"dictionary_manifest_sha256":dictionary_pin,
          "reports":reports,"inventory":inventory,
          "original_model_replay_verified":True,"benchmark_replay_verified":True,
          "independent_benchmark_verified":False,"model_promoted":False,
          "full_ai_state":False,"live_activation":False,"stored_on_chain":False}
    result=dict(body,snapshot_sha256=c.pin(SCHEMA,body))
    require(len(c.canonical(result))<=MAX_BYTES,"snapshot byte budget")
    return result


def with_dictionary(package,pin,action):
    with tempfile.TemporaryDirectory(prefix="inpinity-model-dictionary-") as tmp:
        restored=Path(tmp)/"dictionary"
        dictionary.verify(package,pin,restored)
        with closing(sqlite3.connect((restored/"dictionary.sqlite").resolve().as_uri()+"?mode=ro",uri=True)) as db:
            db.execute("PRAGMA query_only=ON");db.execute("BEGIN")
            return action(db)


def capture(package,dictionary_pin,paths):
    require(isinstance(paths,(list,tuple)) and 1<=len(paths)<=MAX_REPORTS,"explicit model selection")
    reports={};total=0
    for path in paths:
        pin,report=load_report(path)
        require(pin not in reports,"duplicate model selection")
        total+=len(c.canonical(report));require(total<=MAX_BYTES,"report aggregate budget")
        reports[pin]=report
    return with_dictionary(package,dictionary_pin,lambda db:build(db,reports,dictionary_pin))


def verify(snapshot,expected,package,dictionary_pin):
    require(isinstance(snapshot,dict) and c.hash_ok(expected)
            and snapshot.get("runtime")==runtime()
            and snapshot.get("dictionary_manifest_sha256")==dictionary_pin
            and snapshot.get("snapshot_sha256")==expected
            and len(c.canonical(snapshot))<=MAX_BYTES,"model snapshot pin, dependency or runtime")
    rebuilt=with_dictionary(package,dictionary_pin,lambda db:build(db,snapshot["reports"],dictionary_pin))
    require(rebuilt["snapshot_sha256"]==expected and c.canonical(rebuilt)==c.canonical(snapshot),
            "model snapshot replay mismatch")
    return rebuilt


def review(snapshot):
    rows=snapshot["inventory"]
    return {"schema":SCHEMA+".review","snapshot_sha256":snapshot["snapshot_sha256"],
            "dictionary_manifest_sha256":snapshot["dictionary_manifest_sha256"],
            "model_count":len(rows),"baseline_count":sum(x["parent"] is None for x in rows),
            "evolved_count":sum(x["parent"] is not None for x in rows),
            "languages":sorted({x["language"] for x in rows}),"inventory":rows,
            "original_model_replay_verified":True,"benchmark_replay_verified":True,
            "independent_benchmark_verified":False,"model_promoted":False,
            "full_ai_state":False,"live_activation":False,"stored_on_chain":False}


def restore(snapshot,expected,package,dictionary_pin,destination):
    checked=verify(snapshot,expected,package,dictionary_pin)
    dest=Path(destination);dest.mkdir(mode=0o700,parents=False,exist_ok=False)
    try:
        # Keep the verified source package external. Restore the selected
        # report values in their existing content-addressed layout.
        for pin,r in checked["reports"].items():
            folder=dest/("models" if r["artifact"]["schema"]==1 else "evolved-models")
            folder.mkdir(mode=0o700,exist_ok=True)
            if learning_cycle.persist(folder,r)!=pin:
                raise ValueError("restored original report pin")
            actual_pin,actual=load_report(folder/(pin+".json"))
            require(actual_pin==pin and c.canonical(actual)==c.canonical(r),"restored report mismatch")
        result=review(checked);local.write_new(dest/"RECOVERY_VERIFIED.json",result)
        return result
    except BaseException:
        shutil.rmtree(dest)
        raise
