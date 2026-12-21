package guardian

import (
 "crypto/ed25519"
 "crypto/rand"
 "encoding/hex"
 "fmt"
)

// Demo generates ephemeral fixture keys. No private key leaves memory.
// Synthetic qualifications and an independently trusted registry are not
// interchangeable; the demo is never a real guardian appointment.
func Demo(t Target)(Bundle,error){
 if t.BlockTime<=Qualification+1{return Bundle{},fmt.Errorf("invalid demo time")}
 r:=Registry{Schema:Schema,Network:t.Network,Root:t.Root,Fingerprint:t.Fingerprint,Epoch:1,
  From:t.BlockTime-1,Until:t.BlockTime-1+Rotation}
 if r.Until<r.From{return Bundle{},fmt.Errorf("time overflow")}
 keys:=make([]ed25519.PrivateKey,12)
 for i:=0;i<12;i++{
  pub,key,err:=ed25519.GenerateKey(rand.Reader);if err!=nil{return Bundle{},err}
  keys[i]=key
  r.Members=append(r.Members,Member{ID:fmt.Sprintf("demo-%02d",i),Group:uint8(i/4),
    PublicKey:hex.EncodeToString(pub),CitizenSince:r.From-Qualification,NoSlashing:true,
    Evidence:fmt.Sprintf("%064x",i+1)})
 }
 b:=Bundle{History:[]Registry{r},Target:t,Votes:[]Vote{}}
 for _,i:=range []int{0,1,2,4,5,6}{
  id:=r.Members[i].ID
  b.Votes=append(b.Votes,Vote{id,hex.EncodeToString(ed25519.Sign(keys[i],Message(r,t,id)))})
 }
 _,err:=Verify(b,RegistryHash(r),t.Checkpoint)
 return b,err
}
