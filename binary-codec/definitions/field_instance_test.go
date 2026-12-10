package definitions

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/ugorji/go/codec"
)

func TestDefinitions_CreateFieldHeader(t *testing.T) {
	loadDefinitions()
	require.Equal(t, FieldHeader{
		TypeCode:  1,
		FieldCode: 2,
	}, Get().CreateFieldHeader(1, 2))
}

func TestFieldInstanceMap_CodecDecodeSelf(t *testing.T) {
	loadDefinitions()
	var _ codec.Selfer = &Get().Fields

	var jh codec.JsonHandle
	jh.MapKeyAsString = true
	jh.SignedInteger = true
	var m fieldInstanceMap
	dec := codec.NewDecoderBytes([]byte(`[["Sequence",{"nth":4,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]`), &jh)
	require.NoError(t, dec.Decode(&m))
	require.Contains(t, m, "Sequence")
}
