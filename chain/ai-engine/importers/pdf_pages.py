"""Preserve extracted page text, without claiming OCR accuracy."""
import hashlib
import json
from pathlib import Path
from importers.split_snapshot import digest

def extract(path, output, source):
    from pypdf import PdfReader
    path, output = Path(path), Path(output)
    if not source.strip():
        raise ValueError("source required")
    sha = digest(path)
    reader = PdfReader(path)
    count = 0
    with output.open("x",encoding="utf-8") as f:
        for i,page in enumerate(reader.pages,1):
            text = page.extract_text() or ""
            record = {"source":source,"pdf_sha256":sha,"scan_page":i,
                      "printed_page":None,"text":text,"status":"unreviewed",
                      "text_sha256":hashlib.sha256(text.encode("utf-8")).hexdigest()}
            f.write(json.dumps(record,ensure_ascii=False)+"\n")
            count += bool(text.strip())
    if digest(path)!=sha:
        raise ValueError("PDF changed during extraction")
    return {"pages":len(reader.pages),"nonempty_pages":count,"sha256":sha}

def main():
    import argparse
    p=argparse.ArgumentParser()
    p.add_argument("path")
    p.add_argument("output")
    p.add_argument("--source",required=True)
    a=p.parse_args()
    print(json.dumps(extract(a.path,a.output,a.source),indent=2))

if __name__=="__main__":
    main()
