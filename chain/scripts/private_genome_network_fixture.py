"""Real multi-window encrypted recovery fixture for a disposable test chain.

The same synthetic lesson ledger advances between windows. No owner paths,
wallets, archive or identities accepted. The signer is the guarded network
harness, not this fixture or the admission tool.
"""
import json
import shutil
import subprocess

from block_evidence import require, number
import private_genome_cycle as cycle
import knowledge_cycle_orchestrator as orchestrator
import knowledge_cycle_replica as replica
import knowledge_cycle_admission as admission
from knowledge import learning_core
from knowledge_cycle_timing import Timing
from test_active_coordinated_genome import fixture_args

WINDOWS=(100,200,400,500)


class EncryptedNetworkFixture:
    def __init__(self,tmp,windows=WINDOWS):
        require(isinstance(windows,tuple) and 0<len(windows)<=4 and
                all(type(w) is int and w>0 and w%100==0 for w in windows) and
                tuple(sorted(set(windows)))==windows,"fixture windows")
        self.windows=windows
        require(shutil.which("age") and shutil.which("age-keygen"),"age required for network recovery drill")
        self.root=tmp/"encrypted-network-fixture"
        self.root.mkdir(mode=0o700,exist_ok=False)
        self.source=self.root/"source";self.source.mkdir(mode=0o700)
        self.args=fixture_args(self.source)
        self.args["browser_export"]=None
        self.cycles=self.root/"cycles";self.cycles.mkdir(mode=0o700)
        self.replicas=self.root/"replicas";self.replicas.mkdir(mode=0o700)
        self.keys=[];self.epochs={}
        for name in ("primary","recovery"):
            key=self.root/(name+".agekey")
            subprocess.run(["age-keygen","-o",str(key)],stdout=subprocess.DEVNULL,
                           stderr=subprocess.DEVNULL,check=True,timeout=20)
            key.chmod(0o600);self.keys.append(key)

    def prepare(self,drill,window,*,operator=None):
        from private_genome_network import capture
        require(drill.network.startswith("inpinity-knowledge-") and len(self.epochs)<len(self.windows) and window==self.windows[len(self.epochs)],
                "disposable fixture window")
        report=drill.last_report
        _,previous=cycle.head(report)
        plan=cycle.plan(report,previous)
        require(plan["target_window"]==window and plan["action"]=="prepare_verified_backup",
                "encrypted fixture plan")
        if self.epochs:
            item={"id":"epoch-"+str(window),"task":"sense","language":"de","word":"Bank",
                  "sentence":"die Bank steht am Fluss "+str(window),"label":"seat","source":"synthetic-fixture"}
            core,_=learning_core.transact(self.args["databases"]["lessons"],[item],
                                           expected=self.args["expected_lesson_head"])
            self.args["expected_lesson_head"]=core.head
        timing=Timing()
        config=json.loads(json.dumps(self.args,default=str))
        config_pin=orchestrator.c.pin(orchestrator.SCHEMA+".config",config)
        with timing.measure("orchestrate"):
            result=orchestrator.run(report,previous,plan["plan_sha256"],root=self.cycles,config=config,
                                    expected_config=config_pin,primary=self.keys[0],recovery=self.keys[1])
        require(result["dual_recipient_replay_verified"] and not result["execution_authorized"],
                "orchestrator profile")
        source=self.cycles/str(window);target=self.replicas/str(window)
        with timing.measure("replicate"):
            proof=replica.create(source,target,result["cycle_sha256"],*self.keys,allow_same_device=True)
        require(proof["two_recipient_replays_verified"],"replica export replay")
        health=json.loads((source/"health.json").read_bytes())
        version=health["components"]["lessons"]["version"]
        require(version==str(len(self.epochs)+1),"actual lesson progression")
        # Use a real fresh observation from both peers linked to the plan
        # header, not a simulated report or arbitrary RPC-advertised anchor.
        with timing.measure("collect_evidence"):
            drill.wait(plan["observed_header"]+2)
            tips=[number(node[-1]("status")["sync_info"]["latest_block_height"]) for node in drill.nodes[:2]]
            last=min(tips)-1
            require(plan["observed_header"]<last<=window+88,"fixture admission margin")
            evidence=[capture(node[-1],drill.network,plan["observed_header"],last,drill.head is None)
                      for node in drill.nodes[:2]]
            policy_evidence=None
            if operator is not None:
                import knowledge_policy_observation as policy_obs
                policy_evidence=[policy_obs.capture(node[-1],drill.network,plan["observed_header"],last)
                                 for node in drill.nodes[:2]]
        kwargs=dict(source=source,replica_dir=target,expected_cycle=result["cycle_sha256"],
                    expected_replica=proof["replica_sha256"],primary=self.keys[0],recovery=self.keys[1],
                    network=drill.network,authority=drill.actor,anchor=plan["observed_block"],
                    anchor_height=plan["observed_header"],last_height=last,trusting_seconds=86400,
                    allow_same_device_test=True,policy_evidence=policy_evidence,operator=operator)
        with timing.measure("review"):
            reviewed=admission.review(evidence,**kwargs)
        require("unsigned_message" not in reviewed and not reviewed["execution_authorized"],"first review profile")
        with timing.measure("export"):
            released=admission.review(evidence,expected_review=reviewed["review_sha256"],**kwargs)
        work_dir=source/"outbox"/str(window)
        work=cycle.load_work(work_dir,result["work_sha256"])
        message=released["unsigned_message"]
        if operator is None:
            require(message==work["message"],"reviewed original unsigned message")
        else:
            require(message["@type"]=="/inpinity.ai.v1.MsgSubmitScopedPrivateGenome" and
                    message["signer"]==operator and message["expected_revision"]==reviewed["policy_revision"] and
                    all(message[k]==work["message"][k] for k in ("window_end","commitment_sha256","expected_previous_record_sha256")) and
                    released["same_state_policy_verified"] is True and released["execution_authorized"] is False,
                    "scoped reviewed message binding")
        require(not released["signed"] and not released["broadcast"],"unsigned message required")
        current=max(number(node[-1]("status")["sync_info"]["latest_block_height"]) for node in drill.nodes[:2])
        require(current<=window+88,"test signing margin exhausted after replay")
        self.epochs[window]={"source":source,"replica":target,"result":result,"replica_pin":proof["replica_sha256"],
                "timing":timing,"observed_header":last,"pre_sign_tip":current,
                "version":version,"lesson_head":self.args["expected_lesson_head"],
                "message":message,"review_sha256":reviewed["review_sha256"],"original_opening":(work_dir/"opening.json").read_bytes(),
                "original_work":(work_dir/"work.json").read_bytes(),"admitted":False}
        return message

    def admitted(self,window,report):
        epoch=self.epochs[window]
        result=cycle.reconcile(report,epoch["source"]/"outbox"/str(window),epoch["result"]["work_sha256"])
        require(result["action"]=="included_at_observed_head" and result["stored_at_observed_head"] and
                "unsigned_message" not in result,"private outbox not reconciled")
        epoch["admitted"]=True
        # Simulated loss affects only generated completed cycle directories.
        # The synthetic learning source continues to evolve for the next window.
        shutil.rmtree(epoch["source"])

    def recover(self,records):
        require(list(self.epochs)==list(self.windows) and [r[0] for r in records]==list(self.windows),
                "multi-epoch recovery coverage")
        self.keys[0].unlink()
        versions=[];timings=[]
        for window,at,_,record,_,_ in records:
            epoch=self.epochs[window];result=epoch["result"]
            require(epoch["admitted"] and not epoch["source"].exists() and
                    record["CommitmentSHA256"]==epoch["message"]["commitment_sha256"] and
                    record["PreviousRecordSHA256"]==epoch["message"]["expected_previous_record_sha256"],
                    "authenticated record differs from recovered epoch")
            dest=self.root/("restored-"+str(window))
            with epoch["timing"].measure("restore"):
                checked=replica.verify(epoch["replica"],epoch["replica_pin"],result["cycle_sha256"],self.keys[1],dest)
            require(checked["archive_replay_verified"] and checked["encrypted_metadata_verified"] and
                    checked["commitment_sha256"]==record["CommitmentSHA256"],"replica record binding")
            require((dest/"work/opening.json").read_bytes()==epoch["original_opening"] and
                    (dest/"work/work.json").read_bytes()==epoch["original_work"],"original nonce/work changed")
            core,_=learning_core.transact(dest/"state/lessons/lessons.sqlite",expected=epoch["lesson_head"])
            require(str(len(core.events))==epoch["version"],"restored lesson version")
            for path in ("memory/memory.sqlite","dictionary/dictionary.sqlite",
                         "visual/visual-memory/examples.sqlite","RECOVERY_VERIFIED.json"):
                require((dest/"state"/path).is_file(),"missing restored component")
            require(any((dest/"state/models/models").glob("*.json")),"missing recovered model")
            versions.append(epoch["version"])
            timings.append(epoch["timing"].report(window,epoch["observed_header"],epoch["pre_sign_tip"],at))
        require(versions==[str(i+1) for i in range(len(self.windows))] and len({e["lesson_head"] for e in self.epochs.values()})==len(self.windows),
                "distinct restored learning states")
        return {"encrypted_fixture_replay_verified":True,"recovery_recipient_verified":True,
                "original_cycles_removed":len(self.windows),"outbox_nonce_retained":True,"private_openings_match_authenticated_records":True,
                "cycle_timings":timings,"restored_lesson_versions":versions,"restored_components_per_window":5,
                "same_device_fixture_mode":True,"historical_learning_existence_verified":False,
                "owner_data_used":False,"production_authorized":False}
