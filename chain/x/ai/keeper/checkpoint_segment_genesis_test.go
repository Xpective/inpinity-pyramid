//go:build ai_knowledge_tx

package keeper

import (
 "encoding/json"
 "errors"
 "os"
 "path/filepath"
 "strings"
 "testing"

 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/checkpointfiles"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

func TestCheckpointSegmentGenesisRoundTrip(t *testing.T){
 raw,pin:=privateArchiveFixture(t)
 k,ctx,_,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("private-study").WithBlockHeight(400)
 require.NoError(t,k.InitPrivateGenomeGenesis(ctx,raw,pin))
 files:=map[string][]byte{}
 envelope,ep,err:=k.ExportSegmentedKnowledgeGenesis(ctx,1,func(p string,b []byte)error{
  require.NotContains(t,files,p);files[p]=append([]byte(nil),b...);return nil
 })
 require.NoError(t,err);require.Len(t,files,4)
 var a segmentedGenesis
 require.NoError(t,json.Unmarshal(envelope,&a))
 m,err:=k.readSegmentManifest(a.Manifest,a.ManifestSHA256);require.NoError(t,err)
 target,dst,actor,_:=knowledgeFixture(t)
 dst=dst.WithChainID(ctx.ChainID()).WithBlockHeight(400)
 reads:=[]string{}
 fetch:=func(p string)([]byte,error){
  reads=append(reads,p);b,ok:=files[p];if !ok{return nil,errors.New("missing fixture")};return b,nil
 }
 // No prefix of the restored state may escape the cache on late failure.
 last:=m.Private[len(m.Private)-1].SHA256
 original:=files[last];delete(files,last)
 require.Error(t,target.InitSegmentedKnowledgeGenesis(dst,envelope,ep,fetch))
 _,err=target.Checkpoint(dst,100);require.Error(t,err)
 _,err=target.PrivateGenome(dst,100);require.Error(t,err)
 _,err=target.KnowledgeReceipt(dst,1);require.Error(t,err)
 files[last]=append(append([]byte(nil),original...),'x')
 require.Error(t,target.InitSegmentedKnowledgeGenesis(dst,envelope,ep,fetch))
 files[last]=original
 for _,bad:=range []string{"0"+ep[1:],strings.Repeat("0",64)}{
  if bad!=ep{require.Error(t,target.InitSegmentedKnowledgeGenesis(dst,envelope,bad,fetch))}
 }
 require.Error(t,target.InitSegmentedKnowledgeGenesis(dst.WithBlockHeight(399),envelope,ep,fetch))
 require.Error(t,target.InitSegmentedKnowledgeGenesis(dst.WithChainID("other"),envelope,ep,fetch))
 // Valid legacy protobuf but noncanonical/extra encoding must not survive
 // exact re-export. Empty registry bytes are also not silently adopted.
 bad:=a;bad.LegacyProto=append(append([]byte(nil),a.LegacyProto...),0)
 altered,err:=json.Marshal(bad);require.NoError(t,err)
 require.Error(t,target.InitSegmentedKnowledgeGenesis(dst,altered,segmentedGenesisPin(altered),fetch))
 reads=nil
 require.NoError(t,target.InitSegmentedKnowledgeGenesis(dst,envelope,ep,fetch))
 require.Equal(t,[]string{m.Public[0].SHA256,m.Public[1].SHA256,m.Private[0].SHA256,m.Private[1].SHA256},reads)
 rebuilt,rp,err:=target.ExportPrivateGenomeGenesis(dst)
 require.NoError(t,err);require.Equal(t,raw,rebuilt);require.Equal(t,pin,rp)
 again,ap,err:=target.ExportSegmentedKnowledgeGenesis(dst,1,func(p string,b []byte)error{
  require.Equal(t,files[p],b);return nil
 })
 require.NoError(t,err);require.Equal(t,envelope,again);require.Equal(t,ep,ap)
 require.Error(t,target.InitSegmentedKnowledgeGenesis(dst,envelope,ep,fetch))
 previous,err:=target.PrivateGenome(dst,300);require.NoError(t,err)
 next,err:=target.submitPrivateGenome(dst.WithBlockHeight(405),actor,400,previous.RecordSHA256,strings.Repeat("c",64))
 require.NoError(t,err);require.Equal(t,previous.RecordSHA256,next.PreviousRecordSHA256)
}

func TestCheckpointSegmentGenesisDirectory(t *testing.T){
 raw,pin:=privateArchiveFixture(t)
 k,ctx,_,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("private-study").WithBlockHeight(400)
 require.NoError(t,k.InitPrivateGenomeGenesis(ctx,raw,pin))
 parent:=filepath.Join(t.TempDir(),"protected")
 require.NoError(t,os.Mkdir(parent,0700))
 dir:=filepath.Join(parent,"archive")
 ep,err:=checkpointfiles.ExportGenesis(k,ctx,dir,2);require.NoError(t,err)
 _,err=checkpointfiles.ExportGenesis(k,ctx,dir,2);require.Error(t,err)
 gen,err:=os.ReadFile(filepath.Join(dir,"GENESIS.json"));require.NoError(t,err)
 var a segmentedGenesis;require.NoError(t,json.Unmarshal(gen,&a))
 m,err:=k.readSegmentManifest(a.Manifest,a.ManifestSHA256);require.NoError(t,err)
 file:=filepath.Join(dir,m.Private[0].SHA256+".json")
 data,err:=os.ReadFile(file);require.NoError(t,err)
 require.NoError(t,os.Remove(file))
 target,dst,_,_:=knowledgeFixture(t)
 dst=dst.WithChainID(ctx.ChainID()).WithBlockHeight(400)
 require.Error(t,checkpointfiles.RestoreGenesis(target,dst,dir,ep))
 _,err=target.KnowledgeReceipt(dst,1);require.Error(t,err)
 outside:=filepath.Join(parent,"outside.json")
 require.NoError(t,os.WriteFile(outside,data,0600));require.NoError(t,os.Symlink(outside,file))
 require.Error(t,checkpointfiles.RestoreGenesis(target,dst,dir,ep))
 require.NoError(t,os.Remove(file));require.NoError(t,os.WriteFile(file,data,0600))
 require.NoError(t,checkpointfiles.RestoreGenesis(target,dst,dir,ep))
 rebuilt,rp,err:=target.ExportPrivateGenomeGenesis(dst)
 require.NoError(t,err);require.Equal(t,raw,rebuilt);require.Equal(t,pin,rp)
 require.ErrorIs(t,checkpointfiles.RestoreGenesis(target,dst,dir,ep),types.ErrInvalidGenesis)
}
