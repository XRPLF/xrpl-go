package transaction

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"testing"

	ledger "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

const (
	testAmountAccount    = types.Address("rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD")
	testAmountDest       = types.Address("rsA2LpzuawewSBQXkiju3YQTMzW13pAAdW")
	testAmountIssuer     = types.Address("rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh")
	testAmountHash256    = types.Hash256("838766BA2B995C00744175F69A1B11E32C3DBC40E64801A4056FCBD657F57334")
	testAmountMPTIssueID = "00000001A407AF5856CE97C4D485191ACFDCB37A7DEB3EDC"
)

func amountForKindAndIndex(kind string, idx int) types.CurrencyAmount {
	switch kind {
	case "XRP":
		return types.XRPCurrencyAmount(9007199254740993 + uint64(idx))
	case "IOU":
		return types.IssuedCurrencyAmount{
			Currency: "USD",
			Issuer:   testAmountIssuer,
			Value:    "12." + strconv.Itoa(idx+1),
		}
	case "MPT":
		return types.MPTCurrencyAmount{
			MPTIssuanceID: testAmountMPTIssueID,
			Value:         strconv.Itoa(42 + idx),
		}
	case "mixed":
		kinds := []string{"XRP", "IOU", "MPT"}
		return amountForKindAndIndex(kinds[idx%len(kinds)], idx)
	default:
		panic("unexpected amount kind: " + kind)
	}
}

type txAmountSpec struct {
	name      string
	fields    []string
	newEmpty  func() any
	newSeeded func() any
	setField  func(dst any, field string, amount types.CurrencyAmount)
	getField  func(src any, field string) types.CurrencyAmount
}

func txAmountSpecs() []txAmountSpec {
	loanBrokerID := types.LoanBrokerID(testAmountHash256)
	dest := testAmountDest
	destTag := uint32(7)
	domainID := string(testAmountHash256)
	transferFee := uint16(500)
	expiration := uint32(700000000)

	base := func(txType TxType) BaseTx {
		return BaseTx{
			Account:         testAmountAccount,
			TransactionType: txType,
			Fee:             types.XRPCurrencyAmount(12),
			Sequence:        42,
		}
	}

	return []txAmountSpec{
		{
			name:   "AMMBid",
			fields: []string{"BidMin", "BidMax"},
			newEmpty: func() any {
				return &AMMBid{
					BaseTx: base(AMMBidTx),
					Asset:  ledger.Asset{Currency: "XRP"},
					Asset2: ledger.Asset{Currency: "USD", Issuer: testAmountIssuer},
				}
			},
			newSeeded: func() any {
				return &AMMBid{
					BaseTx: base(AMMBidTx),
					Asset:  ledger.Asset{Currency: "XRP"},
					Asset2: ledger.Asset{Currency: "USD", Issuer: testAmountIssuer},
					BidMin: types.XRPCurrencyAmount(10),
					BidMax: types.XRPCurrencyAmount(20),
				}
			},
			setField: func(dst any, field string, amount types.CurrencyAmount) {
				tx := dst.(*AMMBid)
				switch field {
				case "BidMin":
					tx.BidMin = amount
				case "BidMax":
					tx.BidMax = amount
				}
			},
			getField: func(src any, field string) types.CurrencyAmount {
				tx := src.(*AMMBid)
				switch field {
				case "BidMin":
					return tx.BidMin
				case "BidMax":
					return tx.BidMax
				default:
					return nil
				}
			},
		},
		{
			name:   "AMMCreate",
			fields: []string{"Amount", "Amount2"},
			newEmpty: func() any {
				return &AMMCreate{
					BaseTx:     base(AMMCreateTx),
					TradingFee: 500,
				}
			},
			newSeeded: func() any {
				return &AMMCreate{
					BaseTx:     base(AMMCreateTx),
					Amount:     types.XRPCurrencyAmount(10),
					Amount2:    types.XRPCurrencyAmount(20),
					TradingFee: 500,
				}
			},
			setField: func(dst any, field string, amount types.CurrencyAmount) {
				tx := dst.(*AMMCreate)
				switch field {
				case "Amount":
					tx.Amount = amount
				case "Amount2":
					tx.Amount2 = amount
				}
			},
			getField: func(src any, field string) types.CurrencyAmount {
				tx := src.(*AMMCreate)
				switch field {
				case "Amount":
					return tx.Amount
				case "Amount2":
					return tx.Amount2
				default:
					return nil
				}
			},
		},
		{
			name:   "AMMDeposit",
			fields: []string{"Amount", "Amount2", "EPrice", "LPTokenOut"},
			newEmpty: func() any {
				return &AMMDeposit{
					BaseTx:     base(AMMDepositTx),
					Asset:      ledger.Asset{Currency: "XRP"},
					Asset2:     ledger.Asset{Currency: "USD", Issuer: testAmountIssuer},
					TradingFee: 250,
				}
			},
			newSeeded: func() any {
				return &AMMDeposit{
					BaseTx:     base(AMMDepositTx),
					Asset:      ledger.Asset{Currency: "XRP"},
					Asset2:     ledger.Asset{Currency: "USD", Issuer: testAmountIssuer},
					Amount:     types.XRPCurrencyAmount(10),
					Amount2:    types.XRPCurrencyAmount(20),
					EPrice:     types.XRPCurrencyAmount(30),
					LPTokenOut: types.XRPCurrencyAmount(40),
					TradingFee: 250,
				}
			},
			setField: func(dst any, field string, amount types.CurrencyAmount) {
				tx := dst.(*AMMDeposit)
				switch field {
				case "Amount":
					tx.Amount = amount
				case "Amount2":
					tx.Amount2 = amount
				case "EPrice":
					tx.EPrice = amount
				case "LPTokenOut":
					tx.LPTokenOut = amount
				}
			},
			getField: func(src any, field string) types.CurrencyAmount {
				tx := src.(*AMMDeposit)
				switch field {
				case "Amount":
					return tx.Amount
				case "Amount2":
					return tx.Amount2
				case "EPrice":
					return tx.EPrice
				case "LPTokenOut":
					return tx.LPTokenOut
				default:
					return nil
				}
			},
		},
		{
			name:   "AMMWithdraw",
			fields: []string{"Amount", "Amount2", "EPrice"},
			newEmpty: func() any {
				return &AMMWithdraw{
					BaseTx:    base(AMMWithdrawTx),
					Asset:     ledger.Asset{Currency: "XRP"},
					Asset2:    ledger.Asset{Currency: "USD", Issuer: testAmountIssuer},
					LPTokenIn: types.IssuedCurrencyAmount{Currency: "039C99CD9AB0B70B32ECDA51EAAE471625608EA2", Issuer: testAmountIssuer, Value: "10"},
				}
			},
			newSeeded: func() any {
				return &AMMWithdraw{
					BaseTx:  base(AMMWithdrawTx),
					Asset:   ledger.Asset{Currency: "XRP"},
					Asset2:  ledger.Asset{Currency: "USD", Issuer: testAmountIssuer},
					Amount:  types.XRPCurrencyAmount(10),
					Amount2: types.XRPCurrencyAmount(20),
					EPrice:  types.XRPCurrencyAmount(30),
				}
			},
			setField: func(dst any, field string, amount types.CurrencyAmount) {
				tx := dst.(*AMMWithdraw)
				switch field {
				case "Amount":
					tx.Amount = amount
				case "Amount2":
					tx.Amount2 = amount
				case "EPrice":
					tx.EPrice = amount
				}
			},
			getField: func(src any, field string) types.CurrencyAmount {
				tx := src.(*AMMWithdraw)
				switch field {
				case "Amount":
					return tx.Amount
				case "Amount2":
					return tx.Amount2
				case "EPrice":
					return tx.EPrice
				default:
					return nil
				}
			},
		},
		{
			name:   "CheckCash",
			fields: []string{"Amount", "DeliverMin"},
			newEmpty: func() any {
				return &CheckCash{
					BaseTx:  base(CheckCashTx),
					CheckID: testAmountHash256,
				}
			},
			newSeeded: func() any {
				return &CheckCash{
					BaseTx:     base(CheckCashTx),
					CheckID:    testAmountHash256,
					Amount:     types.XRPCurrencyAmount(10),
					DeliverMin: types.XRPCurrencyAmount(5),
				}
			},
			setField: func(dst any, field string, amount types.CurrencyAmount) {
				tx := dst.(*CheckCash)
				switch field {
				case "Amount":
					tx.Amount = amount
				case "DeliverMin":
					tx.DeliverMin = amount
				}
			},
			getField: func(src any, field string) types.CurrencyAmount {
				tx := src.(*CheckCash)
				switch field {
				case "Amount":
					return tx.Amount
				case "DeliverMin":
					return tx.DeliverMin
				default:
					return nil
				}
			},
		},
		{
			name:   "CheckCreate",
			fields: []string{"SendMax"},
			newEmpty: func() any {
				return &CheckCreate{
					BaseTx:         base(CheckCreateTx),
					Destination:    testAmountDest,
					DestinationTag: &destTag,
					Expiration:     expiration,
					InvoiceID:      testAmountHash256,
				}
			},
			newSeeded: func() any {
				return &CheckCreate{
					BaseTx:      base(CheckCreateTx),
					Destination: testAmountDest,
					SendMax:     types.XRPCurrencyAmount(10),
				}
			},
			setField: func(dst any, _ string, amount types.CurrencyAmount) {
				dst.(*CheckCreate).SendMax = amount
			},
			getField: func(src any, _ string) types.CurrencyAmount {
				return src.(*CheckCreate).SendMax
			},
		},
		{
			name:   "Clawback",
			fields: []string{"Amount"},
			newEmpty: func() any {
				return &Clawback{
					BaseTx: base(ClawbackTx),
					Holder: testAmountDest,
				}
			},
			newSeeded: func() any {
				return &Clawback{
					BaseTx: base(ClawbackTx),
					Holder: testAmountDest,
					Amount: types.XRPCurrencyAmount(10),
				}
			},
			setField: func(dst any, _ string, amount types.CurrencyAmount) {
				dst.(*Clawback).Amount = amount
			},
			getField: func(src any, _ string) types.CurrencyAmount {
				return src.(*Clawback).Amount
			},
		},
		{
			name:   "EscrowCreate",
			fields: []string{"Amount"},
			newEmpty: func() any {
				return &EscrowCreate{
					BaseTx:         base(EscrowCreateTx),
					Destination:    testAmountDest,
					DestinationTag: &destTag,
					FinishAfter:    expiration,
				}
			},
			newSeeded: func() any {
				return &EscrowCreate{
					BaseTx:      base(EscrowCreateTx),
					Destination: testAmountDest,
					Amount:      types.XRPCurrencyAmount(10),
				}
			},
			setField: func(dst any, _ string, amount types.CurrencyAmount) {
				dst.(*EscrowCreate).Amount = amount
			},
			getField: func(src any, _ string) types.CurrencyAmount {
				return src.(*EscrowCreate).Amount
			},
		},
		{
			name:   "LoanBrokerCoverClawback",
			fields: []string{"Amount"},
			newEmpty: func() any {
				return &LoanBrokerCoverClawback{
					BaseTx:       base(LoanBrokerCoverClawbackTx),
					LoanBrokerID: &loanBrokerID,
				}
			},
			newSeeded: func() any {
				return &LoanBrokerCoverClawback{
					BaseTx:       base(LoanBrokerCoverClawbackTx),
					LoanBrokerID: &loanBrokerID,
					Amount:       types.XRPCurrencyAmount(10),
				}
			},
			setField: func(dst any, _ string, amount types.CurrencyAmount) {
				dst.(*LoanBrokerCoverClawback).Amount = amount
			},
			getField: func(src any, _ string) types.CurrencyAmount {
				return src.(*LoanBrokerCoverClawback).Amount
			},
		},
		{
			name:   "LoanBrokerCoverDeposit",
			fields: []string{"Amount"},
			newEmpty: func() any {
				return &LoanBrokerCoverDeposit{
					BaseTx:       base(LoanBrokerCoverDepositTx),
					LoanBrokerID: string(testAmountHash256),
				}
			},
			newSeeded: func() any {
				return &LoanBrokerCoverDeposit{
					BaseTx:       base(LoanBrokerCoverDepositTx),
					LoanBrokerID: string(testAmountHash256),
					Amount:       types.XRPCurrencyAmount(10),
				}
			},
			setField: func(dst any, _ string, amount types.CurrencyAmount) {
				dst.(*LoanBrokerCoverDeposit).Amount = amount
			},
			getField: func(src any, _ string) types.CurrencyAmount {
				return src.(*LoanBrokerCoverDeposit).Amount
			},
		},
		{
			name:   "LoanBrokerCoverWithdraw",
			fields: []string{"Amount"},
			newEmpty: func() any {
				return &LoanBrokerCoverWithdraw{
					BaseTx:         base(LoanBrokerCoverWithdrawTx),
					LoanBrokerID:   string(testAmountHash256),
					Destination:    &dest,
					DestinationTag: &destTag,
					CredentialIDs:  types.CredentialIDs{string(testAmountHash256)},
				}
			},
			newSeeded: func() any {
				return &LoanBrokerCoverWithdraw{
					BaseTx:       base(LoanBrokerCoverWithdrawTx),
					LoanBrokerID: string(testAmountHash256),
					Amount:       types.XRPCurrencyAmount(10),
				}
			},
			setField: func(dst any, _ string, amount types.CurrencyAmount) {
				dst.(*LoanBrokerCoverWithdraw).Amount = amount
			},
			getField: func(src any, _ string) types.CurrencyAmount {
				return src.(*LoanBrokerCoverWithdraw).Amount
			},
		},
		{
			name:   "LoanPay",
			fields: []string{"Amount"},
			newEmpty: func() any {
				return &LoanPay{
					BaseTx: base(LoanPayTx),
					LoanID: string(testAmountHash256),
				}
			},
			newSeeded: func() any {
				return &LoanPay{
					BaseTx: base(LoanPayTx),
					LoanID: string(testAmountHash256),
					Amount: types.XRPCurrencyAmount(10),
				}
			},
			setField: func(dst any, _ string, amount types.CurrencyAmount) {
				dst.(*LoanPay).Amount = amount
			},
			getField: func(src any, _ string) types.CurrencyAmount {
				return src.(*LoanPay).Amount
			},
		},
		{
			name:   "NFTokenAcceptOffer",
			fields: []string{"NFTokenBrokerFee"},
			newEmpty: func() any {
				return &NFTokenAcceptOffer{
					BaseTx:           base(NFTokenAcceptOfferTx),
					NFTokenSellOffer: testAmountHash256,
					NFTokenBuyOffer:  testAmountHash256,
				}
			},
			newSeeded: func() any {
				return &NFTokenAcceptOffer{
					BaseTx:           base(NFTokenAcceptOfferTx),
					NFTokenSellOffer: testAmountHash256,
					NFTokenBuyOffer:  testAmountHash256,
					NFTokenBrokerFee: types.XRPCurrencyAmount(10),
				}
			},
			setField: func(dst any, _ string, amount types.CurrencyAmount) {
				dst.(*NFTokenAcceptOffer).NFTokenBrokerFee = amount
			},
			getField: func(src any, _ string) types.CurrencyAmount {
				return src.(*NFTokenAcceptOffer).NFTokenBrokerFee
			},
		},
		{
			name:   "NFTokenCreateOffer",
			fields: []string{"Amount"},
			newEmpty: func() any {
				return &NFTokenCreateOffer{
					BaseTx:      base(NFTokenCreateOfferTx),
					Owner:       testAmountIssuer,
					NFTokenID:   types.NFTokenID(testAmountHash256),
					Expiration:  expiration,
					Destination: testAmountDest,
				}
			},
			newSeeded: func() any {
				return &NFTokenCreateOffer{
					BaseTx:    base(NFTokenCreateOfferTx),
					NFTokenID: types.NFTokenID(testAmountHash256),
					Amount:    types.XRPCurrencyAmount(10),
				}
			},
			setField: func(dst any, _ string, amount types.CurrencyAmount) {
				dst.(*NFTokenCreateOffer).Amount = amount
			},
			getField: func(src any, _ string) types.CurrencyAmount {
				return src.(*NFTokenCreateOffer).Amount
			},
		},
		{
			name:   "NFTokenMint",
			fields: []string{"Amount"},
			newEmpty: func() any {
				return &NFTokenMint{
					BaseTx:       base(NFTokenMintTx),
					NFTokenTaxon: 3,
					Issuer:       testAmountIssuer,
					TransferFee:  &transferFee,
					URI:          "69706673",
					Expiration:   &expiration,
					Destination:  testAmountDest,
				}
			},
			newSeeded: func() any {
				return &NFTokenMint{
					BaseTx:       base(NFTokenMintTx),
					NFTokenTaxon: 3,
					Amount:       types.XRPCurrencyAmount(10),
				}
			},
			setField: func(dst any, _ string, amount types.CurrencyAmount) {
				dst.(*NFTokenMint).Amount = amount
			},
			getField: func(src any, _ string) types.CurrencyAmount {
				return src.(*NFTokenMint).Amount
			},
		},
		{
			name:   "OfferCreate",
			fields: []string{"TakerGets", "TakerPays"},
			newEmpty: func() any {
				return &OfferCreate{
					BaseTx:        base(OfferCreateTx),
					Expiration:    expiration,
					OfferSequence: 9,
					DomainID:      &domainID,
				}
			},
			newSeeded: func() any {
				return &OfferCreate{
					BaseTx:    base(OfferCreateTx),
					TakerGets: types.XRPCurrencyAmount(10),
					TakerPays: types.XRPCurrencyAmount(20),
					DomainID:  &domainID,
				}
			},
			setField: func(dst any, field string, amount types.CurrencyAmount) {
				tx := dst.(*OfferCreate)
				switch field {
				case "TakerGets":
					tx.TakerGets = amount
				case "TakerPays":
					tx.TakerPays = amount
				}
			},
			getField: func(src any, field string) types.CurrencyAmount {
				tx := src.(*OfferCreate)
				switch field {
				case "TakerGets":
					return tx.TakerGets
				case "TakerPays":
					return tx.TakerPays
				default:
					return nil
				}
			},
		},
		{
			name:   "Payment",
			fields: []string{"Amount", "DeliverMax", "DeliverMin", "SendMax"},
			newEmpty: func() any {
				return &Payment{
					BaseTx:         base(PaymentTx),
					CredentialIDs:  types.CredentialIDs{string(testAmountHash256)},
					Destination:    testAmountDest,
					DestinationTag: &destTag,
					InvoiceID:      testAmountHash256,
					Paths:          [][]PathStep{{{Currency: "USD", Issuer: testAmountIssuer}}},
					DomainID:       &domainID,
				}
			},
			newSeeded: func() any {
				return &Payment{
					BaseTx:      base(PaymentTx),
					Destination: testAmountDest,
					Amount:      types.XRPCurrencyAmount(10),
					DeliverMax:  types.XRPCurrencyAmount(20),
					DeliverMin:  types.XRPCurrencyAmount(5),
					SendMax:     types.XRPCurrencyAmount(30),
				}
			},
			setField: func(dst any, field string, amount types.CurrencyAmount) {
				tx := dst.(*Payment)
				switch field {
				case "Amount":
					tx.Amount = amount
				case "DeliverMax":
					tx.DeliverMax = amount
				case "DeliverMin":
					tx.DeliverMin = amount
				case "SendMax":
					tx.SendMax = amount
				}
			},
			getField: func(src any, field string) types.CurrencyAmount {
				tx := src.(*Payment)
				switch field {
				case "Amount":
					return tx.Amount
				case "DeliverMax":
					return tx.DeliverMax
				case "DeliverMin":
					return tx.DeliverMin
				case "SendMax":
					return tx.SendMax
				default:
					return nil
				}
			},
		},
		{
			name:   "TrustSet",
			fields: []string{"LimitAmount"},
			newEmpty: func() any {
				return &TrustSet{
					BaseTx:     base(TrustSetTx),
					QualityIn:  100,
					QualityOut: 200,
				}
			},
			newSeeded: func() any {
				return &TrustSet{
					BaseTx:      base(TrustSetTx),
					LimitAmount: types.XRPCurrencyAmount(10),
				}
			},
			setField: func(dst any, _ string, amount types.CurrencyAmount) {
				dst.(*TrustSet).LimitAmount = amount
			},
			getField: func(src any, _ string) types.CurrencyAmount {
				return src.(*TrustSet).LimitAmount
			},
		},
		{
			name:   "VaultClawback",
			fields: []string{"Amount"},
			newEmpty: func() any {
				return &VaultClawback{
					BaseTx:  base(VaultClawbackTx),
					VaultID: testAmountHash256,
					Holder:  testAmountDest,
				}
			},
			newSeeded: func() any {
				return &VaultClawback{
					BaseTx:  base(VaultClawbackTx),
					VaultID: testAmountHash256,
					Holder:  testAmountDest,
					Amount:  types.XRPCurrencyAmount(10),
				}
			},
			setField: func(dst any, _ string, amount types.CurrencyAmount) {
				dst.(*VaultClawback).Amount = amount
			},
			getField: func(src any, _ string) types.CurrencyAmount {
				return src.(*VaultClawback).Amount
			},
		},
		{
			name:   "VaultDeposit",
			fields: []string{"Amount"},
			newEmpty: func() any {
				return &VaultDeposit{
					BaseTx:  base(VaultDepositTx),
					VaultID: testAmountHash256,
				}
			},
			newSeeded: func() any {
				return &VaultDeposit{
					BaseTx:  base(VaultDepositTx),
					VaultID: testAmountHash256,
					Amount:  types.XRPCurrencyAmount(10),
				}
			},
			setField: func(dst any, _ string, amount types.CurrencyAmount) {
				dst.(*VaultDeposit).Amount = amount
			},
			getField: func(src any, _ string) types.CurrencyAmount {
				return src.(*VaultDeposit).Amount
			},
		},
		{
			name:   "VaultWithdraw",
			fields: []string{"Amount"},
			newEmpty: func() any {
				return &VaultWithdraw{
					BaseTx:         base(VaultWithdrawTx),
					VaultID:        testAmountHash256,
					Destination:    &dest,
					DestinationTag: &destTag,
					CredentialIDs:  types.CredentialIDs{string(testAmountHash256)},
				}
			},
			newSeeded: func() any {
				return &VaultWithdraw{
					BaseTx:  base(VaultWithdrawTx),
					VaultID: testAmountHash256,
					Amount:  types.XRPCurrencyAmount(10),
				}
			},
			setField: func(dst any, _ string, amount types.CurrencyAmount) {
				dst.(*VaultWithdraw).Amount = amount
			},
			getField: func(src any, _ string) types.CurrencyAmount {
				return src.(*VaultWithdraw).Amount
			},
		},
	}
}

func TestTransactionCurrencyAmount_UnmarshalJSONRoundTrip(t *testing.T) {
	for _, spec := range txAmountSpecs() {
		t.Run(spec.name, func(t *testing.T) {
			kinds := []string{"XRP", "IOU", "MPT"}
			if len(spec.fields) > 1 {
				kinds = append(kinds, "mixed")
			}
			for _, kind := range kinds {
				t.Run(kind, func(t *testing.T) {
					want := spec.newEmpty()
					for i, field := range spec.fields {
						spec.setField(want, field, amountForKindAndIndex(kind, i))
					}

					encoded, err := json.Marshal(want)
					require.NoError(t, err)

					got := reflect.New(reflect.TypeOf(want).Elem()).Interface()
					require.NoError(t, json.Unmarshal(encoded, got))
					require.Equal(t, want, got)
				})
			}
		})
	}
}

func TestTransactionCurrencyAmount_UnmarshalJSONOmittedAndNull(t *testing.T) {
	for _, spec := range txAmountSpecs() {
		t.Run(spec.name, func(t *testing.T) {
			t.Run("omitted fields clear receiver", func(t *testing.T) {
				dst := spec.newSeeded()
				require.NoError(t, json.Unmarshal([]byte(`{"Sequence":7}`), dst))
				for _, field := range spec.fields {
					require.Nil(t, spec.getField(dst, field))
				}
			})

			t.Run("explicit null fields decode to nil", func(t *testing.T) {
				var parts []string
				for _, field := range spec.fields {
					parts = append(parts, `"`+field+`": null`)
				}
				payload := `{` + strings.Join(parts, ",") + `}`

				dst := spec.newSeeded()
				require.NoError(t, json.Unmarshal([]byte(payload), dst))
				for _, field := range spec.fields {
					require.Nil(t, spec.getField(dst, field))
				}
			})

			t.Run("top-level null leaves receiver unchanged", func(t *testing.T) {
				for _, fixture := range []string{"null", " \n null\t "} {
					dst := spec.newSeeded()
					before, err := json.Marshal(dst)
					require.NoError(t, err)

					unmarshaler, ok := dst.(json.Unmarshaler)
					require.True(t, ok, "%s must implement json.Unmarshaler", spec.name)
					require.NoError(t, unmarshaler.UnmarshalJSON([]byte(fixture)))
					require.NoError(t, json.Unmarshal([]byte(fixture), dst))

					after, err := json.Marshal(dst)
					require.NoError(t, err)
					require.Equal(t, string(before), string(after))
				}
			})
		})
	}
}

func TestTransactionCurrencyAmount_UnmarshalJSONErrors(t *testing.T) {
	invalidCases := []struct {
		name    string
		raw     string
		wantErr error
	}{
		{name: "invalid XRP", raw: `"bad"`, wantErr: strconv.ErrSyntax},
		{name: "array amount", raw: `[]`},
		{name: "invalid IOU value type", raw: `{"currency":"USD","value":1}`},
		{
			name:    "mixed amount fields",
			raw:     `{"currency":"USD","mpt_issuance_id":"00000001A407AF5856CE97C4D485191ACFDCB37A7DEB3EDC"}`,
			wantErr: types.ErrMixedCurrencyAmountFields,
		},
	}

	for _, spec := range txAmountSpecs() {
		t.Run(spec.name, func(t *testing.T) {
			for _, field := range spec.fields {
				for _, ic := range invalidCases {
					t.Run(field+"/"+ic.name, func(t *testing.T) {
						dst := spec.newSeeded()
						before, err := json.Marshal(dst)
						require.NoError(t, err)

						payload := `{"Sequence":99,"` + field + `":` + ic.raw + `}`
						err = json.Unmarshal([]byte(payload), dst)
						require.Error(t, err)
						require.True(t, strings.HasPrefix(err.Error(), spec.name+"."+field+": "), "unexpected error: %v", err)
						if ic.wantErr != nil {
							require.ErrorIs(t, err, ic.wantErr)
						}

						after, err := json.Marshal(dst)
						require.NoError(t, err)
						require.Equal(t, string(before), string(after))
					})
				}
			}

			t.Run("ordinary field error leaves receiver unchanged", func(t *testing.T) {
				dst := spec.newSeeded()
				before, err := json.Marshal(dst)
				require.NoError(t, err)

				err = json.Unmarshal([]byte(`{"Sequence":"bad"}`), dst)
				require.Error(t, err)

				after, err := json.Marshal(dst)
				require.NoError(t, err)
				require.Equal(t, string(before), string(after))
			})
		})
	}

	t.Run("direct UnmarshalJSON rejects non-JSON Unicode whitespace around null", func(t *testing.T) {
		var p Payment
		require.Error(t, p.UnmarshalJSON([]byte("\u00a0null")))
	})
}
