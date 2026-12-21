package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/analysis"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

func TestSymmetrySharesVerifiedTree(t *testing.T) {
	snapshot:=slotFixture(t)
	s:=NewSlotService(func(context.Context)(types.SlotSnapshot,error){return snapshot,nil})
	call:=func(h http.Handler,query string,status int) []byte {
		t.Helper()
		w:=httptest.NewRecorder()
		h.ServeHTTP(w,httptest.NewRequest("GET","/"+query,nil))
		require.Equal(t,status,w.Code,w.Body.String())
		return w.Body.Bytes()
	}
	var row struct {Result analysis.RowObservation `json:"result"`}
	require.NoError(t,json.Unmarshal(call(s.SymmetryHandler(false),"?row=2",200),&row))
	require.Equal(t,[]uint64{1},row.Result.PiMirrorLeft)
	tree:=s.tree
	require.NotNil(t,tree)
	var count struct {Result analysis.Census `json:"result"`}
	require.NoError(t,json.Unmarshal(call(s.SymmetryHandler(true),"",200),&count))
	require.Equal(t,uint64(4),count.Result.Slots)
	call(s.Handler(true),"?index=0",200)
	require.Same(t,tree,s.tree)
	call(s.SymmetryHandler(false),"?row=3",404)
	call(s.SymmetryHandler(false),"?row=2&row=1",400)
	call(s.SymmetryHandler(true),"?row=2",400)
	snapshot.Pi[0]='9'
	call(s.SymmetryHandler(false),"?row=2",503)
}
