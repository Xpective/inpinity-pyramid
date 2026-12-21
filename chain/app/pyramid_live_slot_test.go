package app

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/merkle"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/transport"
)

func TestLivePyramidSlotProduction(t *testing.T) {
	if os.Getenv("INPINITY_LIVE_SLOT") != "1" {
		t.Skip("set INPINITY_LIVE_SLOT=1 with the local production testchain running")
	}
	_, expected := loadProductionGenesis(t)
	client := &http.Client{Timeout: 25*time.Second}
	const endpoint = "http://127.0.0.1:1317/inpinity/pyramid/v1/slot"
	for _, index := range []uint64{0,1,2,999000,999999} {
		resp, err := client.Get(fmt.Sprintf("%s/proof?index=%d", endpoint,index))
		require.NoError(t, err)
		var data transport.SlotResponse
		err = json.NewDecoder(resp.Body).Decode(&data)
		resp.Body.Close()
		require.Equal(t, 200, resp.StatusCode)
		require.NoError(t, err)
		require.Equal(t, index, data.Index)
		require.Equal(t, expected.SlotCount, data.GenesisSlots)
		require.Equal(t, hex.EncodeToString(expected.GenesisSlotRoot[:]), data.GenesisRoot)
		require.Equal(t, "DRAFT_NOT_FROZEN", data.MerkleStatus)
		require.NotNil(t, data.Proof)
		require.Len(t, data.Proof.Siblings,20)
		p := merkle.GenesisProof{ProofVersion:data.Proof.ProofVersion, EncodingVersion:data.Proof.EncodingVersion,
			SlotCount:data.GenesisSlots, Root:expected.GenesisSlotRoot, Coordinate:merkle.Coordinate{Row:data.Row,Position:data.Position},
			Pi:data.Pi,Phi:data.Phi}
		for _, value := range data.Proof.Siblings {
			raw, err := hex.DecodeString(value)
			require.NoError(t,err)
			require.Len(t,raw,32)
			var hash merkle.Hash
			copy(hash[:],raw)
			p.Siblings=append(p.Siblings,hash)
		}
		require.NoError(t,merkle.VerifyGenesisProof(p,expected.GenesisSlotRoot,expected.SlotCount))
		if index == 0 {
			require.Equal(t,[2]byte{3,1},[2]byte{data.Pi,data.Phi})
			require.Nil(t,data.DecimalIndex)
		} else {
			require.Equal(t,[2]byte{expected.PiDigits[index-1]-'0',expected.PhiDigits[index-1]-'0'},[2]byte{data.Pi,data.Phi})
			require.NotNil(t,data.DecimalIndex)
			require.Equal(t,index-1,*data.DecimalIndex)
		}
		t.Logf("PASS index=%d Pi=%d Phi=%d siblings=%d",index,data.Pi,data.Phi,len(p.Siblings))
	}
	for _, path := range []string{"/proof?index=1000000","?index=18446744073709551615"} {
		resp,err:=client.Get(endpoint+path)
		require.NoError(t,err)
		resp.Body.Close()
		require.Equal(t,404,resp.StatusCode)
	}
}
