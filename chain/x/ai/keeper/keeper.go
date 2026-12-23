package keeper

import (
	"bytes"
	"fmt"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/address"
	corestore "cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

// Keeper owns AI records. Maps are private to prevent bypassing transition checks.
type Keeper struct {
	Schema       collections.Schema
	addressCodec address.Codec
	authority    []byte
	models       collections.Map[string, types.Model]
	versions     collections.Map[collections.Pair[string, uint64], types.ModelVersion]
	knowledge    collections.Map[uint64, []byte]
	checkpoints  collections.Map[uint64, []byte]
	privateGenomes collections.Map[uint64, []byte]
	admissionPolicy collections.Map[uint64, []byte]
	events       collections.Map[string, types.LearningEvent]
}

func NewKeeper(service corestore.KVStoreService, cdc codec.Codec, ac address.Codec, authority []byte) Keeper {
	if len(authority) == 0 {
		panic("empty AI authority")
	}
	if _, err := ac.BytesToString(authority); err != nil {
		panic(fmt.Errorf("invalid AI authority: %w", err))
	}
	sb := collections.NewSchemaBuilder(service)
	k := Keeper{
		addressCodec: ac,
		authority:    append([]byte(nil), authority...),
		models:       collections.NewMap(sb, types.ModelsKey, "models", collections.StringKey, codec.CollValue[types.Model](cdc)),
		versions:     collections.NewMap(sb, types.ModelVersionsKey, "versions", collections.PairKeyCodec(collections.StringKey, collections.Uint64Key), codec.CollValue[types.ModelVersion](cdc)),
		knowledge:    collections.NewMap(sb, types.KnowledgeReceiptsKey, "knowledge_receipts", collections.Uint64Key, collections.BytesValue),
		checkpoints:  collections.NewMap(sb, types.KnowledgeCheckpointsKey, "knowledge_checkpoints_candidate", collections.Uint64Key, collections.BytesValue),
		privateGenomes: collections.NewMap(sb, types.PrivateGenomeCommitmentsKey, "private_genome_commitments_candidate", collections.Uint64Key, collections.BytesValue),
		admissionPolicy: collections.NewMap(sb, types.AdmissionPolicyKey, "admission_policy_candidate", collections.Uint64Key, collections.BytesValue),
		events:       collections.NewMap(sb, types.LearningEventsKey, "learning_events", collections.StringKey, codec.CollValue[types.LearningEvent](cdc)),
	}
	var err error
	k.Schema, err = sb.Build()
	if err != nil {
		panic(err)
	}
	return k
}

func (k Keeper) GetAuthority() []byte { return append([]byte(nil), k.authority...) }

// checkAuthority checks the claimed signer. SDK transaction authentication must
// independently authenticate that signer before invoking the message server.
func (k Keeper) checkAuthority(s string) (string, error) {
	b, err := k.addressCodec.StringToBytes(s)
	if err != nil || !bytes.Equal(b, k.authority) {
		return "", types.ErrUnauthorized
	}
	return k.addressCodec.BytesToString(b)
}
