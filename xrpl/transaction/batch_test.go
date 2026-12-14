package transaction

import (
	"fmt"
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	batchTestAccount1 = "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"
	batchTestAccount2 = "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59"
	batchTestAccount3 = "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe"
	batchTestIssuer   = "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH"
)

// Test transaction fixtures.
func newTestInnerPayment() *Payment {
	return &Payment{
		BaseTx: BaseTx{
			Account:         batchTestAccount1,
			TransactionType: PaymentTx,
			Fee:             types.XRPCurrencyAmount(0),
			Flags:           types.TfInnerBatchTxn,
			SigningPubKey:   "",
			Sequence:        5,
		},
		Amount:      types.XRPCurrencyAmount(6000000),
		Destination: batchTestAccount2,
	}
}

func newTestInnerOfferCreate() *OfferCreate {
	return &OfferCreate{
		BaseTx: BaseTx{
			Account:         batchTestAccount3,
			TransactionType: OfferCreateTx,
			Fee:             types.XRPCurrencyAmount(0),
			Flags:           types.TfInnerBatchTxn,
			SigningPubKey:   "",
			Sequence:        10,
		},
		TakerGets: types.XRPCurrencyAmount(1000000),
		TakerPays: types.IssuedCurrencyAmount{
			Currency: "USD",
			Issuer:   batchTestIssuer,
			Value:    "100",
		},
	}
}

func TestBatch_TxType(t *testing.T) {
	t.Parallel()
	tx := &Batch{}
	assert.Equal(t, BatchTx, tx.TxType())
}

func TestBatchFlatten(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		input    Batch
		expected string
	}{
		{
			name: "pass - batch transaction with typed payment",
			input: Batch{
				BaseTx: BaseTx{
					Account:         "rNCFjv8Ek5oDrNiMJ3pw6eLLFtMjZLJnf2",
					TransactionType: BatchTx,
					Fee:             types.XRPCurrencyAmount(12),
					Flags:           TfAllOrNothing,
				},
				RawTransactions: []RawTransaction{
					{RawTransaction: newTestInnerPayment()},
				},
			},
			expected: `{
				"Account": "rNCFjv8Ek5oDrNiMJ3pw6eLLFtMjZLJnf2",
				"TransactionType": "Batch",
				"Fee": "12",
				"Flags": 65536,
				"RawTransactions": [
					{
						"RawTransaction": {
							"Account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
							"TransactionType": "Payment",
							"Fee": "0",
							"Flags": 1073741824,
							"Sequence": 5,
							"SigningPubKey": "",
							"Amount": "6000000",
							"Destination": "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59"
						}
					}
				]
			}`,
		},
		{
			name: "pass - batch with mixed typed and flat inners",
			input: Batch{
				BaseTx: BaseTx{
					Account:         "rUserBSM7T3b6nHX3Jjua62wgX9unH8s9b",
					TransactionType: BatchTx,
					Fee:             types.XRPCurrencyAmount(40),
					Flags:           TfAllOrNothing,
					Sequence:        3,
					SigningPubKey:   "022D40673B44C82DEE1DDB8B9BB53DCCE4F97B27404DB850F068DD91D685E337EA",
					TxnSignature:    "3045022100EC5D367FAE2B461679AD446FBBE7BA260506579AF4ED5EFC3EC25F4DD1885B38022018C2327DB281743B12553C7A6DC0E45B07D3FC6983F261D7BCB474D89A0EC5B8",
				},
				RawTransactions: []RawTransaction{
					{RawTransaction: newTestInnerOfferCreate()},
					{RawTransaction: newTestInnerPayment().Flatten()},
				},
			},
			expected: `{
				"Account": "rUserBSM7T3b6nHX3Jjua62wgX9unH8s9b",
				"TransactionType": "Batch",
				"Fee": "40",
				"Flags": 65536,
				"Sequence": 3,
				"SigningPubKey": "022D40673B44C82DEE1DDB8B9BB53DCCE4F97B27404DB850F068DD91D685E337EA",
				"TxnSignature": "3045022100EC5D367FAE2B461679AD446FBBE7BA260506579AF4ED5EFC3EC25F4DD1885B38022018C2327DB281743B12553C7A6DC0E45B07D3FC6983F261D7BCB474D89A0EC5B8",
				"RawTransactions": [
					{
						"RawTransaction": {
							"Account": "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
							"TransactionType": "OfferCreate",
							"Fee": "0",
							"Flags": 1073741824,
							"Sequence": 10,
							"SigningPubKey": "",
							"TakerGets": "1000000",
							"TakerPays": {
								"currency": "USD",
								"issuer": "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
								"value": "100"
							}
						}
					},
					{
						"RawTransaction": {
							"Account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
							"TransactionType": "Payment",
							"Fee": "0",
							"Flags": 1073741824,
							"Sequence": 5,
							"SigningPubKey": "",
							"Amount": "6000000",
							"Destination": "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59"
						}
					}
				]
			}`,
		},
		{
			name: "pass - batch with batch signers",
			input: Batch{
				BaseTx: BaseTx{
					Account:         "rNCFjv8Ek5oDrNiMJ3pw6eLLFtMjZLJnf2",
					TransactionType: BatchTx,
					Fee:             types.XRPCurrencyAmount(12),
					Flags:           TfAllOrNothing,
				},
				RawTransactions: []RawTransaction{
					{RawTransaction: newTestInnerPayment()},
				},
				BatchSigners: []types.BatchSigner{
					{
						BatchSigner: types.BatchSignerData{
							Account:       batchTestAccount1,
							SigningPubKey: "ED5F5AC8B98974A3CA843326D9B88CEBD0560177B973EE0B149F782CFAA06DC66A",
							TxnSignature:  "C4E2834B9C0E7519DC47E4C48F19B4B2C5C92FB4F8C5C8F8C8C8C8C8C8C8",
						},
					},
				},
			},
			expected: `{
				"Account": "rNCFjv8Ek5oDrNiMJ3pw6eLLFtMjZLJnf2",
				"TransactionType": "Batch",
				"Fee": "12",
				"Flags": 65536,
				"RawTransactions": [
					{
						"RawTransaction": {
							"Account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
							"TransactionType": "Payment",
							"Fee": "0",
							"Flags": 1073741824,
							"Sequence": 5,
							"SigningPubKey": "",
							"Amount": "6000000",
							"Destination": "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59"
						}
					}
				],
				"BatchSigners": [
					{
						"BatchSigner": {
							"Account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
							"SigningPubKey": "ED5F5AC8B98974A3CA843326D9B88CEBD0560177B973EE0B149F782CFAA06DC66A",
							"TxnSignature": "C4E2834B9C0E7519DC47E4C48F19B4B2C5C92FB4F8C5C8F8C8C8C8C8C8C8"
						}
					}
				]
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := tt.input.Flatten()
			err := testutil.CompareFlattenAndExpected(result, []byte(tt.expected))
			if err != nil {
				t.Error(err)
			}

			// Downstream client and wallet code asserts []map[string]any and
			// inner map[string]any directly rather than transaction.FlatTransaction.
			rawTxs, ok := result["RawTransactions"].([]map[string]any)
			require.True(t, ok, "RawTransactions must flatten to []map[string]any")
			for i, entry := range rawTxs {
				_, ok := entry["RawTransaction"].(map[string]any)
				require.True(t, ok, "RawTransactions[%d].RawTransaction must flatten to map[string]any", i)
			}
		})
	}
}

func TestBatch_Validate(t *testing.T) {
	t.Parallel()
	derivePayment := func(mutate func(*Payment)) *Payment {
		cp := newTestInnerPayment()
		mutate(cp)
		return cp
	}

	invalidOfferCreate := newTestInnerOfferCreate()
	invalidOfferCreate.TakerGets = nil

	loanCounterparty := types.Address(batchTestAccount2)
	invalidPaymentInterval := types.PaymentInterval(10)
	invalidLoanSet := LoanSet{
		BaseTx: BaseTx{
			Account:         batchTestAccount1,
			TransactionType: LoanSetTx,
			Flags:           types.TfInnerBatchTxn,
		},
		LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
		PrincipalRequested: "100000",
		Counterparty:       &loanCounterparty,
		PaymentInterval:    &invalidPaymentInterval,
	}

	validLoanSet := LoanSet{
		BaseTx: BaseTx{
			Account:         batchTestAccount1,
			TransactionType: LoanSetTx,
			Flags:           types.TfInnerBatchTxn,
		},
		LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
		PrincipalRequested: "100000",
		Counterparty:       &loanCounterparty,
	}

	nonEmptySig := "AB"
	validBatchBase := BaseTx{
		Account:         "rNCFjv8Ek5oDrNiMJ3pw6eLLFtMjZLJnf2",
		TransactionType: BatchTx,
		Fee:             types.XRPCurrencyAmount(12),
		Flags:           TfAllOrNothing,
	}

	tests := []struct {
		name           string
		input          Batch
		expected       bool
		expectedErrs   []error
		errMsgContains string
	}{
		{
			name: "pass - valid batch transaction with payment and offer create",
			input: Batch{
				BaseTx: validBatchBase,
				RawTransactions: []RawTransaction{
					{RawTransaction: newTestInnerPayment()},
					{RawTransaction: newTestInnerOfferCreate()},
				},
			},
			expected: true,
		},
		{
			name: "pass - valid batch with LoanSet and reserve-sponsored payment",
			input: Batch{
				BaseTx: BaseTx{
					Account:         "rNCFjv8Ek5oDrNiMJ3pw6eLLFtMjZLJnf2",
					TransactionType: BatchTx,
					Fee:             types.XRPCurrencyAmount(12),
					Flags:           TfIndependent,
				},
				RawTransactions: []RawTransaction{
					{RawTransaction: derivePayment(func(p *Payment) {
						p.Sponsor = batchTestAccount3
						p.SponsorFlags = types.SpfSponsorReserve
					})},
					{RawTransaction: &validLoanSet},
				},
			},
			expected: true,
		},
		{
			name: "pass - valid batch with FlatTransaction escape hatch",
			input: Batch{
				BaseTx: validBatchBase,
				RawTransactions: []RawTransaction{
					{RawTransaction: newTestInnerPayment().Flatten()},
					{RawTransaction: newTestInnerOfferCreate().Flatten()},
				},
			},
			expected: true,
		},
		{
			name: "pass - valid batch with LastLedgerSequence on inner transaction",
			input: Batch{
				BaseTx: validBatchBase,
				RawTransactions: []RawTransaction{
					{
						RawTransaction: func() FlatTransaction {
							inner := newTestInnerPayment().Flatten()
							inner["LastLedgerSequence"] = uint32(1000)
							return inner
						}(),
					},
					{RawTransaction: newTestInnerOfferCreate().Flatten()},
				},
			},
			expected: true,
		},
		{
			name: "fail - empty raw transactions",
			input: Batch{
				BaseTx:          validBatchBase,
				RawTransactions: []RawTransaction{},
			},
			expected:     false,
			expectedErrs: []error{ErrBatchRawTransactionsCount},
		},
		{
			name: "fail - inner transaction missing TfInnerBatchTxn flag",
			input: Batch{
				BaseTx: validBatchBase,
				RawTransactions: []RawTransaction{
					{RawTransaction: derivePayment(func(p *Payment) { p.Flags = 0 })},
					{RawTransaction: newTestInnerPayment()},
				},
			},
			expected:       false,
			expectedErrs:   []error{types.ErrBatchMissingInnerFlag},
			errMsgContains: "RawTransactions[0]:",
		},
		{
			name: "fail - inner transaction with nested typed batch",
			input: Batch{
				BaseTx: validBatchBase,
				RawTransactions: []RawTransaction{
					{RawTransaction: &Batch{BaseTx: BaseTx{Account: batchTestAccount1, TransactionType: BatchTx, Flags: types.TfInnerBatchTxn}}},
					{RawTransaction: newTestInnerPayment()},
				},
			},
			expected:       false,
			expectedErrs:   []error{types.ErrBatchNestedTransaction},
			errMsgContains: "RawTransactions[0]:",
		},
		{
			name: "fail - inner transaction with non-zero fee",
			input: Batch{
				BaseTx: validBatchBase,
				RawTransactions: []RawTransaction{
					{RawTransaction: derivePayment(func(p *Payment) { p.Fee = types.XRPCurrencyAmount(12) })},
					{RawTransaction: newTestInnerPayment()},
				},
			},
			expected:       false,
			expectedErrs:   []error{types.ErrBatchInnerTransactionInvalid},
			errMsgContains: "RawTransactions[0]:",
		},
		{
			name: "fail - inner transaction with non-empty SigningPubKey",
			input: Batch{
				BaseTx: validBatchBase,
				RawTransactions: []RawTransaction{
					{RawTransaction: derivePayment(func(p *Payment) {
						p.SigningPubKey = "ED5F5AC8B98974A3CA843326D9B88CEBD0560177B973EE0B149F782CFAA06DC66A"
					})},
					{RawTransaction: newTestInnerPayment()},
				},
			},
			expected:       false,
			expectedErrs:   []error{types.ErrBatchInnerTransactionInvalid},
			errMsgContains: "RawTransactions[0]:",
		},
		{
			name: "pass - typed inner with LastLedgerSequence",
			input: Batch{
				BaseTx: validBatchBase,
				RawTransactions: []RawTransaction{
					{RawTransaction: derivePayment(func(p *Payment) { p.LastLedgerSequence = 100 })},
					{RawTransaction: newTestInnerOfferCreate()},
				},
			},
			expected: true,
		},
		{
			name: "fail - typed inner with forbidden TxnSignature",
			input: Batch{
				BaseTx: validBatchBase,
				RawTransactions: []RawTransaction{
					{RawTransaction: derivePayment(func(p *Payment) { p.TxnSignature = "DEADBEEF" })},
					{RawTransaction: newTestInnerOfferCreate()},
				},
			},
			expected:       false,
			expectedErrs:   []error{types.ErrBatchInnerTransactionInvalid},
			errMsgContains: "RawTransactions[0]:",
		},
		{
			name: "fail - typed inner with forbidden Signers",
			input: Batch{
				BaseTx: validBatchBase,
				RawTransactions: []RawTransaction{
					{RawTransaction: derivePayment(func(p *Payment) {
						p.Signers = []types.Signer{{SignerData: types.SignerData{
							Account:       batchTestAccount2,
							SigningPubKey: "ED5F5AC8B98974A3CA843326D9B88CEBD0560177B973EE0B149F782CFAA06DC66A",
							TxnSignature:  "DEADBEEF",
						}}}
					})},
					{RawTransaction: newTestInnerOfferCreate()},
				},
			},
			expected:       false,
			expectedErrs:   []error{types.ErrBatchInnerTransactionInvalid},
			errMsgContains: "RawTransactions[0]:",
		},
		{
			name: "fail - typed inner Payment with omitted BaseTx.TransactionType",
			input: Batch{
				BaseTx: validBatchBase,
				RawTransactions: []RawTransaction{
					{RawTransaction: derivePayment(func(p *Payment) { p.TransactionType = "" })},
					{RawTransaction: newTestInnerOfferCreate()},
				},
			},
			expected:       false,
			expectedErrs:   []error{types.ErrBatchInnerTransactionInvalid, ErrInvalidTransactionType},
			errMsgContains: "RawTransactions[0]:",
		},
		{
			name: "fail - typed inner Payment with invalid destination wraps ErrBatchInnerTransactionInvalid and index",
			input: Batch{
				BaseTx: validBatchBase,
				RawTransactions: []RawTransaction{
					{RawTransaction: newTestInnerOfferCreate()},
					{RawTransaction: derivePayment(func(p *Payment) { p.Destination = "not-an-address" })},
				},
			},
			expected:       false,
			expectedErrs:   []error{types.ErrBatchInnerTransactionInvalid, ErrInvalidDestination},
			errMsgContains: "RawTransactions[1]:",
		},
		{
			name: "fail - typed inner Payment with missing amount",
			input: Batch{
				BaseTx: validBatchBase,
				RawTransactions: []RawTransaction{
					{RawTransaction: derivePayment(func(p *Payment) { p.Amount = nil })},
					{RawTransaction: newTestInnerOfferCreate()},
				},
			},
			expected:       false,
			expectedErrs:   []error{types.ErrBatchInnerTransactionInvalid, ErrMissingField{Field: "Amount"}},
			errMsgContains: "RawTransactions[0]:",
		},
		{
			name: "fail - typed inner OfferCreate with missing TakerGets",
			input: Batch{
				BaseTx: validBatchBase,
				RawTransactions: []RawTransaction{
					{RawTransaction: newTestInnerPayment()},
					{RawTransaction: invalidOfferCreate},
				},
			},
			expected:       false,
			expectedErrs:   []error{types.ErrBatchInnerTransactionInvalid, ErrMissingField{Field: "TakerGets"}},
			errMsgContains: "RawTransactions[1]:",
		},
		{
			name: "fail - typed inner LoanSet with invalid PaymentInterval",
			input: Batch{
				BaseTx: validBatchBase,
				RawTransactions: []RawTransaction{
					{RawTransaction: newTestInnerPayment()},
					{RawTransaction: &invalidLoanSet},
				},
			},
			expected:       false,
			expectedErrs:   []error{types.ErrBatchInnerTransactionInvalid, ErrLoanSetPaymentIntervalInvalid},
			errMsgContains: "RawTransactions[1]:",
		},
		{
			name: "fail - typed inner with fee sponsorship",
			input: Batch{
				BaseTx: validBatchBase,
				RawTransactions: []RawTransaction{
					{RawTransaction: derivePayment(func(p *Payment) {
						p.Sponsor = batchTestAccount3
						p.SponsorFlags = types.SpfSponsorFee
					})},
					{RawTransaction: newTestInnerOfferCreate()},
				},
			},
			expected:       false,
			expectedErrs:   []error{ErrInnerBatchFeeSponsorship},
			errMsgContains: "RawTransactions[0]:",
		},
		{
			name: "fail - typed inner with non-empty SponsorSignature",
			input: Batch{
				BaseTx: validBatchBase,
				RawTransactions: []RawTransaction{
					{RawTransaction: derivePayment(func(p *Payment) {
						p.Sponsor = batchTestAccount3
						p.SponsorFlags = types.SpfSponsorReserve
						p.SponsorSignature = &types.SponsorSignature{TxnSignature: &nonEmptySig}
					})},
					{RawTransaction: newTestInnerOfferCreate()},
				},
			},
			expected:       false,
			expectedErrs:   []error{ErrInnerBatchSponsorSignature},
			errMsgContains: "RawTransactions[0]:",
		},
		{
			name: "fail - typed nil inner transaction",
			input: Batch{
				BaseTx: validBatchBase,
				RawTransactions: []RawTransaction{
					{RawTransaction: (*Payment)(nil)},
					{RawTransaction: newTestInnerOfferCreate()},
				},
			},
			expected:       false,
			expectedErrs:   []error{types.ErrBatchRawTransactionMissing},
			errMsgContains: "RawTransactions[0]:",
		},
		{
			name: "fail - batch signer with empty account",
			input: Batch{
				BaseTx: validBatchBase,
				RawTransactions: []RawTransaction{
					{RawTransaction: newTestInnerPayment()},
					{RawTransaction: newTestInnerOfferCreate()},
				},
				BatchSigners: []types.BatchSigner{
					{
						BatchSigner: types.BatchSignerData{
							Account: "",
						},
					},
				},
			},
			expected:     false,
			expectedErrs: []error{types.ErrBatchSignerAccountMissing},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			valid, err := tt.input.Validate()
			assert.Equal(t, tt.expected, valid)
			if len(tt.expectedErrs) == 0 {
				require.NoError(t, err)
				return
			}
			for _, want := range tt.expectedErrs {
				require.ErrorIs(t, err, want)
			}
			if tt.errMsgContains != "" {
				require.ErrorContains(t, err, tt.errMsgContains)
			}
		})
	}
}

func TestBatch_SelfReferentialNestedBatchDoesNotRecurse(t *testing.T) {
	t.Parallel()
	batch := &Batch{
		BaseTx: BaseTx{
			Account:         batchTestAccount1,
			TransactionType: BatchTx,
			Flags:           TfAllOrNothing,
		},
	}
	batch.RawTransactions = []RawTransaction{
		{RawTransaction: batch},
		{RawTransaction: newTestInnerPayment()},
	}

	valid, err := batch.Validate()
	assert.False(t, valid)
	require.ErrorIs(t, err, types.ErrBatchNestedTransaction)

	flat := batch.Flatten()
	rawTxs, ok := flat["RawTransactions"].([]map[string]any)
	require.True(t, ok)
	require.Len(t, rawTxs, 2)
	require.Nil(t, rawTxs[0]["RawTransaction"])
	_, ok = rawTxs[1]["RawTransaction"].(map[string]any)
	require.True(t, ok)
}

func TestBatchValidateRawTransactionCount(t *testing.T) {
	t.Parallel()
	for _, count := range []int{0, 1, 2, 8, 9} {
		t.Run(fmt.Sprintf("count %d", count), func(t *testing.T) {
			t.Parallel()
			rawTransactions := make([]RawTransaction, count)
			for i := range rawTransactions {
				rawTransactions[i] = RawTransaction{RawTransaction: newTestInnerPayment()}
			}
			batch := Batch{
				BaseTx: BaseTx{
					Account:         "rNCFjv8Ek5oDrNiMJ3pw6eLLFtMjZLJnf2",
					TransactionType: BatchTx,
					Fee:             types.XRPCurrencyAmount(12),
					Flags:           TfAllOrNothing,
				},
				RawTransactions: rawTransactions,
			}

			valid, err := batch.Validate()
			if count == 2 || count == 8 {
				assert.True(t, valid)
				require.NoError(t, err)
				return
			}
			assert.False(t, valid)
			require.ErrorIs(t, err, ErrBatchRawTransactionsCount)
			if count == 0 {
				require.ErrorIs(t, err, ErrBatchRawTransactionsEmpty)
			}
		})
	}
}

func TestBatch_Flags(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		setter   func(*Batch)
		expected uint32
	}{
		{
			name:     "pass - SetAllOrNothingFlag",
			setter:   func(b *Batch) { b.SetAllOrNothingFlag() },
			expected: TfAllOrNothing,
		},
		{
			name:     "pass - SetOnlyOneFlag",
			setter:   func(b *Batch) { b.SetOnlyOneFlag() },
			expected: TfOnlyOne,
		},
		{
			name:     "pass - SetUntilFailureFlag",
			setter:   func(b *Batch) { b.SetUntilFailureFlag() },
			expected: TfUntilFailure,
		},
		{
			name:     "pass - SetIndependentFlag",
			setter:   func(b *Batch) { b.SetIndependentFlag() },
			expected: TfIndependent,
		},
		{
			name: "pass - SetAllOrNothingFlag and SetOnlyOneFlag",
			setter: func(b *Batch) {
				b.SetAllOrNothingFlag()
				b.SetOnlyOneFlag()
			},
			expected: TfAllOrNothing | TfOnlyOne,
		},
		{
			name: "pass - all flags",
			setter: func(b *Batch) {
				b.SetAllOrNothingFlag()
				b.SetOnlyOneFlag()
				b.SetUntilFailureFlag()
				b.SetIndependentFlag()
			},
			expected: TfAllOrNothing | TfOnlyOne | TfUntilFailure | TfIndependent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b := &Batch{}
			tt.setter(b)
			if b.Flags != tt.expected {
				t.Errorf("Expected Batch Flags to be %d, got %d", tt.expected, b.Flags)
			}
		})
	}
}

func TestBatchValidateRejectsPseudoTransactionInners(t *testing.T) {
	tests := []struct {
		name   string
		txType any
	}{
		{name: "EnableAmendment by name", txType: EnableAmendmentTx.String()},
		{name: "SetFee by name", txType: SetFeeTx.String()},
		{name: "UNLModify by name", txType: UNLModifyTx.String()},
		{name: "EnableAmendment numeric 100", txType: 100},
		{name: "SetFee numeric 101", txType: uint16(101)},
		{name: "UNLModify numeric 102", txType: float64(102)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := &Batch{
				BaseTx: BaseTx{
					Account:         testAddrAccount,
					TransactionType: BatchTx,
					Flags:           TfAllOrNothing,
				},
				RawTransactions: []RawTransaction{
					{
						RawTransaction: FlatTransaction{
							"TransactionType": tt.txType,
							"Account":         "rrrrrrrrrrrrrrrrrrrrrhoLvTp",
							"Flags":           types.TfInnerBatchTxn,
							"Fee":             "0",
							"SigningPubKey":   "",
						},
					},
					{RawTransaction: newTestInnerPayment()},
				},
			}
			valid, err := b.Validate()
			require.False(t, valid)
			require.ErrorIs(t, err, types.ErrBatchPseudoTransaction)
		})
	}
}
