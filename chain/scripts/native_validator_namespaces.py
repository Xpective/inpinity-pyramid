"""Disposable Linux CI network namespaces, no host bridge or default route.

Requires an explicitly selected CI mode and non-interactive sudo. Only
fresh, randomly named namespaces are created/deleted. Validator processes
drop back to the invoking UID/GID before running any project code.
"""
import contextlib,os,signal,subprocess as sp,sys,uuid
from pathlib import Path

class IsolatedValidatorNetwork:
    def __init__(self):
        self.prefix="inpi-ci-"+uuid.uuid4().hex[:12]
        self.bridge=self.prefix+"-switch"
        self.names={i:self.prefix+"-"+str(i) for i in range(1,5)}
        self.created=[]
    def ip(self,*args):
        return sp.check_output(["sudo","-n","ip",*map(str,args)],stderr=sp.STDOUT,timeout=15,text=True)
    def create(self,name):
        self.ip("netns","add",name);self.created.append(name)
    def __enter__(self):
        if sys.platform!="linux" or os.getuid()==0 or os.getenv("CI")!="true":
            raise RuntimeError("private namespace rehearsal requires non-root Linux CI with sudo")
        try:
            self.create(self.bridge)
            self.ip("-n",self.bridge,"link","add","br0","type","bridge")
            self.ip("-n",self.bridge,"link","set","br0","up")
            for slot,name in self.names.items():
                self.create(name)
                port="v"+str(slot)
                self.ip("-n",self.bridge,"link","add",port,"type","veth","peer","name","eth0","netns",name)
                self.ip("-n",self.bridge,"link","set",port,"master","br0")
                self.ip("-n",self.bridge,"link","set",port,"up")
                self.ip("-n",name,"link","set","lo","up")
                self.ip("-n",name,"addr","add",self.address(slot)+"/24","dev","eth0")
                self.ip("-n",name,"link","set","eth0","up")
                routes=self.ip("-n",name,"route","show")
                if "default" in routes or "10.77.0.0/24" not in routes:
                    raise RuntimeError("unexpected private namespace route")
            return self
        except BaseException:
            self.__exit__(*sys.exc_info());raise
    @staticmethod
    def address(slot):return "10.77.0."+str(slot)
    def command(self,slot,argv,pidfile,home):
        # The pid file belongs to this fresh coordinator directory.
        # exec keeps the unprivileged child's PID stable for SIGTERM.
        launcher="import os,sys; p=sys.argv[1]; f=open(p,'x'); f.write(str(os.getpid())); f.close(); os.execv(sys.argv[2],sys.argv[2:])"
        return ["sudo","-n","ip","netns","exec",self.names[slot],
                "setpriv","--reuid="+str(os.getuid()),"--regid="+str(os.getgid()),"--init-groups",
                "env","HOME="+str(home),sys.executable,"-c",launcher,str(pidfile),*argv]
    def __exit__(self,typ,value,tb):
        errors=[]
        # Never delete a namespace we did not create. Stop residual
        # processes only in these test-owned network namespaces.
        for name in reversed(self.created):
            try:
                pids=self.ip("netns","pids",name).split()
                for pid in pids:
                    if pid.isdigit():
                        sp.run(["sudo","-n","kill","-KILL",pid],capture_output=True,timeout=5)
                self.ip("netns","delete",name)
            except (OSError,sp.SubprocessError) as e:errors.append(str(e))
        self.created.clear()
        if errors:
            print("namespace cleanup errors: "+repr(errors),file=sys.stderr)
            if typ is None:raise RuntimeError("namespace cleanup failed")
        return False

def network(private):
    return IsolatedValidatorNetwork() if private else contextlib.nullcontext(None)
