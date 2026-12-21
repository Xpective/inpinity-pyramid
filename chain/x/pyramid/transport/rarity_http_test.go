package transport

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

func TestRarityHTTPPolicyAndBounds(t *testing.T) {
	snap:=slotFixture(t)
	s:=NewSlotService(func(context.Context)(types.SlotSnapshot,error){return snap,nil})
	for _,v:=range []struct{mode,query string;status int}{
		{"slot","?index=0",200},{"census","",200},{"search","?tier=all&feature=PI_MIRROR",200},
		{"search","?tier=bad",400},{"search","?min=226",400},{"slot","?index=4",404},
	} {
		w:=httptest.NewRecorder()
		s.RarityHandler(v.mode).ServeHTTP(w,httptest.NewRequest(http.MethodGet,"/"+v.query,nil))
		require.Equal(t,v.status,w.Code,w.Body.String())
		if v.status==200 {require.Contains(t,w.Body.String(),`"economic_rights":false`)}
	}
}
