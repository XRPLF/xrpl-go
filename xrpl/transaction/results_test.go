package transaction

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"

	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/stretchr/testify/require"
)

func TestTxResult_String(t *testing.T) {
	tests := []struct {
		name     string
		txResult TxResult
		expected string
	}{
		{name: "TecCLAIM", txResult: TecCLAIM, expected: "tecCLAIM"},
		{name: "TefFAILURE", txResult: TefFAILURE, expected: "tefFAILURE"},
		{name: "TelLOCAL_ERROR", txResult: TelLOCAL_ERROR, expected: "telLOCAL_ERROR"},
		{name: "TemMALFORMED", txResult: TemMALFORMED, expected: "temMALFORMED"},
		{name: "TerQUEUED", txResult: TerQUEUED, expected: "terQUEUED"},
		{name: "TesSUCCESS", txResult: TesSUCCESS, expected: "tesSUCCESS"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.expected, test.txResult.String())
		})
	}
}

func TestTxResult_DefinitionsParity(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "results.go", nil, 0)
	require.NoError(t, err)

	declared := make(map[string]string)
	for _, decl := range file.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.CONST {
			continue
		}
		for _, spec := range genDecl.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			ident, ok := vs.Type.(*ast.Ident)
			if !ok || ident.Name != "TxResult" {
				continue
			}
			for i, name := range vs.Names {
				lit, ok := vs.Values[i].(*ast.BasicLit)
				require.True(t, ok, "constant %s must be a string literal", name.Name)
				val, err := strconv.Unquote(lit.Value)
				require.NoError(t, err)
				_, duplicate := declared[val]
				require.False(t, duplicate, "duplicate TxResult string %q", val)
				declared[val] = name.Name
				require.Equal(t, strings.ToUpper(val[:1])+val[1:], name.Name)
			}
		}
	}

	defsResults := definitions.Get().TransactionResults
	require.NotEmpty(t, defsResults)

	for resultName := range defsResults {
		constName, ok := declared[resultName]
		require.True(t, ok, "definitions.json TRANSACTION_RESULTS entry %q is missing from results.go", resultName)
		require.Equal(t, strings.ToUpper(resultName[:1])+resultName[1:], constName)
	}

	// Preserve existing Go-only constants for backwards compatibility.
	legacyGoOnly := map[string]bool{
		"tecAMM_UNFUNDED":       true,
		"temBAD_AUTH_MASTER":    true,
		"temREDUNDANT_SEND_MAX": true,
		"terSUBMITTED":          true,
	}
	for legacy := range legacyGoOnly {
		_, ok := declared[legacy]
		require.True(t, ok, "legacy Go-only constant %q must not be removed", legacy)
	}
	for val := range declared {
		if _, inDefs := defsResults[val]; !inDefs {
			require.True(t, legacyGoOnly[val], "unexpected constant %q not in definitions.json", val)
		}
	}
}
