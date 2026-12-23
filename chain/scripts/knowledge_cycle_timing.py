"""Fixed-stage monotonic instrumentation for disposable knowledge drills.

Measurements are diagnostic, not consensus inputs or admission authority.
No private paths, keys, content, commitments, or arbitrary stage labels.
"""
from contextlib import contextmanager
import time

SCHEMA="inpinity.ai.cycle-timing.study.v1"
STAGES=("orchestrate","replicate","collect_evidence","review","export","restore")
LIMIT=2**63-1


class Timing:
    def __init__(self,clock=time.monotonic_ns):
        self.clock=clock
        self.values={}
        self.active=False

    @contextmanager
    def measure(self,stage):
        if stage not in STAGES or stage in self.values or self.active:
            raise ValueError("unexpected timing stage")
        start=self.clock()
        self.active=True
        try:
            yield
        except BaseException:
            raise
        else:
            elapsed=self.clock()-start
            if type(elapsed) is not int or not 0<=elapsed<=LIMIT:
                raise ValueError("invalid monotonic elapsed time")
            self.values[stage]=elapsed
        finally:
            self.active=False

    def report(self,window,observed_header,pre_sign_tip,included_height):
        if (set(self.values)!=set(STAGES) or
                not all(type(x) is int for x in (window,observed_header,pre_sign_tip,included_height)) or
                not 0<window<observed_header<=pre_sign_tip<included_height<=window+100 or
                window%100):
            raise ValueError("incomplete timing or admission height profile")
        # Ceiling in ms; total of individual stages excludes intervening
        # operations and signing. Actual heights include that elapsed work.
        ms={k:(self.values[k]+999999)//1000000 for k in STAGES}
        return {"schema":SCHEMA,"window":window,"stage_ms":ms,
                "measured_pre_sign_stage_ms":sum(ms[k] for k in STAGES if k!="restore"),
                "observed_header":observed_header,"pre_sign_rpc_tip":pre_sign_tip,
                "included_height":included_height,"remaining_blocks_at_pre_sign_tip":window+100-pre_sign_tip,
                "blocks_between_observation_and_inclusion":included_height-observed_header,
                "single_host_fixture":True,"latest_network_tip_verified":False,
                "worst_case_measured":False,"production_authorized":False}
