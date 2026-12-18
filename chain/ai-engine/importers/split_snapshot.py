"""Stream a local Wiktextract snapshot into immutable language subsets."""
import argparse
import gzip
import hashlib
import json
from pathlib import Path
import tempfile
import os

LANGUAGES = {"he":"hebrew","el":"greek","grc":"ancient_greek","ru":"russian","de":"german"}

def digest(path):
    h = hashlib.sha256()
    with open(path,"rb") as f:
        for chunk in iter(lambda:f.read(1024*1024),b""):
            h.update(chunk)
    return h.hexdigest()

def split(path, output, source_url, attribution):
    path, output = Path(path), Path(output)
    if output.exists():
        raise FileExistsError(output)
    if not source_url.strip() or not attribution.strip():
        raise ValueError("source metadata required")
    original = digest(path)
    output.parent.mkdir(parents=True,exist_ok=True)
    with tempfile.TemporaryDirectory(dir=output.parent) as tmp:
        stage = Path(tmp)/"snapshot"
        stage.mkdir()
        counts = dict.fromkeys(LANGUAGES,0)
        from contextlib import ExitStack
        with ExitStack() as stack:
            handles = {lang:stack.enter_context((stage/(lang+".jsonl")).open("w",encoding="utf-8")) for lang in LANGUAGES}
            opener = gzip.open if str(path).endswith(".gz") else open
            stream = stack.enter_context(opener(path,"rt",encoding="utf-8"))
            for line in stream:
                entry = json.loads(line)
                lang = entry.get("lang_code")
                if lang in handles:
                    handles[lang].write(line.rstrip("\r\n")+"\n")
                    counts[lang] += 1
        if digest(path)!=original:
            raise ValueError("input changed during split")
        manifest = {"schema":1,"source_url":source_url,"attribution":attribution,"original_sha256":original,
                    "subsets":[{"language":lang,"file":lang+".jsonl","count":counts[lang],"sha256":digest(stage/(lang+".jsonl"))} for lang in LANGUAGES]}
        (stage/"manifest.json").write_text(json.dumps(manifest,ensure_ascii=False,indent=2),encoding="utf-8")
        if output.exists():
            raise FileExistsError(output)
        os.rename(stage,output)
    return manifest

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--path",required=True)
    p.add_argument("--output",required=True)
    p.add_argument("--source-url",required=True)
    p.add_argument("--attribution",required=True)
    a=p.parse_args()
    print(json.dumps(split(a.path,a.output,a.source_url,a.attribution),indent=2))

if __name__=="__main__":
    main()
