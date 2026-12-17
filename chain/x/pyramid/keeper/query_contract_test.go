package keeper_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

func assertProtoField(t *testing.T, message any, fieldName, wireType, number string) {
	t.Helper()

	field, ok := reflect.TypeOf(message).FieldByName(fieldName)
	require.True(t, ok, "protobuf field %s must exist", fieldName)

	parts := strings.Split(field.Tag.Get("protobuf"), ",")
	require.GreaterOrEqual(t, len(parts), 2)
	require.Equal(t, wireType, parts[0], "wire type of %s", fieldName)
	require.Equal(t, number, parts[1], "field number of %s", fieldName)
}

func TestQueryProtobufFieldNumbersRemainStable(t *testing.T) {
	genesis := types.QueryGenesisInfoResponse{}
	assertProtoField(t, genesis, "CompleteRows", "varint", "1")
	assertProtoField(t, genesis, "SlotCount", "varint", "2")
	assertProtoField(t, genesis, "PiDigitsLength", "varint", "3")
	assertProtoField(t, genesis, "PhiDigitsLength", "varint", "4")
	assertProtoField(t, genesis, "PiDigitsSha256", "bytes", "5")
	assertProtoField(t, genesis, "PhiDigitsSha256", "bytes", "6")
	assertProtoField(t, genesis, "GenesisSlotRoot", "bytes", "7")

	digitsRequest := types.QueryDigitsRequest{}
	assertProtoField(t, digitsRequest, "Sequence", "bytes", "1")
	assertProtoField(t, digitsRequest, "StartIndex", "varint", "2")
	assertProtoField(t, digitsRequest, "Limit", "varint", "3")

	digitsResponse := types.QueryDigitsResponse{}
	assertProtoField(t, digitsResponse, "Sequence", "bytes", "1")
	assertProtoField(t, digitsResponse, "StartIndex", "varint", "2")
	assertProtoField(t, digitsResponse, "Digits", "bytes", "3")
}
