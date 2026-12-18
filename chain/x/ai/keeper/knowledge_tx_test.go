//go:build ai_knowledge_tx

package keeper

import (
	"context"
	"testing"

	"github.com/cosmos/cosmos-sdk/codec"
	addresscodec "github.com/cosmos/cosmos-sdk/codec/address"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	sdk "github.com/cosmos/cosmos-sdk/types"
	moduletest "github.com/cosmos/cosmos-sdk/types/module/testutil"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
	"github.com/cosmos/cosmos-sdk/types/tx/signing"
	authsigning "github.com/cosmos/cosmos-sdk/x/auth/signing"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

func TestKnowledgeMsgGuards(t *testing.T) {
	k, ctx, actor, raw := knowledgeFixture(t)
	server := NewKnowledgeMsgServer(k)
	_, err := server.RegisterKnowledge(ctx, nil)
	require.ErrorIs(t, err, types.ErrInvalidInput)
	msg := &types.MsgRegisterKnowledge{Authority: actor, ExpectedCurrentVersion: 1, Receipt: raw}
	_, err = server.RegisterKnowledge(ctx, msg)
	require.ErrorIs(t, err, types.ErrVersionConflict)
	msg.ExpectedCurrentVersion = 0
	msg.Receipt = raw[:len(raw)-1]
	_, err = server.RegisterKnowledge(ctx, msg)
	require.ErrorIs(t, err, types.ErrInvalidInput)
	_, err = k.KnowledgeReceipt(ctx, 1)
	require.Error(t, err)
}

func TestKnowledgeDirectSignature(t *testing.T) {
	k, ctx, _, raw := knowledgeFixture(t)
	cfg := moduletest.MakeTestEncodingConfig()
	msgservice.RegisterMsgServiceDesc(cfg.InterfaceRegistry, &types.KnowledgeMsg_serviceDesc)
	cdc := codec.NewProtoCodec(cfg.InterfaceRegistry)
	key := secp256k1.GenPrivKey()
	pub := key.PubKey()
	ac := addresscodec.NewBech32Codec("cosmos")
	actor, err := ac.BytesToString(pub.Address())
	require.NoError(t, err)
	msg := &types.MsgRegisterKnowledge{Authority: actor, Receipt: raw}
	signers, _, err := cdc.GetMsgV1Signers(msg)
	require.NoError(t, err)
	require.Len(t, signers, 1)
	require.Equal(t, []byte(pub.Address()), signers[0])

	builder := cfg.TxConfig.NewTxBuilder()
	require.NoError(t, builder.SetMsgs(msg))
	mode := signing.SignMode_SIGN_MODE_DIRECT
	data := authsigning.SignerData{Address: actor, ChainID: "knowledge-test-1", AccountNumber: 7, Sequence: 3, PubKey: pub}
	single := &signing.SingleSignatureData{SignMode: mode}
	sig := signing.SignatureV2{PubKey: pub, Data: single, Sequence: data.Sequence}
	require.NoError(t, builder.SetSignatures(sig))
	signBytes := func(tx sdk.Tx, signer authsigning.SignerData) []byte {
		b, err := authsigning.GetSignBytesAdapter(context.Background(), cfg.TxConfig.SignModeHandler(), mode, signer, tx)
		require.NoError(t, err)
		return b
	}
	single.Signature, err = key.Sign(signBytes(builder.GetTx(), data))
	require.NoError(t, err)
	require.NoError(t, builder.SetSignatures(sig))
	wire, err := cfg.TxConfig.TxEncoder()(builder.GetTx())
	require.NoError(t, err)
	decoded, err := cfg.TxConfig.TxDecoder()(wire)
	require.NoError(t, err)
	signed, ok := decoded.(authsigning.Tx)
	require.True(t, ok)
	decodedSigners, err := signed.GetSigners()
	require.NoError(t, err)
	require.Equal(t, signers, decodedSigners)
	sigs, err := signed.GetSignaturesV2()
	require.NoError(t, err)
	require.Len(t, sigs, 1)
	require.NotNil(t, sigs[0].PubKey)
	require.Equal(t, decodedSigners[0], []byte(sigs[0].PubKey.Address()))
	require.Equal(t, data.Sequence, sigs[0].Sequence)
	decodedSignature, ok := sigs[0].Data.(*signing.SingleSignatureData)
	require.True(t, ok)
	require.Equal(t, mode, decodedSignature.SignMode)
	signature := decodedSignature.Signature
	require.True(t, pub.VerifySignature(signBytes(decoded, data), signature))
	wrong := data
	wrong.ChainID = "knowledge-test-2"
	require.False(t, pub.VerifySignature(signBytes(decoded, wrong), signature))
	require.False(t, secp256k1.GenPrivKey().PubKey().VerifySignature(signBytes(decoded, data), signature))
	changed := &types.MsgRegisterKnowledge{Authority: actor, Receipt: raw[:len(raw)-1]}
	require.NoError(t, builder.SetMsgs(changed))
	require.False(t, pub.VerifySignature(signBytes(builder.GetTx(), data), signature))

	request := decoded.GetMsgs()[0].(*types.MsgRegisterKnowledge)
	require.Equal(t, msg.Authority, request.Authority)
	require.Equal(t, raw, request.Receipt)
	// A valid test signature cannot grant governance authority.
	_, err = NewKnowledgeMsgServer(k).RegisterKnowledge(ctx, request)
	require.ErrorIs(t, err, types.ErrUnauthorized)
	// Configure only the isolated test keeper with this ephemeral authority.
	k.addressCodec = ac
	k.authority = signers[0]
	server := NewKnowledgeMsgServer(k)
	reply, err := server.RegisterKnowledge(ctx, request)
	require.NoError(t, err)
	require.Equal(t, uint64(1), reply.Version)
	stored, err := k.KnowledgeReceipt(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, actor, stored.Authority)
	_, err = server.RegisterKnowledge(ctx, request)
	require.ErrorIs(t, err, types.ErrDuplicate)
}
