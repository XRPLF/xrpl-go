package hash

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAccountRoot(t *testing.T) {
	tests := []struct {
		name      string
		address   string
		want      string
		wantError bool
	}{
		{
			name:    "pass - genesis account",
			address: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			want:    "2B6AC232AA4C4BE41BF49D2459FA4A0347E1B543A4C92FCEE0821C0201E2E9A8",
		},
		{
			name:      "fail - invalid address",
			address:   "invalid",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := AccountRoot(tt.address)
			if tt.wantError {
				require.Error(t, err)
				require.Empty(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.want, got)
			}
		})
	}
}

func TestSignerList(t *testing.T) {
	tests := []struct {
		name         string
		address      string
		signerListID []uint32
		want         string
		wantErr      error
		wantError    bool
	}{
		{
			name:    "pass - default signer list ID 0",
			address: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			want:    "778365D5180F5DF3016817D1F318527AD7410D83F8636CF48C43E8AF72AB49BF",
		},
		{
			name:         "pass - explicit signer list ID 0",
			address:      "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			signerListID: []uint32{0},
			want:         "778365D5180F5DF3016817D1F318527AD7410D83F8636CF48C43E8AF72AB49BF",
		},
		{
			name:         "fail - too many signer list IDs",
			address:      "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			signerListID: []uint32{0, 1},
			wantErr:      ErrTooManySignerListIDs,
		},
		{
			name:      "fail - invalid address",
			address:   "invalid",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SignerList(tt.address, tt.signerListID...)
			switch {
			case tt.wantErr != nil:
				require.ErrorIs(t, err, tt.wantErr)
				require.Empty(t, got)
			case tt.wantError:
				require.Error(t, err)
				require.Empty(t, got)
			default:
				require.NoError(t, err)
				require.Equal(t, tt.want, got)
			}
		})
	}
}

func TestOffer(t *testing.T) {
	tests := []struct {
		name      string
		address   string
		sequence  uint32
		want      string
		wantError bool
	}{
		{
			name:     "pass - valid offer",
			address:  "r32UufnaCGL82HubijgJGDmdE5hac7ZvLw",
			sequence: 137,
			want:     "03F0AED09DEEE74CEF85CD57A0429D6113507CF759C597BABB4ADB752F734CE3",
		},
		{
			name:      "fail - invalid address",
			address:   "invalid",
			sequence:  1,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Offer(tt.address, tt.sequence)
			if tt.wantError {
				require.Error(t, err)
				require.Empty(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.want, got)
			}
		})
	}
}

func TestEscrow(t *testing.T) {
	tests := []struct {
		name      string
		address   string
		sequence  uint32
		want      string
		wantError bool
	}{
		{
			name:     "pass - valid escrow",
			address:  "rDx69ebzbowuqztksVDmZXjizTd12BVr4x",
			sequence: 84,
			want:     "61E8E8ED53FA2CEBE192B23897071E9A75217BF5A410E9CB5B45AAB7AECA567A",
		},
		{
			name:      "fail - invalid address",
			address:   "invalid",
			sequence:  84,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Escrow(tt.address, tt.sequence)
			if tt.wantError {
				require.Error(t, err)
				require.Empty(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.want, got)
			}
		})
	}
}

func TestTrustline(t *testing.T) {
	tests := []struct {
		name      string
		address1  string
		address2  string
		currency  string
		want      string
		wantErr   error
		wantError bool
	}{
		{
			name:     "pass - USD standard currency",
			address1: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			address2: "rB5TihdPbKgMrkFqrqUC3yLdE8hhv4BdeY",
			currency: "USD",
			want:     "C683B5BB928F025F1E860D9D69D6C554C2202DE0D45877ADB3077DA4CB9E125C",
		},
		{
			name:     "pass - USD reversed account order matches",
			address1: "rB5TihdPbKgMrkFqrqUC3yLdE8hhv4BdeY",
			address2: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			currency: "USD",
			want:     "C683B5BB928F025F1E860D9D69D6C554C2202DE0D45877ADB3077DA4CB9E125C",
		},
		{
			name:     "pass - UAM standard currency",
			address1: "r3kmLJN5D28dHuH8vZNUZpMC43pEHpaocV",
			address2: "rUAMuQTfVhbfqUDuro7zzy4jj4Wq57MPTj",
			currency: "UAM",
			want:     "AE9ADDC584358E5847ADFC971834E471436FC3E9DE6EA1773DF49F419DC0F65E",
		},
		{
			name:     "pass - 40-char hex currency matches USD encoding",
			address1: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			address2: "rB5TihdPbKgMrkFqrqUC3yLdE8hhv4BdeY",
			currency: "0000000000000000000000005553440000000000",
			want:     "C683B5BB928F025F1E860D9D69D6C554C2202DE0D45877ADB3077DA4CB9E125C",
		},
		{
			name:     "fail - invalid currency length",
			address1: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			address2: "rB5TihdPbKgMrkFqrqUC3yLdE8hhv4BdeY",
			currency: "US",
			wantErr:  ErrInvalidCurrencyCode,
		},
		{
			name:     "fail - invalid 40-char non-hex currency",
			address1: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			address2: "rB5TihdPbKgMrkFqrqUC3yLdE8hhv4BdeY",
			currency: "ZZZZ000000000000000000005553440000000000",
			wantErr:  ErrInvalidCurrencyCode,
		},
		{
			name:     "fail - native XRP cannot form a trustline",
			address1: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			address2: "rB5TihdPbKgMrkFqrqUC3yLdE8hhv4BdeY",
			currency: "XRP",
			wantErr:  ErrInvalidCurrencyCode,
		},
		{
			name:     "fail - non-ASCII 3-byte UTF-8 currency",
			address1: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			address2: "rB5TihdPbKgMrkFqrqUC3yLdE8hhv4BdeY",
			currency: "€",
			wantErr:  ErrInvalidCurrencyCode,
		},
		{
			name:     "fail - 3-char currency containing space",
			address1: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			address2: "rB5TihdPbKgMrkFqrqUC3yLdE8hhv4BdeY",
			currency: "A A",
			wantErr:  ErrInvalidCurrencyCode,
		},
		{
			name:     "fail - 40-char all-zero XRP currency",
			address1: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			address2: "rB5TihdPbKgMrkFqrqUC3yLdE8hhv4BdeY",
			currency: "0000000000000000000000000000000000000000",
			wantErr:  ErrInvalidCurrencyCode,
		},
		{
			name:     "fail - 40-char ISO-encoded XRP bad currency",
			address1: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			address2: "rB5TihdPbKgMrkFqrqUC3yLdE8hhv4BdeY",
			currency: "0000000000000000000000005852500000000000",
			wantErr:  ErrInvalidCurrencyCode,
		},
		{
			name:     "pass - 3-char standard currency starting with 0x",
			address1: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			address2: "rB5TihdPbKgMrkFqrqUC3yLdE8hhv4BdeY",
			currency: "0x1",
			want:     "DFC4AE91064FA81B4B0101330C781FBC1A94673BD02CE690D7D7869AA64404CE",
		},
		{
			name:     "pass - 40-char hex equivalent of 0x1 matches standard encoding",
			address1: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			address2: "rB5TihdPbKgMrkFqrqUC3yLdE8hhv4BdeY",
			currency: "0000000000000000000000003078310000000000",
			want:     "DFC4AE91064FA81B4B0101330C781FBC1A94673BD02CE690D7D7869AA64404CE",
		},
		{
			name:     "pass - raw 160-bit hex with non-ISO bytes in standard slot",
			address1: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			address2: "rB5TihdPbKgMrkFqrqUC3yLdE8hhv4BdeY",
			currency: "00000000000000000000000041442F0000000000",
			want:     "9F18E99F34741458458E64D84F159983CCCF2BE827E20FA57EE18CD2D146C882",
		},
		{
			name:     "fail - 0x-prefixed hex currency rejected",
			address1: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			address2: "rB5TihdPbKgMrkFqrqUC3yLdE8hhv4BdeY",
			currency: "0x0000000000000000000000005553440000000000",
			wantErr:  ErrInvalidCurrencyCode,
		},
		{
			name:      "fail - invalid first address",
			address1:  "invalid",
			address2:  "rB5TihdPbKgMrkFqrqUC3yLdE8hhv4BdeY",
			currency:  "USD",
			wantError: true,
		},
		{
			name:      "fail - invalid second address",
			address1:  "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			address2:  "invalid",
			currency:  "USD",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Trustline(tt.address1, tt.address2, tt.currency)
			switch {
			case tt.wantErr != nil:
				require.ErrorIs(t, err, tt.wantErr)
				require.Empty(t, got)
			case tt.wantError:
				require.Error(t, err)
				require.Empty(t, got)
			default:
				require.NoError(t, err)
				require.Equal(t, tt.want, got)
			}
		})
	}
}

func TestVault(t *testing.T) {
	tests := []struct {
		name      string
		address   string
		sequence  uint32
		want      string
		wantError bool
	}{
		{
			name:     "calcVaultEntryHash",
			address:  "rDcMtA1XpH5DGwiaqFif2cYCvgk5vxHraS",
			sequence: 18,
			want:     "9C3208D7F99E5644643542518859401A96C93D80CC5F757AF0DF1781046C0A6A",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Vault(tt.address, tt.sequence)
			if tt.wantError {
				require.Error(t, err)
				require.Empty(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.want, got)
			}
		})
	}
}

func TestLoanBroker(t *testing.T) {
	tests := []struct {
		name      string
		address   string
		sequence  uint32
		want      string
		wantError bool
	}{
		{
			name:     "calcLoanBrokerHash",
			address:  "rNTrjogemt4dZD13PaqphezBWSmiApNH4K",
			sequence: 84,
			want:     "E799B84AC949CE2D8F27435C784F15C72E6A23ACA6841BA6D2F37A1E5DA4110F",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := LoanBroker(tt.address, tt.sequence)
			if tt.wantError {
				require.Error(t, err)
				require.Empty(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.want, got)
			}
		})
	}
}

func TestLoan(t *testing.T) {
	tests := []struct {
		name         string
		loanBrokerID string
		loanSequence uint32
		want         string
		wantErr      error
	}{
		{
			name:         "calcLoanHash",
			loanBrokerID: "AEB642A65066A6E6F03D312713475D958E0B320B74AD1A76B5B2EABB752E52AA",
			loanSequence: 1,
			want:         "E93874AB62125DF2E86FB6C724B261F8E654E0334715C4D7160C0F148CDC9B47",
		},
		{
			name:         "fail - empty loanBrokerID",
			loanBrokerID: "",
			loanSequence: 1,
			wantErr:      ErrInvalidHex,
		},
		{
			name:         "fail - invalid hex loanBrokerID",
			loanBrokerID: "ZZ",
			loanSequence: 1,
			wantErr:      ErrInvalidHex,
		},
		{
			name:         "fail - short hex loanBrokerID",
			loanBrokerID: "AA",
			loanSequence: 1,
			wantErr:      ErrInvalidHex,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Loan(tt.loanBrokerID, tt.loanSequence)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Empty(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.want, got)
			}
		})
	}
}

func TestMPToken(t *testing.T) {
	tests := []struct {
		name       string
		issuanceID string
		holder     string
		want       string
		wantError  bool
	}{
		{
			name:       "pass - valid inputs",
			issuanceID: "000000000000000000000000000000000000000000000001",
			holder:     "rDTXLQ7ZKZVKz33zJbHjgVShjsBnqMBhmN",
			want:       "421477BB4C4F7195FD4934C1161BCEE697A3472EAE4E176FEE33DB7A3DD46C3F",
		},
		{
			name:       "pass - different issuance ID",
			issuanceID: "000000000000000000000000000000000000000000000002",
			holder:     "rDTXLQ7ZKZVKz33zJbHjgVShjsBnqMBhmN",
			want:       "CF6A7BB8B75ACBE74B0D6D1DF6B446735000DC1D6B512AF0CABE28E551477619",
		},
		{
			name:       "fail - wrong issuance ID length",
			issuanceID: "0001",
			holder:     "rDTXLQ7ZKZVKz33zJbHjgVShjsBnqMBhmN",
			wantError:  true,
		},
		{
			name:       "fail - invalid address",
			issuanceID: "000000000000000000000000000000000000000000000001",
			holder:     "invalid",
			wantError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := MPToken(tt.issuanceID, tt.holder)
			if tt.wantError {
				require.Error(t, err)
				require.Empty(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.want, got)
			}
		})
	}
}

func TestMPTokenIssuance(t *testing.T) {
	tests := []struct {
		name       string
		issuanceID string
		want       string
		wantErr    error
	}{
		{
			name:       "pass - valid issuance ID",
			issuanceID: "000000000000000000000000000000000000000000000001",
			want:       "35AE3B1DD171EC091E8FE05D102B7AA5D9A40AA191EBEE00E4536EB677DF7879",
		},
		{
			name:       "fail - wrong length",
			issuanceID: "0001",
			wantErr:    ErrInvalidMPTokenIssuanceID,
		},
		{
			name:       "fail - 48 characters that are not hex",
			issuanceID: "zz0000000000000000000000000000000000000000000001",
			wantErr:    ErrInvalidMPTokenIssuanceID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := MPTokenIssuance(tt.issuanceID)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Empty(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.want, got)
			}
		})
	}
}
