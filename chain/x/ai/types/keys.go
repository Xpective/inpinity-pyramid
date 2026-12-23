package types

import "cosmossdk.io/collections"

const (
	ModuleName                  = "ai"
	StoreKey                    = ModuleName
	GovModuleName               = "gov"
	GenesisSchemaVersion uint32 = 1
)

var (
	ModelsKey             = collections.NewPrefix(1)
	ModelVersionsKey      = collections.NewPrefix(2)
	LearningEventsKey     = collections.NewPrefix(3)
	DatasetCommitmentsKey = collections.NewPrefix(4)
	CurriculaKey          = collections.NewPrefix(5)
	KnowledgeReceiptsKey  = collections.NewPrefix(6)
	KnowledgeCheckpointsKey = collections.NewPrefix(7)
	PrivateGenomeCommitmentsKey = collections.NewPrefix(8)
	AdmissionPolicyKey = collections.NewPrefix(9)
)
