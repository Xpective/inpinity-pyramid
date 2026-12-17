package keeper

import (
	"context"
	"crypto/sha256"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

const MaxDigitQueryLimit uint64 = 1024

// queryServer implements the read-only Pyramid query service.
type queryServer struct {
	keeper Keeper
}

// NewQueryServerImpl returns the Pyramid query service implementation.
func NewQueryServerImpl(k Keeper) types.QueryServer {
	return &queryServer{keeper: k}
}

// GenesisInfo returns metadata derived from the canonical state stored by the keeper.
// Hashes are calculated from the stored, uncompressed digit bytes, not from
// transport encodings or caller-provided values.
func (q queryServer) GenesisInfo(
	ctx context.Context,
	_ *types.QueryGenesisInfoRequest,
) (*types.QueryGenesisInfoResponse, error) {
	initialized, err := q.keeper.isInitialized(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to inspect Pyramid genesis state")
	}
	if !initialized {
		return nil, status.Error(codes.FailedPrecondition, "Pyramid genesis state is not initialized")
	}

	piDigits, err := q.keeper.PiDigits.Get(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to read canonical Pi digits")
	}
	phiDigits, err := q.keeper.PhiDigits.Get(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to read canonical Phi digits")
	}
	root, err := q.keeper.GenesisSlotRoot.Get(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to read Pyramid genesis root")
	}
	rows, err := q.keeper.CompleteRows.Get(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to read Pyramid complete row count")
	}
	slots, err := q.keeper.SlotCount.Get(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to read Pyramid slot count")
	}

	if len(root) != sha256.Size {
		return nil, status.Error(codes.Internal, "stored Pyramid genesis root has an invalid length")
	}

	piHash := sha256.Sum256(piDigits)
	phiHash := sha256.Sum256(phiDigits)

	return &types.QueryGenesisInfoResponse{
		CompleteRows:    rows,
		SlotCount:       slots,
		PiDigitsLength:  uint64(len(piDigits)),
		PhiDigitsLength: uint64(len(phiDigits)),
		PiDigitsSha256:  append([]byte(nil), piHash[:]...),
		PhiDigitsSha256: append([]byte(nil), phiHash[:]...),
		GenesisSlotRoot: append([]byte(nil), root...),
	}, nil
}

// Digits returns a bounded, zero-based range from the canonical stored
// fractional digits. It is read-only and does not provide a Merkle proof.
func (q queryServer) Digits(
	ctx context.Context,
	req *types.QueryDigitsRequest,
) (*types.QueryDigitsResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "digit query request is required")
	}
	if req.Sequence != "pi" && req.Sequence != "phi" {
		return nil, status.Error(codes.InvalidArgument, "sequence must be exactly 'pi' or 'phi'")
	}
	if req.Limit == 0 || req.Limit > MaxDigitQueryLimit {
		return nil, status.Error(codes.InvalidArgument, "limit must be between 1 and 1024")
	}

	initialized, err := q.keeper.isInitialized(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to inspect Pyramid genesis state")
	}
	if !initialized {
		return nil, status.Error(codes.FailedPrecondition, "Pyramid genesis state is not initialized")
	}

	var digits []byte
	switch req.Sequence {
	case "pi":
		digits, err = q.keeper.PiDigits.Get(ctx)
	case "phi":
		digits, err = q.keeper.PhiDigits.Get(ctx)
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to read canonical digits")
	}

	length := uint64(len(digits))
	if req.StartIndex >= length || req.Limit > length-req.StartIndex {
		return nil, status.Error(codes.OutOfRange, "requested digit range is outside the canonical sequence")
	}

	start := int(req.StartIndex)
	end := start + int(req.Limit)
	return &types.QueryDigitsResponse{
		Sequence:   req.Sequence,
		StartIndex: req.StartIndex,
		Digits:     string(digits[start:end]),
	}, nil
}
