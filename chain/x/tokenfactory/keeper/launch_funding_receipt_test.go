package keeper

import (
 "encoding/hex"
 "fmt"
 "strings"
 "testing"

 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/stretchr/testify/require"
 access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
)

// Only synthetic independently supplied observations here; no bank-backed
// transfer proof, public project authority, or production reviewer keys.
type fundingSourceFixture map[string]LaunchFundingReceipt
func(f fundingSourceFixture) ResolveLaunchFunding(_ sdk.Context,_ sdk.AccAddress,op string)(LaunchFundingReceipt,error){
 p,ok:=f[op];if !ok{return p,fmt.Errorf("missing test evidence")}
 return p,nil
}

func TestFundedReceiptAtomicConsumptionAndRecovery(t *testing.T){
 dir:=t.TempDir()
 db,e:=dbm.NewGoLevelDB("funded-receipt",dir,nil);require.NoError(t,e)
 k,b,_,ctx,ms:=open(t,db)
 k.authority=multiLaunchAuthority{}
 ctx=ctx.WithBlockHeight(2)
 pin,e:=k.ReviewLaunchIndexSource(ctx);require.NoError(t,e)
 require.NoError(t,k.InstallLaunchIndex(ctx,2,pin))
 ctx=ctx.WithBlockHeight(10)
 owner:=hex.EncodeToString(alice)
 dest:=hex.EncodeToString(bob)
 f,a:=secp256k1.GenPrivKey(),secp256k1.GenPrivKey()
 allocation:=access.NativeFundingAllocation{ChainID:network,GenesisHash:strings.Repeat("a",64),TxHash:operation(91),MsgIndex:1,TransferIndex:2,Source:owner,Destination:dest,Denom:"uinpi",Units:"100",Height:3}
 ref,e:=access.FundingAllocationID(allocation);require.NoError(t,e)
 makeProof:=func(project string,slot uint64,op,approval string,alloc access.NativeFundingAllocation)LaunchFundingReceipt{
  t.Helper()
  id,e:=access.FundingAllocationID(alloc);require.NoError(t,e)
  origin:=access.LaunchOrigin{Kind:access.OriginPyramid,ChainID:network,GenesisHash:allocation.GenesisHash,Owner:owner,Project:project,At:1,Height:2,PyramidRoot:creator.AssetRoot,Slot:slot}
  intent:=access.LaunchIntent{Terms:access.LaunchTerms{Origin:origin,Subdenom:project,Denom:"factory/"+owner+"/"+project,Cap:"1000000000000",Decimals:6,Operation:op,ValidUntilHeight:20},FundingRef:id,ApprovalRef:approval}
  terms,e:=access.LaunchTermsPin(intent.Terms);require.NoError(t,e)
  sign:=func(key *secp256k1.PrivKey,role,reference string)creator.SignedLaunchEvidence{
   stmt:=creator.LaunchEvidenceStatement{Domain:creator.LaunchEvidenceVersion,Role:role,TermsPin:terms,Reference:reference,ObservedHeight:5}
   raw,e:=stmt.SignBytes();require.NoError(t,e)
   sig,e:=key.Sign(raw);require.NoError(t,e)
   return creator.SignedLaunchEvidence{Statement:stmt,PublicKey:key.PubKey().Bytes(),Signature:sig}
  }
  return LaunchFundingReceipt{Version:LaunchFundingReceiptVersion,Intent:intent,Allocation:alloc,Destination:dest,Minimum:"100",
   Authorities:creator.LaunchEvidenceAuthorities{FundingReviewer:hex.EncodeToString(f.PubKey().Address()),ApprovalReviewer:hex.EncodeToString(a.PubKey().Address())},
   Funding:sign(f,creator.LaunchFundingRole,id),Approval:sign(a,creator.LaunchApprovalRole,approval)}
 }
 p:=makeProof("pitrone",2,operation(81),operation(82),allocation)
 src:=fundingSourceFixture{operation(81):p}
 require.Equal(t,ref,p.Intent.FundingRef)
 bad:=p.Intent;bad.Terms.Cap="1000000000001"
 _,e=k.registerFundedFixture(ctx,alice,bad,src);require.Error(t,e)
 _,e=k.registerFundedFixture(ctx,bob,p.Intent,src);require.Error(t,e)
 _,e=k.registerFundedFixture(ctx,alice,p.Intent,nil);require.Error(t,e)
 b.metadata=true
 _,e=k.registerFundedFixture(ctx,alice,p.Intent,src);require.Error(t,e)
 b.metadata=false
 _,e=k.Operation(ctx,operation(81));require.Error(t,e)
 abandoned,_:=ctx.CacheContext()
 _,e=k.registerFundedFixture(abandoned,alice,p.Intent,src);require.NoError(t,e)
 r,e:=k.Operation(abandoned,operation(81));require.NoError(t,e);require.Equal(t,&p,r.Funding)
 _,e=k.Operation(ctx,operation(81));require.Error(t,e)
 h,e:=k.ReviewLaunchHistory(ctx,alice);require.NoError(t,e);require.Empty(t,h.Registrations)
 _,e=k.registerFundedFixture(ctx,alice,p.Intent,src);require.NoError(t,e)
 require.NoError(t,k.AuditLaunchIndex(ctx))
 _,e=k.registerFundedFixture(ctx,alice,p.Intent,src);require.Error(t,e)
 // New independently signed terms cannot re-use the same allocation.
 reused:=makeProof("nova",3,operation(83),operation(84),allocation)
 src[operation(83)]=reused
 _,e=k.registerFundedFixture(ctx,alice,reused.Intent,src);require.ErrorContains(t,e,"already consumed")
 other:=allocation;other.TxHash=operation(92)
 approvalReuse:=makeProof("nova",3,operation(85),operation(82),other)
 src[operation(85)]=approvalReuse
 _,e=k.registerFundedFixture(ctx,alice,approvalReuse.Intent,src);require.ErrorContains(t,e,"already consumed")
 newProof:=makeProof("nova",3,operation(86),operation(87),other)
 src[operation(86)]=newProof
 _,e=k.registerFundedFixture(ctx,alice,newProof.Intent,src);require.ErrorContains(t,e,"citizen")
 _,e=k.Execute(ctx,alice,operation(88),denom,"close","");require.NoError(t,e)
 require.NoError(t,k.AuditLaunchIndex(ctx))
 require.True(t,b.GetSupply(ctx,denom).IsZero())
 commit:=ms.Commit();require.NoError(t,db.Close())
 db,e=dbm.NewGoLevelDB("funded-receipt",dir,nil);require.NoError(t,e);defer db.Close()
 k,_,_,ctx,ms=open(t,db);require.Equal(t,commit,ms.LastCommitID())
 ctx=ctx.WithBlockHeight(21)
 require.NoError(t,k.AuditLaunchIndex(ctx))
 r,e=k.Operation(ctx,operation(81));require.NoError(t,e);require.Equal(t,&p,r.Funding)
 // Historical evidence validates at registration height, not current expiry.
 require.Error(t,k.ReviewNextLaunch(ctx,alice,true,true))
 damaged,_:=ctx.CacheContext()
 damaged.KVStore(k.key).Delete([]byte(launchIndexKey))
 damaged.KVStore(k.key).Delete([]byte(launchIndexMarker))
 _,e=k.ReviewLaunchHistory(damaged,alice);require.Error(t,e)
}
