package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"regexp"

	"github.com/cometbft/cometbft/types"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	txtypes "github.com/cosmos/cosmos-sdk/types/tx"
	signing "github.com/cosmos/cosmos-sdk/types/tx/signing"
)

// A product plan is independently retained, not an assertion of real use.
// This profile proves an exact direct-account message and successful result
// relative to a retained successor header. It does not interpret VM effects.
type productTxPlan struct {
	Authority   string `json:"authority"`
	Message     []byte `json:"message"`
	Network     string `json:"network"`
	Product     string `json:"product"`
	Publication string `json:"publication"`
	TypeURL     string `json:"type_url"`
}
type productTxEvidence struct {
	Headers evidence      `json:"headers"`
	Plan    productTxPlan `json:"plan"`
	Tx      []byte        `json:"tx"`
}

var productTypeURL = regexp.MustCompile(`^/[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z][A-Za-z0-9_]*){1,20}$`)

func matchProductTx(e productTxEvidence, expected string) error {
	fail := func() error { return fmt.Errorf("unsupported or mismatched product message") }
	p := e.Plan
	raw, err := json.Marshal(p)
	if err != nil || !knowledgeHash(expected) || fmt.Sprintf("%x", sha256.Sum256(raw)) != expected ||
		!knowledgeHash(p.Product) || !knowledgeHash(p.Publication) || p.Network == "" || len(p.Network) > 128 ||
		len(p.TypeURL) > 256 || !productTypeURL.MatchString(p.TypeURL) || len(p.Message) == 0 || len(p.Message) > 65536 ||
		len(e.Tx) == 0 || len(e.Tx) > 1024*1024 {
		return fail()
	}
	owner, err := bankAddress(p.Authority)
	if err != nil {
		return fail()
	}
	var tx txtypes.TxRaw
	if tx.Unmarshal(e.Tx) != nil || len(tx.Signatures) != 1 || len(tx.Signatures[0]) != 64 {
		return fail()
	}
	var body txtypes.TxBody
	var auth txtypes.AuthInfo
	if body.Unmarshal(tx.BodyBytes) != nil || auth.Unmarshal(tx.AuthInfoBytes) != nil || len(body.Messages) != 1 || body.Messages[0] == nil ||
		body.Messages[0].TypeUrl != p.TypeURL || !bytes.Equal(body.Messages[0].Value, p.Message) || body.Unordered ||
		len(body.ExtensionOptions) != 0 || len(body.NonCriticalExtensionOptions) != 0 || len(auth.SignerInfos) != 1 || auth.SignerInfos[0] == nil || auth.Fee == nil || auth.Tip != nil {
		return fail()
	}
	signer := auth.SignerInfos[0]
	if signer.ModeInfo == nil || signer.ModeInfo.GetSingle() == nil || signer.ModeInfo.GetSingle().Mode != signing.SignMode_SIGN_MODE_DIRECT ||
		signer.PublicKey == nil || signer.PublicKey.TypeUrl != "/cosmos.crypto.secp256k1.PubKey" {
		return fail()
	}
	var pub secp256k1.PubKey
	if pub.Unmarshal(signer.PublicKey.Value) != nil || len(pub.Key) != 33 || (pub.Key[0] != 2 && pub.Key[0] != 3) || !bytes.Equal(owner, pub.Address()) {
		return fail()
	}
	return nil
}

func productResult(e productTxEvidence, v result, successor, planPin string) (map[string]any, error) {
	if !knowledgeHash(successor) || v.FollowingBlock != successor || v.Network != e.Plan.Network || len(v.Rows) != 1 || len(v.Rows[0].Codes) != 1 || v.Rows[0].Codes[0] != 0 || hx(types.Txs{types.Tx(e.Tx)}.Hash()) != v.Rows[0].DataHash {
		return nil, fmt.Errorf("successful single product transaction required")
	}
	return map[string]any{"schema": "inpinity.product-tx-receipt.study.v1", "network": v.Network, "height": v.Height, "block_hash": v.Block, "following_block": v.FollowingBlock, "app_hash": v.AppHash, "tx_hash": fmt.Sprintf("%x", sha256.Sum256(e.Tx)), "code": 0, "plan_pin": planPin, "product": e.Plan.Product, "publication": e.Plan.Publication, "authority": e.Plan.Authority, "exact_message_verified": true, "inclusion_and_code_verified_relative_to_anchor": true, "independent_chain_trust": false, "independent_signature_replay": false, "product_integration_verified": false, "settlement_authorized": false}, nil
}

func runProductTx(in io.Reader, out io.Writer, successor, planPin string) error {
	raw, err := io.ReadAll(io.LimitReader(in, limit+1))
	if err != nil || len(raw) > limit {
		return fmt.Errorf("product transaction evidence size")
	}
	var e productTxEvidence
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err = d.Decode(&e); err != nil {
		return err
	}
	var extra any
	if err = d.Decode(&extra); err != io.EOF {
		return fmt.Errorf("trailing evidence")
	}
	if err = matchProductTx(e, planPin); err != nil {
		return err
	}
	v, err := verify(e.Headers)
	if err != nil {
		return err
	}
	r, err := productResult(e, v, successor, planPin)
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(r)
}
