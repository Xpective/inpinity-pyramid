package rangestore

import(
 "crypto/ed25519"
 "encoding/hex"
 "sort"
 "strings"
 "testing"

 dbm "github.com/cosmos/cosmos-db"
 "github.com/stretchr/testify/require"
)
func TestReviewLifecycle(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close();k,ctx,_:=open(t,db)
 digits:=strings.Repeat("1",2001)
 m,err:=Build(1000001,1002001,digits,digits,Root,strings.Repeat("a",64));require.NoError(t,err)
 seg:=Segment{m,digits,digits,m.Pin()}
 a,pin,cert:=reviewFixture(t,seg)
 ctx=ctx.WithBlockHeight(2)
 require.Error(t,k.BootstrapReviewAuthority(ctx,a,pin,Root))
 require.NoError(t,k.BootstrapReviewAuthority(ctx,a,pin,a.GenesisSHA256))
 require.Error(t,k.BootstrapReviewAuthority(ctx,a,pin,a.GenesisSHA256))
 require.NoError(t,k.StageReviewProposal(ctx,cert));require.Error(t,k.StageReviewProposal(ctx,cert))
 _,status,err:=k.ReviewProposal(ctx,seg.Pin,pin);require.NoError(t,err);require.Equal(t,"pending",status)
 require.Error(t,k.ExecuteReviewProposal(ctx,seg))
 _,status,err=k.ReviewProposal(ctx.WithBlockHeight(5),seg.Pin,pin);require.NoError(t,err);require.Equal(t,"expired",status)
 ctx=ctx.WithBlockHeight(3)
 require.NoError(t,k.ExecuteReviewProposal(ctx,seg));require.Error(t,k.ExecuteReviewProposal(ctx,seg))
 _,status,err=k.ReviewProposal(ctx,seg.Pin,pin);require.NoError(t,err);require.Equal(t,"executed",status)
 // Stage another complete row under epoch 1, then rotate before execution.
 digits2:=strings.Repeat("2",2003)
 m2,err:=Build(1002002,1004004,digits2,digits2,seg.Pin,strings.Repeat("b",64));require.NoError(t,err)
 seg2:=Segment{m2,digits2,digits2,m2.Pin()}
 oldKeys:=map[string]ed25519.PrivateKey{};newKeys:=map[string]ed25519.PrivateKey{}
 for i:=byte(1);i<=6;i++{
  seed:=make([]byte,32);seed[0]=i;key:=ed25519.NewKeyFromSeed(seed);pub:=hex.EncodeToString(key.Public().(ed25519.PublicKey))
  if i<=3{oldKeys[pub]=key}else{newKeys[pub]=key}
 }
 sign:=func(a ReviewAuthority,keys map[string]ed25519.PrivateKey,msg []byte)[]ReviewSignature{
  sigs:=[]ReviewSignature{};for i:=0;i<a.Threshold;i++{sigs=append(sigs,ReviewSignature{i,ed25519.Sign(keys[a.Keys[i]],msg)})};return sigs
 }
 cert2:=ReviewCertificate{Approval:ReviewApproval{Chain:a.Chain,GenesisSHA256:a.GenesisSHA256,AuthorityPin:pin,PriorHead:seg.Pin,ManifestPin:seg2.Pin,Epoch:1,First:m2.First,Last:m2.Last,NotBefore:5,Expires:6}}
 msg,err:=cert2.Approval.SignBytes();require.NoError(t,err);cert2.Signatures=sign(a,oldKeys,msg)
 require.NoError(t,k.StageReviewProposal(ctx,cert2))
 next:=a;next.Epoch=2;next.Keys=nil
 for pub:=range newKeys{next.Keys=append(next.Keys,pub)};sort.Strings(next.Keys)
 nextPin,err:=next.Pin();require.NoError(t,err)
 ctx=ctx.WithBlockHeight(4)
 rotation:=ReviewRotation{pin,nextPin,4};msg,err=rotation.SignBytes();require.NoError(t,err)
 oldSigs,newSigs:=sign(a,oldKeys,msg),sign(next,newKeys,msg)
 require.Error(t,k.RotateReviewAuthority(ctx,next,rotation,oldSigs[:1],newSigs))
 require.Error(t,k.RotateReviewAuthority(ctx,next,rotation,oldSigs,newSigs[:1]))
 require.NoError(t,k.RotateReviewAuthority(ctx,next,rotation,oldSigs,newSigs))
 require.Error(t,k.RotateReviewAuthority(ctx,next,rotation,oldSigs,newSigs))
 active,err:=k.ActiveReviewAuthority(ctx);require.NoError(t,err);require.Equal(t,nextPin,active.Pin)
 ctx=ctx.WithBlockHeight(5)
 _,status,err=k.ReviewProposal(ctx,seg2.Pin,pin);require.NoError(t,err);require.Equal(t,"superseded",status)
 require.Error(t,k.ExecuteReviewProposal(ctx,seg2))
 cert2.Approval.Epoch=2;cert2.Approval.AuthorityPin=nextPin
 msg,err=cert2.Approval.SignBytes();require.NoError(t,err);cert2.Signatures=sign(next,newKeys,msg)
 require.NoError(t,k.StageReviewProposal(ctx,cert2));require.NoError(t,k.ExecuteReviewProposal(ctx,seg2))
 _,status,err=k.ReviewProposal(ctx,seg2.Pin,pin);require.NoError(t,err);require.Equal(t,"superseded",status)
 _,status,err=k.ReviewProposal(ctx,seg2.Pin,nextPin);require.NoError(t,err);require.Equal(t,"executed",status)
 _,err=k.ReadReviewAdmission(ctx,seg.Pin,pin);require.NoError(t,err)
 _,err=k.ReadReviewAdmission(ctx,seg.Pin,nextPin);require.Error(t,err)
 cursor,err:=k.Cursor(ctx);require.NoError(t,err);require.Equal(t,seg2.Pin,cursor.Head)
}
