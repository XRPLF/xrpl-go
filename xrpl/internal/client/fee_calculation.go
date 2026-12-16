package client

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/bits"

	"github.com/XRPLF/xrpl-go/xrpl/currency"
	"github.com/XRPLF/xrpl-go/xrpl/queries/account"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/ledger"
	"github.com/XRPLF/xrpl-go/xrpl/queries/server"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// confidentialFeeMultiplier is the base-fee factor of a confidential MPT
// transaction. rippled charges one base fee for the transaction itself plus an
// extra multiplier of nine, so the combined factor is ten.
const confidentialFeeMultiplier uint64 = 10

// FeeSettings carries the client fee configuration that autofill applies.
type FeeSettings struct {
	// Cushion multiplies the load-adjusted network fee so a transaction stays
	// payable when load rises between autofill and validation.
	Cushion float64
	// MaxFeeXRP caps the fee of every transaction that does not carry a fixed
	// special cost, expressed in XRP.
	MaxFeeXRP string
}

// CalculateFee sets the Fee field of a transaction and returns the drops it
// set, including special costs for EscrowFinish, owner-reserve transactions,
// Batch, confidential MPT transactions, LoanSet, multisigning, and multisigned
// sponsor signatures. For Batch transactions, when nSigners is zero, entries
// already present in BatchSigners are counted automatically.
func CalculateFee(
	ctx context.Context,
	request RequestResultFunc,
	tx *transaction.FlatTransaction,
	nSigners uint64,
	settings FeeSettings,
) (currency.Drops, error) {
	maxFee, err := ParseFeeXRP(settings.MaxFeeXRP)
	if err != nil {
		return currency.Drops{}, err
	}

	// The network fee cannot change while one transaction is priced, so fetch it
	// once and reuse it for every inner Batch transaction.
	netFee, err := networkFeeDropsFor(ctx, request, settings.Cushion, maxFee)
	if err != nil {
		return currency.Drops{}, err
	}

	// A standalone LoanSet carries a CounterpartySignature, and xrpld charges
	// one base fee per counterparty signature like any other signer. An inner
	// Batch LoanSet carries none, so batchFees never adds them.
	if tx.TxType() == transaction.LoanSetTx {
		counterpartySigners, signerErr := counterPartySignersCount(ctx, request, *tx)
		if signerErr != nil {
			return currency.Drops{}, fmt.Errorf("counterparty signers: %w", signerErr)
		}
		nSigners = saturatingAdd(nSigners, counterpartySigners)
	}

	totalFee, err := calculateFeeExact(ctx, request, tx, nSigners, netFee, maxFee)
	if err != nil {
		return currency.Drops{}, err
	}

	// Round half-up once, at the end. rippled sums every base fee a transaction
	// owes, inner Batch transactions included, and scales that total for load in
	// one step, so this is the only rounding the fee sees and no factor can
	// scale a rounding error.
	totalFee = totalFee.RoundHalfUp()

	fee, err := totalFee.WholeString()
	if err != nil {
		return currency.Drops{}, err
	}
	(*tx)["Fee"] = fee
	return totalFee, nil
}

// calculateFeeExact returns the fee a transaction owes for the given network
// fee, keeping any fractional drop and leaving the Fee field untouched, so a
// Batch sums its inner fees at full precision and only the caller rounds.
func calculateFeeExact(
	ctx context.Context,
	request RequestResultFunc,
	tx *transaction.FlatTransaction,
	nSigners uint64,
	netFee currency.Drops,
	maxFee currency.Drops,
) (currency.Drops, error) {
	// baseFeeFactor counts the network base fees this transaction costs, and
	// extraFee holds the costs that are not a multiple of the network fee.
	// rippled sums the same factor, one base fee per account or sponsor
	// multisigner included, and scales the total for load in one step, so each
	// factor multiplies the exact network fee and the result is rounded only once.
	transactionType := tx.TxType()
	baseFeeFactor := confidentialFeeFactor(transactionType)
	var extraFee currency.Drops
	isSpecialTxCost := transactionType == transaction.AccountDeleteTx ||
		transactionType == transaction.AMMCreateTx

	switch transactionType { //nolint:exhaustive // Only transaction types with nonstandard fees need cases.
	case transaction.EscrowFinishTx:
		if fulfillment, ok := (*tx)["Fulfillment"].(string); ok {
			fulfillmentBytesSize := (len(fulfillment) + 1) / 2
			baseFeeFactor = 33 + uint64(fulfillmentBytesSize)/16
		}
	case transaction.AccountDeleteTx, transaction.AMMCreateTx:
		reserveFee, reserveErr := ownerReserveFee(ctx, request)
		if reserveErr != nil {
			return currency.Drops{}, reserveErr
		}
		baseFeeFactor = 0
		extraFee = currency.DropsFromUint64(reserveFee)
	case transaction.BatchTx:
		rawTxFees, batchErr := batchFees(ctx, request, tx, netFee, maxFee)
		if batchErr != nil {
			return currency.Drops{}, batchErr
		}
		if nSigners == 0 {
			nSigners = batchSignersCount((*tx)["BatchSigners"])
		}
		baseFeeFactor = 2
		extraFee = rawTxFees
	}

	totalFee := netFee.Mul(baseFeeFactor).Add(netFee.Mul(nSigners)).Add(extraFee)
	if !isSpecialTxCost {
		totalFee = totalFee.Min(maxFee)
	}
	return totalFee, nil
}

// networkFeeDropsFor calculates the exact current network fee for one base fee.
// The result keeps any fractional drop so callers can apply the transaction's
// base-fee factor before rounding.
func networkFeeDropsFor(
	ctx context.Context,
	request RequestResultFunc,
	cushion float64,
	maxFee currency.Drops,
) (currency.Drops, error) {
	var res server.InfoResponse
	if err := request(ctx, &server.InfoRequest{}, &res); err != nil {
		return currency.Drops{}, err
	}

	baseFeeXRP := res.Info.ValidatedLedger.BaseFeeXRP
	if baseFeeXRP == nil {
		return currency.Drops{}, ErrCouldNotGetBaseFeeXrp
	}

	return NetworkFeeDrops(
		*baseFeeXRP,
		res.Info.LoadFactor,
		cushion,
		maxFee,
	)
}

// confidentialFeeFactor returns the base-fee factor of a confidential MPT
// transaction, or one for all other transaction types.
func confidentialFeeFactor(txType transaction.TxType) uint64 {
	switch txType { //nolint:exhaustive // Only confidential transaction types use this fixed multiplier.
	case transaction.ConfidentialMPTClawbackTx,
		transaction.ConfidentialMPTConvertTx,
		transaction.ConfidentialMPTConvertBackTx,
		transaction.ConfidentialMPTMergeInboxTx,
		transaction.ConfidentialMPTSendTx:
		return confidentialFeeMultiplier
	default:
		return 1
	}
}

// ownerReserveFee fetches the owner reserve increment charged by transactions
// that consume one reserve.
func ownerReserveFee(ctx context.Context, request RequestResultFunc) (uint64, error) {
	var response server.StateResponse
	if err := request(ctx, &server.StateRequest{}, &response); err != nil {
		return 0, err
	}

	reserveInc := response.State.ValidatedLedger.ReserveInc
	if reserveInc == nil {
		return 0, ErrCouldNotFetchOwnerReserve
	}

	return *reserveInc, nil
}

// batchFees calculates the exact total fees for all inner transactions in a
// Batch without mutating the inner maps; AutofillBatchRawTransactions owns
// filling absent inner Fee fields to "0". Inner transactions are always priced
// with zero signers (and without standalone LoanSet counterparty surcharges),
// because outer BatchSigners carry their signatures. The total keeps any
// fractional drop, because rippled sums the inner base fees into the Batch fee
// and scales that sum for load once.
func batchFees(
	ctx context.Context,
	request RequestResultFunc,
	tx *transaction.FlatTransaction,
	netFee currency.Drops,
	maxFee currency.Drops,
) (currency.Drops, error) {
	var totalFees currency.Drops

	rawInners, err := rawTransactionObjects((*tx)["RawTransactions"])
	if err != nil {
		if errors.Is(err, ErrRawTransactionsFieldIsNotAnArray) {
			return currency.Drops{}, ErrRawTransactionsFieldMissing
		}
		return currency.Drops{}, ErrRawTransactionFieldMissing
	}

	for i, innerTx := range rawInners {
		if err := checkBatchInnerNotNested(i, innerTx); err != nil {
			return currency.Drops{}, err
		}
		innerTxFlat := transaction.FlatTransaction(innerTx)
		innerFee, err := calculateFeeExact(ctx, request, &innerTxFlat, 0, netFee, maxFee)
		if err != nil {
			return currency.Drops{}, err
		}

		totalFees = totalFees.Add(innerFee)
	}

	return totalFees, nil
}

// batchSignersCount counts BatchSigner entries already present in a Batch
// transaction's BatchSigners array: single-signed entries with a non-empty
// TxnSignature count as one (ignoring pre-signing single-signer placeholders),
// while multisigned BatchSigner.Signers arrays count their full length to match
// xrpld's Batch::calculateBaseFeeImpl, including unsigned simulation placeholders.
func batchSignersCount(value any) uint64 {
	entries, ok := SignerEntries(value)
	if !ok {
		return 0
	}

	var count uint64
	for _, entry := range entries {
		wrapper, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		signer, ok := wrapper["BatchSigner"].(map[string]any)
		if !ok {
			continue
		}
		if sig, ok := signer["TxnSignature"].(string); ok && sig != "" {
			count++
			continue
		}
		if nestedSigners, ok := SignerEntries(signer["Signers"]); ok {
			count += uint64(len(nestedSigners))
		}
	}

	return count
}

// counterPartySignersCount resolves how many signers the LoanSet counterparty
// uses, which sets the counterparty share of the transaction fee.
func counterPartySignersCount(
	ctx context.Context,
	request RequestResultFunc,
	tx transaction.FlatTransaction,
) (uint64, error) {
	var counterparty types.Address

	if cp, ok := tx["Counterparty"]; ok {
		if cpStr, ok := cp.(string); ok && cpStr != "" {
			counterparty = types.Address(cpStr)
		}
	}

	if counterparty == "" {
		loanBrokerID, ok := tx["LoanBrokerID"].(string)
		if !ok || loanBrokerID == "" {
			return 0, ErrLoanBrokerIDRequired
		}

		var res ledger.EntryResponse
		if err := request(ctx, &ledger.EntryRequest{
			Index:       loanBrokerID,
			LedgerIndex: common.LedgerTitle("validated"),
		}, &res); err != nil {
			return 0, err
		}

		owner, ok := res.Node["Owner"].(string)
		if !ok || owner == "" {
			return 0, ErrCouldNotFetchLoanBrokerOwner
		}
		counterparty = types.Address(owner)
	}

	var accountInfo account.InfoResponse
	if err := request(ctx, &account.InfoRequest{
		Account:     counterparty,
		LedgerIndex: common.LedgerTitle("validated"),
		SignerLists: true,
	}, &accountInfo); err != nil {
		return 0, err
	}

	if len(accountInfo.SignerLists) > 0 {
		return uint64(len(accountInfo.SignerLists[0].SignerEntries)), nil
	}

	return 1, nil
}

func saturatingAdd(a, b uint64) uint64 {
	sum, carry := bits.Add64(a, b, 0)
	if carry != 0 {
		return math.MaxUint64
	}
	return sum
}
