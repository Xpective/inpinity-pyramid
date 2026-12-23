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
func reviewFixture(t *testing.T,s Segment)(ReviewAuthority,string,ReviewCertificate){
 t.Helper()
 keys:=map[string]ed25519.PrivateKey{}
 for i:=byte(1);i<=3;i++{
  seed:=make([]byte,ed25519.SeedSize);seed[0]=i
  k:=ed25519.NewKeyFromSeed(seed);keys[hex.EncodeToString(k.Public().(ed25519.PublicKey))]=k
 }
 a:=ReviewAuthority{Chain:"fixture",GenesisSHA256:strings.Repeat("b",64),Epoch:1,Threshold:2}
 for k:=range keys{a.Keys=append(a.Keys,k)};sort.Strings(a.Keys)
 pin,err:=a.Pin();require.NoError(t,err)
 cert:=ReviewCertificate{Approval:ReviewApproval{Chain:a.Chain,GenesisSHA256:a.GenesisSHA256,AuthorityPin:pin,
  PriorHead:s.Manifest.Previous,ManifestPin:s.Pin,Epoch:1,First:s.Manifest.First,Last:s.Manifest.Last,NotBefore:3,Expires:4}}
 msg,err:=cert.Approval.SignBytes();require.NoError(t,err)
 for i:=0;i<2;i++{cert.Signatures=append(cert.Signatures,ReviewSignature{i,ed25519.Sign(keys[a.Keys[i]],msg)})}
 return a,pin,cert
}
func TestThresholdRangeReview(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close();k,ctx,ms:=open(t,db)
 ctx=ctx.WithBlockHeight(3)
 digits:=strings.Repeat("1",2001)
 m,err:=Build(1000001,1002001,digits,digits,Root,strings.Repeat("a",64));require.NoError(t,err)
 seg:=Segment{m,digits,digits,m.Pin()}
 a,pin,cert:=reviewFixture(t,seg)
 require.NoError(t,VerifyReviewCertificate(a,pin,cert,3))
 for _,height:=range []int64{2,5}{require.Error(t,VerifyReviewCertificate(a,pin,cert,height))}
 bad:=cert;bad.Signatures=cert.Signatures[:1];require.Error(t,k.AppendReviewed(ctx,a,pin,bad,seg))
 bad=cert;bad.Signatures=[]ReviewSignature{cert.Signatures[0],cert.Signatures[0]};require.Error(t,k.AppendReviewed(ctx,a,pin,bad,seg))
 bad=cert;bad.Approval.GenesisSHA256=strings.Repeat("c",64);require.Error(t,k.AppendReviewed(ctx,a,pin,bad,seg))
 bad=cert;bad.Approval.Last--;require.Error(t,k.AppendReviewed(ctx,a,pin,bad,seg))
 require.Error(t,k.AppendReviewed(ctx,a,Root,cert,seg))
 altered:=seg;altered.Pi="2"+digits[1:];require.Error(t,k.AppendReviewed(ctx,a,pin,cert,altered))
 cursor,err:=k.Cursor(ctx);require.NoError(t,err);require.Equal(t,Cursor{1000000,Root,0},cursor)
 require.NoError(t,k.AppendReviewed(ctx,a,pin,cert,seg))
 require.Error(t,k.AppendReviewed(ctx,a,pin,cert,seg))
 _,err=k.ReadReviewAdmission(ctx,seg.Pin,Root);require.Error(t,err)
 admission,err:=k.ReadReviewAdmission(ctx,seg.Pin,pin);require.NoError(t,err);require.Equal(t,int64(3),admission.Height)
 future,err:=k.ReviewRarityAt(ctx,1000002,pin);require.NoError(t,err)
 require.True(t,future.QualifiesByScore);require.False(t,future.EconomicRights);require.Equal(t,"future_candidate_no_entitlement",future.Status)
 reached,err:=k.ReviewRarityAt(ctx.WithBlockHeight(1000003),1000002,pin);require.NoError(t,err)
 require.Equal(t,"candidate_height_reached_no_entitlement",reached.Status);require.False(t,reached.EconomicRights)
 _,err=k.ReviewRarityAt(ctx,1002002,pin);require.Error(t,err)
 id:=ms.Commit();require.NotEmpty(t,id.Hash)
}
