package transaction

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

const (
	testAmountAccount    = types.Address("rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD")
	testAmountDest       = types.Address("rsA2LpzuawewSBQXkiju3YQTMzW13pAAdW")
	testAmountIssuer     = types.Address("rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh")
	testAmountMPTIssueID = "00000001A407AF5856CE97C4D485191ACFDCB37A7DEB3EDC"
)

func testCurrencyAmount(t *testing.T, kind string, idx int) types.CurrencyAmount {
	t.Helper()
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
		return testCurrencyAmount(t, kinds[idx%len(kinds)], idx)
	default:
		t.Fatalf("unexpected amount kind: %s", kind)
		return nil
	}
}

func TestPayment_CurrencyAmountUnmarshalBehavior(t *testing.T) {
	t.Parallel()

	newSeeded := func() *Payment {
		return &Payment{
			BaseTx: BaseTx{
				Account:         testAmountAccount,
				TransactionType: PaymentTx,
				Fee:             types.XRPCurrencyAmount(12),
				Sequence:        42,
			},
			Destination: testAmountDest,
			Amount:      types.XRPCurrencyAmount(10),
			DeliverMax:  types.XRPCurrencyAmount(20),
			DeliverMin:  types.XRPCurrencyAmount(30),
			SendMax:     types.XRPCurrencyAmount(40),
		}
	}

	t.Run("round-trip amounts", func(t *testing.T) {
		t.Parallel()
		for _, kind := range []string{"XRP", "IOU", "MPT", "mixed"} {
			t.Run(kind, func(t *testing.T) {
				t.Parallel()
				want := &Payment{
					BaseTx: BaseTx{
						Account:         testAmountAccount,
						TransactionType: PaymentTx,
						Fee:             types.XRPCurrencyAmount(12),
						Sequence:        42,
					},
					Destination: testAmountDest,
					Amount:      testCurrencyAmount(t, kind, 0),
					DeliverMax:  testCurrencyAmount(t, kind, 1),
					DeliverMin:  testCurrencyAmount(t, kind, 2),
					SendMax:     testCurrencyAmount(t, kind, 3),
				}
				encoded, err := json.Marshal(want)
				require.NoError(t, err)

				var got Payment
				require.NoError(t, json.Unmarshal(encoded, &got))
				require.Equal(t, *want, got)
			})
		}
	})

	t.Run("omitted fields clear receiver", func(t *testing.T) {
		t.Parallel()
		dst := newSeeded()
		require.NoError(t, json.Unmarshal([]byte(`{"Sequence":7}`), dst))
		require.Equal(t, uint32(7), dst.Sequence)
		require.Empty(t, dst.Destination)
		require.Nil(t, dst.Amount)
		require.Nil(t, dst.DeliverMax)
		require.Nil(t, dst.DeliverMin)
		require.Nil(t, dst.SendMax)
	})

	t.Run("explicit null fields decode to nil", func(t *testing.T) {
		t.Parallel()
		dst := newSeeded()
		const payload = `{"Amount":null,"DeliverMax":null,"DeliverMin":null,"SendMax":null}`
		require.NoError(t, json.Unmarshal([]byte(payload), dst))
		require.Nil(t, dst.Amount)
		require.Nil(t, dst.DeliverMax)
		require.Nil(t, dst.DeliverMin)
		require.Nil(t, dst.SendMax)
	})

	t.Run("top-level null leaves receiver unchanged", func(t *testing.T) {
		t.Parallel()
		for _, fixture := range []string{"null", " \n null\t "} {
			dst := newSeeded()
			want := *dst

			require.NoError(t, dst.UnmarshalJSON([]byte(fixture)))
			require.NoError(t, json.Unmarshal([]byte(fixture), dst))
			require.Equal(t, want, *dst)
		}
	})

	t.Run("direct UnmarshalJSON rejects non-JSON Unicode whitespace around null", func(t *testing.T) {
		t.Parallel()
		var p Payment
		require.Error(t, p.UnmarshalJSON([]byte("\u00a0null")))
	})

	t.Run("errors prefix field name and preserve receiver", func(t *testing.T) {
		t.Parallel()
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
				raw:     `{"currency":"USD","mpt_issuance_id":"` + testAmountMPTIssueID + `"}`,
				wantErr: types.ErrMixedCurrencyAmountFields,
			},
		}

		for _, field := range []string{"Amount", "DeliverMax", "DeliverMin", "SendMax"} {
			for _, ic := range invalidCases {
				t.Run(field+"/"+ic.name, func(t *testing.T) {
					t.Parallel()
					dst := newSeeded()
					want := *dst

					payload := `{"Sequence":99,"` + field + `":` + ic.raw + `}`
					err := json.Unmarshal([]byte(payload), dst)
					require.Error(t, err)
					require.True(t, strings.HasPrefix(err.Error(), "Payment."+field+": "), "unexpected error: %v", err)
					if ic.wantErr != nil {
						require.ErrorIs(t, err, ic.wantErr)
					}
					require.Equal(t, want, *dst)
				})
			}
		}

		t.Run("ordinary field error leaves receiver unchanged", func(t *testing.T) {
			t.Parallel()
			dst := newSeeded()
			want := *dst

			require.Error(t, json.Unmarshal([]byte(`{"Sequence":"bad"}`), dst))
			require.Equal(t, want, *dst)
		})
	})
}

func TestTransactionCurrencyAmount_CoverageGuard(t *testing.T) {
	t.Parallel()

	// Every transaction struct with a types.CurrencyAmount field must be registered here.
	registered := []Tx{
		&AMMBid{},
		&AMMCreate{},
		&AMMDeposit{},
		&AMMWithdraw{},
		&CheckCash{},
		&CheckCreate{},
		&Clawback{},
		&EscrowCreate{},
		&LoanBrokerCoverClawback{},
		&LoanBrokerCoverDeposit{},
		&LoanBrokerCoverWithdraw{},
		&LoanPay{},
		&NFTokenAcceptOffer{},
		&NFTokenCreateOffer{},
		&NFTokenMint{},
		&OfferCreate{},
		&Payment{},
		&TrustSet{},
		&VaultClawback{},
		&VaultDeposit{},
		&VaultWithdraw{},
		&XChainAccountCreateCommit{},
		&XChainAddAccountCreateAttestation{},
		&XChainAddClaimAttestation{},
		&XChainClaim{},
		&XChainCommit{},
		&XChainCreateBridge{},
		&XChainCreateClaimID{},
		&XChainModifyBridge{},
	}

	discovered := discoverExportedCurrencyAmountStructs(t, ".")
	registeredNames := make([]string, len(registered))
	for i, tx := range registered {
		registeredNames[i] = reflect.TypeOf(tx).Elem().Name()
	}
	slices.Sort(registeredNames)
	require.Equal(t, discovered, registeredNames, "keep registered list in sync with package structs containing types.CurrencyAmount fields")

	amountType := reflect.TypeFor[types.CurrencyAmount]()

	for _, proto := range registered {
		structType := reflect.TypeOf(proto).Elem()
		name := structType.Name()
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, ok := proto.(json.Unmarshaler)
			require.True(t, ok, "%s must implement json.Unmarshaler", name)

			var amountFields []string
			wantVal := reflect.New(structType)
			elem := wantVal.Elem()
			for i := range structType.NumField() {
				field := structType.Field(i)
				if !field.IsExported() || field.Type != amountType {
					continue
				}
				elem.Field(i).Set(reflect.ValueOf(testCurrencyAmount(t, "mixed", len(amountFields))))
				amountFields = append(amountFields, field.Name)
			}
			require.NotEmpty(t, amountFields, "%s has no types.CurrencyAmount fields", name)

			encoded, err := json.Marshal(wantVal.Interface())
			require.NoError(t, err)

			gotVal := reflect.New(structType)
			require.NoError(t, json.Unmarshal(encoded, gotVal.Interface()))
			require.Equal(t, wantVal.Interface(), gotVal.Interface())

			for _, field := range amountFields {
				dst := reflect.New(structType).Interface()
				err := json.Unmarshal([]byte(`{"`+field+`":"bad"}`), dst)
				require.Error(t, err)
				require.True(t, strings.HasPrefix(err.Error(), name+"."+field+": "), "unexpected error: %v", err)
			}
		})
	}
}

func discoverExportedCurrencyAmountStructs(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)

	fset := token.NewFileSet()
	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		fileName := entry.Name()
		if !strings.HasSuffix(fileName, ".go") || strings.HasSuffix(fileName, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, fileName, nil, parser.ParseComments)
		require.NoError(t, err)
		if ast.IsGenerated(file) {
			continue
		}

		aliases := make(map[string]struct{})
		for _, imp := range file.Imports {
			importPath, err := strconv.Unquote(imp.Path.Value)
			if err != nil || importPath != "github.com/XRPLF/xrpl-go/xrpl/transaction/types" {
				continue
			}
			alias := "types"
			if imp.Name != nil {
				alias = imp.Name.Name
			}
			aliases[alias] = struct{}{}
		}
		if len(aliases) == 0 {
			continue
		}

		for _, decl := range file.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok || genDecl.Tok != token.TYPE {
				continue
			}
			for _, spec := range genDecl.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok || typeSpec.Assign.IsValid() {
					continue
				}
				st, ok := typeSpec.Type.(*ast.StructType)
				if !ok {
					continue
				}
				structName := typeSpec.Name.Name
				if !ast.IsExported(structName) {
					continue
				}
				if hasExportedCurrencyAmountField(st, aliases) {
					names = append(names, structName)
				}
			}
		}
	}
	slices.Sort(names)
	return names
}

func hasExportedCurrencyAmountField(st *ast.StructType, aliases map[string]struct{}) bool {
	for _, field := range st.Fields.List {
		if len(field.Names) == 0 {
			continue
		}
		sel, ok := field.Type.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "CurrencyAmount" {
			continue
		}
		ident, ok := sel.X.(*ast.Ident)
		if !ok {
			continue
		}
		if _, ok := aliases[ident.Name]; !ok {
			continue
		}
		if field.Tag != nil {
			if unquoted, err := strconv.Unquote(field.Tag.Value); err == nil && reflect.StructTag(unquoted).Get("json") == "-" {
				continue
			}
		}
		for _, n := range field.Names {
			if ast.IsExported(n.Name) {
				return true
			}
		}
	}
	return false
}
