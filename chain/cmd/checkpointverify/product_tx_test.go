package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/cometbft/cometbft/types"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	sdk "github.com/cosmos/cosmos-sdk/types"
	txtypes "github.com/cosmos/cosmos-sdk/types/tx"
	signing "github.com/cosmos/cosmos-sdk/types/tx/signing"
)

func TestProductTransactionExactProfile(t *testing.T) {
	key := secp256k1.GenPrivKey()
	pub := key.PubKey().(*secp256k1.PubKey)
	actor, err := sdk.Bech32ifyAddressBytes("inpi", pub.Address())
	if err != nil {
		t.Fatal(err)
	}
	e := productTxEvidence{Plan: productTxPlan{Authority: actor, Message: []byte{10, 1, 65}, Network: "fixture-1", Product: strings.Repeat("a", 64), Publication: strings.Repeat("b", 64), TypeURL: "/inpinity.fixture.v1.MsgProduct"}}
	pubAny, err := codectypes.NewAnyWithValue(pub)
	if err != nil {
		t.Fatal(err)
	}
	body := txtypes.TxBody{Messages: []*codectypes.Any{{TypeUrl: e.Plan.TypeURL, Value: e.Plan.Message}}}
	auth := txtypes.AuthInfo{SignerInfos: []*txtypes.SignerInfo{{PublicKey: pubAny, ModeInfo: &txtypes.ModeInfo{Sum: &txtypes.ModeInfo_Single_{Single: &txtypes.ModeInfo_Single{Mode: signing.SignMode_SIGN_MODE_DIRECT}}}}}, Fee: &txtypes.Fee{GasLimit: 2000000}}
	b, err := body.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	a, err := auth.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	raw := txtypes.TxRaw{BodyBytes: b, AuthInfoBytes: a, Signatures: [][]byte{make([]byte, 64)}}
	e.Tx, err = raw.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	pin := func(p productTxPlan) string {
		b, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprintf("%x", sha256.Sum256(b))
	}
	if err = matchProductTx(e, pin(e.Plan)); err != nil {
		t.Fatal(err)
	}
	bad := e
	bad.Plan.Message = []byte{10, 1, 66}
	if matchProductTx(bad, pin(bad.Plan)) == nil {
		t.Fatal("wrong message accepted")
	}
	bad = e
	bad.Plan.TypeURL = "/inpinity.fixture.v1.MsgOther"
	if matchProductTx(bad, pin(bad.Plan)) == nil {
		t.Fatal("wrong message type accepted")
	}
	bad = e
	bad.Plan.Product = strings.Repeat("c", 64)
	if matchProductTx(bad, pin(e.Plan)) == nil {
		t.Fatal("wrong plan accepted")
	}
	bad = e
	bad.Tx = bytes.Clone(e.Tx[:len(e.Tx)-1])
	if matchProductTx(bad, pin(e.Plan)) == nil {
		t.Fatal("truncated transaction accepted")
	}
	successor := strings.Repeat("d", 64)
	v := result{Network: e.Plan.Network, Height: 10, FollowingBlock: successor, Rows: []row{{DataHash: hx(types.Txs{types.Tx(e.Tx)}.Hash()), Codes: []uint32{0}}}}
	r, err := productResult(e, v, successor, pin(e.Plan))
	if err != nil || r["product_integration_verified"] != false || r["settlement_authorized"] != false {
		t.Fatal(r, err)
	}
	v.Rows[0].Codes[0] = 1
	if _, err = productResult(e, v, successor, pin(e.Plan)); err == nil {
		t.Fatal("failed transaction accepted")
	}
	v.Rows[0].Codes[0] = 0
	v.Rows[0].DataHash = strings.Repeat("e", 64)
	if _, err = productResult(e, v, successor, pin(e.Plan)); err == nil {
		t.Fatal("wrong data hash accepted")
	}
}
