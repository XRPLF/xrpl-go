package transaction

import (
	"encoding/json"
	"errors"
	"strings"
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
	t.Parallel()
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
			name:      "nil receiver flattens to nil without panicking",
			rawTx:     nil,
			expectNil: true,
		},
		{
			name:        "pass - typed payment transaction",
			rawTx:       &RawTransaction{RawTransaction: newTestInnerPayment()},
			expectedMap: map[string]any(newTestInnerPayment().Flatten()),
		},
		{
			name:        "pass - flat payment transaction",
			rawTx:       &RawTransaction{RawTransaction: newTestInnerPayment().Flatten()},
			expectedMap: map[string]any(newTestInnerPayment().Flatten()),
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
			t.Parallel()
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

func TestRawTransaction_Inner(t *testing.T) {
	t.Parallel()
	var nilFlat FlatTransaction
	cyclicBatch := &Batch{
		BaseTx: BaseTx{Account: batchTestAccount1, TransactionType: BatchTx, Flags: TfAllOrNothing},
	}
	cyclicBatch.RawTransactions = []RawTransaction{{RawTransaction: cyclicBatch}}

	tests := []struct {
		name        string
		rawTx       *RawTransaction
		expected    FlatTransaction
		expectedErr error
	}{
		{
			name:        "nil receiver returns ErrBatchRawTransactionMissing",
			rawTx:       nil,
			expectedErr: types.ErrBatchRawTransactionMissing,
		},
		{
			name:     "typed payment returns flattened map",
			rawTx:    &RawTransaction{RawTransaction: newTestInnerPayment()},
			expected: newTestInnerPayment().Flatten(),
		},
		{
			name:     "flat payment returns map directly",
			rawTx:    &RawTransaction{RawTransaction: newTestInnerPayment().Flatten()},
			expected: newTestInnerPayment().Flatten(),
		},
		{
			name:        "pointer to nil FlatTransaction returns ErrBatchRawTransactionMissing",
			rawTx:       &RawTransaction{RawTransaction: &nilFlat},
			expectedErr: types.ErrBatchRawTransactionMissing,
		},
		{
			name:        "nested Batch returns ErrBatchNestedTransaction",
			rawTx:       &RawTransaction{RawTransaction: cyclicBatch},
			expectedErr: types.ErrBatchNestedTransaction,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := tt.rawTx.Inner()
			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
				require.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.expected, got)
		})
	}

	t.Run("flat inner aliases caller map without copying", func(t *testing.T) {
		t.Parallel()
		original := newTestInnerPayment().Flatten()
		rawTx := &RawTransaction{RawTransaction: original}

		got, err := rawTx.Inner()
		require.NoError(t, err)
		got["Sequence"] = uint32(99)
		require.Equal(t, uint32(99), original["Sequence"])
	})
}

func TestRawTransaction_Validate(t *testing.T) {
	t.Parallel()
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

	staleOfferWithReserveSponsor := newTestInnerOfferCreate()
	staleOfferWithReserveSponsor.TransactionType = PaymentTx
	staleOfferWithReserveSponsor.Sponsor = batchTestAccount2
	staleOfferWithReserveSponsor.SponsorFlags = types.SpfSponsorReserve

	stalePaymentWithPseudoType := newTestInnerPayment()
	stalePaymentWithPseudoType.Account = "rrrrrrrrrrrrrrrrrrrrrhoLvTp"
	stalePaymentWithPseudoType.TransactionType = EnableAmendmentTx

	stalePaymentWithMismatchedType := newTestInnerPayment()
	stalePaymentWithMismatchedType.TransactionType = OfferCreateTx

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
		errContains   string
	}{
		{
			name:          "pass - valid flat payment transaction",
			rawTx:         &RawTransaction{RawTransaction: newTestInnerPayment().Flatten()},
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
			name:          "fail - nil receiver",
			rawTx:         nil,
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchRawTransactionMissing},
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
			name:          "fail - flat inner missing Account",
			rawTx:         &RawTransaction{RawTransaction: withoutField("Account")},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, ErrInvalidAccount},
		},
		{
			name:          "fail - flat inner with invalid Account",
			rawTx:         &RawTransaction{RawTransaction: withField("Account", "not-an-address")},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, ErrInvalidAccount},
		},
		{
			name:          "fail - flat inner with named string type Account",
			rawTx:         &RawTransaction{RawTransaction: withField("Account", types.Address(batchTestAccount1))},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, ErrInvalidAccount},
		},
		{
			name: "fail - sponsored flat inner with invalid Account wraps both sentinels",
			rawTx: &RawTransaction{RawTransaction: func() FlatTransaction {
				m := withField("Account", "not-an-address")
				m["Sponsor"] = batchTestAccount2
				m["SponsorFlags"] = types.SpfSponsorReserve
				return m
			}()},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, ErrInvalidAccount},
		},
		{
			name:          "fail - flat inner with ACCOUNT_ZERO",
			rawTx:         &RawTransaction{RawTransaction: withField("Account", "rrrrrrrrrrrrrrrrrrrrrhoLvTp")},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, ErrAccountZero},
		},
		{
			name: "fail - unsponsored flat pseudo-transaction with ACCOUNT_ZERO",
			rawTx: &RawTransaction{RawTransaction: func() FlatTransaction {
				m := withField("TransactionType", "EnableAmendment")
				m["Account"] = "rrrrrrrrrrrrrrrrrrrrrhoLvTp"
				return m
			}()},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, types.ErrBatchPseudoTransaction},
		},
		{
			name: "fail - sponsored flat pseudo-transaction with ACCOUNT_ZERO",
			rawTx: &RawTransaction{RawTransaction: func() FlatTransaction {
				m := withField("TransactionType", "EnableAmendment")
				m["Account"] = "rrrrrrrrrrrrrrrrrrrrrhoLvTp"
				m["Sponsor"] = batchTestAccount2
				m["SponsorFlags"] = types.SpfSponsorReserve
				return m
			}()},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, types.ErrBatchPseudoTransaction},
		},
		{
			name:          "fail - unsponsored flat pseudo-transaction with nonzero Account",
			rawTx:         &RawTransaction{RawTransaction: withField("TransactionType", "EnableAmendment")},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, types.ErrBatchPseudoTransaction},
		},
		{
			name:          "fail - pseudo-transaction SetFee by name",
			rawTx:         &RawTransaction{RawTransaction: withField("TransactionType", "SetFee")},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, types.ErrBatchPseudoTransaction},
		},
		{
			name:          "fail - pseudo-transaction UNLModify by name",
			rawTx:         &RawTransaction{RawTransaction: withField("TransactionType", "UNLModify")},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, types.ErrBatchPseudoTransaction},
		},
		{
			name:          "fail - pseudo-transaction 100 as int",
			rawTx:         &RawTransaction{RawTransaction: withField("TransactionType", 100)},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, types.ErrBatchPseudoTransaction},
		},
		{
			name:          "fail - pseudo-transaction 101 as uint16",
			rawTx:         &RawTransaction{RawTransaction: withField("TransactionType", uint16(101))},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, types.ErrBatchPseudoTransaction},
		},
		{
			name:          "fail - pseudo-transaction 102 as float64",
			rawTx:         &RawTransaction{RawTransaction: withField("TransactionType", float64(102))},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, types.ErrBatchPseudoTransaction},
		},
		{
			name:          "fail - pseudo-transaction 100 as json.Number",
			rawTx:         &RawTransaction{RawTransaction: withField("TransactionType", json.Number("100"))},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, types.ErrBatchPseudoTransaction},
		},
		{
			name: "fail - unsponsored BaseTx pseudo-transaction with ACCOUNT_ZERO",
			rawTx: &RawTransaction{RawTransaction: &BaseTx{
				Account:         "rrrrrrrrrrrrrrrrrrrrrhoLvTp",
				TransactionType: EnableAmendmentTx,
				Flags:           types.TfInnerBatchTxn,
			}},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, types.ErrBatchPseudoTransaction},
		},
		{
			name: "fail - unsponsored BaseTx pseudo-transaction with nonzero Account",
			rawTx: &RawTransaction{RawTransaction: &BaseTx{
				Account:         batchTestAccount1,
				TransactionType: EnableAmendmentTx,
				Flags:           types.TfInnerBatchTxn,
			}},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, types.ErrBatchPseudoTransaction},
		},
		{
			name: "fail - sponsored BaseTx pseudo-transaction with ACCOUNT_ZERO",
			rawTx: &RawTransaction{RawTransaction: &BaseTx{
				Account:         "rrrrrrrrrrrrrrrrrrrrrhoLvTp",
				TransactionType: EnableAmendmentTx,
				Flags:           types.TfInnerBatchTxn,
				Sponsor:         batchTestAccount2,
				SponsorFlags:    types.SpfSponsorReserve,
			}},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, types.ErrBatchPseudoTransaction},
		},
		{
			name: "fail - typed EnableAmendment pseudo-transaction",
			rawTx: &RawTransaction{RawTransaction: &EnableAmendment{
				BaseTx: BaseTx{
					Account:         "rrrrrrrrrrrrrrrrrrrrrhoLvTp",
					TransactionType: EnableAmendmentTx,
					Flags:           types.TfInnerBatchTxn,
				},
			}},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, types.ErrBatchPseudoTransaction},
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
			errContains:   "SigningPubKey",
		},
		{
			name:          "fail - non-zero fee",
			rawTx:         &RawTransaction{RawTransaction: withField("Fee", "100")},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid},
			errContains:   "Fee",
		},
		{
			name:          "fail - invalid fee type",
			rawTx:         &RawTransaction{RawTransaction: withField("Fee", 123)},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid},
			errContains:   "Fee",
		},
		{
			name:          "fail - non-empty signing pub key",
			rawTx:         &RawTransaction{RawTransaction: withField("SigningPubKey", "ED74D4036C6591A4BDF9C54CEFA39B996A5DCE5F86D11FDA1874481CE9D5A1CDC1")},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid},
			errContains:   "SigningPubKey",
		},
		{
			name:          "fail - invalid signing pub key type",
			rawTx:         &RawTransaction{RawTransaction: withField("SigningPubKey", 123)},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid},
			errContains:   "SigningPubKey",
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
			errContains:   "LastLedgerSequence",
		},
		{
			name:          "fail - nil LastLedgerSequence",
			rawTx:         &RawTransaction{RawTransaction: withField("LastLedgerSequence", nil)},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid},
			errContains:   "LastLedgerSequence",
		},
		{
			name:          "fail - negative LastLedgerSequence",
			rawTx:         &RawTransaction{RawTransaction: withField("LastLedgerSequence", -1)},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid},
			errContains:   "LastLedgerSequence",
		},
		{
			name:          "fail - disallowed field Signers",
			rawTx:         &RawTransaction{RawTransaction: withField("Signers", []any{})},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid},
			errContains:   "Signers",
		},
		{
			name:          "fail - disallowed field TxnSignature",
			rawTx:         &RawTransaction{RawTransaction: withField("TxnSignature", "1234567890ABCDEF")},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid},
			errContains:   "TxnSignature",
		},
		{
			name:          "fail - OfferCreate with stale Payment BaseTx.TransactionType cannot reserve-sponsor",
			rawTx:         &RawTransaction{RawTransaction: staleOfferWithReserveSponsor},
			expectedValid: false,
			expectedErrs:  []error{ErrReserveSponsorshipNotAllowed},
		},
		{
			name:          "fail - Payment with stale EnableAmendment BaseTx.TransactionType cannot bypass AccountZero",
			rawTx:         &RawTransaction{RawTransaction: stalePaymentWithPseudoType},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, ErrAccountZero},
		},
		{
			name:          "fail - Payment with mismatched BaseTx.TransactionType",
			rawTx:         &RawTransaction{RawTransaction: stalePaymentWithMismatchedType},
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
			name: "fail - custom validator cannot bypass missing Account",
			rawTx: &RawTransaction{
				RawTransaction: stubValidatableTx{
					stubFlattenableTx: stubFlattenableTx{txType: PaymentTx, flat: withoutField("Account")},
					valid:             true,
				},
			},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, ErrInvalidAccount},
		},
		{
			name: "fail - custom validator cannot bypass ACCOUNT_ZERO",
			rawTx: &RawTransaction{
				RawTransaction: stubValidatableTx{
					stubFlattenableTx: stubFlattenableTx{txType: PaymentTx, flat: withField("Account", "rrrrrrrrrrrrrrrrrrrrrhoLvTp")},
					valid:             true,
				},
			},
			expectedValid: false,
			expectedErrs:  []error{types.ErrBatchInnerTransactionInvalid, ErrAccountZero},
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
			t.Parallel()
			valid, err := tt.rawTx.Validate()
			assert.Equal(t, tt.expectedValid, valid)
			if len(tt.expectedErrs) == 0 {
				require.NoError(t, err)
				return
			}
			for _, want := range tt.expectedErrs {
				require.ErrorIs(t, err, want)
			}
			if tt.errContains != "" {
				require.ErrorContains(t, err, tt.errContains)
			}
		})
	}
}

func TestRawTransaction_JSONRoundTrip(t *testing.T) {
	t.Parallel()
	ticketedPayment := newTestInnerPayment()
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
			{RawTransaction: newTestInnerPayment()},
			{RawTransaction: newTestInnerOfferCreate()},
			{RawTransaction: ticketedPayment},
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

	// Verify encoded wire JSON preserves explicit zero Sequence and empty SigningPubKey on ticketed inner.
	var encodedObj map[string]any
	dec := json.NewDecoder(strings.NewReader(string(encoded)))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&encodedObj))
	encodedRawTxs, ok := encodedObj["RawTransactions"].([]any)
	require.True(t, ok)
	require.Len(t, encodedRawTxs, 3)
	ticketedWrapper, ok := encodedRawTxs[2].(map[string]any)
	require.True(t, ok)
	ticketedInner, ok := ticketedWrapper["RawTransaction"].(map[string]any)
	require.True(t, ok)
	seq, hasSeq := ticketedInner["Sequence"]
	require.True(t, hasSeq, "ticketed inner must encode an explicit Sequence field")
	require.Equal(t, json.Number("0"), seq)
	signingPubKey, ok := ticketedInner["SigningPubKey"].(string)
	require.True(t, ok, "ticketed inner must encode SigningPubKey as a string")
	require.Empty(t, signingPubKey)
	require.Equal(t, "0", ticketedInner["Fee"])

	// Verify wire form matches Flatten (including empty SigningPubKey and zero Sequence on ticketed inner).
	encodedFromFlatten, err := json.Marshal(original.Flatten())
	require.NoError(t, err)
	decodedFromFlatten, err := json.Marshal(decoded.Flatten())
	require.NoError(t, err)
	require.JSONEq(t, string(encodedFromFlatten), string(decodedFromFlatten))
}

func TestRawTransaction_MarshalAndUnmarshalJSONEdgeCases(t *testing.T) {
	t.Parallel()
	t.Run("marshal rejects nested Batch", func(t *testing.T) {
		t.Parallel()
		nested := &Batch{
			BaseTx: BaseTx{Account: batchTestAccount1, TransactionType: BatchTx, Flags: TfAllOrNothing},
		}
		nested.RawTransactions = []RawTransaction{{RawTransaction: nested}}

		_, err := json.Marshal(nested)
		require.ErrorIs(t, err, types.ErrBatchNestedTransaction)
	})

	t.Run("marshal rejects custom inner whose Flatten emits Batch", func(t *testing.T) {
		t.Parallel()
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
		t.Parallel()
		data, err := json.Marshal(RawTransaction{})
		require.NoError(t, err)
		require.JSONEq(t, `{"RawTransaction":null}`, string(data))
	})

	t.Run("unmarshal top-level null is a no-op on populated receiver", func(t *testing.T) {
		t.Parallel()
		inner := newTestInnerPayment()
		rawTx := RawTransaction{RawTransaction: inner}
		require.NoError(t, json.Unmarshal([]byte(` null `), &rawTx))
		require.Same(t, inner, rawTx.RawTransaction)
	})

	t.Run("unmarshal Batch embedded in outer struct preserves outer fields and DisallowUnknownFields", func(t *testing.T) {
		t.Parallel()
		var envelope struct {
			Batch
			Hash string `json:"hash"`
		}
		payload := `{"Account":"` + batchTestAccount1 + `","TransactionType":"Batch","Flags":65536,"hash":"DEADBEEF","RawTransactions":[]}`
		require.NoError(t, json.Unmarshal([]byte(payload), &envelope))
		require.Equal(t, "DEADBEEF", envelope.Hash)
		require.Equal(t, types.Address(batchTestAccount1), envelope.Account)

		var strict Batch
		dec := json.NewDecoder(strings.NewReader(`{"Account":"` + batchTestAccount1 + `","UnknownField":123}`))
		dec.DisallowUnknownFields()
		require.Error(t, dec.Decode(&strict))
	})

	t.Run("unmarshal null field clears populated receiver", func(t *testing.T) {
		t.Parallel()
		rawTx := RawTransaction{RawTransaction: newTestInnerPayment()}
		require.NoError(t, json.Unmarshal([]byte(`{"RawTransaction":null}`), &rawTx))
		require.Nil(t, rawTx.RawTransaction)
	})

	t.Run("unmarshal missing key clears receiver", func(t *testing.T) {
		t.Parallel()
		rawTx := RawTransaction{RawTransaction: newTestInnerPayment()}
		require.NoError(t, json.Unmarshal([]byte(`{}`), &rawTx))
		require.Nil(t, rawTx.RawTransaction)
	})

	t.Run("unmarshal empty object fails Validate with ErrInvalidTransactionType", func(t *testing.T) {
		t.Parallel()
		var rawTx RawTransaction
		require.NoError(t, json.Unmarshal([]byte(`{"RawTransaction":{}}`), &rawTx))
		require.NotNil(t, rawTx.RawTransaction)
		valid, err := rawTx.Validate()
		require.False(t, valid)
		require.ErrorIs(t, err, ErrInvalidTransactionType)
	})

	t.Run("unmarshal non-object returns wrapped json error", func(t *testing.T) {
		t.Parallel()
		var rawTx RawTransaction
		err := json.Unmarshal([]byte(`{"RawTransaction":123}`), &rawTx)
		require.Error(t, err)
		var typeErr *json.UnmarshalTypeError
		require.ErrorAs(t, err, &typeErr)
	})
}
