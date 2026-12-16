package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	ledgerentry "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/account"
	"github.com/XRPLF/xrpl-go/xrpl/queries/transactions"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestDecodeResult(t *testing.T) {
	decodeErr := errors.New("decode failed")
	for _, tt := range []struct {
		name      string
		value     int
		decodeErr error
	}{
		{name: "decoded value", value: 42},
		{name: "zero value still returns a result"},
		{name: "partial result discarded on decode failure", value: 42, decodeErr: fmt.Errorf("field: %w", decodeErr)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			response := responseDecoderFunc(func(v any) error {
				calls++
				*v.(*int) = tt.value
				return tt.decodeErr
			})
			result, err := DecodeResult[int](response, nil)
			require.Equal(t, 1, calls)
			if tt.decodeErr != nil {
				require.Same(t, tt.decodeErr, err)
				require.ErrorIs(t, err, decodeErr)
				require.Nil(t, result)
			} else {
				require.NoError(t, err)
				require.NotNil(t, result)
				require.Equal(t, tt.value, *result)
			}
		})
	}
}

func TestDecodeResultInto(t *testing.T) {
	// JSON tags and both hooks must survive moving decoding out of the transports.
	type response struct {
		Index uint32                  `json:"ledger_index"`
		XRP   types.XRPCurrencyAmount `json:"xrp_amount"`
		MPT   types.MPTPlainAmount    `json:"mpt_amount"`
	}
	for _, tt := range []struct {
		name   string
		number any
	}{
		{name: "RPC number", number: json.Number("123")},
		{name: "WebSocket number", number: float64(123)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var result response
			err := DecodeResultInto(map[string]any{
				"ledger_index": tt.number,
				"xrp_amount":   "9007199254740993",
				"mpt_amount":   "42",
			}, &result)
			require.NoError(t, err)
			require.Equal(t, response{Index: 123, XRP: 9007199254740993, MPT: 42}, result)
		})
	}
}

func TestDecodeResultIntoRejectsInvalidFields(t *testing.T) {
	for _, tt := range []struct {
		name  string
		value any
	}{
		{name: "wrong type", value: true},
		{name: "invalid amount text", value: "not an amount"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var result struct {
				Amount types.XRPCurrencyAmount `json:"amount"`
			}
			err := DecodeResultInto(map[string]any{"amount": tt.value}, &result)
			require.Error(t, err)
		})
	}
}

func TestDecodeResultRequestError(t *testing.T) {
	requestErr := errors.New("request failed")
	// The request error takes precedence even if a transport supplies a response.
	decodeCalls := 0
	unexpected := responseDecoderFunc(func(any) error {
		decodeCalls++
		return errors.New("unexpected decode")
	})
	for _, tt := range []struct {
		name     string
		response ResponseDecoder
	}{
		{name: "no response"},
		{name: "response ignored", response: unexpected},
	} {
		t.Run(tt.name, func(t *testing.T) {
			result, err := DecodeResult[int](tt.response, requestErr)
			require.Same(t, requestErr, err)
			require.Nil(t, result)
			require.Zero(t, decodeCalls)
		})
	}
}

func TestDecodeResultInto_AMMLedgerEntry(t *testing.T) {
	const payload = `{
		"Account": "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
		"Asset": {"currency": "XRP"},
		"Asset2": {"currency": "TST", "issuer": "rP9jPyP5kyvFRb6ZiRghAGw5u8SGAmU4bd"},
		"AuctionSlot": {
			"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
			"AuthAccounts": [
				{"AuthAccount": {"Account": "rMKXGCbJ5d8LbrqthdG46q3f969MVK2Qeg"}}
			],
			"DiscountedFee": 60,
			"Expiration": 721870180,
			"Price": {
				"currency": "039C99CD9AB0B70B32ECDA51EAAE471625608EA2",
				"issuer": "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
				"value": "0.8696263565463045"
			}
		},
		"Flags": 0,
		"LPTokenBalance": {
			"currency": "039C99CD9AB0B70B32ECDA51EAAE471625608EA2",
			"issuer": "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
			"value": "71150.53584131501"
		},
		"LedgerEntryType": "AMM",
		"OwnerNode": "0",
		"TradingFee": 600,
		"VoteSlots": [
			{"VoteEntry": {"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD", "TradingFee": 600, "VoteWeight": 100000}}
		]
	}`

	var raw map[string]any
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&raw))

	var got ledgerentry.AMM
	require.NoError(t, DecodeResultInto(raw, &got))

	require.Equal(t, types.IssuedCurrencyAmount{
		Currency: "039C99CD9AB0B70B32ECDA51EAAE471625608EA2",
		Issuer:   "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
		Value:    "71150.53584131501",
	}, got.LPTokenBalance)
	require.Equal(t, types.IssuedCurrencyAmount{
		Currency: "039C99CD9AB0B70B32ECDA51EAAE471625608EA2",
		Issuer:   "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
		Value:    "0.8696263565463045",
	}, got.AuctionSlot.Price)
	require.Equal(t, types.Address("rE54zDvgnghAoPopCgvtiqWNq3dU5y836S"), got.Account)
	require.Equal(t, uint16(600), got.TradingFee)
	require.Equal(t, "0", got.OwnerNode)
}

func TestDecodeResultInto_EmbeddedStructs(t *testing.T) {
	t.Run("explicitly tagged embedded struct stays nested", func(t *testing.T) {
		type nestedResult struct {
			ledgerentry.AccountRoot `json:"account_data"`
			Validated               bool `json:"validated"`
		}
		var got nestedResult
		err := DecodeResultInto(map[string]any{
			"account_data": map[string]any{
				"Account":  "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
				"Balance":  "5000",
				"Sequence": json.Number("42"),
			},
			"validated": true,
		}, &got)
		require.NoError(t, err)
		require.Equal(t, types.Address("rE54zDvgnghAoPopCgvtiqWNq3dU5y836S"), got.Account)
		require.Equal(t, types.XRPCurrencyAmount(5000), got.Balance)
		require.Equal(t, uint32(42), got.Sequence)
		require.True(t, got.Validated)
	})

	t.Run("per-field squash flattens embedded struct", func(t *testing.T) {
		type flatResult struct {
			ledgerentry.AccountRoot `json:",squash"`
			Validated               bool `json:"validated"`
		}
		var got flatResult
		err := DecodeResultInto(map[string]any{
			"Account":   "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
			"Balance":   "5000",
			"Sequence":  json.Number("42"),
			"validated": true,
		}, &got)
		require.NoError(t, err)
		require.Equal(t, types.Address("rE54zDvgnghAoPopCgvtiqWNq3dU5y836S"), got.Account)
		require.Equal(t, types.XRPCurrencyAmount(5000), got.Balance)
		require.Equal(t, uint32(42), got.Sequence)
		require.True(t, got.Validated)
	})
}

func TestDecodeResultInto_ReusedDestinationClearsStaleFields(t *testing.T) {
	type page struct {
		LedgerIndex uint32 `json:"ledger_index,omitempty"`
		Validated   *bool  `json:"validated,omitempty"`
		Marker      any    `json:"marker,omitempty"`
	}

	var dst page
	require.NoError(t, DecodeResultInto(map[string]any{
		"ledger_index": json.Number("10"),
		"validated":    true,
		"marker":       map[string]any{"ledger": json.Number("9"), "seq": json.Number("1"), "delegate": true},
	}, &dst))
	require.Equal(t, uint32(10), dst.LedgerIndex)
	require.NotNil(t, dst.Validated)
	require.True(t, *dst.Validated)
	require.NotNil(t, dst.Marker)

	// Next page omits marker and validated: stale fields must be cleared.
	require.NoError(t, DecodeResultInto(map[string]any{
		"ledger_index": json.Number("11"),
	}, &dst))
	require.Equal(t, uint32(11), dst.LedgerIndex)
	require.Nil(t, dst.Validated)
	require.Nil(t, dst.Marker)

	// Failed decode leaves previous destination intact.
	require.Error(t, DecodeResultInto(map[string]any{
		"ledger_index": "not-a-number",
	}, &dst))
	require.Equal(t, uint32(11), dst.LedgerIndex)
}

func TestValidateRequest(t *testing.T) {
	var (
		nilLines    *account.LinesRequest
		nilChannels *account.ChannelsRequest
		nilSimulate *transactions.SimulateRequest
		nilTx       *transactions.TxRequest
		nilEntry    *transactions.EntryRequest
		nilAccTx    *account.TransactionsRequest
	)

	tests := []struct {
		name    string
		req     Request
		wantErr error
	}{
		{name: "untyped nil", req: nil, wantErr: ErrInvalidRequestPayload},
		{name: "typed nil with no-op validator", req: nilLines, wantErr: ErrInvalidRequestPayload},
		{name: "typed nil with dereferencing validator", req: nilChannels, wantErr: ErrInvalidRequestPayload},
		{name: "typed nil SimulateRequest returns ErrInvalidRequestPayload", req: nilSimulate, wantErr: ErrInvalidRequestPayload},
		{name: "typed nil TxRequest returns ErrInvalidRequestPayload", req: nilTx, wantErr: ErrInvalidRequestPayload},
		{name: "typed nil EntryRequest returns ErrInvalidRequestPayload", req: nilEntry, wantErr: ErrInvalidRequestPayload},
		{name: "typed nil TransactionsRequest returns ErrInvalidRequestPayload", req: nilAccTx, wantErr: ErrInvalidRequestPayload},
		{name: "valid request succeeds", req: &account.LinesRequest{Account: "rAcc"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateRequest(tt.req)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}
}

type arrayJSONRequest struct{}

func (arrayJSONRequest) MarshalJSON() ([]byte, error) { return []byte("[1]"), nil }

func TestMarshalRequestObject(t *testing.T) {
	_, err := MarshalRequestObject(arrayJSONRequest{})
	require.ErrorIs(t, err, ErrInvalidRequestPayload)

	_, err = MarshalRequestObject(nil)
	require.ErrorIs(t, err, ErrInvalidRequestPayload)

	params, err := MarshalRequestObject(&account.LinesRequest{Account: "rAcc", Limit: 10})
	require.NoError(t, err)
	require.Equal(t, "rAcc", params["account"])
	require.Equal(t, json.Number("10"), params["limit"])
}

func TestMarshalRequestObject_InvalidPayloads(t *testing.T) {
	var typedNil *struct{ A int }
	for _, tt := range []struct {
		name string
		req  any
	}{
		{name: "untyped nil", req: nil},
		{name: "typed nil", req: typedNil},
		{name: "non-object scalar", req: 42},
		{name: "non-object slice", req: []int{1, 2}},
		{name: "unmarshalable field", req: struct{ Bad func() }{Bad: func() {}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := MarshalRequestObject(tt.req)
			require.ErrorIs(t, err, ErrInvalidRequestPayload)
			require.Nil(t, raw)
		})
	}
}
