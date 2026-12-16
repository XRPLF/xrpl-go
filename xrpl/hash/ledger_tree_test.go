package hash

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestLedgerHeader(t *testing.T) {
	tests := []struct {
		name    string
		header  LedgerHeaderData
		want    string
		wantErr error
	}{
		{
			name: "pass - ledger 15202439 header (xrpl.js hashLedger fixture)",
			header: LedgerHeaderData{
				LedgerIndex:         15202439,
				TotalCoins:          "99998831688050493",
				ParentHash:          "12724A65B030C15A1573AA28B1BBB5DF3DA4589AA3623675A31CAE69B23B1C4E",
				TransactionHash:     "325EACC5271322539EEEC2D6A5292471EF1B3E72AE7180533EFC3B8F0AD435C8",
				AccountHash:         "D9ABF622DA26EEEE48203085D4BC23B0F77DC6F8724AC33D975DA3CA492D2E44",
				ParentCloseTime:     492656460,
				CloseTime:           492656470,
				CloseTimeResolution: 10,
				CloseFlags:          0,
			},
			want: "F4D865D83EB88C1A1911B9E90641919A1314F36E1B099F8E95FE3B7C77BE3349",
		},
		{
			name: "pass - ledger 38129 header",
			header: LedgerHeaderData{
				LedgerIndex:         38129,
				TotalCoins:          "99999999999996310",
				ParentHash:          "3401E5B2E5D3A53EB0891088A5F2D9364BBB6CE5B37A337D2C0660DAF9C4175E",
				TransactionHash:     "DB83BF807416C5B3499A73130F843CF615AB8E797D79FE7D330ADF1BFA93951A",
				AccountHash:         "2C23D15B6B549123FB351E4B5CDE81C564318EB845449CD43C3EA7953C4DB452",
				ParentCloseTime:     410424200,
				CloseTime:           410424200,
				CloseTimeResolution: 10,
				CloseFlags:          0,
			},
			want: "E6DB7365949BF9814D76BCC730B01818EB9136A89DB224F3F9F5AAE4569D758E",
		},
		{
			name: "fail - zero ledger_index",
			header: LedgerHeaderData{
				LedgerIndex:         0,
				TotalCoins:          "100",
				ParentHash:          zeroHashHex,
				TransactionHash:     zeroHashHex,
				AccountHash:         zeroHashHex,
				CloseTimeResolution: 10,
			},
			wantErr: ErrInvalidLedgerHeader,
		},
		{
			name: "fail - zero close_time_resolution",
			header: LedgerHeaderData{
				LedgerIndex:         1,
				TotalCoins:          "100",
				ParentHash:          zeroHashHex,
				TransactionHash:     zeroHashHex,
				AccountHash:         zeroHashHex,
				CloseTimeResolution: 0,
			},
			wantErr: ErrInvalidLedgerHeader,
		},
		{
			name: "fail - invalid total_coins",
			header: LedgerHeaderData{
				LedgerIndex:         1,
				TotalCoins:          "not-a-number",
				ParentHash:          zeroHashHex,
				TransactionHash:     zeroHashHex,
				AccountHash:         zeroHashHex,
				CloseTimeResolution: 10,
			},
			wantErr: ErrInvalidLedgerHeader,
		},
		{
			name: "fail - invalid parent_hash length",
			header: LedgerHeaderData{
				LedgerIndex:         1,
				TotalCoins:          "100",
				ParentHash:          "ABCD",
				TransactionHash:     zeroHashHex,
				AccountHash:         zeroHashHex,
				CloseTimeResolution: 10,
			},
			wantErr: ErrInvalidLedgerHeader,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := LedgerHeader(tt.header)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Empty(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestLedgerHeaderUnmarshalJSON(t *testing.T) {
	const v1HeaderJSON = `{
		"account_hash": "D9ABF622DA26EEEE48203085D4BC23B0F77DC6F8724AC33D975DA3CA492D2E44",
		"close_time": 492656470,
		"parent_close_time": 492656460,
		"close_flags": 0,
		"ledger_index": "15202439",
		"close_time_resolution": 10,
		"parent_hash": "12724A65B030C15A1573AA28B1BBB5DF3DA4589AA3623675A31CAE69B23B1C4E",
		"total_coins": "99998831688050493",
		"transaction_hash": "325EACC5271322539EEEC2D6A5292471EF1B3E72AE7180533EFC3B8F0AD435C8"
	}`

	var header LedgerHeaderData
	require.NoError(t, json.Unmarshal([]byte(v1HeaderJSON), &header))
	require.Equal(t, LedgerIndex(15202439), header.LedgerIndex)

	got, err := LedgerHeader(header)
	require.NoError(t, err)
	require.Equal(t, "F4D865D83EB88C1A1911B9E90641919A1314F36E1B099F8E95FE3B7C77BE3349", got)

	var invalidHeader LedgerHeaderData
	err = json.Unmarshal([]byte(`{"ledger_index":"not-a-number"}`), &invalidHeader)
	require.ErrorIs(t, err, ErrInvalidLedgerHeader)

	err = json.Unmarshal([]byte(`{"ledger_index":null}`), &invalidHeader)
	require.ErrorIs(t, err, ErrInvalidLedgerHeader)

	var nilIndex *LedgerIndex
	require.ErrorIs(t, nilIndex.UnmarshalJSON([]byte(`1`)), ErrInvalidLedgerHeader)
	require.ErrorIs(t, nilIndex.UnmarshalJSON([]byte(`"1"`)), ErrInvalidLedgerHeader)

	var directIndex LedgerIndex
	require.ErrorIs(t, directIndex.UnmarshalJSON([]byte(``)), ErrInvalidLedgerHeader)
	require.ErrorIs(t, directIndex.UnmarshalJSON([]byte(`null`)), ErrInvalidLedgerHeader)

	// Unmarshaling an empty object must preserve existing fields including LedgerIndex.
	preserved := LedgerHeaderData{LedgerIndex: 15202439}
	require.NoError(t, json.Unmarshal([]byte(`{}`), &preserved))
	require.Equal(t, LedgerIndex(15202439), preserved.LedgerIndex)
}

func TestLedgerDataJSONRoundTripAndPreservation(t *testing.T) {
	// Non-nil empty slices must survive JSON round-trip (e.g. ledger 40000 with empty transactions).
	original := LedgerData{
		LedgerHeaderData: LedgerHeaderData{
			LedgerIndex:         40000,
			TotalCoins:          "100000000000000000",
			ParentHash:          zeroHashHex,
			TransactionHash:     zeroHashHex,
			AccountHash:         zeroHashHex,
			ParentCloseTime:     0,
			CloseTime:           10,
			CloseTimeResolution: 10,
			CloseFlags:          0,
		},
		Transactions: []map[string]any{},
		AccountState: []map[string]any{},
	}

	encoded, err := json.Marshal(original)
	require.NoError(t, err)
	require.Contains(t, string(encoded), `"transactions":[]`)
	require.Contains(t, string(encoded), `"accountState":[]`)

	var roundTripped LedgerData
	require.NoError(t, json.Unmarshal(encoded, &roundTripped))
	require.NotNil(t, roundTripped.Transactions)
	require.NotNil(t, roundTripped.AccountState)
	require.Empty(t, roundTripped.Transactions)
	require.Empty(t, roundTripped.AccountState)

	_, err = Ledger(roundTripped)
	require.NoError(t, err)

	// Nil slices must still be omitted when marshaled.
	nilTrees := LedgerData{LedgerHeaderData: original.LedgerHeaderData}
	encodedNil, err := json.Marshal(nilTrees)
	require.NoError(t, err)
	require.NotContains(t, string(encodedNil), `"transactions"`)
	require.NotContains(t, string(encodedNil), `"accountState"`)

	// Unmarshaling {} into an existing LedgerData preserves LedgerIndex, Transactions, and AccountState.
	existing := LedgerData{
		LedgerHeaderData: LedgerHeaderData{LedgerIndex: 40000},
		Transactions:     []map[string]any{{"TransactionType": "Payment"}},
		AccountState:     []map[string]any{{"LedgerEntryType": "AccountRoot"}},
	}
	require.NoError(t, json.Unmarshal([]byte(`{}`), &existing))
	require.Equal(t, LedgerIndex(40000), existing.LedgerIndex)
	require.Len(t, existing.Transactions, 1)
	require.Len(t, existing.AccountState, 1)

	// Explicit null clears existing slices while preserving LedgerIndex.
	require.NoError(t, json.Unmarshal([]byte(`{"transactions":null,"accountState":null}`), &existing))
	require.Equal(t, LedgerIndex(40000), existing.LedgerIndex)
	require.Nil(t, existing.Transactions)
	require.Nil(t, existing.AccountState)
}

func TestTxTree(t *testing.T) {
	const ledger38129TxJSON = `{"Account":"r3kmLJN5D28dHuH8vZNUZpMC43pEHpaocV","Amount":"10000000000","Destination":"rLQBHVhFnaC5gLEkgr6HgBJJ3bgeZHg9cj","Fee":"10","Flags":0,"Sequence":62,"SigningPubKey":"034AADB09CFF4A4804073701EC53C3510CDC95917C2BB0150FB742D0C66E6CEE9E","TransactionType":"Payment","TxnSignature":"3045022022EB32AECEF7C644C891C19F87966DF9C62B1F34BABA6BE774325E4BB8E2DD62022100A51437898C28C2B297112DF8131F2BB39EA5FE613487DDD611525F1796264639","hash":"3B1A4E1C9BB6A7208EB146BCDB86ECEA6068ED01466D933528CA2B4C64F753EF","metaData":{"AffectedNodes":[{"CreatedNode":{"LedgerEntryType":"AccountRoot","LedgerIndex":"4C6ACBD635B0F07101F7FA25871B0925F8836155462152172755845CE691C49E","NewFields":{"Account":"rLQBHVhFnaC5gLEkgr6HgBJJ3bgeZHg9cj","Balance":"10000000000","Sequence":1}}},{"ModifiedNode":{"FinalFields":{"Account":"r3kmLJN5D28dHuH8vZNUZpMC43pEHpaocV","Balance":"981481999380","Flags":0,"OwnerCount":0,"Sequence":63},"LedgerEntryType":"AccountRoot","LedgerIndex":"B33FDD5CF3445E1A7F2BE9B06336BEBD73A5E3EE885D3EF93F7E3E2992E46F1A","PreviousFields":{"Balance":"991481999390","Sequence":62},"PreviousTxnID":"2485FDC606352F1B0785DA5DE96FB9DBAF43EB60ECBB01B7F6FA970F512CDA5F","PreviousTxnLgrSeq":31317}}],"TransactionIndex":0,"TransactionResult":"tesSUCCESS"}}`

	var tx map[string]any
	require.NoError(t, json.Unmarshal([]byte(ledger38129TxJSON), &tx))

	var txWithMetaKey map[string]any
	require.NoError(t, json.Unmarshal([]byte(ledger38129TxJSON), &txWithMetaKey))
	txWithMetaKey["meta"] = txWithMetaKey["metaData"]
	delete(txWithMetaKey, "metaData")

	// API v2 format: tx_json + meta, with DeliverMax instead of Amount.
	var v2TxBody map[string]any
	require.NoError(t, json.Unmarshal([]byte(ledger38129TxJSON), &v2TxBody))
	v2Meta := v2TxBody["metaData"]
	delete(v2TxBody, "metaData")
	v2TxBody["DeliverMax"] = v2TxBody["Amount"]
	delete(v2TxBody, "Amount")
	v2DeliverMaxTx := map[string]any{
		"tx_json":        v2TxBody,
		"meta":           v2Meta,
		"hash":           "3B1A4E1C9BB6A7208EB146BCDB86ECEA6068ED01466D933528CA2B4C64F753EF",
		"ledger_hash":    "3401E5B2E5D3A53EB0891088A5F2D9364BBB6CE5B37A337D2C0660DAF9C4175E",
		"ledger_index":   uint32(38129),
		"validated":      true,
		"close_time_iso": "2013-01-02T16:25:30Z",
		"ctid":           "C00094F100000000",
	}

	v2ForgedTopLevelAmountTx := map[string]any{
		"tx_json": v2TxBody,
		"meta":    v2Meta,
		"Amount":  "999999999999",
	}

	v2ForgedTopLevelOptionalFieldTx := map[string]any{
		"tx_json":        v2TxBody,
		"meta":           v2Meta,
		"DestinationTag": uint32(42),
	}

	v2NonObjectTxJSON := map[string]any{
		"tx_json": "not-an-object",
		"meta":    v2Meta,
	}

	var conflictingMetaTx map[string]any
	require.NoError(t, json.Unmarshal([]byte(ledger38129TxJSON), &conflictingMetaTx))
	conflictingMetaTx["meta"] = map[string]any{"TransactionResult": "tecCLAIMED"}

	var v2ConflictingDeliverMaxBody map[string]any
	require.NoError(t, json.Unmarshal([]byte(ledger38129TxJSON), &v2ConflictingDeliverMaxBody))
	v2ConflictingMeta := v2ConflictingDeliverMaxBody["metaData"]
	delete(v2ConflictingDeliverMaxBody, "metaData")
	v2ConflictingDeliverMaxBody["DeliverMax"] = "999999"
	v2ConflictingDeliverMaxTx := map[string]any{
		"tx_json": v2ConflictingDeliverMaxBody,
		"meta":    v2ConflictingMeta,
	}

	var missingMetaTx map[string]any
	require.NoError(t, json.Unmarshal([]byte(ledger38129TxJSON), &missingMetaTx))
	delete(missingMetaTx, "metaData")

	var nilMetaTx map[string]any
	require.NoError(t, json.Unmarshal([]byte(ledger38129TxJSON), &nilMetaTx))
	nilMetaTx["metaData"] = nil

	var typedNilMetaTx map[string]any
	require.NoError(t, json.Unmarshal([]byte(ledger38129TxJSON), &typedNilMetaTx))
	typedNilMetaTx["metaData"] = map[string]any(nil)

	var nilMetaWithFallbackTx map[string]any
	require.NoError(t, json.Unmarshal([]byte(ledger38129TxJSON), &nilMetaWithFallbackTx))
	nilMetaWithFallbackTx["meta"] = nilMetaWithFallbackTx["metaData"]
	nilMetaWithFallbackTx["metaData"] = nil

	var unsignedTx map[string]any
	require.NoError(t, json.Unmarshal([]byte(ledger38129TxJSON), &unsignedTx))
	delete(unsignedTx, "SigningPubKey")
	delete(unsignedTx, "TxnSignature")

	var txWithSyntheticMeta map[string]any
	require.NoError(t, json.Unmarshal([]byte(ledger38129TxJSON), &txWithSyntheticMeta))
	txWithSyntheticMeta["metaData"].(map[string]any)["delivered_amount"] = "10000000000"
	txWithSyntheticMeta["metaData"].(map[string]any)["nftoken_id"] = "000800006203F49C21D5D6E022CB16DE3538F248662FC73C29ABA6A90000000D"

	var txWithOwnerFunds map[string]any
	require.NoError(t, json.Unmarshal([]byte(ledger38129TxJSON), &txWithOwnerFunds))
	txWithOwnerFunds["owner_funds"] = "50000000"

	var corruptTx map[string]any
	require.NoError(t, json.Unmarshal([]byte(ledger38129TxJSON), &corruptTx))
	corruptTx["Amount"] = "12000000000"

	tests := []struct {
		name    string
		txs     []map[string]any
		want    string
		wantErr error
	}{
		{
			name: "pass - empty tx list returns zero hash",
			txs:  []map[string]any{},
			want: zeroHashHex,
		},
		{
			name: "pass - ledger 38129 transaction tree",
			txs:  []map[string]any{tx},
			want: "DB83BF807416C5B3499A73130F843CF615AB8E797D79FE7D330ADF1BFA93951A",
		},
		{
			name: "pass - metadata under API v2 meta key",
			txs:  []map[string]any{txWithMetaKey},
			want: "DB83BF807416C5B3499A73130F843CF615AB8E797D79FE7D330ADF1BFA93951A",
		},
		{
			name: "pass - nil metaData falls back to API v2 meta key",
			txs:  []map[string]any{nilMetaWithFallbackTx},
			want: "DB83BF807416C5B3499A73130F843CF615AB8E797D79FE7D330ADF1BFA93951A",
		},
		{
			name:    "fail - unsigned transaction rejected",
			txs:     []map[string]any{unsignedTx},
			wantErr: ErrNonSignedTransaction,
		},
		{
			name: "pass - API v2 Payment with DeliverMax and no Amount",
			txs:  []map[string]any{v2DeliverMaxTx},
			want: "DB83BF807416C5B3499A73130F843CF615AB8E797D79FE7D330ADF1BFA93951A",
		},
		{
			name:    "fail - API v2 Payment with conflicting Amount and DeliverMax",
			txs:     []map[string]any{v2ConflictingDeliverMaxTx},
			wantErr: ErrAmountAndDeliverMaxMustBeIdentical,
		},
		{
			name:    "fail - API v2 tx_json with forged top-level Amount rejected",
			txs:     []map[string]any{v2ForgedTopLevelAmountTx},
			wantErr: ErrInvalidTransactionEnvelope,
		},
		{
			name:    "fail - API v2 tx_json with forged optional top-level field not in tx_json rejected",
			txs:     []map[string]any{v2ForgedTopLevelOptionalFieldTx},
			wantErr: ErrInvalidTransactionEnvelope,
		},
		{
			name:    "fail - non-object tx_json rejected",
			txs:     []map[string]any{v2NonObjectTxJSON},
			wantErr: ErrInvalidTransactionEnvelope,
		},
		{
			name:    "fail - conflicting non-nil metaData and meta rejected",
			txs:     []map[string]any{conflictingMetaTx},
			wantErr: ErrInvalidTransactionMetadata,
		},
		{
			name: "pass - synthetic RPC metadata fields are stripped without mutating input",
			txs:  []map[string]any{txWithSyntheticMeta},
			want: "DB83BF807416C5B3499A73130F843CF615AB8E797D79FE7D330ADF1BFA93951A",
		},
		{
			name: "pass - RPC owner_funds field is stripped without mutating input",
			txs:  []map[string]any{txWithOwnerFunds},
			want: "DB83BF807416C5B3499A73130F843CF615AB8E797D79FE7D330ADF1BFA93951A",
		},
		{
			name: "pass - modified tx produces xrpl.js corrupt hash",
			txs:  []map[string]any{corruptTx},
			want: "EAA1ADF4D627339450F0E95EA88B7069186DD64230BAEBDCF3EEC4D616A9FC68",
		},
		{
			name:    "fail - duplicate transaction produces SHAMap collision",
			txs:     []map[string]any{tx, tx},
			wantErr: ErrDuplicateSHAMapNode,
		},
		{
			name:    "fail - missing metadata",
			txs:     []map[string]any{missingMetaTx},
			wantErr: ErrMissingTransactionMetadata,
		},
		{
			name:    "fail - nil metadata",
			txs:     []map[string]any{nilMetaTx},
			wantErr: ErrMissingTransactionMetadata,
		},
		{
			name:    "fail - typed nil map metadata",
			txs:     []map[string]any{typedNilMetaTx},
			wantErr: ErrMissingTransactionMetadata,
		},
		{
			name: "fail - non-object metadata",
			txs: []map[string]any{
				{
					"TransactionType": "Payment",
					"Account":         testAccount,
					"SigningPubKey":   testPublicKey,
					"TxnSignature":    testSignature,
					"metaData":        "not-an-object",
				},
			},
			wantErr: ErrInvalidTransactionMetadata,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := TxTree(tt.txs)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Empty(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}

	// Verify API v2 DeliverMax normalization did not mutate caller's tx_json map.
	require.Equal(t, "10000000000", v2TxBody["DeliverMax"])
	// Verify synthetic metadata and owner_funds stripping did not mutate caller maps.
	require.Equal(t, "10000000000", txWithSyntheticMeta["metaData"].(map[string]any)["delivered_amount"])
	require.Equal(t, "50000000", txWithOwnerFunds["owner_funds"])
	require.NotContains(t, v2TxBody, "Amount")

	// Multi-transaction tree with a pseudo-transaction is order-invariant.
	pseudoTx := map[string]any{
		"Account":         "rrrrrrrrrrrrrrrrrrrrrhoLvTp",
		"Amendment":       "AE35ABDEFBDE520372B31C957020B34A7A4A9DC3115A69803A44016477C84D6E",
		"Fee":             "0",
		"LedgerSequence":  uint32(84206081),
		"Sequence":        uint32(0),
		"SigningPubKey":   "",
		"TransactionType": transaction.EnableAmendmentTx.String(),
		"metaData": map[string]any{
			"AffectedNodes":     []any{},
			"TransactionIndex":  uint32(1),
			"TransactionResult": "tesSUCCESS",
		},
	}
	multiA, err := TxTree([]map[string]any{tx, pseudoTx})
	require.NoError(t, err)
	multiB, err := TxTree([]map[string]any{pseudoTx, tx})
	require.NoError(t, err)
	require.Len(t, multiA, 64)
	require.Equal(t, multiA, multiB)

	// Unknown nested lowercase fields are rejected (matching rippled).
	var unknownNestedTx map[string]any
	require.NoError(t, json.Unmarshal([]byte(ledger38129TxJSON), &unknownNestedTx))
	unknownNestedTx["Memos"] = []any{
		map[string]any{
			"Memo": map[string]any{
				"MemoType":         "74657374",
				"parsed_memo_type": "test",
			},
		},
	}
	_, err = TxTree([]map[string]any{unknownNestedTx})
	require.Error(t, err)
	require.ErrorContains(t, err, "parsed_memo_type")

	// Error at index 1 includes array position while preserving sentinel identity.
	_, err = TxTree([]map[string]any{tx, missingMetaTx})
	require.ErrorIs(t, err, ErrMissingTransactionMetadata)
	require.ErrorContains(t, err, "transactions[1]")
}

func TestStateTree_LedgerFullFixtures(t *testing.T) {
	tests := []struct {
		name            string
		fixture         string
		wantLedgerIndex uint32
		wantStateLen    int
		wantTxLen       int
		wantStateHash   string
		wantTxHash      string
		wantLedgerHash  string
	}{
		{
			name:            "ledger 38129 with transactions and state",
			fixture:         "ledger-full-38129.json",
			wantLedgerIndex: 38129,
			wantStateLen:    261,
			wantTxLen:       1,
			wantStateHash:   "2C23D15B6B549123FB351E4B5CDE81C564318EB845449CD43C3EA7953C4DB452",
			wantTxHash:      "DB83BF807416C5B3499A73130F843CF615AB8E797D79FE7D330ADF1BFA93951A",
			wantLedgerHash:  "E6DB7365949BF9814D76BCC730B01818EB9136A89DB224F3F9F5AAE4569D758E",
		},
		{
			name:            "ledger 40000 with empty transactions and state",
			fixture:         "ledger-full-40000.json",
			wantLedgerIndex: 40000,
			wantStateLen:    261,
			wantTxLen:       0,
			wantStateHash:   "1B536BFBDFC92B9550F2F63D32F7269D451885FFB2CAB374332EBC2D663320E0",
			wantTxHash:      zeroHashHex,
			wantLedgerHash:  "16BB8E41DD96D643BC72E1981865C5D76B990464E2EA151FEAC16CDF1AE29388",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixturePath := filepath.Join("..", "..", "binary-codec", "testdata", "fixtures", tt.fixture)
			raw, err := os.ReadFile(fixturePath)
			require.NoError(t, err)

			var ledgerData LedgerData
			require.NoError(t, json.Unmarshal(raw, &ledgerData))
			require.Equal(t, LedgerIndex(tt.wantLedgerIndex), ledgerData.LedgerIndex)
			require.Len(t, ledgerData.AccountState, tt.wantStateLen)
			require.Len(t, ledgerData.Transactions, tt.wantTxLen)

			gotStateHash, err := StateTree(ledgerData.AccountState)
			require.NoError(t, err)
			require.Equal(t, tt.wantStateHash, gotStateHash)

			gotTxHash, err := TxTree(ledgerData.Transactions)
			require.NoError(t, err)
			require.Equal(t, tt.wantTxHash, gotTxHash)

			gotLedgerHash, err := Ledger(ledgerData)
			require.NoError(t, err)
			require.Equal(t, tt.wantLedgerHash, gotLedgerHash)
		})
	}
}

func TestStateTree(t *testing.T) {
	entry1 := map[string]any{
		"LedgerEntryType":   "AccountRoot",
		"index":             "02CE52E3E46AD340B1C7900F86AFB959AE0C246916E3463905EDD61DE26FFFDD",
		"Account":           "rBKPS4oLSaV2KVVuHH8EpQqMGgGefGFQs7",
		"PreviousTxnID":     "8D7F42ED0621FBCFAE55CC6F2A9403A2AFB205708CCBA3109BB61DB8DDA261B4",
		"PreviousTxnLgrSeq": uint32(8901),
		"OwnerCount":        uint32(0),
		"Flags":             uint32(0),
		"Sequence":          uint32(1),
		"Balance":           "370000000",
	}
	entry2 := map[string]any{
		"LedgerEntryType":   "AccountRoot",
		"index":             "02CE52E3E46AD340B1C7900F86AFB959AE0C246916E3463905EDD61DE26FFFDE",
		"Account":           "rLs1MzkFWCxTbuAHgjeTZK4fcCDDnf2KRv",
		"PreviousTxnID":     "DF530FB14C5304852F20080B0A8EEF3A6BDD044F41F4EBBD68B8B321145FE4FF",
		"PreviousTxnLgrSeq": uint32(7),
		"OwnerCount":        uint32(0),
		"Flags":             uint32(0),
		"Sequence":          uint32(1),
		"Balance":           "10000000000",
	}

	t.Run("pass - empty state tree returns zero hash", func(t *testing.T) {
		got, err := StateTree(nil)
		require.NoError(t, err)
		require.Equal(t, zeroHashHex, got)
	})

	t.Run("pass - insertion order invariance across deep SHAMap split", func(t *testing.T) {
		// entry1 and entry2 share 63 hex nibbles, forcing a 63-level inner node split.
		const wantRoot = "5FAB35B75A2DF8FB902FD7A2D51524104587371DEC0188B0BFD5F3B3A35AF341"
		hashA, err := StateTree([]map[string]any{entry1, entry2})
		require.NoError(t, err)
		hashB, err := StateTree([]map[string]any{entry2, entry1})
		require.NoError(t, err)
		require.Equal(t, wantRoot, hashA)
		require.Equal(t, hashA, hashB)
	})

	t.Run("pass - named Hash256 index matches plain string index", func(t *testing.T) {
		want, err := StateTree([]map[string]any{entry1})
		require.NoError(t, err)

		namedEntry := map[string]any{
			"LedgerEntryType":   entry1["LedgerEntryType"],
			"index":             types.Hash256(entry1["index"].(string)),
			"Account":           entry1["Account"],
			"PreviousTxnID":     entry1["PreviousTxnID"],
			"PreviousTxnLgrSeq": entry1["PreviousTxnLgrSeq"],
			"OwnerCount":        entry1["OwnerCount"],
			"Flags":             entry1["Flags"],
			"Sequence":          entry1["Sequence"],
			"Balance":           entry1["Balance"],
		}
		got, err := StateTree([]map[string]any{namedEntry})
		require.NoError(t, err)
		require.Equal(t, want, got)
	})

	t.Run("pass - custom non-ISO 160-bit currency starting with 00 preserves currency bytes", func(t *testing.T) {
		const customCurrency = "0001000000000000000000000000000000000000"
		trustlineIndex, err := Trustline("rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh", "rB5TihdPbKgMrkFqrqUC3yLdE8hhv4BdeY", customCurrency)
		require.NoError(t, err)

		rippleState := map[string]any{
			"LedgerEntryType": "RippleState",
			"index":           trustlineIndex,
			"Balance": map[string]any{
				"currency": customCurrency,
				"issuer":   "rrrrrrrrrrrrrrrrrrrrBZbvji",
				"value":    "10",
			},
			"LowLimit": map[string]any{
				"currency": customCurrency,
				"issuer":   "rB5TihdPbKgMrkFqrqUC3yLdE8hhv4BdeY",
				"value":    "100",
			},
			"HighLimit": map[string]any{
				"currency": customCurrency,
				"issuer":   "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
				"value":    "100",
			},
			"Flags":             uint32(0),
			"LowNode":           "0",
			"HighNode":          "0",
			"PreviousTxnID":     "8D7F42ED0621FBCFAE55CC6F2A9403A2AFB205708CCBA3109BB61DB8DDA261B4",
			"PreviousTxnLgrSeq": uint32(10),
		}
		otherCurrencyState := map[string]any{
			"LedgerEntryType": "RippleState",
			"index":           trustlineIndex,
			"Balance": map[string]any{
				"currency": "0002000000000000000000000000000000000000",
				"issuer":   "rrrrrrrrrrrrrrrrrrrrBZbvji",
				"value":    "10",
			},
			"LowLimit": map[string]any{
				"currency": "0002000000000000000000000000000000000000",
				"issuer":   "rB5TihdPbKgMrkFqrqUC3yLdE8hhv4BdeY",
				"value":    "100",
			},
			"HighLimit": map[string]any{
				"currency": "0002000000000000000000000000000000000000",
				"issuer":   "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
				"value":    "100",
			},
			"Flags":             uint32(0),
			"LowNode":           "0",
			"HighNode":          "0",
			"PreviousTxnID":     "8D7F42ED0621FBCFAE55CC6F2A9403A2AFB205708CCBA3109BB61DB8DDA261B4",
			"PreviousTxnLgrSeq": uint32(10),
		}

		gotCustom, err := StateTree([]map[string]any{rippleState})
		require.NoError(t, err)
		gotOther, err := StateTree([]map[string]any{otherCurrencyState})
		require.NoError(t, err)
		require.NotEqual(t, gotOther, gotCustom)
	})

	t.Run("pass - RippleState with raw 160-bit non-ISO bytes in standard slot", func(t *testing.T) {
		rawCurrencyState := map[string]any{
			"LedgerEntryType": "RippleState",
			"index":           "9F18E99F34741458458E64D84F159983CCCF2BE827E20FA57EE18CD2D146C882",
			"Balance": map[string]any{
				"currency": "00000000000000000000000041442F0000000000",
				"issuer":   "rrrrrrrrrrrrrrrrrrrrBZbvji",
				"value":    "10",
			},
			"LowLimit": map[string]any{
				"currency": "00000000000000000000000041442F0000000000",
				"issuer":   "rB5TihdPbKgMrkFqrqUC3yLdE8hhv4BdeY",
				"value":    "100",
			},
			"HighLimit": map[string]any{
				"currency": "00000000000000000000000041442F0000000000",
				"issuer":   "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
				"value":    "100",
			},
			"Flags":             uint32(0),
			"LowNode":           "0",
			"HighNode":          "0",
			"PreviousTxnID":     "8D7F42ED0621FBCFAE55CC6F2A9403A2AFB205708CCBA3109BB61DB8DDA261B4",
			"PreviousTxnLgrSeq": uint32(10),
		}
		gotRaw, err := StateTree([]map[string]any{rawCurrencyState})
		require.NoError(t, err)
		require.Equal(t, "5D3E58EEBF9F173009EC899EC5175A5C2AF2B91737B4FEFE7D03EBF05E79FAB6", gotRaw)
	})

	t.Run("pass - expanded MPTokenIssuance strips synthetic mpt_issuance_id without mutating input", func(t *testing.T) {
		const issuer = "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"
		const seq uint32 = 1
		mptID, err := MPTID(seq, issuer)
		require.NoError(t, err)
		issuanceIndex, err := MPTokenIssuance(mptID)
		require.NoError(t, err)

		baseEntry := map[string]any{
			"LedgerEntryType":   "MPTokenIssuance",
			"index":             issuanceIndex,
			"Issuer":            issuer,
			"Sequence":          seq,
			"OwnerNode":         "0",
			"Flags":             uint32(0),
			"PreviousTxnID":     "8D7F42ED0621FBCFAE55CC6F2A9403A2AFB205708CCBA3109BB61DB8DDA261B4",
			"PreviousTxnLgrSeq": uint32(10),
		}
		expandedEntry := maps.Clone(baseEntry)
		expandedEntry["mpt_issuance_id"] = mptID

		wantHash, err := StateTree([]map[string]any{baseEntry})
		require.NoError(t, err)

		gotHash, err := StateTree([]map[string]any{expandedEntry})
		require.NoError(t, err)
		require.Equal(t, wantHash, gotHash)
		require.Equal(t, mptID, expandedEntry["mpt_issuance_id"])
	})

	t.Run("fail - missing index field includes array position", func(t *testing.T) {
		_, err := StateTree([]map[string]any{entry1, {"LedgerEntryType": "AccountRoot"}})
		require.ErrorIs(t, err, ErrMissingLedgerEntryIndex)
		require.ErrorContains(t, err, "accountState[1]")
	})

	t.Run("fail - duplicate entry index includes array position", func(t *testing.T) {
		_, err := StateTree([]map[string]any{entry1, entry1})
		require.ErrorIs(t, err, ErrDuplicateSHAMapNode)
		require.ErrorContains(t, err, "accountState[1]")
	})
}

func TestLedger(t *testing.T) {
	const ledger38129TxJSON = `{"Account":"r3kmLJN5D28dHuH8vZNUZpMC43pEHpaocV","Amount":"10000000000","Destination":"rLQBHVhFnaC5gLEkgr6HgBJJ3bgeZHg9cj","Fee":"10","Flags":0,"Sequence":62,"SigningPubKey":"034AADB09CFF4A4804073701EC53C3510CDC95917C2BB0150FB742D0C66E6CEE9E","TransactionType":"Payment","TxnSignature":"3045022022EB32AECEF7C644C891C19F87966DF9C62B1F34BABA6BE774325E4BB8E2DD62022100A51437898C28C2B297112DF8131F2BB39EA5FE613487DDD611525F1796264639","hash":"3B1A4E1C9BB6A7208EB146BCDB86ECEA6068ED01466D933528CA2B4C64F753EF","metaData":{"AffectedNodes":[{"CreatedNode":{"LedgerEntryType":"AccountRoot","LedgerIndex":"4C6ACBD635B0F07101F7FA25871B0925F8836155462152172755845CE691C49E","NewFields":{"Account":"rLQBHVhFnaC5gLEkgr6HgBJJ3bgeZHg9cj","Balance":"10000000000","Sequence":1}}},{"ModifiedNode":{"FinalFields":{"Account":"r3kmLJN5D28dHuH8vZNUZpMC43pEHpaocV","Balance":"981481999380","Flags":0,"OwnerCount":0,"Sequence":63},"LedgerEntryType":"AccountRoot","LedgerIndex":"B33FDD5CF3445E1A7F2BE9B06336BEBD73A5E3EE885D3EF93F7E3E2992E46F1A","PreviousFields":{"Balance":"991481999390","Sequence":62},"PreviousTxnID":"2485FDC606352F1B0785DA5DE96FB9DBAF43EB60ECBB01B7F6FA970F512CDA5F","PreviousTxnLgrSeq":31317}}],"TransactionIndex":0,"TransactionResult":"tesSUCCESS"}}`

	var validTx map[string]any
	require.NoError(t, json.Unmarshal([]byte(ledger38129TxJSON), &validTx))

	var corruptTx map[string]any
	require.NoError(t, json.Unmarshal([]byte(ledger38129TxJSON), &corruptTx))
	corruptTx["Amount"] = "12000000000"

	baseHeader := LedgerHeaderData{
		LedgerIndex:         38129,
		TotalCoins:          "99999999999996310",
		ParentHash:          "3401E5B2E5D3A53EB0891088A5F2D9364BBB6CE5B37A337D2C0660DAF9C4175E",
		TransactionHash:     "DB83BF807416C5B3499A73130F843CF615AB8E797D79FE7D330ADF1BFA93951A",
		AccountHash:         "2C23D15B6B549123FB351E4B5CDE81C564318EB845449CD43C3EA7953C4DB452",
		ParentCloseTime:     410424200,
		CloseTime:           410424200,
		CloseTimeResolution: 10,
		CloseFlags:          0,
	}

	tests := []struct {
		name    string
		data    LedgerData
		want    string
		wantErr error
	}{
		{
			name:    "fail - missing transactions",
			data:    LedgerData{LedgerHeaderData: baseHeader},
			wantErr: ErrMissingTransactions,
		},
		{
			name: "fail - corrupt transaction",
			data: LedgerData{
				LedgerHeaderData: baseHeader,
				Transactions:     []map[string]any{corruptTx},
				AccountState:     []map[string]any{},
			},
			wantErr: ErrTransactionHashMismatch,
		},
		{
			name: "fail - missing accountState",
			data: LedgerData{
				LedgerHeaderData: baseHeader,
				Transactions:     []map[string]any{validTx},
			},
			wantErr: ErrMissingAccountState,
		},
		{
			name: "fail - mismatched state hash",
			data: LedgerData{
				LedgerHeaderData: baseHeader,
				Transactions:     []map[string]any{validTx},
				AccountState:     []map[string]any{},
			},
			wantErr: ErrStateHashMismatch,
		},
		{
			name: "pass - matching empty trees",
			data: LedgerData{
				LedgerHeaderData: LedgerHeaderData{
					LedgerIndex:         1,
					TotalCoins:          "100000000000000000",
					ParentHash:          zeroHashHex,
					TransactionHash:     zeroHashHex,
					AccountHash:         zeroHashHex,
					ParentCloseTime:     0,
					CloseTime:           10,
					CloseTimeResolution: 10,
					CloseFlags:          0,
				},
				Transactions: []map[string]any{},
				AccountState: []map[string]any{},
			},
			want: func() string {
				h, _ := LedgerHeader(LedgerHeaderData{
					LedgerIndex:         1,
					TotalCoins:          "100000000000000000",
					ParentHash:          zeroHashHex,
					TransactionHash:     zeroHashHex,
					AccountHash:         zeroHashHex,
					ParentCloseTime:     0,
					CloseTime:           10,
					CloseTimeResolution: 10,
					CloseFlags:          0,
				})
				return h
			}(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Ledger(tt.data)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Empty(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestLedgerTreeErrorContext(t *testing.T) {
	const ledger38129TxJSON = `{"Account":"r3kmLJN5D28dHuH8vZNUZpMC43pEHpaocV","Amount":"10000000000","Destination":"rLQBHVhFnaC5gLEkgr6HgBJJ3bgeZHg9cj","Fee":"10","Flags":0,"Sequence":62,"SigningPubKey":"034AADB09CFF4A4804073701EC53C3510CDC95917C2BB0150FB742D0C66E6CEE9E","TransactionType":"Payment","TxnSignature":"3045022022EB32AECEF7C644C891C19F87966DF9C62B1F34BABA6BE774325E4BB8E2DD62022100A51437898C28C2B297112DF8131F2BB39EA5FE613487DDD611525F1796264639","hash":"3B1A4E1C9BB6A7208EB146BCDB86ECEA6068ED01466D933528CA2B4C64F753EF","metaData":{"AffectedNodes":[{"CreatedNode":{"LedgerEntryType":"AccountRoot","LedgerIndex":"4C6ACBD635B0F07101F7FA25871B0925F8836155462152172755845CE691C49E","NewFields":{"Account":"rLQBHVhFnaC5gLEkgr6HgBJJ3bgeZHg9cj","Balance":"10000000000","Sequence":1}}},{"ModifiedNode":{"FinalFields":{"Account":"r3kmLJN5D28dHuH8vZNUZpMC43pEHpaocV","Balance":"981481999380","Flags":0,"OwnerCount":0,"Sequence":63},"LedgerEntryType":"AccountRoot","LedgerIndex":"B33FDD5CF3445E1A7F2BE9B06336BEBD73A5E3EE885D3EF93F7E3E2992E46F1A","PreviousFields":{"Balance":"991481999390","Sequence":62},"PreviousTxnID":"2485FDC606352F1B0785DA5DE96FB9DBAF43EB60ECBB01B7F6FA970F512CDA5F","PreviousTxnLgrSeq":31317}}],"TransactionIndex":0,"TransactionResult":"tesSUCCESS"}}`

	var validTx map[string]any
	require.NoError(t, json.Unmarshal([]byte(ledger38129TxJSON), &validTx))

	baseHeader := LedgerHeaderData{
		LedgerIndex:         38129,
		TotalCoins:          "99999999999996310",
		ParentHash:          "3401E5B2E5D3A53EB0891088A5F2D9364BBB6CE5B37A337D2C0660DAF9C4175E",
		TransactionHash:     "DB83BF807416C5B3499A73130F843CF615AB8E797D79FE7D330ADF1BFA93951A",
		AccountHash:         "2C23D15B6B549123FB351E4B5CDE81C564318EB845449CD43C3EA7953C4DB452",
		ParentCloseTime:     410424200,
		CloseTime:           410424200,
		CloseTimeResolution: 10,
		CloseFlags:          0,
	}

	got, err := Ledger(LedgerData{
		LedgerHeaderData: baseHeader,
		Transactions:     []map[string]any{{"TransactionType": "Payment"}},
		AccountState:     []map[string]any{},
	})
	require.ErrorIs(t, err, ErrNonSignedTransaction)
	require.ErrorContains(t, err, "transaction tree:")
	require.Empty(t, got)

	got, err = Ledger(LedgerData{
		LedgerHeaderData: baseHeader,
		Transactions:     []map[string]any{validTx},
		AccountState:     []map[string]any{{"LedgerEntryType": "AccountRoot"}},
	})
	require.ErrorIs(t, err, ErrMissingLedgerEntryIndex)
	require.ErrorContains(t, err, "state tree:")
	require.Empty(t, got)
}
