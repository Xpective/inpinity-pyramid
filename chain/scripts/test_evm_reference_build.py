"""Exercise the complete SC reference launcher with local command doubles.
These tests NEVER download dependencies or run an EVM. The separate
sc-reference workflow must execute real Go/SDK/VM tests.
"""
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest

SCRIPT = Path(__file__).with_name('evm_reference_build.sh')
FIXTURE = SCRIPT.parent / 'fixtures' / 'evm_signed_lab_test.go.txt'
ORACLES = ('evm_supply_review.go', 'evm_balance_plan.go', 'evm_execution_boundary.go')
ORACLE_DIR = SCRIPT.parent.parent / 'offchain' / 'monetary'
MOCK = r'''
import json, os, sys
from pathlib import Path
name = Path(sys.argv[0]).name
args = sys.argv[1:]
mode = os.environ['SC_TEST_MODE']
with open(os.environ['SC_TEST_LOG'], 'a') as log:
    log.write(json.dumps([name, args, os.getcwd()])+'\n')
if name == 'git':
    if args[0] == 'init':
        root = Path(args[-1])
        (root/'evmd/tests/integration').mkdir(parents=True)
    elif 'rev-parse' in args:
        ref = args[-1]
        pins = {'HEAD':'1c66b7619e68d300c69127c7db9697f4ace9eee9',
                'HEAD:go.mod':'97ae0ec1561867c32f6ca1fc5eea1a456a7c5272',
                'HEAD:evmd/go.mod':'9dbd6cea15fcaebff5e7ec59c2482bdfaef6fc04'}
        print('wrong' if mode=='bad-pin' and ref=='HEAD:go.mod' else pins[ref])
    elif 'diff' in args and mode=='changed-dependency':
        sys.exit(1)
    elif not any(x in args for x in ('fetch','checkout','diff')):
        sys.exit(9)
elif name == 'go':
    assert os.environ['GOFLAGS'] == '-mod=readonly -modcacherw'
    if args == ['env','GOVERSION']:
        print('go1.23.2' if mode=='old-go' else 'go1.26.12')
    elif args == ['mod','verify']:
        if mode=='bad-module': sys.exit(1)
    elif args[0]=='build':
        assert '-tags=test' not in args, 'reference binary must not enable test hooks'
        binary=Path(args[args.index('-o')+1]); binary.write_text('#!/bin/sh\nexit 0\n'); binary.chmod(0o700)
    elif args[0]=='version':
        pass
    elif args[0]=='test':
        assert '-tags=test' in args, 'upstream tests require test build tag'
        if '-run' in args:
            selector=args[args.index('-run')+1]
            names={'^Test(KeeperTestSuite|NestedEVMExtensionCallSuite|MsgEthereumTxDispatchedByAnotherMsg)$':['TestKeeperTestSuite','TestNestedEVMExtensionCallSuite','TestMsgEthereumTxDispatchedByAnotherMsg'],
                   '^TestBalanceHandlerTestSuite$':['TestBalanceHandlerTestSuite'],
                   '^TestInpinity(SignedBytecodeReference|OrderedRuntimeBoundary)}[selector]
            if 'TestInpinitySignedBytecodeReference' in names:
                assert Path('tests/integration/inpinity_signed_lab_test.go').read_bytes()==Path(os.environ['SC_TEST_FIXTURE']).read_bytes()
                for name in ('evm_supply_review.go','evm_balance_plan.go','evm_execution_boundary.go'):
                    expected=(Path(os.environ['SC_TEST_ORACLE_DIR'])/name).read_text().replace('package monetary','package integration',1)
                    assert (Path('tests/integration')/('inpinity_'+name)).read_text()==expected
                if mode=='missing-test': names=['TestInpinitySignedBytecodeReference']
                if mode=='skipped-test':
                    print('--- SKIP: TestInpinityOrderedRuntimeBoundary (0.00s)'); names=['TestInpinitySignedBytecodeReference']
            for test in names: print('--- PASS: '+test+' (0.01s)')
            if mode=='failed-test' and 'TestInpinitySignedBytecodeReference' in names: sys.exit(1)
        print('PASS')
    else:
        sys.exit(9)
else:
    sys.exit(9)
'''


class ReferenceLauncherTest(unittest.TestCase):
    def run_case(self, mode, missing_fixture=False):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            scripts = root/'scripts'; scripts.mkdir()
            shutil.copyfile(SCRIPT, scripts/SCRIPT.name)
            (scripts/'fixtures').mkdir()
            if not missing_fixture:
                shutil.copyfile(FIXTURE, scripts/'fixtures'/FIXTURE.name)
            oracle=root/'offchain'/'monetary'; oracle.mkdir(parents=True)
            for name in ORACLES: shutil.copyfile(ORACLE_DIR/name,oracle/name)
            bin_dir = root/'bin'; bin_dir.mkdir()
            for name in ('git','go'):
                path = bin_dir/name
                path.write_text('#!'+sys.executable+'\n'+MOCK)
                path.chmod(0o700)
            log=root/'commands.jsonl'; log.touch()
            scratch=root/'scratch'; scratch.mkdir()
            env=dict(os.environ, PATH=str(bin_dir)+os.pathsep+os.environ['PATH'], TMPDIR=str(scratch), SC_TEST_MODE=mode, SC_TEST_LOG=str(log), SC_TEST_FIXTURE=str(FIXTURE), SC_TEST_ORACLE_DIR=str(ORACLE_DIR))
            proc=subprocess.run(['bash',str(scripts/SCRIPT.name)],cwd=root,env=env,capture_output=True,text=True,timeout=30)
            calls=[json.loads(line) for line in log.read_text().splitlines()]
            self.assertEqual(list(scratch.iterdir()), [], 'disposable directory must be removed')
            self.assertEqual((scripts/SCRIPT.name).read_bytes(), SCRIPT.read_bytes())
            return proc,calls

    def test_complete_launcher(self):
        proc,calls=self.run_case('ok')
        self.assertEqual(proc.returncode,0,proc.stderr)
        self.assertIn('upstream reference only',proc.stdout)
        tests=[args for name,args,_ in calls if name=='go' and args[0]=='test']
        self.assertEqual(len(tests),4)
        self.assertEqual(tests[-1][-2:],['^TestInpinity(SignedBytecodeReference|OrderedRuntimeBoundary))
        self.assertIn('diff',calls[-1][1])

    def test_early_failure(self):
        for mode,missing in [('old-go',False),('ok',True),('bad-pin',False),('bad-module',False)]:
            with self.subTest(mode=mode,missing=missing):
                proc,calls=self.run_case(mode,missing)
                self.assertNotEqual(proc.returncode,0)
                self.assertFalse(any(n=='go' and a[0]=='test' for n,a,_ in calls))
                self.assertNotIn('upstream reference only',proc.stdout)

    def test_rejects_false_green_and_changed_dependencies(self):
        for mode in ('missing-test','skipped-test','failed-test','changed-dependency'):
            with self.subTest(mode=mode):
                proc,_=self.run_case(mode)
                self.assertNotEqual(proc.returncode,0)
                self.assertNotIn('upstream reference only',proc.stdout)


if __name__=='__main__':
    unittest.main()
:['TestInpinitySignedBytecodeReference','TestInpinityOrderedRuntimeBoundary']}[selector]
            if names==['TestInpinitySignedBytecodeReference']:
                assert Path('tests/integration/inpinity_signed_lab_test.go').read_bytes()==Path(os.environ['SC_TEST_FIXTURE']).read_bytes()
                if mode=='missing-test': names=[]
                if mode=='skipped-test':
                    print('--- SKIP: TestInpinitySignedBytecodeReference (0.00s)'); names=[]
            for test in names: print('--- PASS: '+test+' (0.01s)')
            if mode=='failed-test' and 'TestInpinitySignedBytecodeReference' in names: sys.exit(1)
        print('PASS')
    else:
        sys.exit(9)
else:
    sys.exit(9)
'''


class ReferenceLauncherTest(unittest.TestCase):
    def run_case(self, mode, missing_fixture=False):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            scripts = root/'scripts'; scripts.mkdir()
            shutil.copyfile(SCRIPT, scripts/SCRIPT.name)
            (scripts/'fixtures').mkdir()
            if not missing_fixture:
                shutil.copyfile(FIXTURE, scripts/'fixtures'/FIXTURE.name)
            bin_dir = root/'bin'; bin_dir.mkdir()
            for name in ('git','go'):
                path = bin_dir/name
                path.write_text('#!'+sys.executable+'\n'+MOCK)
                path.chmod(0o700)
            log=root/'commands.jsonl'; log.touch()
            scratch=root/'scratch'; scratch.mkdir()
            env=dict(os.environ, PATH=str(bin_dir)+os.pathsep+os.environ['PATH'], TMPDIR=str(scratch), SC_TEST_MODE=mode, SC_TEST_LOG=str(log), SC_TEST_FIXTURE=str(FIXTURE))
            proc=subprocess.run(['bash',str(scripts/SCRIPT.name)],cwd=root,env=env,capture_output=True,text=True,timeout=30)
            calls=[json.loads(line) for line in log.read_text().splitlines()]
            self.assertEqual(list(scratch.iterdir()), [], 'disposable directory must be removed')
            self.assertEqual((scripts/SCRIPT.name).read_bytes(), SCRIPT.read_bytes())
            return proc,calls

    def test_complete_launcher(self):
        proc,calls=self.run_case('ok')
        self.assertEqual(proc.returncode,0,proc.stderr)
        self.assertIn('upstream reference only',proc.stdout)
        tests=[args for name,args,_ in calls if name=='go' and args[0]=='test']
        self.assertEqual(len(tests),4)
        self.assertEqual(tests[-1][-2:],['^TestInpinitySignedBytecodeReference$','./tests/integration'])
        self.assertIn('diff',calls[-1][1])

    def test_early_failure(self):
        for mode,missing in [('old-go',False),('ok',True),('bad-pin',False),('bad-module',False)]:
            with self.subTest(mode=mode,missing=missing):
                proc,calls=self.run_case(mode,missing)
                self.assertNotEqual(proc.returncode,0)
                self.assertFalse(any(n=='go' and a[0]=='test' for n,a,_ in calls))
                self.assertNotIn('upstream reference only',proc.stdout)

    def test_rejects_false_green_and_changed_dependencies(self):
        for mode in ('missing-test','skipped-test','failed-test','changed-dependency'):
            with self.subTest(mode=mode):
                proc,_=self.run_case(mode)
                self.assertNotEqual(proc.returncode,0)
                self.assertNotIn('upstream reference only',proc.stdout)


if __name__=='__main__':
    unittest.main()
,'./tests/integration'])
        self.assertIn('diff',calls[-1][1])

    def test_early_failure(self):
        for mode,missing in [('old-go',False),('ok',True),('bad-pin',False),('bad-module',False)]:
            with self.subTest(mode=mode,missing=missing):
                proc,calls=self.run_case(mode,missing)
                self.assertNotEqual(proc.returncode,0)
                self.assertFalse(any(n=='go' and a[0]=='test' for n,a,_ in calls))
                self.assertNotIn('upstream reference only',proc.stdout)

    def test_rejects_false_green_and_changed_dependencies(self):
        for mode in ('missing-test','skipped-test','failed-test','changed-dependency'):
            with self.subTest(mode=mode):
                proc,_=self.run_case(mode)
                self.assertNotEqual(proc.returncode,0)
                self.assertNotIn('upstream reference only',proc.stdout)


if __name__=='__main__':
    unittest.main()
:['TestInpinitySignedBytecodeReference','TestInpinityOrderedRuntimeBoundary']}[selector]
            if names==['TestInpinitySignedBytecodeReference']:
                assert Path('tests/integration/inpinity_signed_lab_test.go').read_bytes()==Path(os.environ['SC_TEST_FIXTURE']).read_bytes()
                if mode=='missing-test': names=[]
                if mode=='skipped-test':
                    print('--- SKIP: TestInpinitySignedBytecodeReference (0.00s)'); names=[]
            for test in names: print('--- PASS: '+test+' (0.01s)')
            if mode=='failed-test' and 'TestInpinitySignedBytecodeReference' in names: sys.exit(1)
        print('PASS')
    else:
        sys.exit(9)
else:
    sys.exit(9)
'''


class ReferenceLauncherTest(unittest.TestCase):
    def run_case(self, mode, missing_fixture=False):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            scripts = root/'scripts'; scripts.mkdir()
            shutil.copyfile(SCRIPT, scripts/SCRIPT.name)
            (scripts/'fixtures').mkdir()
            if not missing_fixture:
                shutil.copyfile(FIXTURE, scripts/'fixtures'/FIXTURE.name)
            bin_dir = root/'bin'; bin_dir.mkdir()
            for name in ('git','go'):
                path = bin_dir/name
                path.write_text('#!'+sys.executable+'\n'+MOCK)
                path.chmod(0o700)
            log=root/'commands.jsonl'; log.touch()
            scratch=root/'scratch'; scratch.mkdir()
            env=dict(os.environ, PATH=str(bin_dir)+os.pathsep+os.environ['PATH'], TMPDIR=str(scratch), SC_TEST_MODE=mode, SC_TEST_LOG=str(log), SC_TEST_FIXTURE=str(FIXTURE))
            proc=subprocess.run(['bash',str(scripts/SCRIPT.name)],cwd=root,env=env,capture_output=True,text=True,timeout=30)
            calls=[json.loads(line) for line in log.read_text().splitlines()]
            self.assertEqual(list(scratch.iterdir()), [], 'disposable directory must be removed')
            self.assertEqual((scripts/SCRIPT.name).read_bytes(), SCRIPT.read_bytes())
            return proc,calls

    def test_complete_launcher(self):
        proc,calls=self.run_case('ok')
        self.assertEqual(proc.returncode,0,proc.stderr)
        self.assertIn('upstream reference only',proc.stdout)
        tests=[args for name,args,_ in calls if name=='go' and args[0]=='test']
        self.assertEqual(len(tests),4)
        self.assertEqual(tests[-1][-2:],['^TestInpinitySignedBytecodeReference$','./tests/integration'])
        self.assertIn('diff',calls[-1][1])

    def test_early_failure(self):
        for mode,missing in [('old-go',False),('ok',True),('bad-pin',False),('bad-module',False)]:
            with self.subTest(mode=mode,missing=missing):
                proc,calls=self.run_case(mode,missing)
                self.assertNotEqual(proc.returncode,0)
                self.assertFalse(any(n=='go' and a[0]=='test' for n,a,_ in calls))
                self.assertNotIn('upstream reference only',proc.stdout)

    def test_rejects_false_green_and_changed_dependencies(self):
        for mode in ('missing-test','skipped-test','failed-test','changed-dependency'):
            with self.subTest(mode=mode):
                proc,_=self.run_case(mode)
                self.assertNotEqual(proc.returncode,0)
                self.assertNotIn('upstream reference only',proc.stdout)


if __name__=='__main__':
    unittest.main()
