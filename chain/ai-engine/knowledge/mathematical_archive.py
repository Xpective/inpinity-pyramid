"""Portable age-encrypted mathematical companion, bound to a verified base Genome.

Source-free v1 and bounded portable worker v2. Existing base age archives are unchanged.
No private signing keys, arbitrary source file extraction or live restoration.
"""
import json,os,subprocess,tempfile
from pathlib import Path
from knowledge import mathematical_graph as graph, mathematical_genome as companion, unified_genome as base, encrypted_genome as age

SCHEMA="inpinity.mathematical-genome.age-sidecar.v1"
MAX_BYTES=8*1024*1024
MAX_CIPHER=MAX_BYTES+65536
PORTABLE_SCHEMA="inpinity.mathematical-genome.age-sidecar.v2"
PORTABLE_MAX=40*1024*1024
PORTABLE_CIPHER=PORTABLE_MAX+1024*1024

def assemble(home,selection_file,selection_pin,base_root,base_pin,companion_pin):
    p=graph._scripts();w=p.w
    selected=w.read(selection_file,65536)
    p.require(type(selected) is list and 1<=len(selected)<=graph.MAX_SELECTION and p.digest(selected)==selection_pin,"selection pin")
    from knowledge import mathematical_worker_archive as worker
    portable=any(row["sources"] is not None for row in selected)
    manifest=companion.assemble(home,selection_file,selection_pin,base_root,base_pin)
    p.require(manifest["companion_sha256"]==companion_pin,"companion pin mismatch")
    entries=[]
    for row in selected:
        tp=row["task_pin"]
        entry={"task":w.read(Path(row["task"]),65536),"authority":w.read(Path(row["authority"]),65536),
               "certificate":w.read(Path(home)/"mathematical-evidence"/(tp+".json"),p.MAX_REPORT)}
        if portable:entry["worker_sources"]=None if row["sources"] is None else worker.collect(row["sources"],entry["task"])
        entries.append(entry)
    payload={"schema":PORTABLE_SCHEMA if portable else SCHEMA,"base_manifest_sha256":base_pin,"selection":selected,"selection_sha256":selection_pin,
             "companion":manifest,"entries":entries}
    # Recheck the exact bytes that will be sealed.
    p.require(len(w.canonical(payload))<=(PORTABLE_MAX if portable else MAX_BYTES),"sidecar payload budget")
    verify_payload(payload,base_root,base_pin,companion_pin)
    return payload

def verify_payload(payload,base_root,base_pin,companion_pin):
    p=graph._scripts();require=p.require
    require(type(payload) is dict and set(payload)=={"schema","base_manifest_sha256","selection","selection_sha256","companion","entries"}
            and payload["schema"] in (SCHEMA,PORTABLE_SCHEMA) and payload["base_manifest_sha256"]==base_pin and p.c.hexkey(companion_pin),"sidecar identity")
    selected=payload["selection"];entries=payload["entries"];sp=payload["selection_sha256"]
    require(type(selected) is list and type(entries) is list and 1<=len(selected)==len(entries)<=graph.MAX_SELECTION and p.digest(selected)==sp,"sidecar selection")
    portable=payload["schema"]==PORTABLE_SCHEMA
    require(all(type(row) is dict and set(row)==graph.FIELDS for row in selected),"sidecar selection fields")
    require(portable==any(row["sources"] is not None for row in selected),"sidecar source profile")
    require(len(p.w.canonical(payload))<=(PORTABLE_MAX if portable else MAX_BYTES),"sidecar payload budget")
    ids=[row["task_pin"] for row in selected]
    require(all(p.c.hexkey(x) for x in ids) and ids==sorted(set(ids)),"sidecar task order")
    checked=[]
    for row,entry in zip(selected,entries):
        fields={"task","authority","certificate"}|({"worker_sources"} if portable else set())
        require(type(entry) is dict and set(entry)==fields,"sidecar entry")
        cert=entry["certificate"];task=entry["task"]
        require(cert["certificate_sha256"]==row["certificate_pin"],"portable certificate identity")
        p.validate_task(task,row["task_pin"])
        data=entry.get("worker_sources")
        needs=task["kind"]=="pi-phi-prefix-v1"
        require(needs==(data is not None)==(row["sources"] is not None),"portable worker source scope")
        if needs:
            from knowledge import mathematical_worker_archive as worker
            with tempfile.TemporaryDirectory(prefix=".math-worker-replay-") as tmp:
                sources=worker.materialize(data,task,Path(tmp)/"worker")
                p.verify_certificate(cert,task,row["task_pin"],entry["authority"],row["authority_pin"],sources)
        else:
            p.verify_certificate(cert,task,row["task_pin"],entry["authority"],row["authority_pin"])
        checked.append((row,cert["body"]["result"]))
    g=graph.derive(checked,sp)
    expected=companion.bind(base.verify(base_root,base_pin),g,sp,base_pin)
    require(expected["companion_sha256"]==companion_pin and expected==payload["companion"],"sidecar companion replay mismatch")
    return expected

def seal(home,selection_file,selection_pin,base_root,base_pin,companion_pin,recipients,output):
    p=graph._scripts();require=p.require
    output=Path(output).absolute()
    require(not output.resolve().is_relative_to(Path(base_root).resolve()) and not output.resolve().is_relative_to(Path(home).resolve()),"sidecar outside source directories")
    require(not output.exists() and not output.is_symlink(),"output already exists")
    values=age.recipients(recipients)
    payload=assemble(home,selection_file,selection_pin,base_root,base_pin,companion_pin)
    portable=payload["schema"]==PORTABLE_SCHEMA
    raw=p.w.canonical(payload);require(len(raw)<=(PORTABLE_MAX if portable else MAX_BYTES),"sidecar payload budget")
    args=[age.executable(),"--encrypt"]
    for value in values:args.extend(("-r",value))
    with tempfile.NamedTemporaryFile(dir=output.parent) as tmp:
        result=subprocess.run(args,input=raw,stdout=tmp,stderr=subprocess.DEVNULL,timeout=60)
        require(result.returncode==0,"age encryption failed")
        tmp.flush();os.fsync(tmp.fileno())
        size,pin=age.digest(Path(tmp.name),PORTABLE_CIPHER if portable else MAX_CIPHER);os.link(tmp.name,output)
    age.sync_directory(output.parent)
    return {"schema":payload["schema"]+".sealed","ciphertext_sha256":pin,"ciphertext_bytes":size,
            "base_manifest_sha256":base_pin,"companion_sha256":companion_pin,"entries":len(payload["entries"]),
            "encrypted":True,"decryption_tested":False,"stored_on_chain":False,"live_activation":False}

def open_sidecar(path,pin,base_root,base_pin,companion_pin,identity,destination=None):
    p=graph._scripts();require=p.require
    path=Path(path);age.regular(path)
    require(p.c.hexkey(pin) and p.c.hexkey(base_pin) and p.c.hexkey(companion_pin),"detached sidecar pins")
    key=age.native_identity(identity);dest=None if destination is None else Path(destination).absolute()
    if dest is not None:
        require(not dest.exists() and not dest.is_symlink() and dest.parent.resolve()==dest.parent
                and not dest.resolve().is_relative_to(Path(base_root).resolve()),"fresh recovery destination outside base")
    with path.open("rb") as stream:
        raw=stream.read(PORTABLE_CIPHER+1)
    import hashlib
    require(0<len(raw)<=PORTABLE_CIPHER and hashlib.sha256(raw).hexdigest()==pin,"sidecar ciphertext pin")
    # Only bounded authenticated plaintext is materialized in memory.
    with tempfile.TemporaryFile() as cipher:
        cipher.write(raw);cipher.seek(0)
        with subprocess.Popen([age.executable(),"--decrypt","-i",str(key)],stdin=cipher,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL) as proc:
            try:
                payload_raw=proc.stdout.read(PORTABLE_MAX+1)
                require(len(payload_raw)<=PORTABLE_MAX,"sidecar plaintext budget")
                require(proc.wait(timeout=60)==0,"age authentication failed")
            except BaseException:
                if proc.poll() is None:proc.kill()
                proc.wait();raise
    payload=json.loads(payload_raw)
    require(p.w.canonical(payload)==payload_raw,"sidecar canonical payload")
    result=verify_payload(payload,base_root,base_pin,companion_pin)
    portable=payload["schema"]==PORTABLE_SCHEMA
    require(portable or len(raw)<=MAX_CIPHER,"legacy sidecar ciphertext budget")
    relocated_pin=None
    if dest is not None:
        # Never interpret archived path names as filesystem instructions.
        # Publish only fixed hash-named artifacts in a new directory.
        dest.mkdir(mode=0o700,parents=False,exist_ok=False)
        try:
            home=dest/"ai";home.mkdir(mode=0o700)
            evidence=home/"mathematical-evidence";evidence.mkdir(mode=0o700)
            rows=[]
            for row,entry in zip(payload["selection"],payload["entries"]):
                tp=row["task_pin"]
                tf=dest/(tp+"-task.json");af=dest/(tp+"-authority.json")
                for f,v in ((tf,entry["task"]),(af,entry["authority"]),(evidence/(tp+".json"),entry["certificate"])):p.w.write_new(f,v)
                source=None
                if entry.get("worker_sources") is not None:
                    from knowledge import mathematical_worker_archive as worker
                    source=dest/(tp+"-sources.json")
                    paths=worker.materialize(entry["worker_sources"],entry["task"],dest/(tp+"-worker"))
                    p.w.write_new(source,paths)
                rows.append(dict(row,task=str(tf),authority=str(af),sources=None if source is None else str(source)))
            relocated_pin=p.digest(rows);p.w.write_new(dest/"selection.json",rows)
            p.w.write_new(dest/"original-companion.json",result)
            age.sync_directory(dest)
        except BaseException:
            import shutil
            shutil.rmtree(dest);raise
    return {"schema":payload["schema"]+".review","ciphertext_sha256":pin,"base_manifest_sha256":base_pin,"companion_sha256":companion_pin,
            "age_authenticated":True,"mathematical_certificates_recomputed":True,"base_replayed":True,
            "restored_to_new_directory":dest is not None,"relocated_selection_sha256":relocated_pin,
            "source_free_tasks_only":not portable,"worker_archives_replayed":portable,"base_archive_format_changed":False,"stored_on_chain":False,"live_activation":False}


def open_pair(base_archive,base_ciphertext_pin,capture_pin,base_pin,base_identity,
              math_archive,math_ciphertext_pin,companion_pin,math_identity,destination=None):
    """Recover two independently pinned ciphertexts as one local package.

    No dependency on an already decrypted base or original math paths.
    Stage both verified packages before publishing a fresh destination.
    The original formats, signatures and manifest pins stay unchanged.
    """
    p=graph._scripts();require=p.require
    require(all(p.c.hexkey(x) for x in (base_ciphertext_pin,capture_pin,base_pin,math_ciphertext_pin,companion_pin)),
            "detached paired recovery pins")
    require(Path(base_archive).resolve()!=Path(math_archive).resolve(),"distinct ciphertexts required")
    dest=None if destination is None else Path(destination).absolute()
    if dest is not None:
        require(dest.parent.resolve()==dest.parent and not os.path.lexists(dest),"fresh canonical recovery destination")
    with tempfile.TemporaryDirectory(prefix=".math-paired-recovery-",dir=dest.parent if dest is not None else None) as tmp:
        staged=Path(tmp)/"package";staged.mkdir(mode=0o700)
        base_root=staged/"base"
        base_result=age.open_vault(base_archive,base_ciphertext_pin,capture_pin,base_pin,base_identity,base_root)
        require(base_result["age_authenticated"] is True and base_result["component_replay_verified"] is True,"base recovery required")
        math_root=staged/"mathematical"
        result=open_sidecar(math_archive,math_ciphertext_pin,base_root,base_pin,companion_pin,math_identity,
                            math_root if dest is not None else None)
        relocated=None
        if dest is not None:
            selection=math_root/"selection.json";rows=p.w.read(selection,65536)
            require(p.digest(rows)==result["relocated_selection_sha256"],"staged selection pin")
            checked=graph.build(math_root/"ai",rows,result["relocated_selection_sha256"])
            # The sidecar restore created absolute staged paths. Rebase only
            # our own staged selection to the final, reserved destination.
            # A new selection digest is intentional, not the original pin.
            final=dest/"mathematical"
            rebased=[]
            for row in rows:
                tp=row["task_pin"];sources=None
                if row["sources"] is not None:
                    from knowledge import mathematical_worker_archive as worker
                    f=math_root/(tp+"-sources.json");f.unlink()
                    p.w.write_new(f,worker.paths_at(final/(tp+"-worker")))
                    sources=str(final/f.name)
                rebased.append(dict(row,task=str(final/(tp+"-task.json")),authority=str(final/(tp+"-authority.json")),sources=sources))
            relocated=p.digest(rebased)
            selection.unlink();p.w.write_new(selection,rebased)
            require(checked["body"]["all_selected_certificates_recomputed"] is True,"restored graph replay")
        body={"schema":"inpinity.mathematical-genome.paired-recovery.v1",
              "base_ciphertext_sha256":base_ciphertext_pin,"base_capture_sha256":capture_pin,
              "base_manifest_sha256":base_pin,"mathematical_ciphertext_sha256":math_ciphertext_pin,
              "companion_sha256":companion_pin,"relocated_selection_sha256":relocated,
              "both_age_archives_authenticated":True,"base_components_replayed":True,
              "mathematical_certificates_recomputed":True,"source_free_tasks_only":result["source_free_tasks_only"],
              "worker_archives_replayed":result["worker_archives_replayed"],
              "restored_to_new_directory":dest is not None,"cross_store_atomic_capture":False,
              "full_ai_state":False,"stored_on_chain":False,"live_activation":False}
        report={"body":body,"recovery_sha256":p.digest(body)}
        if dest is not None:
            p.w.write_new(staged/"RECOVERY_VERIFIED.json",report)
            age.sync_directory(math_root);age.sync_directory(staged)
            dest.mkdir(mode=0o700,parents=False,exist_ok=False)
            try:os.rename(staged,dest)
            except BaseException:dest.rmdir();raise
            age.sync_directory(dest.parent)
        return report
