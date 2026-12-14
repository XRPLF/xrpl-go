package transaction

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubFlattenableTx struct {
	txType TxType
	flat   FlatTransaction
}

func (s stubFlattenableTx) TxType() TxType           { return s.txType }
func (s stubFlattenableTx) Flatten() FlatTransaction { return s.flat }

type stubValidatableTx struct {
	stubFlattenableTx
	valid bool
	err   error
}

func (s stubValidatableTx) Validate() (bool, error) { return s.valid, s.err }

func minimalValidFlatInner() FlatTransaction {
	return FlatTransaction{
		"TransactionType": "Payment",
		"Account":         batchTestAccount1,
		"Flags":           types.TfInnerBatchTxn,
		"Fee":             "0",
		"SigningPubKey":   "",
	}
}

func TestRawTransaction_Flatten(t *testing.T) {
	var nilFlat FlatTransaction
	cyclicBatch := &Batch{
		BaseTx: BaseTx{Account: batchTestAccount1, TransactionType: BatchTx, Flags: TfAllOrNothing},
	}
	cyclicBatch.RawTransactions = []RawTransaction{{RawTransaction: cyclicBatch}}

	tests := []struct {
		name        string
		rawTx       *RawTransaction
		expectNil   bool
		expectedMap map[string]any
	}{
		{
			name:        "pass - typed payment transaction",
			rawTx:       &RawTransaction{RawTransaction: &paymentTx},
			expectedMap: map[string]any(paymentTx.Flatten()),
		},
		{
			name:        "pass - flat payment transaction",
			rawTx:       &RawTransaction{RawTransaction: paymentTx.Flatten()},
			expectedMap: map[string]any(paymentTx.Flatten()),
		},
		{
			name:        "pass - empty flat transaction",
			rawTx:       &RawTransaction{RawTransaction: FlatTransaction{}},
			expectedMap: map[string]any{},
		},
		{
			name:      "pass - nil inner transaction",
			rawTx:     &RawTransaction{RawTransaction: nil},
			expectNil: true,
		},
		{
			name:      "pass - typed nil payment pointer",
			rawTx:     &RawTransaction{RawTransaction: (*Payment)(nil)},
			expectNil: true,
		},
		{
			name:      "pass - pointer to nil FlatTransaction",
			rawTx:     &RawTransaction{RawTransaction: &nilFlat},
			expectNil: true,
		},
		{
			name:      "pass - self-referential nested Batch does not recurse",
			rawTx:     &RawTransaction{RawTransaction: cyclicBatch},
			expectNil: true,
		},
		{
			name: "pass - custom inner whose Flatten emits Batch flattens to nil",
			rawTx: &RawTransaction{
				RawTransaction: stubFlattenableTx{
					txType: PaymentTx,
					flat:   FlatTransaction{"TransactionType": "Batch"},
				},
			},
			expectNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.rawTx.Flatten()
			require.Len(t, result, 1)
			val, exists := result["RawTransaction"]
			require.True(t, exists)
			if tt.expectNil {
				require.Nil(t, val)
				return
			}
			inner, ok := val.(map[string]any)
			require.True(t, ok, "flattened RawTransaction must be map[string]any")
			require.Equal(t, tt.expectedMap, inner)
		})
	}
}

func TestRawTransaction_Validate(t *testing.T) {
	var nilFlat FlatTransaction
	validFlat := minimalValidFlatInner()

	withField := func(key string, value any) FlatTransaction {
		m := minimalValidFlatInner()
		m[key] = value
		return m
	}
	withoutField := func(key string) FlatTransaction {
		m := minimalValidFlatInner()
		delete(m, key)
		return m
	}

	staleOfferWithReserveSponsor := offerCreateTx
	staleOfferWithReserveSponsor.TransactionType = PaymentTx
	staleOfferWithReserveSponsor.Sponsor = batchTestAccount2
	staleOfferWithReserveSponsor.SponsorFlags = types.SpfSponsorReserve

	stalePaymentWithPseudoType := paymentTx
	stalePaymentWithPseudoType.Account = "rrrrrrrrrrrrrrrrrrrrrhoLvTp"
	stalePaymentWithPseudoType.TransactionType = EnableAmendmentTx

	customErr := errors.New("custom inner validator error")
	unsponsoredFlat := minimalValidFlatInner()
	sponsoredFeeFlat := minimalValidFlatInner()
	sponsoredFeeFlat["Sponsor"] = batchTestAccount2
	sponsoredFeeFlat["SponsorFlags"] = types.SpfSponsorFee

	tests := []struct {
		name          string
		rawTx         *RawTransaction
		expectedValid bool
		expectedErrs  []error
	}{
		{
			name:          "pass - valid flat payment transaction",
			rawTx:         &RawTransaction{RawTransaction: paymentTx.Flatten()},
			expectedValid: true,
		},
		{
			name:          "pass - pointer to valid FlatTransaction",
			rawTx:         &RawTransaction{RawTransaction: &validFlat},
			expectedValid: true,
		},
		{
			name:          "pass - json-decoded float64 flags",
			rawTx:         &RawTransaction{RawTransaction: withField("Flags", float64(types.TfInnerBatchTxn))},
			expectedValid: true,
		},
		{
			name:          "pass - combined flags",
			rawTx:         &RawTransaction{RawTransaction: withField("Flags", types.TfInnerBatchTxn|0x00020000)},
			expectedValid: true,
		},
		{
			name:          "fail - nil inner transaction",
			rawTx:         &RawTransaction{RawTransaction: nil},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchRawTransactionMissing},
		},
		{
			name:          "fail - nil FlatTransaction",
			rawTx:         &RawTransaction{RawTransaction: FlatTransaction(nil)},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchRawTransactionMissing},
		},
		{
			name:          "fail - nil *FlatTransaction",
			rawTx:         &RawTransaction{RawTransaction: (*FlatTransaction)(nil)},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchRawTransactionMissing},
		},
		{
			name:          "fail - pointer to nil FlatTransaction",
			rawTx:         &RawTransaction{RawTransaction: &nilFlat},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchRawTransactionMissing},
		},
		{
			name:          "fail - missing TransactionType",
			rawTx:         &RawTransaction{RawTransaction: withoutField("TransactionType")},
			expectedValid: false,
			expectedErrs:  []error{ErrInvalidTransactionType},
		},
		{
			name: "fail - mismatched TxType and flattened TransactionType",
			rawTx: &RawTransaction{
				RawTransaction: stubFlattenableTx{
					txType: PaymentTx,
					flat:   withField("TransactionType", "OfferCreate"),
				},
			},
			expectedValid: false,
			expectedErrs:  []error{ErrInvalidTransactionType},
		},
		{
			name: "fail - custom inner whose Flatten emits Batch",
			rawTx: &RawTransaction{
				RawTransaction: stubFlattenableTx{
					txType: PaymentTx,
					flat:   withField("TransactionType", "Batch"),
				},
			},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchNestedTransaction},
		},
		{
			name:          "fail - nested batch transaction",
			rawTx:         &RawTransaction{RawTransaction: withField("TransactionType", "Batch")},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchNestedTransaction},
		},
		{
			name:          "fail - missing TfInnerBatchTxn flag",
			rawTx:         &RawTransaction{RawTransaction: withField("Flags", uint32(0))},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchMissingInnerFlag},
		},
		{
			name:          "fail - missing flags field",
			rawTx:         &RawTransaction{RawTransaction: withoutField("Flags")},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchMissingInnerFlag},
		},
		{
			name:          "fail - invalid flags type",
			rawTx:         &RawTransaction{RawTransaction: withField("Flags", "invalid_flags")},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchMissingInnerFlag},
		},
		{
			name:          "fail - missing explicit empty SigningPubKey",
			rawTx:         &RawTransaction{RawTransaction: withoutField("SigningPubKey")},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid},
		},
		{
			name:          "fail - non-zero fee",
			rawTx:         &RawTransaction{RawTransaction: withField("Fee", "100")},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid},
		},
		{
			name:          "fail - invalid fee type",
			rawTx:         &RawTransaction{RawTransaction: withField("Fee", 123)},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid},
		},
		{
			name:          "fail - non-empty signing pub key",
			rawTx:         &RawTransaction{RawTransaction: withField("SigningPubKey", "ED74D4036C6591A4BDF9C54CEFA39B996A5DCE5F86D11FDA1874481CE9D5A1CDC1")},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid},
		},
		{
			name:          "fail - invalid signing pub key type",
			rawTx:         &RawTransaction{RawTransaction: withField("SigningPubKey", 123)},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid},
		},
		{
			name:          "pass - valid LastLedgerSequence",
			rawTx:         &RawTransaction{RawTransaction: withField("LastLedgerSequence", uint32(12345))},
			expectedValid: true,
		},
		{
			name:          "fail - invalid LastLedgerSequence type",
			rawTx:         &RawTransaction{RawTransaction: withField("LastLedgerSequence", "12345")},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid},
		},
		{
			name:          "fail - nil LastLedgerSequence",
			rawTx:         &RawTransaction{RawTransaction: withField("LastLedgerSequence", nil)},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid},
		},
		{
			name:          "fail - negative LastLedgerSequence",
			rawTx:         &RawTransaction{RawTransaction: withField("LastLedgerSequence", -1)},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid},
		},
		{
			name:          "fail - disallowed field Signers",
			rawTx:         &RawTransaction{RawTransaction: withField("Signers", []any{})},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid},
		},
		{
			name:          "fail - disallowed field TxnSignature",
			rawTx:         &RawTransaction{RawTransaction: withField("TxnSignature", "1234567890ABCDEF")},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid},
		},
		{
			name:          "fail - OfferCreate with stale Payment BaseTx.TransactionType cannot reserve-sponsor",
			rawTx:         &RawTransaction{RawTransaction: &staleOfferWithReserveSponsor},
			expectedValid: false,
			expectedErrs:  []error{ErrReserveSponsorshipNotAllowed},
		},
		{
			name:          "fail - Payment with stale EnableAmendment BaseTx.TransactionType cannot bypass AccountZero",
			rawTx:         &RawTransaction{RawTransaction: &stalePaymentWithPseudoType},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, ErrInvalidTransactionType},
		},
		{
			name: "fail - custom validator cannot bypass wire sponsorship rules",
			rawTx: &RawTransaction{
				RawTransaction: stubValidatableTx{
					stubFlattenableTx: stubFlattenableTx{txType: PaymentTx, flat: sponsoredFeeFlat},
					valid:             true,
				},
			},
			expectedValid: false,
			expectedErrs:  []error{ErrInnerBatchFeeSponsorship},
		},
		{
			name: "fail - custom validator returning (true, err) propagates error",
			rawTx: &RawTransaction{
				RawTransaction: stubValidatableTx{
					stubFlattenableTx: stubFlattenableTx{txType: PaymentTx, flat: unsponsoredFlat},
					valid:             true,
					err:               customErr,
				},
			},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, customErr},
		},
		{
			name: "fail - custom validator returning (false, nil) maps to ErrBatchInnerTransactionInvalid",
			rawTx: &RawTransaction{
				RawTransaction: stubValidatableTx{
					stubFlattenableTx: stubFlattenableTx{txType: PaymentTx, flat: unsponsoredFlat},
					valid:             false,
				},
			},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid, err := tt.rawTx.Validate()
			assert.Equal(t, tt.expectedValid, valid)
			if len(tt.expectedErrs) == 0 {
				require.NoError(t, err)
				return
			}
			for _, want := range tt.expectedErrs {
				require.ErrorIs(t, err, want)
			}
		})
	}
}

func TestRawTransaction_JSONRoundTrip(t *testing.T) {
	ticketedPayment := paymentTx
	ticketedPayment.Sequence = 0
	ticketedPayment.TicketSequence = 7

	original := Batch{
		BaseTx: BaseTx{
			Account:         batchTestAccount1,
			TransactionType: BatchTx,
			Fee:             types.XRPCurrencyAmount(40),
			Flags:           TfAllOrNothing,
			Sequence:        3,
		},
		RawTransactions: []RawTransaction{
			{RawTransaction: &paymentTx},
			{RawTransaction: &offerCreateTx},
			{RawTransaction: &ticketedPayment},
		},
	}

	valid, err := original.Validate()
	require.True(t, valid)
	require.NoError(t, err)

	encoded, err := json.Marshal(original)
	require.NoError(t, err)

	var decoded Batch
	require.NoError(t, json.Unmarshal(encoded, &decoded))

	valid, err = decoded.Validate()
	require.True(t, valid)
	require.NoError(t, err)

	// Verify wire form matches Flatten (including empty SigningPubKey and zero Sequence on ticketed inner).
	encodedFromFlatten, err := json.Marshal(original.Flatten())
	require.NoError(t, err)
	decodedFromFlatten, err := json.Marshal(decoded.Flatten())
	require.NoError(t, err)
	require.JSONEq(t, string(encodedFromFlatten), string(decodedFromFlatten))
}

func TestRawTransaction_MarshalAndUnmarshalJSONEdgeCases(t *testing.T) {
	t.Run("marshal rejects nested Batch", func(t *testing.T) {
		nested := &Batch{
			BaseTx: BaseTx{Account: batchTestAccount1, TransactionType: BatchTx, Flags: TfAllOrNothing},
		}
		nested.RawTransactions = []RawTransaction{{RawTransaction: nested}}

		_, err := json.Marshal(nested)
		require.ErrorIs(t, err, types.ErrBatchNestedTransaction)
	})

	t.Run("marshal rejects custom inner whose Flatten emits Batch", func(t *testing.T) {
		rawTx := RawTransaction{
			RawTransaction: stubFlattenableTx{
				txType: PaymentTx,
				flat:   FlatTransaction{"TransactionType": "Batch"},
			},
		}

		_, err := json.Marshal(rawTx)
		require.ErrorIs(t, err, types.ErrBatchNestedTransaction)
	})

	t.Run("marshal nil inner produces null", func(t *testing.T) {
		data, err := json.Marshal(RawTransaction{})
		require.NoError(t, err)
		require.JSONEq(t, `{"RawTransaction":null}`, string(data))
	})

	t.Run("unmarshal null clears populated receiver", func(t *testing.T) {
		rawTx := RawTransaction{RawTransaction: &paymentTx}
		require.NoError(t, json.Unmarshal([]byte(`{"RawTransaction":null}`), &rawTx))
		require.Nil(t, rawTx.RawTransaction)
	})

	t.Run("unmarshal missing key clears receiver", func(t *testing.T) {
		rawTx := RawTransaction{RawTransaction: &paymentTx}
		require.NoError(t, json.Unmarshal([]byte(`{}`), &rawTx))
		require.Nil(t, rawTx.RawTransaction)
	})

	t.Run("unmarshal empty object fails Validate with ErrInvalidTransactionType", func(t *testing.T) {
		var rawTx RawTransaction
		require.NoError(t, json.Unmarshal([]byte(`{"RawTransaction":{}}`), &rawTx))
		require.NotNil(t, rawTx.RawTransaction)
		valid, err := rawTx.Validate()
		require.False(t, valid)
		require.ErrorIs(t, err, ErrInvalidTransactionType)
	})

	t.Run("unmarshal non-object returns json error", func(t *testing.T) {
		var rawTx RawTransaction
		require.Error(t, json.Unmarshal([]byte(`{"RawTransaction":123}`), &rawTx))
	})
}
