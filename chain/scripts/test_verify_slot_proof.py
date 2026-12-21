import copy
import hashlib
import struct
import unittest

import verify_slot_proof as verifier


class VerifySlotProofTest(unittest.TestCase):
    def fixture(self):
        def leaf(row, pos, pi, phi):
            return hashlib.sha256(b"inpinity.slot.v1" + struct.pack(">QQBB", row,pos,pi,phi)).digest()
        def parent(a,b):
            return hashlib.sha256(b"inpinity.internal.v1"+a+b).digest()
        a,b,c,d = [leaf(*v) for v in [(1,1,3,1),(2,1,1,6),(2,2,4,1),(2,3,1,8)]]
        root = parent(parent(a,b),parent(c,d)).hex()
        doc = {"schema":"inpinity.pyramid.slot.v1","scope":"genesis_coordinate",
               "merkle_status":"DRAFT_NOT_FROZEN","genesis_root":root,"genesis_slots":"4",
               "genesis_rows":"2","global_index":"2","row":"2","position":"2","row_width":"3",
               "mirror_position":"2","axis":True,"decimal_index":"1","pi":4,"phi":1,
               "leaf_hash":c.hex(),"proof":{"proof_version":1,"encoding_version":1,
               "siblings":[d.hex(),parent(a,b).hex()]}}
        return doc,root

    def test_verify_and_pins(self):
        doc,root=self.fixture()
        self.assertEqual(verifier.verify(doc,root,4,2)["verified"],"genesis_membership")
        for r,count,index in [("00"*32,4,2),(root,9,2),(root,4,1),(root,4,4)]:
            with self.assertRaises(ValueError):
                verifier.verify(doc,r,count,index)

    def test_tampering(self):
        doc,root=self.fixture()
        for key,value in [("pi",5),("phi",True),("decimal_index","0"),("global_index","02"),
                          ("position","1"),("leaf_hash","00"*32),("axis",False)]:
            with self.assertRaises(ValueError):
                verifier.verify(dict(doc,**{key:value}),root,4,2)
        for key,value in [("proof_version",2),("encoding_version",True),
                          ("siblings",["00"*32]*2),("siblings",[])]:
            changed=copy.deepcopy(doc)
            changed["proof"][key]=value
            with self.assertRaises(ValueError):
                verifier.verify(changed,root,4,2)
