from copy import deepcopy
import hashlib
import io
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

from knowledge import encrypted_genome as g, coordinated_genome as coordinated, continuity as c
from test_active_coordinated_genome import fixture_args


class EncryptedGenomeTests(unittest.TestCase):
    def setUp(self):
        if not shutil.which("age") or not shutil.which("age-keygen"):
            if os.environ.get("INPINITY_REQUIRE_AGE")=="1":
                self.fail("age and age-keygen are mandatory in the encryption CI")
            self.skipTest("install age and age-keygen for actual cryptographic tests")
        tmp=tempfile.TemporaryDirectory();self.addCleanup(tmp.cleanup)
        self.root=Path(tmp.name)
        self.keys=[];self.recipients=[]
        for i in range(3):
            key=self.root/f"identity-{i}.key"
            subprocess.run(["age-keygen","-o",str(key)],stdout=subprocess.DEVNULL,
                           stderr=subprocess.DEVNULL,check=True)
            key.chmod(0o600)
            public=subprocess.check_output(["age-keygen","-y",str(key)],text=True).strip()
            self.keys.append(key);self.recipients.append(public)
        self.package=self.root/"package"
        result=coordinated.capture(**fixture_args(self.root),destination=self.package)
        self.cp=result["capture_sha256"];self.mp=result["manifest_sha256"]
        self.archive=self.root/"vault.age"
        self.report=g.seal(self.package,self.cp,self.mp,self.recipients[:2],self.archive)
        self.pin=self.report["ciphertext_sha256"]

    def opened(self,path=None,expected=None,key=None,destination=None):
        return g.open_vault(path or self.archive,expected or self.pin,self.cp,self.mp,
                            key or self.keys[0],destination)

    def test_health_projection_after_actual_decryption(self):
        import knowledge_health as health
        from knowledge import continuity as continuity
        body=health.inspect_encrypted(self.archive,self.pin,self.cp,self.mp,self.keys[1])
        self.assertTrue(body["encrypted_archive_authenticated"])
        self.assertEqual(body["source_mode"],"encrypted")
        plain=health.inspect_coordinated(self.package,self.cp,self.mp)
        self.assertEqual(body["components"],plain["components"])
        raw=continuity.canonical(body)
        for secret in (self.pin,self.cp,self.mp,str(self.root),self.recipients[0]):
            self.assertNotIn(secret.encode(),raw)
        with self.assertRaises(ValueError):
            health.inspect_encrypted(self.archive,self.pin,self.cp,self.mp,self.keys[2])

    def test_real_age_roundtrip_and_recovery_recipient(self):
        self.assertTrue(self.report["encrypted"])
        self.assertFalse(self.report["decryption_tested"])
        self.assertEqual(self.report["recipient_count"],2)
        raw=self.archive.read_bytes()
        self.assertTrue(raw.startswith(b"age-encryption.org/v1\n"))
        self.assertNotIn(b"die Bank steht am Fluss",raw)
        self.assertNotIn(self.cp.encode(),raw)
        primary=self.opened()
        self.assertTrue(primary["age_authenticated"])
        self.assertTrue(primary["component_replay_verified"])
        self.assertEqual(primary,self.opened(key=self.keys[1]))
        dest=self.root/"recovered-package"
        result=self.opened(key=self.keys[1],destination=dest)
        self.assertTrue(result["plaintext_package_restored"])
        self.assertEqual(g.inventory(dest),g.inventory(self.package))
        self.assertEqual(coordinated.verify(dest,self.cp,self.mp)["components"],result["components"])
        # Exact restored content, randomized ciphertext on re-sealing.
        second=self.root/"second.age"
        again=g.seal(dest,self.cp,self.mp,self.recipients[:2],second)
        self.assertNotEqual(again["ciphertext_sha256"],self.pin)
        self.assertTrue(self.opened(second,again["ciphertext_sha256"])["age_authenticated"])
        with self.assertRaises((ValueError,FileExistsError)):
            self.opened(destination=dest)
        with self.assertRaises((ValueError,FileExistsError)):
            g.seal(self.package,self.cp,self.mp,self.recipients[:2],self.archive)
        self.assertEqual(self.archive.read_bytes(),raw)

    def test_verified_private_commitment_opening(self):
        from knowledge import private_genome_commitment as private, active_snapshot as local
        args=dict(archive=self.archive,ciphertext=self.pin,capture=self.cp,manifest=self.mp,
                  identity=self.keys[0],network="private-study",authority="inpi1fixture",
                  window="100",previous="")
        first=private.prepare(**args)
        second=private.prepare(**args)
        self.assertNotEqual(first["commitment_sha256"],second["commitment_sha256"])
        path=self.root/"opening.json";local.write_new(path,first)
        verified=private.verify(private.read_opening(path),first["commitment_sha256"],self.archive,self.keys[1])
        self.assertTrue(verified["archive_replay_verified"])
        self.assertFalse(verified["chain_admission_verified"])
        self.assertFalse(verified["historical_learning_existence_verified"])
        for field in first["fields"][6:]:
            self.assertNotIn(field,str(verified))
        with self.assertRaises(ValueError):
            private.verify(first,first["commitment_sha256"],self.archive,self.keys[2])
        with self.assertRaises(ValueError):
            private.verify(first,"0"*64,self.archive,self.keys[0])

    def test_corruption_wrong_keys_and_pins(self):
        with self.assertRaises(ValueError):self.opened(key=self.keys[2])
        with self.assertRaises(ValueError):self.opened(expected="0"*64)
        with self.assertRaises(ValueError):
            g.open_vault(self.archive,self.pin,"0"*64,self.mp,self.keys[0])
        raw=self.archive.read_bytes()
        changed=bytearray(raw);changed[-1]^=1
        for i,data in enumerate((bytes(changed),raw[:-1],raw+b"extra")):
            path=self.root/f"bad-{i}.age";path.write_bytes(data)
            # Even a recomputed ciphertext hash cannot bypass authentication.
            destination=self.root/f"failed-{i}"
            with self.assertRaises((ValueError,OSError)):
                self.opened(path,hashlib.sha256(data).hexdigest(),destination=destination)
            self.assertFalse(destination.exists())
        self.keys[0].chmod(0o644)
        with self.assertRaises(ValueError):self.opened()
        self.keys[0].chmod(0o600)
        with self.assertRaises(ValueError):
            g.seal(self.package,self.cp,self.mp,[self.recipients[0]]*2,self.root/"duplicate.age")

    def test_reject_unsafe_inner_inventory_and_unverified_package(self):
        body=g.header(g.inventory(self.package),self.cp,self.mp)
        for name in ("../escape","/absolute","dictionary/sources/../../escape"):
            bad=deepcopy(body);bad["files"][0]["name"]=name
            raw=c.canonical(bad)
            root=self.root/"extract";root.mkdir(exist_ok=True)
            with self.assertRaises(ValueError):
                g.extract(io.BytesIO(g.MAGIC+len(raw).to_bytes(4,"big")+raw),root,self.cp,self.mp)
            self.assertFalse(list(root.iterdir()))
        extra=self.package/"unexpected.key";extra.write_text("synthetic non-key fixture")
        with self.assertRaises(ValueError):
            g.seal(self.package,self.cp,self.mp,self.recipients[:1],self.root/"unexpected.age")
        extra.unlink()
        (self.package/"lessons.json").write_bytes(b"{}")
        output=self.root/"invalid.age"
        with self.assertRaises((ValueError,KeyError)):
            g.seal(self.package,self.cp,self.mp,self.recipients[:1],output)
        self.assertFalse(output.exists())


if __name__=="__main__":
    unittest.main()
