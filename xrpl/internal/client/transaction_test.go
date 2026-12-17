package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestRejectPseudoTransaction(t *testing.T) {
	validInner := map[string]any{"RawTransaction": map[string]any{"TransactionType": "Payment", "Flags": uint32(types.TfInnerBatchTxn), "SigningPubKey": ""}}

	tests := []struct {
		name       string
		tx         map[string]any
		wantErr    error
		wantErrSub string
	}{
		{name: "EnableAmendment string", tx: map[string]any{"TransactionType": "EnableAmendment"}, wantErr: ErrPseudoTransactionNotSubmittable},
		{name: "SetFee string", tx: map[string]any{"TransactionType": "SetFee"}, wantErr: ErrPseudoTransactionNotSubmittable},
		{name: "UNLModify string", tx: map[string]any{"TransactionType": "UNLModify"}, wantErr: ErrPseudoTransactionNotSubmittable},
		{name: "EnableAmendment TxType", tx: map[string]any{"TransactionType": transaction.EnableAmendmentTx}, wantErr: ErrPseudoTransactionNotSubmittable},
		{name: "EnableAmendment numeric int 100", tx: map[string]any{"TransactionType": 100}, wantErr: ErrPseudoTransactionNotSubmittable},
		{name: "SetFee numeric uint16 101", tx: map[string]any{"TransactionType": uint16(101)}, wantErr: ErrPseudoTransactionNotSubmittable},
		{name: "UNLModify numeric float64 102", tx: map[string]any{"TransactionType": float64(102)}, wantErr: ErrPseudoTransactionNotSubmittable},
		{name: "EnableAmendment numeric json.Number 100", tx: map[string]any{"TransactionType": json.Number("100")}, wantErr: ErrPseudoTransactionNotSubmittable},
		{name: "Batch with pseudo-tx inner by name", tx: map[string]any{"TransactionType": "Batch", "RawTransactions": []map[string]any{{"RawTransaction": map[string]any{"TransactionType": "SetFee"}}, validInner}}, wantErr: ErrPseudoTransactionNotSubmittable, wantErrSub: "RawTransactions[0]"},
		{name: "Batch with pseudo-tx inner by numeric code", tx: map[string]any{"TransactionType": 71, "RawTransactions": []any{map[string]any{"RawTransaction": map[string]any{"TransactionType": uint16(102)}}, validInner}}, wantErr: ErrPseudoTransactionNotSubmittable, wantErrSub: "RawTransactions[0]"},
		{name: "Batch pseudo-tx before malformed wrapper still rejects pseudo-tx", tx: map[string]any{"TransactionType": "Batch", "RawTransactions": []map[string]any{{"RawTransaction": map[string]any{"TransactionType": "SetFee"}}, {"RawTransaction": nil}}}, wantErr: ErrPseudoTransactionNotSubmittable, wantErrSub: "RawTransactions[0]"},
		{name: "Batch malformed wrapper before pseudo-tx rejects wrapper shape locally", tx: map[string]any{"TransactionType": "Batch", "RawTransactions": []map[string]any{{"RawTransaction": nil}, {"RawTransaction": map[string]any{"TransactionType": "SetFee"}}}}, wantErr: ErrRawTransactionFieldIsNotAnObject, wantErrSub: "RawTransactions[0]"},
		{name: "Batch non-array RawTransactions rejected locally", tx: map[string]any{"TransactionType": "Batch", "RawTransactions": "not-an-array"}, wantErr: ErrRawTransactionsFieldIsNotAnArray},
		{name: "Payment allowed", tx: map[string]any{"TransactionType": "Payment"}},
		{name: "Payment numeric 0 allowed", tx: map[string]any{"TransactionType": 0}},
		{name: "missing TransactionType allowed", tx: map[string]any{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := RejectPseudoTransaction(tt.tx)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				if tt.wantErrSub != "" {
					require.Contains(t, err.Error(), tt.wantErrSub)
				}
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestInitiator(t *testing.T) {
	const (
		account  = "rJy554HmWFFJQGnRfZuoo8nV97XSMq77h7"
		delegate = "rPMh7Pi9ct699iZUTWaytJUoHcJ7cgyziK"
	)

	tests := []struct {
		name        string
		tx          map[string]any
		wantField   string
		wantAddress string
		wantErr     error
	}{
		{name: "Account without Delegate", tx: map[string]any{"Account": account}, wantField: "Account", wantAddress: account},
		{name: "nil Delegate is absent", tx: map[string]any{"Account": account, "Delegate": nil}, wantField: "Account", wantAddress: account},
		{name: "Delegate takes precedence", tx: map[string]any{"Account": account, "Delegate": delegate}, wantField: "Delegate", wantAddress: delegate},
		{name: "missing Account with Delegate", tx: map[string]any{"Delegate": delegate}, wantErr: transaction.ErrInvalidAccount},
		{name: "empty Account", tx: map[string]any{"Account": ""}, wantErr: transaction.ErrInvalidAccount},
		{name: "non-string Delegate", tx: map[string]any{"Account": account, "Delegate": 7}, wantErr: transaction.ErrInvalidDelegate},
		{name: "empty Delegate", tx: map[string]any{"Account": account, "Delegate": ""}, wantErr: transaction.ErrInvalidDelegate},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			field, address, err := Initiator(tt.tx)
			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.wantField, field)
			require.Equal(t, tt.wantAddress, address)
		})
	}
}

func TestInspectSignedTransaction(t *testing.T) {
	const (
		account   = "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"
		publicKey = "ED5F5AC8B98974A3CA843326D9B88CEBD0560177B973EE0B149F782CFAA06DC66A"
		signature = "AABBCC"
	)
	validSigner := map[string]any{"Signer": map[string]any{
		"Account": account, "SigningPubKey": publicKey, "TxnSignature": signature,
	}}

	tests := []struct {
		name       string
		tx         map[string]any
		allowInner bool
		form       SignedTransactionForm
		wantErr    bool
	}{
		{name: "unsigned", tx: map[string]any{}, form: UnsignedTransaction},
		{name: "single", tx: map[string]any{"SigningPubKey": publicKey, "TxnSignature": signature}, form: SingleSignedTransaction},
		{name: "multisign", tx: map[string]any{"SigningPubKey": "", "Signers": []any{validSigner}}, form: MultiSignedTransaction},
		{name: "multisign missing top-level key", tx: map[string]any{"Signers": []map[string]any{validSigner}}, wantErr: true},
		{name: "multisign nonempty top-level key", tx: map[string]any{"SigningPubKey": publicKey, "Signers": []any{validSigner}}, wantErr: true},
		{name: "multisign wrong top-level key type", tx: map[string]any{"SigningPubKey": 42, "Signers": []any{validSigner}}, wantErr: true},
		{name: "partial single", tx: map[string]any{"SigningPubKey": publicKey}, wantErr: true},
		{name: "empty single public key", tx: map[string]any{"SigningPubKey": "", "TxnSignature": signature}, wantErr: true},
		{name: "empty single signature", tx: map[string]any{"SigningPubKey": publicKey, "TxnSignature": ""}, wantErr: true},
		{name: "wrong single public key type", tx: map[string]any{"SigningPubKey": 42, "TxnSignature": signature}, wantErr: true},
		{name: "wrong single signature type", tx: map[string]any{"SigningPubKey": publicKey, "TxnSignature": 42}, wantErr: true},
		{name: "mixed forms", tx: map[string]any{"SigningPubKey": publicKey, "TxnSignature": signature, "Signers": []any{validSigner}}, wantErr: true},
		{name: "empty signers", tx: map[string]any{"SigningPubKey": "", "Signers": []any{}}, wantErr: true},
		{name: "malformed signers type", tx: map[string]any{"SigningPubKey": "", "Signers": "invalid"}, wantErr: true},
		{name: "malformed signer wrapper", tx: map[string]any{"SigningPubKey": "", "Signers": []any{42}}, wantErr: true},
		{name: "malformed signer data", tx: map[string]any{"SigningPubKey": "", "Signers": []any{map[string]any{"Signer": 42}}}, wantErr: true},
		{name: "signer empty account", tx: map[string]any{"SigningPubKey": "", "Signers": []any{map[string]any{"Signer": map[string]any{"Account": "", "SigningPubKey": publicKey, "TxnSignature": signature}}}}, wantErr: true},
		{name: "signer wrong account type", tx: map[string]any{"SigningPubKey": "", "Signers": []any{map[string]any{"Signer": map[string]any{"Account": 42, "SigningPubKey": publicKey, "TxnSignature": signature}}}}, wantErr: true},
		{name: "signer empty public key", tx: map[string]any{"SigningPubKey": "", "Signers": []any{map[string]any{"Signer": map[string]any{"Account": account, "SigningPubKey": "", "TxnSignature": signature}}}}, wantErr: true},
		{name: "signer wrong public key type", tx: map[string]any{"SigningPubKey": "", "Signers": []any{map[string]any{"Signer": map[string]any{"Account": account, "SigningPubKey": 42, "TxnSignature": signature}}}}, wantErr: true},
		{name: "signer empty signature", tx: map[string]any{"SigningPubKey": "", "Signers": []any{map[string]any{"Signer": map[string]any{"Account": account, "SigningPubKey": publicKey, "TxnSignature": ""}}}}, wantErr: true},
		{name: "signer wrong signature type", tx: map[string]any{"SigningPubKey": "", "Signers": []any{map[string]any{"Signer": map[string]any{"Account": account, "SigningPubKey": publicKey, "TxnSignature": 42}}}}, wantErr: true},
		{name: "signer wrapper unexpected field", tx: map[string]any{"SigningPubKey": "", "Signers": []any{map[string]any{"Signer": map[string]any{"Account": account, "SigningPubKey": publicKey, "TxnSignature": signature}, "Sequence": uint32(12)}}}, wantErr: true},
		{name: "signer unexpected encodable field", tx: map[string]any{"SigningPubKey": "", "Signers": []any{map[string]any{"Signer": map[string]any{"Account": account, "SigningPubKey": publicKey, "TxnSignature": signature, "Sequence": uint32(12)}}}}, wantErr: true},
		{name: "inner Batch", tx: map[string]any{"Flags": uint32(types.TfInnerBatchTxn), "SigningPubKey": ""}, allowInner: true, form: InnerBatchTransaction},
		{name: "inner Batch with LastLedgerSequence", tx: map[string]any{"Flags": uint32(types.TfInnerBatchTxn), "SigningPubKey": "", "LastLedgerSequence": uint32(1000)}, allowInner: true, form: InnerBatchTransaction},
		{name: "inner Batch missing key", tx: map[string]any{"Flags": uint32(types.TfInnerBatchTxn)}, allowInner: true, wantErr: true},
		{name: "inner Batch directly submitted", tx: map[string]any{"Flags": uint32(types.TfInnerBatchTxn), "SigningPubKey": ""}, wantErr: true},
		{name: "signed inner Batch", tx: map[string]any{"Flags": uint32(types.TfInnerBatchTxn), "SigningPubKey": publicKey, "TxnSignature": signature}, allowInner: true, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			signingType, err := InspectSignedTransaction(tt.tx, tt.allowInner)
			if tt.wantErr {
				require.ErrorIs(t, err, ErrInvalidSignedTransaction)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.form, signingType)
		})
	}
}

func TestInspectSignedBatchInners(t *testing.T) {
	type namedTransactionType string

	const (
		publicKey = "ED5F5AC8B98974A3CA843326D9B88CEBD0560177B973EE0B149F782CFAA06DC66A"
		signature = "AABBCC"
	)
	validInner := map[string]any{"RawTransaction": map[string]any{"Flags": uint32(types.TfInnerBatchTxn), "SigningPubKey": ""}}

	tests := []struct {
		name    string
		tx      map[string]any
		wantErr error
	}{
		{name: "non-Batch is ignored", tx: map[string]any{"TransactionType": "Payment", "SigningPubKey": publicKey}},
		{name: "valid inner form with named type", tx: map[string]any{"TransactionType": namedTransactionType("Batch"), "RawTransactions": []any{validInner, validInner}}},
		{name: "valid inner form with numeric Batch code", tx: map[string]any{"TransactionType": 71, "RawTransactions": []any{validInner, validInner}}},
		{name: "numeric Batch code rejects signed inner", tx: map[string]any{"TransactionType": 71, "RawTransactions": []any{map[string]any{"RawTransaction": map[string]any{"Flags": uint32(types.TfInnerBatchTxn), "SigningPubKey": "", "TxnSignature": signature}}, validInner}}, wantErr: ErrInvalidSignedTransaction},
		{name: "flattened inner slice", tx: map[string]any{"TransactionType": "Batch", "RawTransactions": []map[string]any{validInner, validInner}}},
		{name: "inner with LastLedgerSequence", tx: map[string]any{"TransactionType": "Batch", "RawTransactions": []any{map[string]any{"RawTransaction": map[string]any{"Flags": uint32(types.TfInnerBatchTxn), "SigningPubKey": "", "LastLedgerSequence": uint32(1000)}}, validInner}}},
		{name: "inner carries a signature", tx: map[string]any{"TransactionType": "Batch", "RawTransactions": []any{map[string]any{"RawTransaction": map[string]any{"Flags": uint32(types.TfInnerBatchTxn), "SigningPubKey": "", "TxnSignature": signature}}, validInner}}, wantErr: ErrInvalidSignedTransaction},
		{name: "inner with empty CounterpartySignature object is allowed", tx: map[string]any{"TransactionType": "Batch", "RawTransactions": []any{map[string]any{"RawTransaction": map[string]any{"Flags": uint32(types.TfInnerBatchTxn), "SigningPubKey": "", "CounterpartySignature": map[string]any{}}}, validInner}}},
		{name: "inner with empty CounterpartySignature SigningPubKey is allowed", tx: map[string]any{"TransactionType": "Batch", "RawTransactions": []any{map[string]any{"RawTransaction": map[string]any{"Flags": uint32(types.TfInnerBatchTxn), "SigningPubKey": "", "CounterpartySignature": map[string]any{"SigningPubKey": ""}}}, validInner}}},
		{name: "inner with populated CounterpartySignature rejected", tx: map[string]any{"TransactionType": "Batch", "RawTransactions": []any{map[string]any{"RawTransaction": map[string]any{"Flags": uint32(types.TfInnerBatchTxn), "SigningPubKey": "", "CounterpartySignature": map[string]any{"SigningPubKey": publicKey, "TxnSignature": signature}}}, validInner}}, wantErr: ErrInvalidSignedTransaction},
		{name: "inner with empty CounterpartySignature TxnSignature rejected", tx: map[string]any{"TransactionType": "Batch", "RawTransactions": []any{map[string]any{"RawTransaction": map[string]any{"Flags": uint32(types.TfInnerBatchTxn), "SigningPubKey": "", "CounterpartySignature": map[string]any{"TxnSignature": ""}}}, validInner}}, wantErr: ErrInvalidSignedTransaction},
		{name: "inner with empty CounterpartySignature Signers rejected", tx: map[string]any{"TransactionType": "Batch", "RawTransactions": []any{map[string]any{"RawTransaction": map[string]any{"Flags": uint32(types.TfInnerBatchTxn), "SigningPubKey": "", "CounterpartySignature": map[string]any{"Signers": []any{}}}}, validInner}}, wantErr: ErrInvalidSignedTransaction},
		{name: "inner with SponsorSignature TxnSignature rejected", tx: map[string]any{"TransactionType": "Batch", "RawTransactions": []any{map[string]any{"RawTransaction": map[string]any{"Flags": uint32(types.TfInnerBatchTxn), "SigningPubKey": "", "SponsorSignature": map[string]any{"TxnSignature": ""}}}, validInner}}, wantErr: ErrInvalidSignedTransaction},
		{name: "nested Batch by name", tx: map[string]any{"TransactionType": "Batch", "RawTransactions": []any{map[string]any{"RawTransaction": map[string]any{"TransactionType": "Batch", "Flags": uint32(types.TfInnerBatchTxn), "SigningPubKey": ""}}, validInner}}, wantErr: types.ErrBatchNestedTransaction},
		{name: "nested Batch by numeric code", tx: map[string]any{"TransactionType": 71, "RawTransactions": []any{map[string]any{"RawTransaction": map[string]any{"TransactionType": 71, "Flags": uint32(types.TfInnerBatchTxn), "SigningPubKey": ""}}, validInner}}, wantErr: types.ErrBatchNestedTransaction},
		{name: "inner missing inner-batch flag", tx: map[string]any{"TransactionType": "Batch", "RawTransactions": []any{map[string]any{"RawTransaction": map[string]any{"SigningPubKey": ""}}, validInner}}, wantErr: ErrInvalidSignedTransaction},
		{name: "malformed RawTransactions", tx: map[string]any{"TransactionType": "Batch", "RawTransactions": "invalid"}, wantErr: ErrRawTransactionsFieldIsNotAnArray},
		{name: "malformed inner wrapper", tx: map[string]any{"TransactionType": "Batch", "RawTransactions": []any{42}}, wantErr: ErrRawTransactionFieldIsNotAnObject},
		{name: "typed-nil inner wrapper", tx: map[string]any{"TransactionType": "Batch", "RawTransactions": []any{map[string]any(nil), validInner}}, wantErr: ErrRawTransactionFieldIsNotAnObject},
		{name: "typed-nil inner transaction", tx: map[string]any{"TransactionType": "Batch", "RawTransactions": []any{map[string]any{"RawTransaction": map[string]any(nil)}, validInner}}, wantErr: ErrRawTransactionFieldIsNotAnObject},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := InspectSignedBatchInners(tt.tx)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestValidateSubmissionRejectsInnerPseudoTransaction(t *testing.T) {
	const (
		publicKey = "ED5F5AC8B98974A3CA843326D9B88CEBD0560177B973EE0B149F782CFAA06DC66A"
		signature = "AABBCC"
	)
	validInner := map[string]any{"RawTransaction": map[string]any{"Flags": uint32(types.TfInnerBatchTxn), "SigningPubKey": ""}}

	tests := []struct {
		name      string
		innerType any
	}{
		{name: "by name", innerType: "EnableAmendment"},
		{name: "by numeric code", innerType: uint16(101)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx := map[string]any{
				"TransactionType": "Batch",
				"SigningPubKey":   publicKey,
				"TxnSignature":    signature,
				"RawTransactions": []any{
					map[string]any{"RawTransaction": map[string]any{
						"TransactionType": tt.innerType,
						"Flags":           uint32(types.TfInnerBatchTxn),
						"SigningPubKey":   "",
					}},
					validInner,
				},
			}
			_, err := ValidateSubmission(tx, SubmitSigned)
			require.ErrorIs(t, err, ErrPseudoTransactionNotSubmittable)
		})
	}
}

func TestInspectSignedBatchInnersCount(t *testing.T) {
	validInner := map[string]any{"RawTransaction": map[string]any{
		"Flags":         uint32(types.TfInnerBatchTxn),
		"SigningPubKey": "",
	}}

	for _, count := range []int{0, 1, 2, 8, 9} {
		t.Run(fmt.Sprintf("count %d", count), func(t *testing.T) {
			rawTransactions := make([]any, count)
			for i := range rawTransactions {
				rawTransactions[i] = validInner
			}
			err := InspectSignedBatchInners(map[string]any{
				"TransactionType": "Batch",
				"RawTransactions": rawTransactions,
			})
			if count == 2 || count == 8 {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, ErrBatchRawTransactionsCount)
		})
	}
}

func TestInspectLoanSetCounterpartySignature(t *testing.T) {
	type namedTransactionType string

	const (
		account   = "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"
		publicKey = "ED5F5AC8B98974A3CA843326D9B88CEBD0560177B973EE0B149F782CFAA06DC66A"
		signature = "AABBCC"
	)
	validSigner := map[string]any{"Signer": map[string]any{
		"Account": account, "SigningPubKey": publicKey, "TxnSignature": signature,
	}}

	tests := []struct {
		name           string
		tx             map[string]any
		wantErr        error
		wantSignedForm bool
	}{
		{name: "non-LoanSet is ignored", tx: map[string]any{"TransactionType": "Payment"}},
		{name: "inner Batch LoanSet without CounterpartySignature is allowed", tx: map[string]any{"TransactionType": "LoanSet", "Flags": uint32(types.TfInnerBatchTxn)}},
		{name: "valid single-signed CounterpartySignature", tx: map[string]any{"TransactionType": "LoanSet", "CounterpartySignature": map[string]any{"SigningPubKey": publicKey, "TxnSignature": signature}}},
		{name: "valid multisigned CounterpartySignature without SigningPubKey", tx: map[string]any{"TransactionType": "LoanSet", "CounterpartySignature": map[string]any{"Signers": []any{validSigner}}}},
		{name: "multisigned CounterpartySignature with empty SigningPubKey rejected under fixCleanup3_5_0", tx: map[string]any{"TransactionType": "LoanSet", "CounterpartySignature": map[string]any{"SigningPubKey": "", "Signers": []map[string]any{validSigner}}}, wantErr: ErrLoanSetMissingCounterpartySignature, wantSignedForm: true},
		{name: "missing CounterpartySignature", tx: map[string]any{"TransactionType": "LoanSet"}, wantErr: ErrLoanSetMissingCounterpartySignature},
		{name: "missing CounterpartySignature with named TransactionType", tx: map[string]any{"TransactionType": namedTransactionType("LoanSet")}, wantErr: ErrLoanSetMissingCounterpartySignature},
		{name: "missing CounterpartySignature with numeric LoanSet code", tx: map[string]any{"TransactionType": uint16(80)}, wantErr: ErrLoanSetMissingCounterpartySignature},
		{name: "nil CounterpartySignature", tx: map[string]any{"TransactionType": "LoanSet", "CounterpartySignature": nil}, wantErr: ErrLoanSetMissingCounterpartySignature},
		{name: "empty CounterpartySignature map", tx: map[string]any{"TransactionType": "LoanSet", "CounterpartySignature": map[string]any{}}, wantErr: ErrLoanSetMissingCounterpartySignature},
		{name: "non-object CounterpartySignature", tx: map[string]any{"TransactionType": "LoanSet", "CounterpartySignature": "invalid"}, wantErr: ErrLoanSetMissingCounterpartySignature, wantSignedForm: true},
		{name: "unexpected field in CounterpartySignature", tx: map[string]any{"TransactionType": "LoanSet", "CounterpartySignature": map[string]any{"Extra": "value"}}, wantErr: ErrLoanSetMissingCounterpartySignature, wantSignedForm: true},
		{name: "partial single-signed CounterpartySignature missing TxnSignature", tx: map[string]any{"TransactionType": "LoanSet", "CounterpartySignature": map[string]any{"SigningPubKey": publicKey}}, wantErr: ErrLoanSetMissingCounterpartySignature, wantSignedForm: true},
		{name: "partial single-signed CounterpartySignature empty SigningPubKey", tx: map[string]any{"TransactionType": "LoanSet", "CounterpartySignature": map[string]any{"SigningPubKey": "", "TxnSignature": signature}}, wantErr: ErrLoanSetMissingCounterpartySignature, wantSignedForm: true},
		{name: "multisigned CounterpartySignature mixing TxnSignature and Signers", tx: map[string]any{"TransactionType": "LoanSet", "CounterpartySignature": map[string]any{"TxnSignature": signature, "Signers": []any{validSigner}}}, wantErr: ErrLoanSetMissingCounterpartySignature, wantSignedForm: true},
		{name: "multisigned CounterpartySignature with nonempty SigningPubKey", tx: map[string]any{"TransactionType": "LoanSet", "CounterpartySignature": map[string]any{"SigningPubKey": publicKey, "Signers": []any{validSigner}}}, wantErr: ErrLoanSetMissingCounterpartySignature, wantSignedForm: true},
		{name: "multisigned CounterpartySignature with empty Signers", tx: map[string]any{"TransactionType": "LoanSet", "CounterpartySignature": map[string]any{"Signers": []any{}}}, wantErr: ErrLoanSetMissingCounterpartySignature, wantSignedForm: true},
		{name: "multisigned CounterpartySignature with invalid signer", tx: map[string]any{"TransactionType": "LoanSet", "CounterpartySignature": map[string]any{"Signers": []any{map[string]any{"Signer": map[string]any{"Account": account}}}}}, wantErr: ErrLoanSetMissingCounterpartySignature, wantSignedForm: true},
		{name: "multisigned CounterpartySignature with ACCOUNT_ZERO signer", tx: map[string]any{"TransactionType": "LoanSet", "CounterpartySignature": map[string]any{"Signers": []any{map[string]any{"Signer": map[string]any{"Account": "rrrrrrrrrrrrrrrrrrrrrhoLvTp", "SigningPubKey": publicKey, "TxnSignature": signature}}}}}, wantErr: ErrLoanSetMissingCounterpartySignature, wantSignedForm: true},
		{name: "multisigned CounterpartySignature with unexpected field in signer wrapper", tx: map[string]any{"TransactionType": "LoanSet", "CounterpartySignature": map[string]any{"Signers": []any{map[string]any{"Signer": map[string]any{"Account": account, "SigningPubKey": publicKey, "TxnSignature": signature}, "Sequence": uint32(12)}}}}, wantErr: ErrLoanSetMissingCounterpartySignature, wantSignedForm: true},
		{name: "multisigned CounterpartySignature with unexpected encodable field in signer", tx: map[string]any{"TransactionType": "LoanSet", "CounterpartySignature": map[string]any{"Signers": []any{map[string]any{"Signer": map[string]any{"Account": account, "SigningPubKey": publicKey, "TxnSignature": signature, "Sequence": uint32(12)}}}}}, wantErr: ErrLoanSetMissingCounterpartySignature, wantSignedForm: true},
		{name: "multisigned CounterpartySignature with duplicate signer", tx: map[string]any{"TransactionType": "LoanSet", "CounterpartySignature": map[string]any{"Signers": []any{validSigner, validSigner}}}, wantErr: ErrLoanSetMissingCounterpartySignature, wantSignedForm: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := InspectLoanSetCounterpartySignature(tt.tx)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				if tt.wantSignedForm {
					require.ErrorIs(t, err, ErrInvalidSignedTransaction)
				}
				return
			}
			require.NoError(t, err)
		})
	}

	t.Run("ValidateSigners enforces 1..32, strict ascending order, uniqueness, and non-zero accounts", func(t *testing.T) {
		ordered := make([]any, types.MaxTransactionSigners+1)
		for i := range ordered {
			var id [20]byte
			id[19] = byte(i + 1)
			addr, err := addresscodec.EncodeAccountIDToClassicAddress(id[:])
			require.NoError(t, err)
			ordered[i] = map[string]any{"Signer": map[string]any{
				"Account": addr, "SigningPubKey": publicKey, "TxnSignature": signature,
			}}
		}
		require.NoError(t, ValidateSigners(ordered[:types.MaxTransactionSigners]))
		require.ErrorIs(t, ValidateSigners(ordered), ErrInvalidSignedTransaction)
		require.ErrorIs(t, ValidateSigners([]any{ordered[1], ordered[0]}), ErrInvalidSignedTransaction)
		require.ErrorIs(t, ValidateSigners([]any{ordered[0], ordered[0]}), ErrInvalidSignedTransaction)
	})

	t.Run("ExtractMultisignedCounterpartySigners rejects SigningPubKey alongside Signers", func(t *testing.T) {
		_, err := ExtractMultisignedCounterpartySigners(map[string]any{
			"TransactionType": "LoanSet",
			"CounterpartySignature": map[string]any{
				"SigningPubKey": "",
				"Signers":       []any{validSigner},
			},
		})
		require.ErrorIs(t, err, ErrInvalidSignedTransaction)
	})
}

func TestDecodeTransactionBlobRecovery(t *testing.T) {
	t.Run("error panic preserves identity", func(t *testing.T) {
		panicErr := errors.New("codec panic")
		tx, err := decodeTransactionBlob("ignored", func(string) (map[string]any, error) {
			panic(panicErr)
		})

		require.Nil(t, tx)
		require.EqualError(t, err, "decode transaction blob: codec panic")
		require.ErrorIs(t, err, panicErr)
	})

	t.Run("non-error panic becomes decode error", func(t *testing.T) {
		tx, err := decodeTransactionBlob("ignored", func(string) (map[string]any, error) {
			panic("codec panic")
		})

		require.Nil(t, tx)
		require.EqualError(t, err, "decode transaction blob: codec panic")
	})
}

func TestTransactionHelpers(t *testing.T) {
	t.Run("clone is deep for JSON-like values", func(t *testing.T) {
		original := map[string]any{
			"RawTransactions": []map[string]any{{
				"RawTransaction": map[string]any{"Fee": "10"},
			}},
		}
		cloned := CloneTransaction(original)
		clonedRaw := cloned["RawTransactions"].([]map[string]any)
		clonedRaw[0]["RawTransaction"].(map[string]any)["Fee"] = "0"

		originalRaw := original["RawTransactions"].([]map[string]any)
		require.Equal(t, "10", originalRaw[0]["RawTransaction"].(map[string]any)["Fee"])
	})

	t.Run("clone is deep for flattened concrete slice types", func(t *testing.T) {
		original := map[string]any{
			"NFTokenOffers": []string{"offer-1", "offer-2"},
			"Paths":         [][]any{{map[string]any{"issuer": "rIssuer"}}},
		}
		cloned := CloneTransaction(original)
		cloned["NFTokenOffers"].([]string)[0] = "changed"
		cloned["Paths"].([][]any)[0][0].(map[string]any)["issuer"] = "rChanged"

		require.Equal(t, []string{"offer-1", "offer-2"}, original["NFTokenOffers"])
		require.Equal(t, "rIssuer", original["Paths"].([][]any)[0][0].(map[string]any)["issuer"])
	})

	t.Run("replace preserves map aliases", func(t *testing.T) {
		destination := map[string]any{"old": true}
		alias := destination
		ReplaceTransactionContents(destination, map[string]any{"new": true})
		require.Equal(t, map[string]any{"new": true}, alias)
	})

	t.Run("DeliverMax conversion", func(t *testing.T) {
		type namedTransactionType string

		deliverMax := map[string]any{"currency": "USD", "issuer": "rIssuer", "value": "1"}
		for _, txType := range []any{"Payment", namedTransactionType("Payment"), 0, int32(0), int64(0), uint16(0), uint32(0), float64(0), json.Number("0")} {
			tx := map[string]any{"TransactionType": txType, "DeliverMax": deliverMax}
			require.NoError(t, NormalizePaymentDeliverMax(tx))
			require.Equal(t, deliverMax, tx["Amount"])
			require.NotContains(t, tx, "DeliverMax")
		}
	})

	t.Run("DeliverMax ignored for non-Payment", func(t *testing.T) {
		for _, txType := range []any{"OfferCreate", 1, uint16(1), json.Number("1"), json.Number("Payment"), nil} {
			tx := map[string]any{"TransactionType": txType, "DeliverMax": "15"}
			require.NoError(t, NormalizePaymentDeliverMax(tx))
			require.Equal(t, "15", tx["DeliverMax"])
			require.NotContains(t, tx, "Amount")
		}
	})

	t.Run("DeliverMax conflict is non-mutating", func(t *testing.T) {
		tx := map[string]any{"TransactionType": "Payment", "Amount": "1", "DeliverMax": "2"}
		require.ErrorIs(t, NormalizePaymentDeliverMax(tx), ErrAmountAndDeliverMaxMustBeIdentical)
		require.Equal(t, map[string]any{"TransactionType": "Payment", "Amount": "1", "DeliverMax": "2"}, tx)
	})

	t.Run("AccountDelete forces fail hard", func(t *testing.T) {
		type namedTransactionType string

		require.True(t, SubmissionFailHard(map[string]any{"TransactionType": namedTransactionType("AccountDelete")}, false))
		require.True(t, SubmissionFailHard(map[string]any{"TransactionType": 21}, false))
		require.True(t, SubmissionFailHard(map[string]any{"TransactionType": json.Number("21")}, false))
		require.False(t, SubmissionFailHard(map[string]any{"TransactionType": "Payment"}, false))
		require.False(t, SubmissionFailHard(map[string]any{"TransactionType": 0}, false))
		require.True(t, SubmissionFailHard(map[string]any{"TransactionType": "Payment"}, true))
	})

	t.Run("malformed blob never panics", func(t *testing.T) {
		require.NotPanics(t, func() {
			_, err := DecodeTransactionBlob("not-hex")
			require.Error(t, err)
			require.NotErrorIs(t, err, ErrInvalidSignedTransaction)
		})
	})
}

func TestAutofillBatchRawTransactions_LastLedgerSequence(t *testing.T) {
	const account = "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH"
	fetchSeq := func(string) (uint32, error) { return 42, nil }
	baseInner := func() map[string]any {
		return map[string]any{
			"TransactionType": "Payment",
			"Account":         account,
			"Flags":           uint32(types.TfInnerBatchTxn),
		}
	}

	tests := []struct {
		name        string
		inner       map[string]any
		wantLLS     any
		wantPresent bool
		wantErr     error
	}{
		{
			name:        "preserves explicit uint32 LastLedgerSequence",
			inner:       map[string]any{"TransactionType": "Payment", "Account": account, "Flags": uint32(types.TfInnerBatchTxn), "LastLedgerSequence": uint32(1000)},
			wantLLS:     uint32(1000),
			wantPresent: true,
		},
		{
			name:        "does not autofill absent LastLedgerSequence",
			inner:       baseInner(),
			wantPresent: false,
		},
		{
			name:    "rejects nil LastLedgerSequence",
			inner:   map[string]any{"TransactionType": "Payment", "Account": account, "Flags": uint32(types.TfInnerBatchTxn), "LastLedgerSequence": nil},
			wantErr: types.ErrBatchInnerTransactionInvalid,
		},
		{
			name:    "rejects non-numeric LastLedgerSequence",
			inner:   map[string]any{"TransactionType": "Payment", "Account": account, "Flags": uint32(types.TfInnerBatchTxn), "LastLedgerSequence": "1000"},
			wantErr: types.ErrBatchInnerTransactionInvalid,
		},
		{
			name:    "rejects negative LastLedgerSequence",
			inner:   map[string]any{"TransactionType": "Payment", "Account": account, "Flags": uint32(types.TfInnerBatchTxn), "LastLedgerSequence": -1},
			wantErr: types.ErrBatchInnerTransactionInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx := map[string]any{
				"Account":         account,
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{"RawTransaction": tt.inner},
					{"RawTransaction": baseInner()},
				},
			}
			err := AutofillBatchRawTransactions(tx, fetchSeq)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.ErrorContains(t, err, "RawTransactions[0] LastLedgerSequence:")
				return
			}
			require.NoError(t, err)
			got, present := tt.inner["LastLedgerSequence"]
			require.Equal(t, tt.wantPresent, present)
			if tt.wantPresent {
				require.Equal(t, tt.wantLLS, got)
			}
		})
	}
}

func TestAutofillBatchRawTransactions_ShapesAndTypedNil(t *testing.T) {
	t.Parallel()

	t.Run("accepts JSON []any RawTransactions and mutates inner in place", func(t *testing.T) {
		t.Parallel()
		inner1 := map[string]any{"TransactionType": "Payment", "Account": "rInner", "Flags": uint32(types.TfInnerBatchTxn)}
		inner2 := map[string]any{"TransactionType": "Payment", "Account": "rInner", "Flags": uint32(types.TfInnerBatchTxn)}
		tx := map[string]any{
			"TransactionType": "Batch",
			"Account":         "rOuter",
			"RawTransactions": []any{
				map[string]any{"RawTransaction": inner1},
				map[string]any{"RawTransaction": inner2},
			},
		}
		err := AutofillBatchRawTransactions(tx, func(string) (uint32, error) {
			return 10, nil
		})
		require.NoError(t, err)
		require.Equal(t, "0", inner1["Fee"])
		signingPubKey, ok := inner1["SigningPubKey"].(string)
		require.True(t, ok)
		require.Empty(t, signingPubKey)
		require.Equal(t, uint32(10), inner1["Sequence"])
		require.Equal(t, uint32(11), inner2["Sequence"])
	})

	t.Run("rejects typed-nil inner map", func(t *testing.T) {
		t.Parallel()
		var nilMap map[string]any
		tx := map[string]any{
			"TransactionType": "Batch",
			"Account":         "rOuter",
			"RawTransactions": []map[string]any{{"RawTransaction": nilMap}},
		}
		err := AutofillBatchRawTransactions(tx, func(string) (uint32, error) {
			return 10, nil
		})
		require.ErrorIs(t, err, ErrRawTransactionFieldIsNotAnObject)
	})

	t.Run("accepts named-string Account types and detects outer account match", func(t *testing.T) {
		t.Parallel()
		const addr = types.Address("rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH")
		inner1 := map[string]any{"TransactionType": "Payment", "Account": addr, "Flags": uint32(types.TfInnerBatchTxn)}
		inner2 := map[string]any{"TransactionType": "Payment", "Account": addr, "Flags": uint32(types.TfInnerBatchTxn)}
		tx := map[string]any{
			"TransactionType": "Batch",
			"Account":         addr,
			"RawTransactions": []map[string]any{
				{"RawTransaction": inner1},
				{"RawTransaction": inner2},
			},
		}
		err := AutofillBatchRawTransactions(tx, func(string) (uint32, error) {
			return 42, nil
		})
		require.NoError(t, err)
		require.Equal(t, uint32(43), inner1["Sequence"])
		require.Equal(t, uint32(44), inner2["Sequence"])
	})

	t.Run("ticketed outer Batch does not increment first same-account inner sequence", func(t *testing.T) {
		t.Parallel()
		const account = "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH"
		inner1 := map[string]any{"TransactionType": "Payment", "Account": account, "Flags": uint32(types.TfInnerBatchTxn)}
		inner2 := map[string]any{"TransactionType": "Payment", "Account": account, "Flags": uint32(types.TfInnerBatchTxn)}
		tx := map[string]any{
			"TransactionType": "Batch",
			"Account":         account,
			"Sequence":        uint32(0),
			"TicketSequence":  uint32(7),
			"RawTransactions": []map[string]any{
				{"RawTransaction": inner1},
				{"RawTransaction": inner2},
			},
		}
		err := AutofillBatchRawTransactions(tx, func(string) (uint32, error) {
			return 42, nil
		})
		require.NoError(t, err)
		require.Equal(t, uint32(42), inner1["Sequence"])
		require.Equal(t, uint32(43), inner2["Sequence"])
	})
}
