"""Read-only comparison of the running local image studio with this checkout."""
import argparse
import hashlib
import http.client
import json
from pathlib import Path

ROOT=Path(__file__).resolve().parents[2]
FILES=("explorer/ai.html","explorer/ai.css","explorer/modules/ai.js",
       "explorer/modules/tripixel.js","explorer/modules/vision.js",
       "explorer/modules/inpimage.js","explorer/modules/image-lab.js")
MAX=2*1024*1024


def fetch(port,path):
    conn=http.client.HTTPConnection("127.0.0.1",port,timeout=5)
    try:
        conn.request("GET",path,headers={"X-Inpinity-AI":"1","Cache-Control":"no-cache"})
        res=conn.getresponse()
        data=res.read(MAX+1)
        if res.status!=200 or len(data)>MAX:
            raise ValueError(f"{path}: HTTP {res.status} or byte budget")
        return data
    finally:
        conn.close()


def check(get,root=ROOT):
    files={}
    for name in FILES:
        expected=(root/name).read_bytes()
        actual=get("/"+name)
        files[name]={"checkout_sha256":hashlib.sha256(expected).hexdigest(),
                     "served_sha256":hashlib.sha256(actual).hexdigest(),
                     "matches_checkout":actual==expected}
    flags=json.loads(get("/api/v1/ai/studio"))
    if not isinstance(flags,dict) or any(type(flags.get(k)) is not bool for k in ("coach","visual","research","inbox")):
        raise ValueError("unexpected studio capabilities")
    return {"files":files,"all_files_match":all(r["matches_checkout"] for r in files.values()),
            "server_flags":flags,"browser_examples_checked":False,
            "browser_storage_note":"Use the original browser and exact origin (scheme, host, port). Export/import examples before changing origin.",
            "writes_performed":False}


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--port",type=int,default=8001)
    parser.add_argument("--require-visual-memory",action="store_true")
    args=parser.parse_args()
    if not 1<=args.port<=65535:
        parser.error("port out of range")
    try:
        result=check(lambda path:fetch(args.port,path))
        print(json.dumps(result,indent=2,sort_keys=True))
        print(f"Generator: http://127.0.0.1:{args.port}/explorer/ai.html#ai-generate")
        return int(not result["all_files_match"] or
                   (args.require_visual_memory and not result["server_flags"]["visual"]))
    except (ValueError,OSError,TypeError,http.client.HTTPException) as exc:
        print(f"FAIL Image Studio: {exc}")
        return 1


if __name__=="__main__":
    raise SystemExit(main())
