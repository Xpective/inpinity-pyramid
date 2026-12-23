//go:build ai_knowledge_tx

package keeper

import (
 "os"
 "path/filepath"
 "testing"

 "github.com/stretchr/testify/require"
)

func TestCheckpointSegmentDirectory(t *testing.T){
 raw,pin:=privateArchiveFixture(t)
 k,ctx,_,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("private-study").WithBlockHeight(400)
 require.NoError(t,k.InitPrivateGenomeGenesis(ctx,raw,pin))
 parent:=filepath.Join(t.TempDir(),"protected")
 require.NoError(t,os.Mkdir(parent,0700))
 dir:=filepath.Join(parent,"archive")
 mp,err:=k.ExportCheckpointSegmentDirectory(ctx,1);require.NoError(t,err)
 require.NoError(t,k.VerifyCheckpointSegmentDirectory(dir,mp))
 _,err=k.ExportCheckpointSegmentDirectory(ctx,1);require.Error(t,err)
 manifest,err:=os.ReadFile(filepath.Join(dir,"MANIFEST.json"));require.NoError(t,err)
 m,err:=k.readSegmentManifest(manifest,mp);require.NoError(t,err)
 for _,p:=range []string{"MANIFEST.json",m.Public[0].SHA256+".json",m.Private[1].SHA256+".json"}{
  info,e:=os.Stat(filepath.Join(dir,p));require.NoError(t,e);require.Zero(t,info.Mode().Perm()&0077)
 }
 p:=filepath.Join(dir,m.Public[0].SHA256+".json")
 data,err:=os.ReadFile(p);require.NoError(t,err)
 require.NoError(t,os.Remove(p))
 require.NoError(t,k.VerifySelectedCheckpointSegmentDirectory(dir,mp,"private",1))
 require.Error(t,k.VerifyCheckpointSegmentDirectory(dir,mp))
 record,found,err:=k.LookupCheckpointSegmentDirectory(dir,mp,"private",300)
 require.NoError(t,err);require.True(t,found)
 original,err:=k.privateGenomes.Get(ctx,300);require.NoError(t,err);require.Equal(t,original,record)
 _,found,err=k.LookupCheckpointSegmentDirectory(dir,mp,"private",200)
 require.NoError(t,err);require.False(t,found)
 _,found,err=k.LookupCheckpointSegmentDirectory(dir,mp,"public",100)
 require.Error(t,err);require.False(t,found)
 target:=filepath.Join(parent,"other.json")
 require.NoError(t,os.WriteFile(target,data,0600))
 require.NoError(t,os.Symlink(target,p))
 require.Error(t,k.VerifyCheckpointSegmentDirectory(dir,mp))
 require.NoError(t,os.Remove(p))
 require.NoError(t,os.WriteFile(p,data,0600))
 require.NoError(t,k.VerifyCheckpointSegmentDirectory(dir,mp))
 // A missing window inside a single segment is distinct from a missing file.
 combined:=filepath.Join(parent,"combined")
 cp,err:=k.ExportCheckpointSegmentDirectory(ctx,combined,2);require.NoError(t,err)
 _,found,err=k.LookupCheckpointSegmentDirectory(combined,cp,"private",200)
 require.NoError(t,err);require.False(t,found)
}
