"""Page-level historical search with immutable source provenance."""
import hashlib
import json
import sqlite3

def ingest(db,path):
    db.execute("CREATE TABLE IF NOT EXISTS historical_pages(pdf TEXT, page INTEGER, source TEXT, text TEXT, digest TEXT, PRIMARY KEY(pdf,page))")
    count=0
    with db:
        with open(path,encoding="utf-8") as f:
            for line in f:
                r=json.loads(line)
                digest=hashlib.sha256(r["text"].encode("utf-8")).hexdigest()
                if digest!=r["text_sha256"] or r["scan_page"]!=count+1:
                    raise ValueError("invalid page sequence or digest")
                row=(r["pdf_sha256"],r["scan_page"],r["source"],r["text"],digest)
                old=db.execute("SELECT pdf,page,source,text,digest FROM historical_pages WHERE pdf=? AND page=?",row[:2]).fetchone()
                if old is not None and old!=row:
                    raise ValueError("conflicting page")
                db.execute("INSERT OR IGNORE INTO historical_pages VALUES(?,?,?,?,?)",row)
                count+=1
        if not count:
            raise ValueError("empty source")
    return count

def search(db,query,limit=20):
    if not query.strip() or not 1<=limit<=100:
        raise ValueError("invalid search")
    return [{"pdf_sha256":p,"scan_page":n,"source":s,"text":t,"text_sha256":d,"status":"unreviewed"} for p,n,s,t,d in db.execute("SELECT pdf,page,source,text,digest FROM historical_pages WHERE instr(lower(text),lower(?))>0 ORDER BY pdf,page LIMIT ?",(query,limit))]

def main():
    import argparse
    p=argparse.ArgumentParser()
    p.add_argument("--db",required=True)
    p.add_argument("--import-pages",action="append",default=[])
    p.add_argument("--search")
    a=p.parse_args()
    db=sqlite3.connect(a.db)
    try:
        for path in a.import_pages:
            print(json.dumps({"path":path,"pages":ingest(db,path)}))
        if a.search:
            print(json.dumps(search(db,a.search),ensure_ascii=False,indent=2))
    finally:
        db.close()

if __name__=="__main__":
    main()
