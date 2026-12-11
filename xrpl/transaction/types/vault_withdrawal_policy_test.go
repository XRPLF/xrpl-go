package types

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVaultWithdrawalPolicy_IsValid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		policy   VaultWithdrawalPolicy
		expected bool
	}{
		{
			name:     "pass - first come, first served",
			policy:   VaultStrategyFirstComeFirstServe,
			expected: true,
		},
		{
			name:     "fail - explicit zero",
			policy:   VaultWithdrawalPolicy(0),
			expected: false,
		},
		{
			name:     "fail - unknown",
			policy:   VaultWithdrawalPolicy(2),
			expected: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			result := test.policy.IsValid()
			require.Equal(t, test.expected, result)
		})
	}
}
