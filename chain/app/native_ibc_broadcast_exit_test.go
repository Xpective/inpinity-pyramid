//go:build native_ibc_process_review

package app

import(
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "io"
 "net"
 "net/http"
 "os"
 "os/exec"
 "testing"
 "time"

 cmthttp "github.com/cometbft/cometbft/rpc/client/http"
 cmttypes "github.com/cometbft/cometbft/types"
 "github.com/stretchr/testify/require"
)

const fixtureBroadcastEnv="INPINITY_DISPOSABLE_BROADCAST_EXIT"
const fixtureBeforeExit=71
const fixtureAfterExit=72

type ibcBroadcastSpec struct{
 Worker ibcProcessSpec
 Phase,TxSHA256 string
 Tx []byte
}
type ibcBroadcastInterruption struct{
 Phase,Network,TxSHA256 string
 WorkerPID,ExitCode int
 Height int64
 InclusionVerified,ResultVerified bool
 AutomaticRetry bool
}

// This child is test-only. It can submit one pre-signed fixture tx to
// its exact pinned private worker endpoint. No signing key, disk tx
// queue, public endpoint, arbitrary retry or production daemon option.
// os.Exit deliberately bypasses normal Go cleanup and receipt return.
func TestNativeIBCBroadcastExitWorker(t *testing.T){
 if os.Getenv(fixtureBroadcastEnv)!="1"{t.Skip("only disposable broadcast exit child")}
 raw,err:=io.ReadAll(io.LimitReader(os.Stdin,512*1024+1));require.NoError(t,err)
 require.LessOrEqual(t,len(raw),512*1024)
 var spec ibcBroadcastSpec
 require.NoError(t,json.Unmarshal(raw,&spec))
 require.Contains(t,[]string{"before","after"},spec.Phase)
 require.NotEmpty(t,spec.Tx);require.LessOrEqual(t,len(spec.Tx),256*1024)
 require.Equal(t,reviewSHA(spec.Tx),spec.TxSHA256)
 cfg,err:=ibcProcessConfig(spec.Worker);require.NoError(t,err)
 genesis,err:=boundedReviewRead(cfg.GenesisFile(),64*1024*1024);require.NoError(t,err)
 require.Equal(t,spec.Worker.GenesisPin,reviewSHA(genesis))
 address:=fmt.Sprintf("127.0.0.1:%d",spec.Worker.Port)
 dial:=&net.Dialer{Timeout:2*time.Second}
 transport:=&http.Transport{DialContext:func(ctx context.Context,network,addr string)(net.Conn,error){
  if addr!=address{return nil,fmt.Errorf("non-fixture RPC destination")}
  return dial.DialContext(ctx,"tcp4",addr)
 },MaxIdleConnsPerHost:1}
 client:=&http.Client{Transport:transport,Timeout:20*time.Second,
  CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 rpc,err:=cmthttp.NewWithClient("http://"+address,"/websocket",client);require.NoError(t,err)
 ctx,cancel:=context.WithTimeout(context.Background(),25*time.Second);defer cancel()
 status,err:=rpc.Status(ctx);require.NoError(t,err)
 require.Equal(t,spec.Worker.Network,status.NodeInfo.Network)
 require.Equal(t,spec.Worker.NodeID,string(status.NodeInfo.ID()))
 if spec.Phase=="before"{os.Exit(fixtureBeforeExit)}
 receipt,err:=rpc.BroadcastTxCommit(ctx,cmttypes.Tx(spec.Tx));require.NoError(t,err)
 require.Equal(t,cmttypes.Tx(spec.Tx).Hash(),[]byte(receipt.Hash))
 require.Zero(t,receipt.CheckTx.Code,receipt.CheckTx.Log)
 require.Zero(t,receipt.TxResult.Code,receipt.TxResult.Log)
 require.Positive(t,receipt.Height)
 // Lose the receipt at the controller boundary after known successful
 // consensus execution. No result or height is written to the parent.
 os.Exit(fixtureAfterExit)
}

func interruptIBCFixtureBroadcast(t *testing.T,ctx context.Context,s *ibcRemoteSide,raw []byte,phase string)ibcBroadcastInterruption{
 t.Helper()
 require.Contains(t,[]string{"before","after"},phase)
 exe,err:=os.Executable();require.NoError(t,err)
 spec:=ibcBroadcastSpec{s.spec,phase,reviewSHA(raw),raw}
 input,err:=json.Marshal(spec);require.NoError(t,err)
 require.LessOrEqual(t,len(input),512*1024)
 childCtx,cancel:=context.WithTimeout(ctx,35*time.Second);defer cancel()
 cmd:=exec.CommandContext(childCtx,exe,"-test.run=^TestNativeIBCBroadcastExitWorker$","-test.timeout=30s")
 cmd.Env=append(os.Environ(),fixtureBroadcastEnv+"=1")
 cmd.Stdin=bytes.NewReader(input)
 var logs bytes.Buffer
 cmd.Stdout=&logs;cmd.Stderr=&logs
 require.NoError(t,cmd.Start())
 pid:=cmd.Process.Pid
 require.NotEqual(t,os.Getpid(),pid);require.NotEqual(t,s.pid,pid)
 err=cmd.Wait()
 var exit *exec.ExitError
 require.ErrorAs(t,err,&exit,logs.String())
 want:=fixtureBeforeExit;if phase=="after"{want=fixtureAfterExit}
 require.Equal(t,want,exit.ExitCode(),logs.String())
 return ibcBroadcastInterruption{Phase:phase,Network:s.spec.Network,TxSHA256:spec.TxSHA256,WorkerPID:pid,ExitCode:want}
}

// Never infer non-inclusion from a missing RPC transaction. Poll only
// the read-only index; fail closed on ambiguity. Verify the raw signed
// transaction and its Merkle proof against signed H.DataHash. H+1's
// LastResultsHash separately commits deterministic execution results;
// event attributes are not authenticated by that results hash.
func recoverIBCFixtureBroadcast(t *testing.T,ctx context.Context,s *ibcRemoteSide,raw []byte,
 wait func(*ibcRemoteSide,int64),header func(*ibcRemoteSide,int64)*cmttypes.SignedHeader)int64{
 t.Helper()
 hash:=cmttypes.Tx(raw).Hash()
 queryCtx,cancel:=context.WithTimeout(ctx,15*time.Second);defer cancel()
 for{
  result,err:=s.rpc.Tx(queryCtx,hash,true)
  if err==nil{
   require.NotNil(t,result);require.Positive(t,result.Height)
   require.Equal(t,hash,[]byte(result.Hash))
   require.True(t,bytes.Equal(raw,result.Tx))
   require.True(t,bytes.Equal(raw,result.Proof.Data))
   require.Equal(t,int64(result.Index),result.Proof.Proof.Index)
   wait(s,result.Height+2)
   first,next:=header(s,result.Height),header(s,result.Height+1)
   require.Equal(t,[]byte(first.Hash()),[]byte(next.LastBlockID.Hash))
   require.NoError(t,result.Proof.Validate(first.DataHash))
   results,err:=s.rpc.BlockResults(queryCtx,&result.Height);require.NoError(t,err)
   require.NotNil(t,results);require.Equal(t,result.Height,results.Height)
   require.Equal(t,result.Proof.Proof.Total,int64(len(results.TxsResults)))
   require.Less(t,int(result.Index),len(results.TxsResults))
   for _,r:=range results.TxsResults{require.NotNil(t,r)}
   require.Equal(t,[]byte(next.LastResultsHash),cmttypes.NewResults(results.TxsResults).Hash())
   require.Zero(t,results.TxsResults[result.Index].Code)
   require.Zero(t,result.TxResult.Code)
   return result.Height
  }
  select{case <-queryCtx.Done():t.Fatalf("prepared transaction unresolved; no retry: %v",err)
  case <-time.After(100*time.Millisecond):}
 }
}
