//go:build native_ibc_process_review

package app

import(
 "bytes"
 "context"
 "encoding/json"
 "os/exec"
 "path/filepath"
 "testing"
 "time"

 "github.com/stretchr/testify/require"
)

// Disposable journal subprocesses only: controller retains the last
// returned pin, and a fresh reader must recover the exact preparation
// before the signed RPC broadcast. No private keys or raw signed tx
// bytes are sent to Python. There is no production relayer here.
type ibcFixtureJournal struct{
 t *testing.T
 db,head string
 preparations,observations int
}

func (j *ibcFixtureJournal) call(op string,body map[string]any)json.RawMessage{
 j.t.Helper()
 body["operation"]=op;body["expected"]=j.head
 raw,err:=json.Marshal(body);require.NoError(j.t,err)
 ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,"python3","-B","../scripts/relay_fixture_journal.py","--database",j.db)
 cmd.Stdin=bytes.NewReader(raw)
 var stderr bytes.Buffer
 cmd.Stderr=&stderr
 result,err:=cmd.Output();require.NoError(j.t,err,stderr.String())
 require.LessOrEqual(j.t,len(result),1024*1024)
 require.True(j.t,json.Valid(result))
 return json.RawMessage(result)
}

func (j *ibcFixtureJournal) advance(op string,body map[string]any){
 j.t.Helper()
 var reply struct{Head string;Inserted bool}
 require.NoError(j.t,json.Unmarshal(j.call(op,body),&reply))
 require.Len(j.t,reply.Head,64);require.NotEqual(j.t,j.head,reply.Head)
 if op!="init"{require.True(j.t,reply.Inserted)}
 j.head=reply.Head
}

func newIBCFixtureJournal(t *testing.T,a,b *ibcRemoteSide)*ibcFixtureJournal{
 t.Helper()
 j:=&ibcFixtureJournal{t:t,db:filepath.Join(t.TempDir(),"prepared.sqlite")}
 side:=func(s *ibcRemoteSide)map[string]string{return map[string]string{
  "network":s.spec.Network,"genesis_sha256":s.spec.GenesisPin,"port":"transfer","channel":"channel-0"}}
 j.advance("init",map[string]any{"profile":map[string]any{"a":side(a),"b":side(b)}})
 return j
}

func(j *ibcFixtureJournal) prepare(packet map[string]any,action,tx string){
 j.t.Helper()
 body:=map[string]any{"packet":packet,"action":action,"tx_sha256":tx}
 j.advance("prepare",body)
 // New OS subprocess after committed prepare, before BroadcastTxCommit.
 // Do not recover by replacing or unlocking a pending intent.
 var reply struct{Head string;IntentVerified bool;BroadcastEnabled bool}
 require.NoError(j.t,json.Unmarshal(j.call("check",body),&reply))
 require.Equal(j.t,j.head,reply.Head);require.True(j.t,reply.IntentVerified)
 require.False(j.t,reply.BroadcastEnabled)
 j.preparations++
}

func(j *ibcFixtureJournal) observe(receipt ibcProcessHandshakeReceipt,artifact []byte){
 j.t.Helper()
 j.advance("observe",map[string]any{"receipt":receipt,"artifact":artifact})
 j.observations++
}

func(j *ibcFixtureJournal) finish()json.RawMessage{
 j.t.Helper()
 require.Equal(j.t,12,j.preparations);require.Equal(j.t,19,j.observations)
 raw:=j.call("finish",map[string]any{})
 var reply struct{Head string;Records,Preparations,Observations int;BroadcastEnabled,ProductionAuthorized bool}
 require.NoError(j.t,json.Unmarshal(raw,&reply))
 require.Equal(j.t,j.head,reply.Head);require.Equal(j.t,31,reply.Records)
 require.Equal(j.t,j.preparations,reply.Preparations);require.Equal(j.t,j.observations,reply.Observations)
 require.False(j.t,reply.BroadcastEnabled||reply.ProductionAuthorized)
 return raw
}
