package client_test

import (
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/rpc"
	"github.com/XRPLF/xrpl-go/xrpl/websocket"
	"github.com/stretchr/testify/require"
)

func TestPublicClientErrorIdentity(t *testing.T) {
	require.ErrorIs(t, rpc.ErrAmountAndDeliverMaxMustBeIdentical, websocket.ErrAmountAndDeliverMaxMustBeIdentical)
	require.ErrorIs(t, rpc.ErrTransactionNotMultisigned, websocket.ErrTransactionNotMultisigned)
	require.ErrorIs(t, rpc.ErrBatchRawTransactionsCount, websocket.ErrBatchRawTransactionsCount)
	require.ErrorIs(t, rpc.ErrInvalidLastLedgerSequence, websocket.ErrInvalidLastLedgerSequence)
	require.ErrorIs(t, rpc.ErrSignerDataIsEmpty, rpc.ErrTransactionNotMultisigned)
	require.ErrorIs(t, websocket.ErrSignerDataIsEmpty, websocket.ErrTransactionNotMultisigned)
	require.ErrorIs(t, rpc.ErrAccountCannotBeDeleted, websocket.ErrAccountCannotBeDeleted)
	require.ErrorIs(t, rpc.ErrAccountHasSponsorshipObligations, websocket.ErrAccountHasSponsorshipObligations)
	require.ErrorIs(t, rpc.ErrAccountDeleteSponsorMismatch, websocket.ErrAccountDeleteSponsorMismatch)
	require.ErrorIs(t, rpc.ErrMissingTxSignatureOrSigningPubKey, websocket.ErrMissingTxSignatureOrSigningPubKey)
	require.ErrorIs(t, rpc.ErrNilTransaction, websocket.ErrNilTransaction)
	require.ErrorIs(t, rpc.ErrMissingLastLedgerSequenceInTransaction, websocket.ErrMissingLastLedgerSequenceInTransaction)
	require.ErrorIs(t, rpc.ErrMissingWallet, websocket.ErrMissingWallet)
	require.ErrorIs(t, rpc.ErrMissingAccountInTransaction, websocket.ErrMissingAccountInTransaction)
	require.ErrorIs(t, rpc.ErrInvalidFulfillmentLength, websocket.ErrInvalidFulfillmentLength)
	require.ErrorIs(t, rpc.ErrFeeFieldMissing, websocket.ErrFeeFieldMissing)
	require.ErrorIs(t, rpc.ErrCannotFundWalletWithoutClassicAddress, websocket.ErrCannotFundWalletWithoutClassicAddress)
	require.ErrorIs(t, rpc.ErrFundWalletBalanceNotUpdated, websocket.ErrFundWalletBalanceNotUpdated)
	require.ErrorIs(t, rpc.ErrCouldNotFetchLoanBroker, websocket.ErrCouldNotFetchLoanBroker)
	require.ErrorIs(t, rpc.ErrCounterpartyRequired, websocket.ErrCounterpartyRequired)
	require.ErrorIs(t, rpc.ErrRawTransactionsFieldMissing, websocket.ErrRawTransactionsFieldMissing)
	require.ErrorIs(t, rpc.ErrRawTransactionFieldMissing, websocket.ErrRawTransactionFieldMissing)
	require.ErrorIs(t, rpc.ErrCouldNotGetBaseFeeXrp, websocket.ErrCouldNotGetBaseFeeXrp)
	require.ErrorIs(t, rpc.ErrCouldNotFetchOwnerReserve, websocket.ErrCouldNotFetchOwnerReserve)
	require.ErrorIs(t, rpc.ErrLoanBrokerIDRequired, websocket.ErrLoanBrokerIDRequired)
	require.ErrorIs(t, rpc.ErrCouldNotFetchLoanBrokerOwner, websocket.ErrCouldNotFetchLoanBrokerOwner)
	require.ErrorIs(t, rpc.ErrFaucetProviderRequired, websocket.ErrFaucetProviderRequired)
	require.ErrorIs(t, rpc.ErrUnsupportedFaucetOptions, websocket.ErrUnsupportedFaucetOptions)
	require.ErrorIs(t, rpc.ErrInvalidRequestPayload, websocket.ErrInvalidRequestPayload)
	require.ErrorIs(t, rpc.ErrNoNextPage, websocket.ErrNoNextPage)
	require.ErrorIs(t, rpc.ErrPaginationLoop, websocket.ErrPaginationLoop)
	require.ErrorIs(t, rpc.ErrInvalidMarker, websocket.ErrInvalidMarker)
	require.ErrorIs(t, rpc.ErrInvalidMaxPages, websocket.ErrInvalidMaxPages)
	require.ErrorIs(t, rpc.ErrMaxPagesExceeded, websocket.ErrMaxPagesExceeded)
	require.ErrorIs(t, rpc.ErrInvalidLimit, websocket.ErrInvalidLimit)
	require.EqualError(t, websocket.ErrCannotFundWalletWithoutClassicAddress, "cannot fund wallet without a classic address")
}

func TestAccountDeleteErrorCompatibility(t *testing.T) {
	tests := []struct {
		name        string
		objects     error
		obligations error
		mismatch    error
	}{
		{"rpc", rpc.ErrAccountCannotBeDeleted, rpc.ErrAccountHasSponsorshipObligations, rpc.ErrAccountDeleteSponsorMismatch},
		{"websocket", websocket.ErrAccountCannotBeDeleted, websocket.ErrAccountHasSponsorshipObligations, websocket.ErrAccountDeleteSponsorMismatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.EqualError(t, tt.objects, "account cannot be deleted; there are Escrows, PayChannels, RippleStates, or Checks associated with the account")
			require.NotErrorIs(t, tt.obligations, tt.objects)
			require.NotErrorIs(t, tt.mismatch, tt.objects)
		})
	}
}

func TestAutofillNilTransactionAcrossTransports(t *testing.T) {
	require.ErrorIs(t, new(rpc.Client).Autofill(nil), websocket.ErrNilTransaction)
	require.ErrorIs(t, new(websocket.Client).Autofill(nil), rpc.ErrNilTransaction)
}
