package queryjson

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/stretchr/testify/require"
)

func TestUnmarshalStruct(t *testing.T) {
	type sample struct {
		Name string `json:"name"`
	}

	t.Run("nil receiver", func(t *testing.T) {
		var dst *sample
		var aux sample
		var inv *json.InvalidUnmarshalError
		err := UnmarshalStruct([]byte(`{"name":"x"}`), dst, &aux, func() error { return nil })
		require.ErrorAs(t, err, &inv)
	})

	t.Run("top-level null is no-op", func(t *testing.T) {
		dst := sample{Name: "keep"}
		var aux sample
		called := false
		require.NoError(t, UnmarshalStruct([]byte(` null `), &dst, &aux, func() error {
			called = true
			return nil
		}))
		require.False(t, called)
		require.Equal(t, "keep", dst.Name)
	})

	t.Run("error does not commit", func(t *testing.T) {
		dst := sample{Name: "keep"}
		var aux sample
		called := false
		require.Error(t, UnmarshalStruct([]byte(`{"name":123}`), &dst, &aux, func() error {
			called = true
			return nil
		}))
		require.False(t, called)
		require.Equal(t, "keep", dst.Name)
	})

	t.Run("commit error propagates", func(t *testing.T) {
		dst := sample{Name: "keep"}
		var aux sample
		commitErr := errors.New("bad commit")
		require.ErrorIs(t, UnmarshalStruct([]byte(`{"name":"x"}`), &dst, &aux, func() error {
			return commitErr
		}), commitErr)
		require.Equal(t, "keep", dst.Name)
	})
}

func TestOptionalLedgerSpecifier(t *testing.T) {
	var o OptionalLedgerSpecifier
	require.NoError(t, json.Unmarshal([]byte(`"validated"`), &o))
	require.Equal(t, common.Validated, o.Value)

	require.NoError(t, json.Unmarshal([]byte(`42`), &o))
	require.Equal(t, common.LedgerIndex(42), o.Value)

	require.NoError(t, json.Unmarshal([]byte(`null`), &o))
	require.Nil(t, o.Value)

	require.ErrorIs(t, json.Unmarshal([]byte(`"bogus"`), &o), common.ErrInvalidLedgerSpecifier)
}

func TestMetaField(t *testing.T) {
	type sampleMeta struct {
		Result string `json:"TransactionResult"`
	}

	t.Run("empty and null", func(t *testing.T) {
		var m MetaField[sampleMeta]
		require.True(t, m.IsZero())
		require.NoError(t, json.Unmarshal([]byte(`null`), &m))
		require.True(t, m.IsZero())
	})

	t.Run("binary string", func(t *testing.T) {
		var m MetaField[sampleMeta]
		require.NoError(t, json.Unmarshal([]byte(`"201C0000"`), &m))
		require.False(t, m.IsZero())
		require.Equal(t, "201C0000", m.Blob)
		require.Empty(t, m.Object.Result)

		encoded, err := json.Marshal(m)
		require.NoError(t, err)
		require.JSONEq(t, `"201C0000"`, string(encoded))
	})

	t.Run("json object", func(t *testing.T) {
		var m MetaField[sampleMeta]
		require.NoError(t, json.Unmarshal([]byte(`{"TransactionResult":"tesSUCCESS"}`), &m))
		require.False(t, m.IsZero())
		require.Equal(t, "tesSUCCESS", m.Object.Result)
		require.Empty(t, m.Blob)

		encoded, err := json.Marshal(m)
		require.NoError(t, err)
		require.JSONEq(t, `{"TransactionResult":"tesSUCCESS"}`, string(encoded))
	})

	t.Run("omitzero omits empty MetaField", func(t *testing.T) {
		encoded, err := json.Marshal(struct {
			Meta MetaField[sampleMeta] `json:"meta,omitzero"`
		}{})
		require.NoError(t, err)
		require.JSONEq(t, `{}`, string(encoded))
	})

	t.Run("reuse clears inactive arm", func(t *testing.T) {
		var m MetaField[sampleMeta]
		require.NoError(t, json.Unmarshal([]byte(`{"TransactionResult":"tesSUCCESS"}`), &m))
		require.Equal(t, "tesSUCCESS", m.Object.Result)
		require.Empty(t, m.Blob)

		require.NoError(t, json.Unmarshal([]byte(`"201C0000"`), &m))
		require.Equal(t, "201C0000", m.Blob)
		require.Equal(t, sampleMeta{}, m.Object)

		require.NoError(t, json.Unmarshal([]byte(`{"TransactionResult":"tecCLAIM"}`), &m))
		require.Empty(t, m.Blob)
		require.Equal(t, "tecCLAIM", m.Object.Result)
	})

	t.Run("invalid type", func(t *testing.T) {
		var m MetaField[sampleMeta]
		require.Error(t, json.Unmarshal([]byte(`12345`), &m))
	})
}
