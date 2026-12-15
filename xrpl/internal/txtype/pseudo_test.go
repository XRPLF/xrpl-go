package txtype

import (
	"encoding/json"
	"testing"

	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/stretchr/testify/require"
)

func TestPseudoCodesMatchDefinitions(t *testing.T) {
	defs := definitions.Get()
	for name, wantCode := range map[string]uint32{
		EnableAmendment: enableAmendmentCode,
		SetFee:          setFeeCode,
		UNLModify:       unlModifyCode,
	} {
		got, err := defs.GetTransactionTypeCodeByTransactionTypeName(name)
		require.NoError(t, err)
		require.Equal(t, int32(wantCode), got, "code mismatch for %s", name)
	}
}

func TestPseudoName(t *testing.T) {
	type namedString string

	tests := []struct {
		name     string
		input    any
		wantName string
		wantOK   bool
	}{
		{name: "EnableAmendment string", input: "EnableAmendment", wantName: EnableAmendment, wantOK: true},
		{name: "SetFee string", input: "SetFee", wantName: SetFee, wantOK: true},
		{name: "UNLModify string", input: "UNLModify", wantName: UNLModify, wantOK: true},
		{name: "named string", input: namedString("EnableAmendment"), wantName: EnableAmendment, wantOK: true},
		{name: "int 100", input: 100, wantName: EnableAmendment, wantOK: true},
		{name: "uint16 101", input: uint16(101), wantName: SetFee, wantOK: true},
		{name: "float64 102", input: float64(102), wantName: UNLModify, wantOK: true},
		{name: "json.Number 100", input: json.Number("100"), wantName: EnableAmendment, wantOK: true},
		{name: "ordinary Payment", input: "Payment", wantName: "", wantOK: false},
		{name: "numeric Payment 0", input: 0, wantName: "", wantOK: false},
		{name: "nil", input: nil, wantName: "", wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := PseudoName(tt.input)
			require.Equal(t, tt.wantOK, ok)
			require.Equal(t, tt.wantName, got)
		})
	}
}
