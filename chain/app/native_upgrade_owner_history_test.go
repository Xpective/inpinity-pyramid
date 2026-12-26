//go:build native_upgrade_review

package app

import(
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "sort"
 "testing"

 abci "github.com/cometbft/cometbft/abci/types"
 "github.com/stretchr/testify/require"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/replay"
)

const upgradeOwnerArchiveStore="native_upgrade_owner_archive_review"
var upgradeOwnerArchiveKey=[]byte("owner-history/v1")
type upgradeOwnerHistory struct{
 Scope replay.OwnerHistoryScope
 First,Latest replay.OwnerGenerationAnchor
}

// Synthetic archived records only; no funded claim is created. Store
// an immutable genesis-scoped commitment in a dedicated fixture store,
// separate from the Monetary archive keyspace. Reopen the full archived
// bytes against the retained source anchor in both successor processes.
func prepareUpgradeOwnerHistory(t *testing.T,home,pin string,fresh bool,prior upgradeOwnerHistory)upgradeOwnerHistory{
 t.Helper()
 g,e:=hex.DecodeString(pin);require.NoError(t,e);require.Len(t,g,32)
 scope:=replay.OwnerHistoryScope{Chain:nativeReleaseNetwork,Custody:nativeFixtureAddress("upgrade-history-only")}
 copy(scope.Genesis[:],g)
 dir:=filepath.Join(home,"owner-history")
 if fresh{
  require.NoError(t,os.Mkdir(dir,0700))
  signer:=ed25519.NewKeyFromSeed(bytes.Repeat([]byte{7},32))
  rows:=[]replay.OwnerPayload{};ops:=[]replay.OwnerSignedOperation{};records:=[]replay.Record{}
  var first,latest replay.OwnerGenerationAnchor
  for i:=0;i<2;i++{
   id:=fmt.Sprintf("liquidity/upgrade-fixture/%d",i)
   row:=replay.OwnerPayload{ClaimID:id,Row:[]byte(fmt.Sprintf(`{"ID":%q,"Status":"paid"}`,id))}
   rows=append(rows,row)
   r,e:=replay.OwnerClosedRecord(scope,id,sha256.Sum256(row.Row));require.NoError(t,e);records=append(records,r)
   raw:=[]byte(fmt.Sprintf("synthetic upgrade operation %d",i))
   ops=append(ops,replay.OwnerSignedOperation{Raw:raw,PublicKey:signer.Public().(ed25519.PublicKey),Signature:ed25519.Sign(signer,raw)})
   sort.Slice(ops,func(i,j int)bool{x,y:=sha256.Sum256(ops[i].Raw),sha256.Sum256(ops[j].Raw);return bytes.Compare(x[:],y[:])<0})
   r,e=replay.OwnerOperationRecord(scope,sha256.Sum256(raw));require.NoError(t,e);records=append(records,r)
   archive,e:=replay.BuildCompactArchive(records);require.NoError(t,e)
   latest,e=replay.PublishOwnerGeneration(dir,scope,latest,archive,rows,ops);require.NoError(t,e)
   if i==0{first=latest}
  }
  prior=upgradeOwnerHistory{Scope:scope,First:first,Latest:latest}
 }
 require.Equal(t,scope,prior.Scope)
 require.EqualValues(t,2,prior.First.Count);require.EqualValues(t,4,prior.Latest.Count)
 sealed,a,rows,e:=replay.RecoverOwnerGenerationChain(dir,scope,[]replay.OwnerGenerationAnchor{prior.First,prior.Latest},prior.First,prior.Latest)
 require.NoError(t,e);require.Len(t,rows,2);require.Len(t,sealed.Operations,2)
 // Independently query both old claim and old operation absence paths.
 check:=func(id string,op replay.Hash,allowed bool){
  r,e:=replay.OwnerClosedRecord(scope,id,op);require.NoError(t,e)
  o,e:=replay.OwnerOperationRecord(scope,op);require.NoError(t,e)
  cp,e:=a.Prove(r);require.NoError(t,e);opProof,e:=a.Prove(o);require.NoError(t,e)
  require.Equal(t,allowed,replay.VerifyOwnerHistoryAbsence(a.Root(),scope,id,op,cp,opProof)==nil)
 }
 freshOp:=sha256.Sum256([]byte("new operation"))
 check("liquidity/upgrade-fixture/0",freshOp,false)
 check("liquidity/new",sha256.Sum256([]byte("synthetic upgrade operation 0")),false)
 check("liquidity/new",freshOp,true)
 return prior
}

func verifyUpgradeOwnerHistory(t *testing.T,ctx context.Context,a *App,p nativeDaemonPoint,h upgradeOwnerHistory){
 t.Helper()
 raw,e:=json.Marshal(h);require.NoError(t,e)
 q,e:=a.Query(ctx,&abci.RequestQuery{Path:"/store/"+upgradeOwnerArchiveStore+"/key",Data:upgradeOwnerArchiveKey,Height:p.Height,Prove:true})
 require.NoError(t,e);require.Zero(t,q.Code,q.Log);require.Equal(t,p.Height,q.Height);require.Equal(t,raw,q.Value)
 root,e:=hex.DecodeString(p.AppHash);require.NoError(t,e)
 row:=money.MonetaryStateValue{Key:q.Key,Value:q.Value,Proof:q.ProofOps}
 require.NoError(t,money.VerifyReviewMembership(root,upgradeOwnerArchiveStore,upgradeOwnerArchiveKey,row))
 wrong:=bytes.Clone(root);wrong[0]^=1
 require.Error(t,money.VerifyReviewMembership(wrong,upgradeOwnerArchiveStore,upgradeOwnerArchiveKey,row))
 row.Value=append(bytes.Clone(row.Value),' ')
 require.Error(t,money.VerifyReviewMembership(root,upgradeOwnerArchiveStore,upgradeOwnerArchiveKey,row))
}
