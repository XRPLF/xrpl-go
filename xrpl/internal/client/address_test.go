package client

import (
	"testing"

	transactiontypes "github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestSetValidAddresses(t *testing.T) {
	const (
		classic         = "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59"
		mainnetNoTag    = "X7AcgcsBL6XDcUb289X4mJ8djcdyKaB5hJDWMArnXr61cqZ"
		mainnetTagOne   = "X7AcgcsBL6XDcUb289X4mJ8djcdyKaGZMhc9YTE92ehJ2Fu"
		testnetTag14    = "T719a5UwUCnEs54UsxG9CJYYDhwmFCvqXVCALUGJGSbNV3x"
		pepperClassic   = "rPEPPER7kfTD9w2To4CQk6UCfuHM9c6GDY"
		mainnetTagZero  = "XV5sbjUmgPpvXv4ixFWZ5ptAYZ6PD2m4Er6SnvjVLpMWPjR"
		invalidXAddress = "XVLhHMPHU98es4dbozjVtdWzVrDjtV5fdx1mHp98tDMoQXa"
	)

	taglessXAddresses := make(map[string]any, len(taglessAddressFields))
	taglessClassicAddresses := make(map[string]any, len(taglessAddressFields))
	for _, field := range taglessAddressFields {
		taglessXAddresses[field] = mainnetNoTag
		taglessClassicAddresses[field] = classic
	}

	tests := []struct {
		name        string
		tx          map[string]any
		expected    map[string]any
		expectedErr error
	}{
		{
			name:     "classic address is unchanged",
			tx:       map[string]any{"Account": classic},
			expected: map[string]any{"Account": classic},
		},
		{
			name: "named classic addresses normalize to plain strings",
			tx: map[string]any{
				"Account":         transactiontypes.Address(classic),
				"Destination":     transactiontypes.Address(classic),
				"Authorize":       transactiontypes.Address(classic),
				"Unauthorize":     transactiontypes.Address(classic),
				"Owner":           transactiontypes.Address(classic),
				"RegularKey":      transactiontypes.Address(classic),
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{"RawTransaction": map[string]any{"Account": transactiontypes.Address(classic)}},
				},
			},
			expected: map[string]any{
				"Account":         classic,
				"Destination":     classic,
				"Authorize":       classic,
				"Unauthorize":     classic,
				"Owner":           classic,
				"RegularKey":      classic,
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{"RawTransaction": map[string]any{"Account": classic}},
				},
			},
		},
		{
			name:        "invalid X-address is rejected",
			tx:          map[string]any{"Account": invalidXAddress},
			expected:    map[string]any{"Account": invalidXAddress},
			expectedErr: ErrInvalidAddress,
		},
		{
			name:     "mainnet no-tag Account",
			tx:       map[string]any{"Account": mainnetNoTag},
			expected: map[string]any{"Account": classic},
		},
		{
			name: "testnet nonzero Destination tag",
			tx: map[string]any{
				"Destination": testnetTag14,
			},
			expected: map[string]any{
				"Destination":    classic,
				"DestinationTag": uint32(14),
			},
		},
		{
			name: "embedded zero Source tag preserves presence",
			tx: map[string]any{
				"Account": mainnetTagZero,
			},
			expected: map[string]any{
				"Account":   pepperClassic,
				"SourceTag": uint32(0),
			},
		},
		{
			name: "matching explicit tag",
			tx: map[string]any{
				"Destination":    mainnetTagOne,
				"DestinationTag": uint32(1),
			},
			expected: map[string]any{
				"Destination":    classic,
				"DestinationTag": uint32(1),
			},
		},
		{
			name: "embedded nonzero conflicts with explicit zero",
			tx: map[string]any{
				"Destination":    mainnetTagOne,
				"DestinationTag": uint32(0),
			},
			expected: map[string]any{
				"Destination":    mainnetTagOne,
				"DestinationTag": uint32(0),
			},
			expectedErr: ErrMismatchedTag,
		},
		{
			name: "embedded zero conflicts with explicit nonzero",
			tx: map[string]any{
				"Account":   mainnetTagZero,
				"SourceTag": uint32(1),
			},
			expected: map[string]any{
				"Account":   mainnetTagZero,
				"SourceTag": uint32(1),
			},
			expectedErr: ErrMismatchedTag,
		},
		{
			name: "invalid explicit tag type",
			tx: map[string]any{
				"Destination":    mainnetTagOne,
				"DestinationTag": float64(1),
			},
			expected: map[string]any{
				"Destination":    mainnetTagOne,
				"DestinationTag": float64(1),
			},
			expectedErr: ErrTagFieldIsNotAUint32,
		},
		{
			name:     "all tagless address fields",
			tx:       taglessXAddresses,
			expected: taglessClassicAddresses,
		},
		{
			name:        "tagged Authorize is rejected",
			tx:          map[string]any{"Authorize": mainnetTagOne},
			expected:    map[string]any{"Authorize": mainnetTagOne},
			expectedErr: ErrAccountIDTagNotAllowed,
		},
		{
			name:        "tagged Unauthorize is rejected",
			tx:          map[string]any{"Unauthorize": testnetTag14},
			expected:    map[string]any{"Unauthorize": testnetTag14},
			expectedErr: ErrAccountIDTagNotAllowed,
		},
		{
			name:        "tagged Owner is rejected",
			tx:          map[string]any{"Owner": mainnetTagOne},
			expected:    map[string]any{"Owner": mainnetTagOne},
			expectedErr: ErrAccountIDTagNotAllowed,
		},
		{
			name:        "tagged RegularKey is rejected",
			tx:          map[string]any{"RegularKey": mainnetTagZero},
			expected:    map[string]any{"RegularKey": mainnetTagZero},
			expectedErr: ErrAccountIDTagNotAllowed,
		},
		{
			name: "unsupported tag leaves earlier address unchanged",
			tx: map[string]any{
				"Account": mainnetNoTag,
				"Owner":   mainnetTagOne,
			},
			expected: map[string]any{
				"Account": mainnetNoTag,
				"Owner":   mainnetTagOne,
			},
			expectedErr: ErrAccountIDTagNotAllowed,
		},
		{
			name: "later error leaves named classic address unchanged",
			tx: map[string]any{
				"Account": transactiontypes.Address(classic),
				"Owner":   mainnetTagOne,
			},
			expected: map[string]any{
				"Account": transactiontypes.Address(classic),
				"Owner":   mainnetTagOne,
			},
			expectedErr: ErrAccountIDTagNotAllowed,
		},
		{
			name: "tagged Batch inner field is rejected",
			tx: map[string]any{
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{"RawTransaction": map[string]any{"Owner": testnetTag14}},
				},
			},
			expected: map[string]any{
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{"RawTransaction": map[string]any{"Owner": testnetTag14}},
				},
			},
			expectedErr: ErrAccountIDTagNotAllowed,
		},
		{
			name: "Batch inner addresses and tags",
			tx: map[string]any{
				"Account":         mainnetNoTag,
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{"RawTransaction": map[string]any{
						"Account":     mainnetTagZero,
						"Destination": testnetTag14,
					}},
				},
			},
			expected: map[string]any{
				"Account":         classic,
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{"RawTransaction": map[string]any{
						"Account":        pepperClassic,
						"SourceTag":      uint32(0),
						"Destination":    classic,
						"DestinationTag": uint32(14),
					}},
				},
			},
		},
		{
			name: "Batch inner addresses and tags in JSON []any shape with numeric code",
			tx: map[string]any{
				"Account":         mainnetNoTag,
				"TransactionType": 71,
				"RawTransactions": []any{
					map[string]any{"RawTransaction": map[string]any{
						"Account":     mainnetTagZero,
						"Destination": testnetTag14,
					}},
				},
			},
			expected: map[string]any{
				"Account":         classic,
				"TransactionType": 71,
				"RawTransactions": []any{
					map[string]any{"RawTransaction": map[string]any{
						"Account":        pepperClassic,
						"SourceTag":      uint32(0),
						"Destination":    classic,
						"DestinationTag": uint32(14),
					}},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := SetValidAddresses(tt.tx)
			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tt.expected, tt.tx)
		})
	}

	taggedXAddresses := []struct {
		name    string
		address string
	}{
		{name: "nonzero tag", address: mainnetTagOne},
		{name: "zero tag", address: mainnetTagZero},
	}
	for _, field := range taglessAddressFields {
		for _, tagged := range taggedXAddresses {
			t.Run(field+" rejects embedded "+tagged.name, func(t *testing.T) {
				tx := map[string]any{field: tagged.address}

				err := SetValidAddresses(tx)

				require.ErrorIs(t, err, ErrAccountIDTagNotAllowed)
				require.Equal(t, map[string]any{field: tagged.address}, tx)
			})
		}
	}
}

func TestSetValidAddressesSponsorFieldsInBatch(t *testing.T) {
	for _, field := range []string{"Sponsor", "Sponsee", "CounterpartySponsor"} {
		t.Run(field, func(t *testing.T) {
			inner := map[string]any{
				"TransactionType": "Payment",
				field:             "X7AcgcsBL6XDcUb289X4mJ8djcdyKaB5hJDWMArnXr61cqZ",
			}
			tx := map[string]any{
				"TransactionType": "Batch",
				field:             "X7AcgcsBL6XDcUb289X4mJ8djcdyKaB5hJDWMArnXr61cqZ",
				"RawTransactions": []map[string]any{{"RawTransaction": inner}},
			}
			require.NoError(t, SetValidAddresses(tx))
			require.Equal(t, "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59", tx[field])
			require.Equal(t, "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59", inner[field])
		})
	}
}

func TestSetValidAddressesRejectsNestedSponsorTagAtomically(t *testing.T) {
	for _, field := range []string{"Sponsor", "Sponsee", "CounterpartySponsor"} {
		t.Run(field, func(t *testing.T) {
			const untagged = "X7AcgcsBL6XDcUb289X4mJ8djcdyKaB5hJDWMArnXr61cqZ"
			const taggedZero = "XV5sbjUmgPpvXv4ixFWZ5ptAYZ6PD2m4Er6SnvjVLpMWPjR"
			inner := map[string]any{
				"TransactionType": "Payment",
				field:             taggedZero,
			}
			tx := map[string]any{
				"TransactionType": "Batch",
				"Account":         untagged,
				field:             untagged,
				"RawTransactions": []map[string]any{{"RawTransaction": inner}},
			}
			require.ErrorIs(t, SetValidAddresses(tx), ErrAccountIDTagNotAllowed)
			require.Equal(t, untagged, tx["Account"])
			require.Equal(t, untagged, tx[field])
			require.Equal(t, taggedZero, inner[field])
		})
	}
}
