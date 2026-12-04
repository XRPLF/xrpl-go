package transaction

import (
	"encoding/json"
	"strings"
	"testing"

	binarycodec "github.com/Patel-Raj11/xrpl-go/binary-codec"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

const credentialIDBytes = 32

type withdrawalTestTx interface {
	Tx
	Validate() (bool, error)
	Flatten() FlatTransaction
}

func TestWithdrawalCredentialValidation(t *testing.T) {
	id := strings.Repeat("AB", credentialIDBytes)
	tests := []struct {
		name  string
		ids   types.CredentialIDs
		valid bool
	}{
		{"absent", nil, true},
		{"empty", types.CredentialIDs{}, false},
		{"one", types.CredentialIDs{id}, true},
		{"duplicate case", types.CredentialIDs{id, strings.ToLower(id)}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			txs := []withdrawalTestTx{
				&VaultWithdraw{
					BaseTx:        BaseTx{TransactionType: VaultWithdrawTx, Account: "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es"},
					VaultID:       types.Hash256(id),
					Amount:        types.XRPCurrencyAmount(1),
					CredentialIDs: tc.ids,
				},
				&LoanBrokerCoverWithdraw{
					BaseTx:        BaseTx{TransactionType: LoanBrokerCoverWithdrawTx, Account: "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es"},
					LoanBrokerID:  id,
					Amount:        types.XRPCurrencyAmount(1),
					CredentialIDs: tc.ids,
				},
			}
			for _, tx := range txs {
				t.Run(tx.TxType().String(), func(t *testing.T) {
					ok, err := tx.Validate()
					require.Equal(t, tc.valid, ok)
					if tc.valid {
						require.NoError(t, err)
					} else {
						require.ErrorIs(t, err, ErrInvalidCredentialIDs)
						require.ErrorContains(t, err, "1 to 8 distinct, nonzero 256-bit hexadecimal IDs")
					}
				})
			}
		})
	}
}

func TestWithdrawalCredentialsJSON(t *testing.T) {
	const id = "ABABABABABABABABABABABABABABABABABABABABABABABABABABABABABABABAB"
	tests := []struct {
		name       string
		ids        types.CredentialIDs
		vaultJSON  string
		brokerJSON string
	}{
		{
			name:       "absent",
			vaultJSON:  `{"Account":"","TransactionType":"","VaultID":"","Amount":null}`,
			brokerJSON: `{"Account":"","TransactionType":"","LoanBrokerID":"","Amount":null}`,
		},
		{
			name:       "explicit empty preserved",
			ids:        types.CredentialIDs{},
			vaultJSON:  `{"Account":"","TransactionType":"","VaultID":"","Amount":null,"CredentialIDs":[]}`,
			brokerJSON: `{"Account":"","TransactionType":"","LoanBrokerID":"","Amount":null,"CredentialIDs":[]}`,
		},
		{
			name:       "one credential",
			ids:        types.CredentialIDs{id},
			vaultJSON:  `{"Account":"","TransactionType":"","VaultID":"","Amount":null,"CredentialIDs":["` + id + `"]}`,
			brokerJSON: `{"Account":"","TransactionType":"","LoanBrokerID":"","Amount":null,"CredentialIDs":["` + id + `"]}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Run("VaultWithdraw", func(t *testing.T) {
				want := VaultWithdraw{CredentialIDs: tc.ids}
				var decoded VaultWithdraw
				require.NoError(t, json.Unmarshal([]byte(tc.vaultJSON), &decoded))
				require.Equal(t, want, decoded)
				data, err := json.Marshal(want)
				require.NoError(t, err)
				require.JSONEq(t, tc.vaultJSON, string(data))
			})
			t.Run("LoanBrokerCoverWithdraw", func(t *testing.T) {
				want := LoanBrokerCoverWithdraw{CredentialIDs: tc.ids}
				var decoded LoanBrokerCoverWithdraw
				require.NoError(t, json.Unmarshal([]byte(tc.brokerJSON), &decoded))
				require.Equal(t, want, decoded)
				data, err := json.Marshal(want)
				require.NoError(t, err)
				require.JSONEq(t, tc.brokerJSON, string(data))
			})
		})
	}
}

func TestWithdrawalCredentialsFlattenPresence(t *testing.T) {
	vault := VaultWithdraw{}
	broker := LoanBrokerCoverWithdraw{}
	require.NotContains(t, vault.Flatten(), "CredentialIDs")
	require.NotContains(t, broker.Flatten(), "CredentialIDs")

	vault.CredentialIDs = types.CredentialIDs{}
	broker.CredentialIDs = types.CredentialIDs{}
	require.Equal(t, []string{}, vault.Flatten()["CredentialIDs"])
	require.Equal(t, []string{}, broker.Flatten()["CredentialIDs"])
}

func TestWithdrawalCredentialsBinaryRoundTrip(t *testing.T) {
	const signingPrefix = "53545800" // "STX\x00", the single-signing prefix.
	id := strings.Repeat("AB", credentialIDBytes)
	ids := types.CredentialIDs{id, strings.Repeat("CD", credentialIDBytes)}
	txs := []withdrawalTestTx{
		&VaultWithdraw{
			BaseTx:        BaseTx{Account: "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es"},
			VaultID:       types.Hash256(id),
			Amount:        types.XRPCurrencyAmount(1),
			CredentialIDs: ids,
		},
		&LoanBrokerCoverWithdraw{
			BaseTx:        BaseTx{Account: "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es"},
			LoanBrokerID:  id,
			Amount:        types.XRPCurrencyAmount(1),
			CredentialIDs: ids,
		},
	}
	for _, tx := range txs {
		t.Run(tx.TxType().String(), func(t *testing.T) {
			flat := tx.Flatten()
			blob, err := binarycodec.Encode(flat)
			require.NoError(t, err)
			decoded, err := binarycodec.Decode(blob)
			require.NoError(t, err)
			require.Equal(t, []string(ids), decoded["CredentialIDs"])
			require.Equal(t, map[string]any(flat), decoded)
			signing, err := binarycodec.EncodeForSigning(flat)
			require.NoError(t, err)
			require.Equal(t, signingPrefix+blob, signing)
		})
	}
}
