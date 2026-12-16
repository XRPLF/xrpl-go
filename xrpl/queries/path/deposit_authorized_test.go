package path_test

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/path"
	pathtypes "github.com/XRPLF/xrpl-go/xrpl/queries/path/types"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestDepositAuthorizedRequest(t *testing.T) {
	s := path.DepositAuthorizedRequest{
		SourceAccount:      "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
		DestinationAccount: "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
		LedgerIndex:        common.Validated,
		Credentials:        []string{"7DB0788C020F02780A673DC74757F23823FA3014C1866E72CC4CD8B226CD6EF4"},
	}

	j := `{
	"source_account": "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
	"destination_account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
	"ledger_index": "validated",
	"credentials": [
		"7DB0788C020F02780A673DC74757F23823FA3014C1866E72CC4CD8B226CD6EF4"
	]
}`

	require.NoError(t, s.Validate())
	if err := testutil.Serialize(t, s, j); err != nil {
		t.Error(err)
	}

	// Nil credentials omit the field cleanly.
	noCreds, err := json.Marshal(&path.DepositAuthorizedRequest{
		SourceAccount:      "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
		DestinationAccount: "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
	})
	require.NoError(t, err)
	require.NotContains(t, string(noCreds), "credentials")

	// Clio accepts both ledger_hash and ledger_index (prioritizing ledger_hash).
	require.NoError(t, (&path.DepositAuthorizedRequest{LedgerHash: "AA", LedgerIndex: common.Validated}).Validate())

	// Validate rejects nil receiver and empty/malformed/duplicate/zero/>8 credentials.
	var nilReq *path.DepositAuthorizedRequest
	require.ErrorIs(t, nilReq.Validate(), pathtypes.ErrInvalidDepositAuthorizedRequest)
	require.ErrorIs(t, (&path.DepositAuthorizedRequest{Credentials: types.CredentialIDs{}}).Validate(), pathtypes.ErrInvalidCredentials)
	require.ErrorIs(t, (&path.DepositAuthorizedRequest{Credentials: types.CredentialIDs{"bad"}}).Validate(), pathtypes.ErrInvalidCredentials)
	require.ErrorIs(t, (&path.DepositAuthorizedRequest{Credentials: types.CredentialIDs{"0000000000000000000000000000000000000000000000000000000000000000"}}).Validate(), pathtypes.ErrInvalidCredentials)
	dup := "7DB0788C020F02780A673DC74757F23823FA3014C1866E72CC4CD8B226CD6EF4"
	require.ErrorIs(t, (&path.DepositAuthorizedRequest{Credentials: types.CredentialIDs{dup, strings.ToLower(dup)}}).Validate(), pathtypes.ErrInvalidCredentials)
	tooMany := make(types.CredentialIDs, 9)
	for i := range tooMany {
		tooMany[i] = strings.Repeat("0", 62) + string([]byte{'0', byte('1' + i)})
	}
	require.ErrorIs(t, (&path.DepositAuthorizedRequest{Credentials: tooMany}).Validate(), pathtypes.ErrInvalidCredentials)
}

func depositAuthorizedResponseFixture() (path.DepositAuthorizedResponse, string) {
	s := path.DepositAuthorizedResponse{
		DepositAuthorized:  true,
		DestinationAccount: "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
		LedgerHash:         "BD03A10653ED9D77DCA859B7A735BF0580088A8F287FA2C5403E0A19C58EF322",
		LedgerIndex:        8,
		LedgerCurrentIndex: 9,
		SourceAccount:      "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
		Credentials:        []string{"7DB0788C020F02780A673DC74757F23823FA3014C1866E72CC4CD8B226CD6EF4"},
		Validated:          true,
	}
	j := `{
	"deposit_authorized": true,
	"destination_account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
	"ledger_hash": "BD03A10653ED9D77DCA859B7A735BF0580088A8F287FA2C5403E0A19C58EF322",
	"ledger_index": 8,
	"ledger_current_index": 9,
	"source_account": "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
	"credentials": [
		"7DB0788C020F02780A673DC74757F23823FA3014C1866E72CC4CD8B226CD6EF4"
	],
	"validated": true
}`
	return s, j
}

func TestDepositAuthorizedResponseSerialize(t *testing.T) {
	value, payload := depositAuthorizedResponseFixture()
	require.NoError(t, testutil.Serialize(t, value, payload))
}

func TestDepositAuthorizedResponseJSONDecode(t *testing.T) {
	want, payload := depositAuthorizedResponseFixture()
	var got path.DepositAuthorizedResponse
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&got))
	require.Equal(t, want, got)
}

func TestDepositAuthorizedResponseClientDecode(t *testing.T) {
	want, payload := depositAuthorizedResponseFixture()
	var data map[string]any
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&data))
	var got path.DepositAuthorizedResponse
	require.NoError(t, clientinternal.DecodeResultInto(data, &got))
	require.Equal(t, want, got)
}
