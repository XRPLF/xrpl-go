package client

import (
	"cmp"
	"context"
	"errors"
	"math"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/XRPLF/xrpl-go/xrpl/currency"
	ledgertypes "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/account"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/ledger"
	"github.com/XRPLF/xrpl-go/xrpl/queries/server"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	transactiontypes "github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// defaultTestMaxFeeXRP is the fee cap of cases that do not exercise capping.
const defaultTestMaxFeeXRP = "2"

const (
	testCounterparty    = "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH"
	testLoanBrokerOwner = "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1"
)

// errRequest is the transport failure the request stubs report.
var errRequest = errors.New("request failed")

func float64Pointer(value float64) *float64 {
	return new(value)
}

func uint64Pointer(value uint64) *uint64 {
	return new(value)
}

// signerLists builds the account_info signer list data for an account with the
// given number of signer entries.
func signerLists(entries int) []ledgertypes.SignerList {
	return []ledgertypes.SignerList{{SignerEntries: make([]ledgertypes.SignerEntryWrapper, entries)}}
}

// feeLedger holds the canned validated-ledger data that the fee queries read,
// so a case declares only the values it depends on.
type feeLedger struct {
	baseFeeXRP *float64
	loadFactor float64
	reserveInc *uint64
	// loanBrokerOwner is the Owner that the LoanBroker ledger entry reports.
	loanBrokerOwner string
	// accountSignerLists is the signer list data that account_info reports.
	accountSignerLists []ledgertypes.SignerList
	// signerListAccount records the account whose signer lists were requested.
	signerListAccount transactiontypes.Address
}

// requestFunc answers every fee query from the canned ledger data. Fee queries
// must read the validated ledger, so the stub asserts that selector too.
func (l *feeLedger) requestFunc(t *testing.T) RequestResultFunc {
	t.Helper()
	return func(_ context.Context, req Request, result any) error {
		switch request := req.(type) {
		case *server.InfoRequest:
			response, ok := result.(*server.InfoResponse)
			require.True(t, ok)
			response.Info.ValidatedLedger.BaseFeeXRP = l.baseFeeXRP
			response.Info.LoadFactor = l.loadFactor
		case *server.StateRequest:
			response, ok := result.(*server.StateResponse)
			require.True(t, ok)
			response.State.ValidatedLedger.ReserveInc = l.reserveInc
		case *ledger.EntryRequest:
			require.Equal(t, common.LedgerTitle("validated"), request.LedgerIndex)
			response, ok := result.(*ledger.EntryResponse)
			require.True(t, ok)
			response.Node = ledgertypes.FlatLedgerObject{"Owner": l.loanBrokerOwner}
		case *account.InfoRequest:
			require.Equal(t, common.LedgerTitle("validated"), request.LedgerIndex)
			require.True(t, request.SignerLists)
			l.signerListAccount = request.Account
			response, ok := result.(*account.InfoResponse)
			require.True(t, ok)
			response.SignerLists = l.accountSignerLists
		default:
			t.Fatalf("unexpected request %T", req)
		}
		return nil
	}
}

// failingRequestFunc fails the query that uses the given method and answers
// every other query from the canned ledger data.
func (l *feeLedger) failingRequestFunc(t *testing.T, method string) RequestResultFunc {
	t.Helper()
	answer := l.requestFunc(t)
	return func(ctx context.Context, req Request, result any) error {
		if req.Method() == method {
			return errRequest
		}
		return answer(ctx, req, result)
	}
}

func TestCalculateFee(t *testing.T) {
	t.Parallel()

	// A sixteen byte fulfillment, which adds one base fee to the EscrowFinish cost.
	const sixteenByteFulfillment = "00000000000000000000000000000000"

	tests := []struct {
		name        string
		tx          transaction.FlatTransaction
		nSigners    uint64
		cushion     float64
		maxFeeXRP   string
		ledger      feeLedger
		expectedFee string
	}{
		{
			name:        "ordinary transaction",
			tx:          transaction.FlatTransaction{"TransactionType": transaction.PaymentTx},
			cushion:     1,
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			expectedFee: "10",
		},
		{
			name:        "ordinary transaction with two signers",
			tx:          transaction.FlatTransaction{"TransactionType": transaction.PaymentTx},
			nSigners:    2,
			cushion:     1,
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			expectedFee: "30",
		},
		{
			name: "single sponsor adds no surcharge before signing",
			tx: transaction.FlatTransaction{
				"TransactionType": transaction.PaymentTx,
				"Sponsor":         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59", "SponsorFlags": uint32(1),
			},
			cushion:     1,
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			expectedFee: "10",
		},
		{
			name: "multisigned sponsor adds one base fee per sponsor signer",
			tx: transaction.FlatTransaction{
				"TransactionType": transaction.PaymentTx,
				"Sponsor":         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59", "SponsorFlags": uint32(1),
			},
			nSigners:    3,
			cushion:     1,
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			expectedFee: "40",
		},
		{
			name: "account and sponsor multisigner counts sum together",
			tx: transaction.FlatTransaction{
				"TransactionType": transaction.PaymentTx,
				"Sponsor":         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59", "SponsorFlags": uint32(1),
			},
			nSigners:    2 + 3,
			cushion:     1,
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			expectedFee: "60",
		},
		{
			name: "multisigned sponsor on a fractional network fee rounds once",
			tx: transaction.FlatTransaction{
				"TransactionType": transaction.PaymentTx,
				"Sponsor":         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59", "SponsorFlags": uint32(1),
			},
			nSigners:    2,
			cushion:     1,
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1.24},
			expectedFee: "37",
		},
		{
			name: "maximum fee caps multisigned sponsor surcharge on ordinary transaction",
			tx: transaction.FlatTransaction{
				"TransactionType": transaction.PaymentTx,
				"Sponsor":         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59", "SponsorFlags": uint32(1),
			},
			nSigners:    3,
			cushion:     1,
			maxFeeXRP:   "0.000025",
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			expectedFee: "25",
		},
		{
			name: "AccountDelete adds multisigned sponsor fee above the maximum fee",
			tx: transaction.FlatTransaction{
				"TransactionType": transaction.AccountDeleteTx,
				"Sponsor":         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59", "SponsorFlags": uint32(1),
			},
			nSigners: 1 + 2,
			cushion:  1,
			ledger: feeLedger{
				baseFeeXRP: new(0.00001),
				loadFactor: 1,
				reserveInc: uint64Pointer(2000000),
			},
			expectedFee: "2000030",
		},
		{
			name: "Batch adds batch signers and multisigned outer sponsor signers",
			tx: transaction.FlatTransaction{
				"TransactionType": transaction.BatchTx,
				"Sponsor":         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59", "SponsorFlags": uint32(1),
				"RawTransactions": []map[string]any{
					{"RawTransaction": map[string]any{"TransactionType": transaction.PaymentTx}},
					{"RawTransaction": map[string]any{"TransactionType": transaction.PaymentTx}},
				},
			},
			nSigners:    1 + 2,
			cushion:     1,
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			expectedFee: "70",
		},
		{
			name: "Batch with co-signed inner reserve sponsor counts single BatchSigner signature",
			tx: transaction.FlatTransaction{
				"TransactionType": transaction.BatchTx,
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType":  transaction.CheckCreateTx,
							"Sponsor":          "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
							"SponsorFlags":     transactiontypes.SpfSponsorReserve,
							"SponsorSignature": map[string]any{"SigningPubKey": ""},
						},
					},
					{"RawTransaction": map[string]any{"TransactionType": transaction.PaymentTx}},
				},
			},
			nSigners:    1,
			cushion:     1,
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			expectedFee: "50",
		},
		{
			name: "Batch with multisigned inner reserve sponsor counts nested BatchSigner signatures",
			tx: transaction.FlatTransaction{
				"TransactionType": transaction.BatchTx,
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType":  transaction.CheckCreateTx,
							"Sponsor":          "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
							"SponsorFlags":     transactiontypes.SpfSponsorReserve,
							"SponsorSignature": map[string]any{"SigningPubKey": ""},
						},
					},
					{"RawTransaction": map[string]any{"TransactionType": transaction.PaymentTx}},
				},
			},
			nSigners:    2,
			cushion:     1,
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			expectedFee: "60",
		},
		{
			name:        "cushion scales the network fee",
			tx:          transaction.FlatTransaction{"TransactionType": transaction.PaymentTx},
			cushion:     1.2,
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			expectedFee: "12",
		},
		{
			name:        "maximum fee caps an ordinary transaction",
			tx:          transaction.FlatTransaction{"TransactionType": transaction.PaymentTx},
			nSigners:    2,
			cushion:     1,
			maxFeeXRP:   "0.000015",
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			expectedFee: "15",
		},
		{
			name:        "confidential MPT transaction",
			tx:          transaction.FlatTransaction{"TransactionType": transaction.ConfidentialMPTSendTx},
			cushion:     1,
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			expectedFee: "100",
		},
		{
			name:        "confidential MPT transaction with two signers",
			tx:          transaction.FlatTransaction{"TransactionType": transaction.ConfidentialMPTSendTx},
			nSigners:    2,
			cushion:     1,
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			expectedFee: "120",
		},
		{
			name:        "fractional network fee rounds once",
			tx:          transaction.FlatTransaction{"TransactionType": transaction.PaymentTx},
			cushion:     1,
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1.24},
			expectedFee: "12",
		},
		{
			name:        "signers do not amplify a rounded drop",
			tx:          transaction.FlatTransaction{"TransactionType": transaction.PaymentTx},
			nSigners:    2,
			cushion:     1,
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1.24},
			expectedFee: "37",
		},
		{
			name:        "confidential multiplier does not amplify a rounded drop",
			tx:          transaction.FlatTransaction{"TransactionType": transaction.ConfidentialMPTSendTx},
			cushion:     1,
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1.24},
			expectedFee: "124",
		},
		{
			name:        "confidential MPT transaction with signers on a fractional network fee",
			tx:          transaction.FlatTransaction{"TransactionType": transaction.ConfidentialMPTSendTx},
			nSigners:    2,
			cushion:     1,
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1.24},
			expectedFee: "149",
		},
		{
			name:        "EscrowFinish without a fulfillment",
			tx:          transaction.FlatTransaction{"TransactionType": transaction.EscrowFinishTx},
			cushion:     1,
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			expectedFee: "10",
		},
		{
			name: "EscrowFinish with an empty fulfillment",
			tx: transaction.FlatTransaction{
				"TransactionType": transaction.EscrowFinishTx,
				"Fulfillment":     "",
			},
			cushion:     1,
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			expectedFee: "330",
		},
		{
			name: "EscrowFinish scales with the fulfillment size",
			tx: transaction.FlatTransaction{
				"TransactionType": transaction.EscrowFinishTx,
				"Fulfillment":     sixteenByteFulfillment,
			},
			cushion:     1,
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			expectedFee: "340",
		},
		{
			name:    "AccountDelete charges the owner reserve above the maximum fee",
			tx:      transaction.FlatTransaction{"TransactionType": transaction.AccountDeleteTx},
			cushion: 1,
			ledger: feeLedger{
				baseFeeXRP: new(0.00001),
				loadFactor: 1,
				reserveInc: uint64Pointer(5000000),
			},
			expectedFee: "5000000",
		},
		{
			name:     "AccountDelete adds one base fee per signer",
			tx:       transaction.FlatTransaction{"TransactionType": transaction.AccountDeleteTx},
			nSigners: 1,
			cushion:  1,
			ledger: feeLedger{
				baseFeeXRP: new(0.00001),
				loadFactor: 1,
				reserveInc: uint64Pointer(2000000),
			},
			expectedFee: "2000010",
		},
		{
			name:    "AMMCreate charges the owner reserve",
			tx:      transaction.FlatTransaction{"TransactionType": transaction.AMMCreateTx},
			cushion: 1,
			ledger: feeLedger{
				baseFeeXRP: new(0.00001),
				loadFactor: 1,
				reserveInc: uint64Pointer(2000000),
			},
			expectedFee: "2000000",
		},
		{
			name: "LoanSet with an explicit counterparty",
			tx: transaction.FlatTransaction{
				"TransactionType": transaction.LoanSetTx,
				"Counterparty":    testCounterparty,
			},
			cushion: 1,
			ledger: feeLedger{
				baseFeeXRP:         new(0.00001),
				loadFactor:         1,
				accountSignerLists: signerLists(3),
			},
			expectedFee: "40",
		},
		{
			name: "LoanSet resolves the counterparty from the LoanBroker",
			tx: transaction.FlatTransaction{
				"TransactionType": transaction.LoanSetTx,
				"LoanBrokerID":    "ABC",
			},
			cushion: 1,
			ledger: feeLedger{
				baseFeeXRP:      new(0.00001),
				loadFactor:      1,
				loanBrokerOwner: testLoanBrokerOwner,
			},
			expectedFee: "20",
		},
		{
			name: "LoanSet adds one base fee per signer",
			tx: transaction.FlatTransaction{
				"TransactionType": transaction.LoanSetTx,
				"Counterparty":    testCounterparty,
			},
			nSigners: 2,
			cushion:  1,
			ledger: feeLedger{
				baseFeeXRP:         new(0.00001),
				loadFactor:         1,
				accountSignerLists: signerLists(3),
			},
			expectedFee: "60",
		},
		{
			name: "LoanSet saturates extreme nSigners instead of wrapping",
			tx: transaction.FlatTransaction{
				"TransactionType": transaction.LoanSetTx,
				"Counterparty":    testCounterparty,
			},
			nSigners: math.MaxUint64,
			cushion:  1,
			ledger: feeLedger{
				baseFeeXRP: new(0.00001),
				loadFactor: 1,
			},
			expectedFee: "2000000",
		},
		{
			name: "EscrowFinish saturates extreme nSigners instead of wrapping",
			tx: transaction.FlatTransaction{
				"TransactionType": transaction.EscrowFinishTx,
				"Fulfillment":     sixteenByteFulfillment,
			},
			nSigners: math.MaxUint64,
			cushion:  1,
			ledger: feeLedger{
				baseFeeXRP: new(0.00001),
				loadFactor: 1,
			},
			expectedFee: "2000000",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			settings := FeeSettings{
				Cushion:   test.cushion,
				MaxFeeXRP: cmp.Or(test.maxFeeXRP, defaultTestMaxFeeXRP),
			}

			fee, err := CalculateFee(
				context.Background(),
				test.ledger.requestFunc(t),
				&test.tx,
				test.nSigners,
				settings,
			)
			require.NoError(t, err)
			require.Equal(t, test.expectedFee, test.tx["Fee"])

			returnedFee, err := fee.WholeString()
			require.NoError(t, err)
			require.Equal(t, test.expectedFee, returnedFee)
		})
	}
}

// TestCalculateFeeBatch pins the Batch total, the zeroed inner fees that a
// Batch requires, stateless counting of present BatchSigners, and that inner
// Batch transactions issue no extra counterparty lookups.
func TestCalculateFeeBatch(t *testing.T) {
	t.Parallel()

	twoPayments := []map[string]any{
		{"RawTransaction": map[string]any{"TransactionType": transaction.PaymentTx}},
		{"RawTransaction": map[string]any{"TransactionType": transaction.PaymentTx}},
	}
	loanSetAndPayment := func(innerLoanSet map[string]any) []map[string]any {
		return []map[string]any{
			{"RawTransaction": innerLoanSet},
			{
				"RawTransaction": map[string]any{
					"TransactionType": transaction.PaymentTx,
					"Flags":           transactiontypes.TfInnerBatchTxn,
				},
			},
		}
	}
	singleBatchSigner := []map[string]any{
		{
			"BatchSigner": map[string]any{
				"Account":       testCounterparty,
				"SigningPubKey": "EDAA",
				"TxnSignature":  "BBCC",
			},
		},
	}

	tests := []struct {
		name            string
		rawTransactions []map[string]any
		batchSigners    any
		nSigners        uint64
		expectedFee     string
	}{
		{
			name: "confidential MPT and Payment",
			rawTransactions: []map[string]any{
				{"RawTransaction": map[string]any{"TransactionType": transaction.ConfidentialMPTSendTx}},
				{"RawTransaction": map[string]any{"TransactionType": transaction.PaymentTx}},
			},
			// Two base fees for the Batch itself, plus the 100 and 10 drop inner fees.
			expectedFee: "130",
		},
		{
			name: "inner LoanSet with explicit counterparty and Payment",
			rawTransactions: loanSetAndPayment(map[string]any{
				"TransactionType": transaction.LoanSetTx,
				"Counterparty":    testCounterparty,
				"LoanBrokerID":    "ABC",
				"Flags":           transactiontypes.TfInnerBatchTxn,
			}),
			// One outer BatchSigner for the LoanSet counterparty: two base fees for the Batch,
			// one for the outer BatchSigner, and one per inner transaction.
			nSigners:    1,
			expectedFee: "50",
		},
		{
			// With BatchV1_1, preflight requires Counterparty. This fee test rules out
			// account_info and ledger_entry lookups.
			name: "inner LoanSet with LoanBrokerID only and Payment",
			rawTransactions: loanSetAndPayment(map[string]any{
				"TransactionType": transaction.LoanSetTx,
				"LoanBrokerID":    "ABC",
				"Flags":           transactiontypes.TfInnerBatchTxn,
			}),
			nSigners:    1,
			expectedFee: "50",
		},
		{
			name: "inner LoanSet and Payment with signed BatchSigners and nSigners zero",
			rawTransactions: loanSetAndPayment(map[string]any{
				"TransactionType": transaction.LoanSetTx,
				"Counterparty":    testCounterparty,
				"LoanBrokerID":    "ABC",
				"Flags":           transactiontypes.TfInnerBatchTxn,
			}),
			batchSigners: singleBatchSigner,
			expectedFee:  "50",
		},
		{
			name:            "two Payments with signed BatchSigners and nSigners zero",
			rawTransactions: twoPayments,
			batchSigners:    singleBatchSigner,
			expectedFee:     "50",
		},
		{
			name:            "BatchSigner with nested multisign Signers",
			rawTransactions: twoPayments,
			batchSigners: []map[string]any{
				{
					"BatchSigner": map[string]any{
						"Account": testCounterparty,
						"Signers": []map[string]any{
							{"Signer": map[string]any{"Account": testCounterparty, "SigningPubKey": "EDAA", "TxnSignature": "BBCC"}},
							{"Signer": map[string]any{"Account": testLoanBrokerOwner, "SigningPubKey": "EDDD", "TxnSignature": "EEFF"}},
						},
					},
				},
			},
			// Two base fees for the Batch, two for the nested Signers, and one per inner Payment.
			expectedFee: "60",
		},
		{
			name:            "decoded []any BatchSigners with single and nested Signers",
			rawTransactions: twoPayments,
			batchSigners: []any{
				map[string]any{
					"BatchSigner": map[string]any{
						"Account":       testCounterparty,
						"SigningPubKey": "EDAA",
						"TxnSignature":  "BBCC",
					},
				},
				map[string]any{
					"BatchSigner": map[string]any{
						"Account": testLoanBrokerOwner,
						"Signers": []any{
							map[string]any{"Signer": map[string]any{"Account": testCounterparty, "SigningPubKey": "EDAA", "TxnSignature": "BBCC"}},
							map[string]any{"Signer": map[string]any{"Account": testLoanBrokerOwner, "SigningPubKey": "EDDD", "TxnSignature": "EEFF"}},
						},
					},
				},
			},
			// Two base fees for the Batch, one for the single BatchSigner, two for the nested Signers, and two for the inner Payments.
			expectedFee: "70",
		},
		{
			name:            "unsigned BatchSigner placeholders are ignored",
			rawTransactions: twoPayments,
			batchSigners: []map[string]any{
				{
					"BatchSigner": map[string]any{
						"Account":       testCounterparty,
						"SigningPubKey": "EDAA",
					},
				},
				{
					"BatchSigner": map[string]any{
						"Account":       testLoanBrokerOwner,
						"SigningPubKey": "EDDD",
						"TxnSignature":  "",
					},
				},
			},
			expectedFee: "40",
		},
		{
			name: "explicit nSigners does not double count present BatchSigners",
			rawTransactions: loanSetAndPayment(map[string]any{
				"TransactionType": transaction.LoanSetTx,
				"Counterparty":    testCounterparty,
				"LoanBrokerID":    "ABC",
				"Flags":           transactiontypes.TfInnerBatchTxn,
			}),
			batchSigners: singleBatchSigner,
			nSigners:     1,
			expectedFee:  "50",
		},
		{
			name:            "BatchSigner nested multisign Signers count unsigned simulation placeholders",
			rawTransactions: twoPayments,
			batchSigners: []map[string]any{
				{
					"BatchSigner": map[string]any{
						"Account": testCounterparty,
						"Signers": []map[string]any{
							{"Signer": map[string]any{"Account": testCounterparty, "SigningPubKey": "EDAA", "TxnSignature": "BBCC"}},
							{"Signer": map[string]any{"Account": testLoanBrokerOwner, "SigningPubKey": "EDDD", "TxnSignature": ""}},
						},
					},
				},
			},
			// Matches xrpld's Batch::calculateBaseFeeImpl, which counts nested Signers.size().
			expectedFee: "60",
		},
		{
			name:            "explicit nSigners takes precedence over present BatchSigners",
			rawTransactions: twoPayments,
			batchSigners:    singleBatchSigner,
			nSigners:        2,
			// Two base fees for the Batch, two for explicit nSigners (not one from BatchSigners and not three), plus two inner Payments.
			expectedFee: "60",
		},
		{
			name:            "Batch saturates extreme nSigners instead of wrapping",
			rawTransactions: twoPayments,
			nSigners:        math.MaxUint64,
			expectedFee:     "2000000",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			// Clone the inner transaction maps so parallel subtests that share
			// fixture slices do not race when batchFees writes innerTx["Fee"].
			rawTxs := CloneTransaction(map[string]any{"RawTransactions": test.rawTransactions})["RawTransactions"].([]map[string]any)
			tx := transaction.FlatTransaction{
				"TransactionType": transaction.BatchTx,
				"RawTransactions": rawTxs,
			}
			if test.batchSigners != nil {
				tx["BatchSigners"] = test.batchSigners
			}
			// Only server_info is permitted; any counterparty account_info or ledger_entry query fails the test.
			request := func(_ context.Context, req Request, result any) error {
				if _, ok := req.(*server.InfoRequest); !ok {
					t.Fatalf("unexpected request %T", req)
				}
				response, ok := result.(*server.InfoResponse)
				require.True(t, ok)
				response.Info.ValidatedLedger.BaseFeeXRP = new(0.00001)
				response.Info.LoadFactor = 1
				return nil
			}
			settings := FeeSettings{Cushion: 1, MaxFeeXRP: defaultTestMaxFeeXRP}

			fee, err := CalculateFee(context.Background(), request, &tx, test.nSigners, settings)
			require.NoError(t, err)
			require.Equal(t, test.expectedFee, tx["Fee"])

			returnedFee, err := fee.WholeString()
			require.NoError(t, err)
			require.Equal(t, test.expectedFee, returnedFee)

			for _, rawTx := range rawTxs {
				innerTx, ok := rawTx["RawTransaction"].(map[string]any)
				require.True(t, ok)
				require.NotContains(t, innerTx, "Fee", "CalculateFee must not mutate inner Fee fields")
			}
		})
	}
}

// TestCalculateFeeBatchSumsInnerFeesExactly pins that the Batch total sums the
// exact inner fees and rounds once. Rounding every inner fee first discards its
// fractional drop, which the inner count then multiplies into a shortfall.
func TestCalculateFeeBatchSumsInnerFeesExactly(t *testing.T) {
	t.Parallel()

	rawTransactions := make([]map[string]any, 0, 8)
	for range 8 {
		rawTransactions = append(rawTransactions, map[string]any{
			"RawTransaction": map[string]any{"TransactionType": transaction.PaymentTx},
		})
	}
	tx := transaction.FlatTransaction{
		"TransactionType": transaction.BatchTx,
		"RawTransactions": rawTransactions,
	}
	// A ten drop base fee under this load factor is 10.4 drops per base fee.
	data := feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1.04}
	settings := FeeSettings{Cushion: 1, MaxFeeXRP: defaultTestMaxFeeXRP}

	_, err := CalculateFee(context.Background(), data.requestFunc(t), &tx, 0, settings)
	require.NoError(t, err)
	// Ten base fees: two for the Batch itself and one per inner transaction.
	require.Equal(t, "104", tx["Fee"])
}

func TestCalculateFeeRejectsIncompleteData(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		tx          transaction.FlatTransaction
		maxFeeXRP   string
		ledger      feeLedger
		expectedErr error
	}{
		{
			name:        "invalid maximum fee",
			tx:          transaction.FlatTransaction{"TransactionType": transaction.PaymentTx},
			maxFeeXRP:   "invalid",
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			expectedErr: ErrInvalidFeeValue,
		},
		{
			name:        "absent base fee",
			tx:          transaction.FlatTransaction{"TransactionType": transaction.PaymentTx},
			ledger:      feeLedger{loadFactor: 1},
			expectedErr: ErrCouldNotGetBaseFeeXrp,
		},
		{
			name:        "absent owner reserve",
			tx:          transaction.FlatTransaction{"TransactionType": transaction.AccountDeleteTx},
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			expectedErr: ErrCouldNotFetchOwnerReserve,
		},
		{
			name:        "LoanSet without a counterparty or a LoanBroker",
			tx:          transaction.FlatTransaction{"TransactionType": transaction.LoanSetTx},
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			expectedErr: ErrLoanBrokerIDRequired,
		},
		{
			name: "LoanSet with a LoanBroker that has no owner",
			tx: transaction.FlatTransaction{
				"TransactionType": transaction.LoanSetTx,
				"LoanBrokerID":    "ABC",
			},
			ledger:      feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			expectedErr: ErrCouldNotFetchLoanBrokerOwner,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			settings := FeeSettings{
				Cushion:   1,
				MaxFeeXRP: cmp.Or(test.maxFeeXRP, defaultTestMaxFeeXRP),
			}

			_, err := CalculateFee(context.Background(), test.ledger.requestFunc(t), &test.tx, 0, settings)
			require.ErrorIs(t, err, test.expectedErr)
		})
	}
}

func TestCalculateFeePropagatesRequestFailures(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		tx     transaction.FlatTransaction
		ledger feeLedger
		failOn string
	}{
		{
			name:   "server_info",
			tx:     transaction.FlatTransaction{"TransactionType": transaction.PaymentTx},
			ledger: feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			failOn: "server_info",
		},
		{
			name:   "server_state",
			tx:     transaction.FlatTransaction{"TransactionType": transaction.AccountDeleteTx},
			ledger: feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			failOn: "server_state",
		},
		{
			name: "ledger_entry",
			tx: transaction.FlatTransaction{
				"TransactionType": transaction.LoanSetTx,
				"LoanBrokerID":    "ABC",
			},
			ledger: feeLedger{
				baseFeeXRP:      new(0.00001),
				loadFactor:      1,
				loanBrokerOwner: testLoanBrokerOwner,
			},
			failOn: "ledger_entry",
		},
		{
			name: "account_info",
			tx: transaction.FlatTransaction{
				"TransactionType": transaction.LoanSetTx,
				"Counterparty":    testCounterparty,
			},
			ledger: feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1},
			failOn: "account_info",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			settings := FeeSettings{Cushion: 1, MaxFeeXRP: defaultTestMaxFeeXRP}
			request := test.ledger.failingRequestFunc(t, test.failOn)

			_, err := CalculateFee(context.Background(), request, &test.tx, 0, settings)
			require.ErrorIs(t, err, errRequest)
		})
	}
}

func TestNetworkFeeDropsFor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		baseFeeXRP    *float64
		loadFactor    float64
		cushion       float64
		maxFeeXRP     string
		expectedDrops string
		expectedErr   error
	}{
		{name: "absent base fee", loadFactor: 1, cushion: 1, expectedErr: ErrCouldNotGetBaseFeeXrp},
		{name: "explicit zero base fee", baseFeeXRP: float64Pointer(0), loadFactor: 1, cushion: 1, expectedDrops: "0"},
		{name: "default base fee", baseFeeXRP: new(0.00001), loadFactor: 1, cushion: 1, expectedDrops: "10"},
		{name: "load factor scales the base fee", baseFeeXRP: new(0.00001), loadFactor: 2, cushion: 1, expectedDrops: "20"},
		{name: "cushion scales the base fee", baseFeeXRP: new(0.00001), loadFactor: 1, cushion: 1.2, expectedDrops: "12"},
		{name: "maximum fee caps the network fee", baseFeeXRP: float64Pointer(1), loadFactor: 1000, cushion: 1, maxFeeXRP: "0.123456", expectedDrops: "123456"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			data := feeLedger{baseFeeXRP: test.baseFeeXRP, loadFactor: test.loadFactor}
			maxFee, err := ParseFeeXRP(cmp.Or(test.maxFeeXRP, defaultTestMaxFeeXRP))
			require.NoError(t, err)

			actual, err := networkFeeDropsFor(context.Background(), data.requestFunc(t), test.cushion, maxFee)
			if test.expectedErr != nil {
				require.ErrorIs(t, err, test.expectedErr)
				return
			}
			require.NoError(t, err)
			actualDrops, err := actual.WholeString()
			require.NoError(t, err)
			require.Equal(t, test.expectedDrops, actualDrops)
		})
	}
}

// TestNetworkFeeDropsForKeepsFractionalDrops pins the contract callers rely on:
// the query returns the exact network fee, so the base-fee factor multiplies an
// unrounded value.
func TestNetworkFeeDropsForKeepsFractionalDrops(t *testing.T) {
	t.Parallel()

	data := feeLedger{baseFeeXRP: new(0.00001), loadFactor: 1.24}
	maxFee, err := ParseFeeXRP(defaultTestMaxFeeXRP)
	require.NoError(t, err)

	netFee, err := networkFeeDropsFor(context.Background(), data.requestFunc(t), 1, maxFee)
	require.NoError(t, err)
	require.False(t, netFee.IsWhole())

	// Ten drops under a load factor of 1.24 is 12.4 drops.
	tenthDrops, err := netFee.Mul(10).WholeString()
	require.NoError(t, err)
	require.Equal(t, "124", tenthDrops)
}

func TestConfidentialFeeFactor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		txType   transaction.TxType
		expected uint64
	}{
		{name: "Clawback", txType: transaction.ConfidentialMPTClawbackTx, expected: 10},
		{name: "Convert", txType: transaction.ConfidentialMPTConvertTx, expected: 10},
		{name: "ConvertBack", txType: transaction.ConfidentialMPTConvertBackTx, expected: 10},
		{name: "MergeInbox", txType: transaction.ConfidentialMPTMergeInboxTx, expected: 10},
		{name: "Send", txType: transaction.ConfidentialMPTSendTx, expected: 10},
		{name: "ordinary transaction", txType: transaction.PaymentTx, expected: 1},
		{name: "special variable-fee transaction", txType: transaction.BatchTx, expected: 1},
		{name: "pseudo-transaction", txType: transaction.EnableAmendmentTx, expected: 1},
		{name: "unknown transaction", txType: transaction.TxType("FutureTransaction"), expected: 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, test.expected, confidentialFeeFactor(test.txType))
		})
	}
}

func TestOwnerReserveFee(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		reserveInc  *uint64
		expected    uint64
		expectedErr error
	}{
		{name: "absent reserve", expectedErr: ErrCouldNotFetchOwnerReserve},
		{name: "explicit zero reserve", reserveInc: uint64Pointer(0), expected: 0},
		{name: "positive reserve", reserveInc: uint64Pointer(2000000), expected: 2000000},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			data := feeLedger{reserveInc: test.reserveInc}

			actual, err := ownerReserveFee(context.Background(), data.requestFunc(t))
			if test.expectedErr != nil {
				require.ErrorIs(t, err, test.expectedErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.expected, actual)
		})
	}
}

func TestCounterPartySignersCount(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		tx              transaction.FlatTransaction
		ledger          feeLedger
		expectedCount   uint64
		expectedAccount transactiontypes.Address
	}{
		{
			name:            "explicit counterparty with a signer list",
			tx:              transaction.FlatTransaction{"Counterparty": testCounterparty},
			ledger:          feeLedger{accountSignerLists: signerLists(3)},
			expectedCount:   3,
			expectedAccount: testCounterparty,
		},
		{
			name:            "explicit counterparty without a signer list",
			tx:              transaction.FlatTransaction{"Counterparty": testCounterparty},
			expectedCount:   1,
			expectedAccount: testCounterparty,
		},
		{
			name:            "explicit counterparty with an empty signer list",
			tx:              transaction.FlatTransaction{"Counterparty": testCounterparty},
			ledger:          feeLedger{accountSignerLists: signerLists(0)},
			expectedCount:   0,
			expectedAccount: testCounterparty,
		},
		{
			name: "counterparty resolved from the LoanBroker",
			tx:   transaction.FlatTransaction{"LoanBrokerID": "ABC"},
			ledger: feeLedger{
				loanBrokerOwner:    testLoanBrokerOwner,
				accountSignerLists: signerLists(2),
			},
			expectedCount:   2,
			expectedAccount: testLoanBrokerOwner,
		},
		{
			name: "LoanBroker owner without a signer list",
			tx:   transaction.FlatTransaction{"LoanBrokerID": "ABC"},
			ledger: feeLedger{
				loanBrokerOwner: testLoanBrokerOwner,
			},
			expectedCount:   1,
			expectedAccount: testLoanBrokerOwner,
		},
		{
			name: "explicit counterparty takes precedence over the LoanBroker",
			tx: transaction.FlatTransaction{
				"Counterparty": testCounterparty,
				"LoanBrokerID": "ABC",
			},
			ledger:          feeLedger{loanBrokerOwner: testLoanBrokerOwner},
			expectedCount:   1,
			expectedAccount: testCounterparty,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			actual, err := counterPartySignersCount(context.Background(), test.ledger.requestFunc(t), test.tx)
			require.NoError(t, err)
			require.Equal(t, test.expectedCount, actual)
			require.Equal(t, test.expectedAccount, test.ledger.signerListAccount)
		})
	}
}

func TestCounterPartySignersCountRejectsMissingBrokerData(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		tx          transaction.FlatTransaction
		ledger      feeLedger
		expectedErr error
	}{
		{
			name:        "no counterparty and no LoanBrokerID",
			tx:          transaction.FlatTransaction{},
			expectedErr: ErrLoanBrokerIDRequired,
		},
		{
			name:        "empty counterparty and empty LoanBrokerID",
			tx:          transaction.FlatTransaction{"Counterparty": "", "LoanBrokerID": ""},
			expectedErr: ErrLoanBrokerIDRequired,
		},
		{
			name:        "LoanBrokerID is not a string",
			tx:          transaction.FlatTransaction{"LoanBrokerID": 1},
			expectedErr: ErrLoanBrokerIDRequired,
		},
		{
			name:        "LoanBroker without an owner",
			tx:          transaction.FlatTransaction{"LoanBrokerID": "ABC"},
			expectedErr: ErrCouldNotFetchLoanBrokerOwner,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, err := counterPartySignersCount(context.Background(), test.ledger.requestFunc(t), test.tx)
			require.ErrorIs(t, err, test.expectedErr)
		})
	}
}

func TestBatchFeesRejectsMalformedBatch(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		tx          transaction.FlatTransaction
		expectedErr error
	}{
		{
			name:        "missing RawTransactions",
			tx:          transaction.FlatTransaction{},
			expectedErr: ErrRawTransactionsFieldMissing,
		},
		{
			name:        "missing RawTransaction wrapper",
			tx:          transaction.FlatTransaction{"RawTransactions": []map[string]any{{}}},
			expectedErr: ErrRawTransactionFieldMissing,
		},
		{
			name:        "typed-nil inner RawTransaction",
			tx:          transaction.FlatTransaction{"RawTransactions": []map[string]any{{"RawTransaction": map[string]any(nil)}}},
			expectedErr: ErrRawTransactionFieldMissing,
		},
		{
			name: "nested Batch in JSON []any shape",
			tx: transaction.FlatTransaction{
				"RawTransactions": []any{
					map[string]any{
						"RawTransaction": map[string]any{
							"TransactionType": 71,
						},
					},
				},
			},
			expectedErr: transactiontypes.ErrBatchNestedTransaction,
		},
		{
			name: "nested Batch",
			tx: transaction.FlatTransaction{
				"RawTransactions": []map[string]any{{
					"RawTransaction": map[string]any{
						"TransactionType": transaction.BatchTx,
					},
				}},
			},
			expectedErr: transactiontypes.ErrBatchNestedTransaction,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			// Every case fails before issuing a request, so neither the
			// transport nor the fee values are reached.
			request := func(context.Context, Request, any) error {
				t.Fatal("unexpected request")
				return nil
			}
			_, err := batchFees(context.Background(), request, &test.tx, currency.Drops{}, currency.Drops{})
			require.ErrorIs(t, err, test.expectedErr)
		})
	}
}
