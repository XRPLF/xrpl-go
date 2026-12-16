package path_test

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/path"

	pathtypes "github.com/XRPLF/xrpl-go/xrpl/queries/path/types"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestBookOffersRequest(t *testing.T) {
	s := path.BookOffersRequest{
		Taker: "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
		TakerGets: ledger.Asset{
			Currency: "XRP",
		},
		TakerPays: ledger.Asset{
			Currency: "USD",
			Issuer:   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
		},
		Limit: 10,
	}
	j := `{
	"taker_gets": {
		"currency": "XRP"
	},
	"taker_pays": {
		"currency": "USD",
		"issuer": "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B"
	},
	"taker": "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
	"limit": 10
}`

	if err := testutil.Serialize(t, s, j); err != nil {
		t.Error(err)
	}
}

func TestBookOffersRequestWithDomain(t *testing.T) {
	domain := "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"
	s := path.BookOffersRequest{
		Taker: "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
		TakerGets: ledger.Asset{
			Currency: "XRP",
		},
		TakerPays: ledger.Asset{
			Currency: "USD",
			Issuer:   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
		},
		Limit:  10,
		Domain: &domain,
	}
	j := `{
	"taker_gets": {
		"currency": "XRP"
	},
	"taker_pays": {
		"currency": "USD",
		"issuer": "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B"
	},
	"taker": "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
	"limit": 10,
	"domain": "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"
}`

	if err := testutil.Serialize(t, s, j); err != nil {
		t.Error(err)
	}
}

func bookOffersResponseFixture() (path.BookOffersResponse, string) {
	s := path.BookOffersResponse{
		LedgerCurrentIndex: 7035305,
		LedgerIndex:        7035305,
		LedgerHash:         "123",
		Validated:          new(true),
		Offers: []pathtypes.BookOffer{
			{
				Account:           "rM3X3QSr8icjTGpaF52dozhbT2BZSXJQYM",
				BookDirectory:     "7E5F614417C2D0A7CEFEB73C4AA773ED5B078DE2B5771F6D55055E4C405218EB",
				BookNode:          "0000000000000000",
				Flags:             0,
				LedgerEntryType:   ledger.OfferEntry,
				OwnerNode:         "0000000000000AE0",
				PreviousTxnID:     "6956221794397C25A53647182E5C78A439766D600724074C99D78982E37599F1",
				PreviousTxnLgrSeq: 7022646,
				Sequence:          264542,
				TakerGets:         types.IssuedCurrencyAmount{Issuer: "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B", Currency: "EUR", Value: "17.90363633316433"},
				TakerPays:         types.IssuedCurrencyAmount{Issuer: "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B", Currency: "USD", Value: "27.05340557506234"},
				Quality:           "1.511056473200875",
				OwnerFunds:        "100",
				TakerGetsFunded:   types.XRPCurrencyAmount(1000000),
				TakerPaysFunded:   types.XRPCurrencyAmount(100),
			},
			{
				Account:           "rhsxKNyN99q6vyYCTHNTC1TqWCeHr7PNgp",
				BookDirectory:     "7E5F614417C2D0A7CEFEB73C4AA773ED5B078DE2B5771F6D5505DCAA8FE12000",
				BookNode:          "0000000000000000",
				Flags:             131072,
				LedgerEntryType:   ledger.OfferEntry,
				OwnerNode:         "0000000000000001",
				PreviousTxnID:     "8AD748CD489F7FF34FCD4FB73F77F1901E27A6EFA52CCBB0CCDAAB934E5E754D",
				PreviousTxnLgrSeq: 7007546,
				Sequence:          265,
				TakerGets:         types.IssuedCurrencyAmount{Issuer: "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B", Currency: "EUR", Value: "2.542743233917848"},
				TakerPays:         types.IssuedCurrencyAmount{Issuer: "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B", Currency: "USD", Value: "4.19552633596446"},
				Quality:           "1.65",
			},
		},
	}
	j := `{
	"ledger_current_index": 7035305,
	"ledger_index": 7035305,
	"ledger_hash": "123",
	"offers": [
		{
			"Flags": 0,
			"LedgerEntryType": "Offer",
			"Account": "rM3X3QSr8icjTGpaF52dozhbT2BZSXJQYM",
			"BookDirectory": "7E5F614417C2D0A7CEFEB73C4AA773ED5B078DE2B5771F6D55055E4C405218EB",
			"BookNode": "0000000000000000",
			"OwnerNode": "0000000000000AE0",
			"PreviousTxnID": "6956221794397C25A53647182E5C78A439766D600724074C99D78982E37599F1",
			"PreviousTxnLgrSeq": 7022646,
			"Sequence": 264542,
			"TakerPays": {
				"issuer": "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
				"currency": "USD",
				"value": "27.05340557506234"
			},
			"TakerGets": {
				"issuer": "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
				"currency": "EUR",
				"value": "17.90363633316433"
			},
			"owner_funds": "100",
			"taker_gets_funded": "1000000",
			"taker_pays_funded": "100",
			"quality": "1.511056473200875"
		},
		{
			"Flags": 131072,
			"LedgerEntryType": "Offer",
			"Account": "rhsxKNyN99q6vyYCTHNTC1TqWCeHr7PNgp",
			"BookDirectory": "7E5F614417C2D0A7CEFEB73C4AA773ED5B078DE2B5771F6D5505DCAA8FE12000",
			"BookNode": "0000000000000000",
			"OwnerNode": "0000000000000001",
			"PreviousTxnID": "8AD748CD489F7FF34FCD4FB73F77F1901E27A6EFA52CCBB0CCDAAB934E5E754D",
			"PreviousTxnLgrSeq": 7007546,
			"Sequence": 265,
			"TakerPays": {
				"issuer": "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
				"currency": "USD",
				"value": "4.19552633596446"
			},
			"TakerGets": {
				"issuer": "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
				"currency": "EUR",
				"value": "2.542743233917848"
			},
			"quality": "1.65"
		}
	],
	"validated": true
}`
	return s, j
}

func TestBookOffersResponseSerialize(t *testing.T) {
	value, payload := bookOffersResponseFixture()
	require.NoError(t, testutil.Serialize(t, value, payload))
}

func TestBookOffersResponseJSONDecode(t *testing.T) {
	want, payload := bookOffersResponseFixture()
	var got path.BookOffersResponse
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&got))
	require.Equal(t, want, got)
}

func TestBookOffersResponseClientDecode(t *testing.T) {
	want, payload := bookOffersResponseFixture()
	var data map[string]any
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&data))
	var got path.BookOffersResponse
	require.NoError(t, clientinternal.DecodeResultInto(data, &got))
	require.Equal(t, want, got)
}

func TestBookOffersMPTLedgerSpecifierAndDomainOfferFields(t *testing.T) {
	req := path.BookOffersRequest{
		TakerGets:   ledger.Asset{MPTIssuanceID: "00000123456789ABCDEF0123456789ABCDEF0123456789AB"},
		TakerPays:   ledger.Asset{Currency: "XRP"},
		LedgerIndex: common.Validated,
	}
	require.NoError(t, req.Validate())
	encoded, err := json.Marshal(req)
	require.NoError(t, err)
	require.JSONEq(t, `{
		"taker_gets": {"mpt_issuance_id": "00000123456789ABCDEF0123456789ABCDEF0123456789AB"},
		"taker_pays": {"currency": "XRP"},
		"ledger_index": "validated"
	}`, string(encoded))

	badReq := path.BookOffersRequest{
		TakerGets: ledger.Asset{
			Currency:      "USD",
			MPTIssuanceID: "00000123456789ABCDEF0123456789ABCDEF0123456789AB",
		},
		TakerPays: ledger.Asset{Currency: "XRP"},
	}
	require.ErrorIs(t, badReq.Validate(), common.ErrConflictingBookAsset)

	payload := `{
  "ledger_index": 100,
  "validated": true,
  "offers": [
    {
      "Account": "rM3X3QSr8icjTGpaF52dozhbT2BZSXJQYM",
      "LedgerEntryType": "Offer",
      "DomainID": "0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF",
      "AdditionalBooks": [
        {
          "Book": {
            "BookDirectory": "7E5F614417C2D0A7CEFEB73C4AA773ED5B078DE2B5771F6D55055E4C405218EB",
            "BookNode": "0000000000000000"
          }
        }
      ]
    }
  ]
}`
	var raw map[string]any
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&raw))

	var got path.BookOffersResponse
	require.NoError(t, clientinternal.DecodeResultInto(raw, &got))
	require.Len(t, got.Offers, 1)
	require.NotNil(t, got.Offers[0].DomainID)
	require.Equal(t, "0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF", *got.Offers[0].DomainID)
	require.Len(t, got.Offers[0].AdditionalBooks, 1)
	require.Equal(t, "7E5F614417C2D0A7CEFEB73C4AA773ED5B078DE2B5771F6D55055E4C405218EB", got.Offers[0].AdditionalBooks[0].Book.BookDirectory)
}

func TestBookOffersRequestUnmarshalLedgerIndex(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    common.LedgerSpecifier
		wantErr error
	}{
		{
			name:    "numeric ledger index",
			payload: `{"taker_gets":{"currency":"XRP"},"taker_pays":{"currency":"USD"},"ledger_index":54300932}`,
			want:    common.LedgerIndex(54300932),
		},
		{
			name:    "named ledger specifier",
			payload: `{"taker_gets":{"currency":"XRP"},"taker_pays":{"currency":"USD"},"ledger_index":"validated"}`,
			want:    common.Validated,
		},
		{
			name:    "invalid named ledger specifier",
			payload: `{"taker_gets":{"currency":"XRP"},"taker_pays":{"currency":"USD"},"ledger_index":"bogus"}`,
			wantErr: common.ErrInvalidLedgerSpecifier,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got path.BookOffersRequest
			err := json.Unmarshal([]byte(tt.payload), &got)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got.LedgerIndex)
		})
	}

	existing := path.BookOffersRequest{Taker: "rKeep", LedgerIndex: common.Closed}
	require.NoError(t, json.Unmarshal([]byte(`null`), &existing))
	require.Equal(t, path.BookOffersRequest{Taker: "rKeep", LedgerIndex: common.Closed}, existing)

	var nilReq *path.BookOffersRequest
	require.ErrorIs(t, nilReq.Validate(), pathtypes.ErrInvalidBookOffersRequest)
	var inv *json.InvalidUnmarshalError
	require.ErrorAs(t, nilReq.UnmarshalJSON([]byte(`{}`)), &inv)

	var nilOffer *pathtypes.BookOffer
	require.ErrorAs(t, nilOffer.UnmarshalJSON([]byte(`{}`)), &inv)

	existingOffer := pathtypes.BookOffer{Account: "rKeep", TakerGets: types.XRPCurrencyAmount(10)}
	require.NoError(t, json.Unmarshal([]byte(`null`), &existingOffer))
	require.Equal(t, pathtypes.BookOffer{Account: "rKeep", TakerGets: types.XRPCurrencyAmount(10)}, existingOffer)
}
