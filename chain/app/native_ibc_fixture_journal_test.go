//go:build native_ibc_process_review

package app

import(
 "bytes"
 "context"
 "encoding/json"
 "fmt"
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
 require.NoError(j.t,verifyFixtureIntentReply(j.call("check",body),j.head))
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
 require.NoError(j.t,verifyFixtureFinishReply(raw,j.head,j.preparations,j.observations))
 return raw
}

 
// Python's wire protocol is snake_case. A missing false-valued guard
// must not silently decode as false; require explicit booleans.
func verifyFixtureIntentReply(raw []byte,head string)error{
 var reply struct{
  Head string `json:"head"`
  IntentVerified *bool `json:"intent_verified"`
  BroadcastEnabled *bool `json:"broadcast_enabled"`
 }
 if err:=json.Unmarshal(raw,&reply);err!=nil{return err}
 if reply.Head!=head||reply.IntentVerified==nil||!*reply.IntentVerified||
  reply.BroadcastEnabled==nil||*reply.BroadcastEnabled{return fmt.Errorf("invalid prepared intent reply")}
 return nil
}

func verifyFixtureFinishReply(raw []byte,head string,preparations,observations int)error{
 var reply struct{
  Head string `json:"head"`
  Records int `json:"records"`
  Preparations int `json:"preparations"`
  Observations int `json:"observations"`
  BroadcastEnabled *bool `json:"broadcast_enabled"`
  ProductionAuthorized *bool `json:"production_authorized"`
  EvidenceAuthenticated *bool `json:"evidence_authenticated"`
 }
 if err:=json.Unmarshal(raw,&reply);err!=nil{return err}
 if reply.Head!=head||reply.Records!=31||reply.Preparations!=preparations||reply.Observations!=observations||
  reply.BroadcastEnabled==nil||*reply.BroadcastEnabled||reply.ProductionAuthorized==nil||*reply.ProductionAuthorized||
  reply.EvidenceAuthenticated==nil||*reply.EvidenceAuthenticated{return fmt.Errorf("invalid journal finish reply")}
 return nil
}

func TestNativeIBCFixtureJournalWire(t *testing.T){
 const head="aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
 good:=map[string]any{"head":head,"intent_verified":true,"broadcast_enabled":false}
 raw,err:=json.Marshal(good);require.NoError(t,err)
 require.NoError(t,verifyFixtureIntentReply(raw,head))
 for _,key:=range []string{"head","intent_verified","broadcast_enabled"}{
  changed:=map[string]any{"head":head,"intent_verified":true,"broadcast_enabled":false}
  delete(changed,key)
  raw,err:=json.Marshal(changed);require.NoError(t,err)
  require.Error(t,verifyFixtureIntentReply(raw,head))
 }
 for key,value:=range map[string]any{"head":"wrong","intent_verified":false,"broadcast_enabled":true}{
  changed:=map[string]any{"head":head,"intent_verified":true,"broadcast_enabled":false}
  changed[key]=value
  raw,err:=json.Marshal(changed);require.NoError(t,err)
  require.Error(t,verifyFixtureIntentReply(raw,head))
 }
 finish:=func()map[string]any{return map[string]any{"head":head,"records":31,"preparations":12,"observations":19,
  "broadcast_enabled":false,"production_authorized":false,"evidence_authenticated":false}}
 raw,err=json.Marshal(finish());require.NoError(t,err)
 require.NoError(t,verifyFixtureFinishReply(raw,head,12,19))
 for _,key:=range []string{"broadcast_enabled","production_authorized","evidence_authenticated"}{
  for _,value:=range []any{nil,true}{
   changed:=finish()
   if value==nil{delete(changed,key)}else{changed[key]=value}
   raw,err:=json.Marshal(changed);require.NoError(t,err)
   require.Error(t,verifyFixtureFinishReply(raw,head,12,19))
  }
 }
 changed:=finish();changed["records"]=30
 raw,err=json.Marshal(changed);require.NoError(t,err)
 require.Error(t,verifyFixtureFinishReply(raw,head,12,19))
}
