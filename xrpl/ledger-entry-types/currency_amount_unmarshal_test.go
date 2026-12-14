package ledger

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

func TestAMM_CurrencyAmountUnmarshalBehavior(t *testing.T) {
	t.Parallel()

	newSeeded := func() AMM {
		return AMM{
			Account:        "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
			TradingFee:     500,
			LPTokenBalance: types.XRPCurrencyAmount(10),
			AuctionSlot: AuctionSlot{
				Account: "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				Price:   types.XRPCurrencyAmount(5),
			},
		}
	}

	t.Run("omitted and null clear receiver", func(t *testing.T) {
		t.Parallel()
		for _, fixture := range []string{`{}`, `{"LPTokenBalance":null}`, "{\"LPTokenBalance\": \n null }"} {
			amm := newSeeded()
			require.NoError(t, json.Unmarshal([]byte(fixture), &amm))
			require.Equal(t, AMM{}, amm)
		}
	})

	t.Run("top-level null leaves receiver unchanged", func(t *testing.T) {
		t.Parallel()
		for _, fixture := range []string{"null", " \n null\t "} {
			amm := newSeeded()
			want := amm
			require.NoError(t, amm.UnmarshalJSON([]byte(fixture)))
			require.NoError(t, json.Unmarshal([]byte(fixture), &amm))
			require.Equal(t, want, amm)
		}
	})

	t.Run("errors prefix field name and preserve receiver", func(t *testing.T) {
		t.Parallel()
		for _, tt := range []struct {
			name       string
			fixture    string
			wantErr    error
			wantPrefix string
		}{
			{"invalid LPTokenBalance", `{"TradingFee":600,"LPTokenBalance":"bad"}`, strconv.ErrSyntax, "AMM.LPTokenBalance: "},
			{"mixed LPTokenBalance fields", `{"LPTokenBalance":{"currency":"USD","mpt_issuance_id":"id"}}`, types.ErrMixedCurrencyAmountFields, "AMM.LPTokenBalance: "},
			{"invalid nested AuctionSlot Price", `{"LPTokenBalance":"10","AuctionSlot":{"Price":"bad"}}`, strconv.ErrSyntax, "AuctionSlot.Price: "},
			{"ordinary field error", `{"LPTokenBalance":"10","TradingFee":"bad"}`, nil, ""},
		} {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				amm := newSeeded()
				want := amm

				err := json.Unmarshal([]byte(tt.fixture), &amm)
				require.Error(t, err)
				if tt.wantPrefix != "" {
					require.True(t, strings.HasPrefix(err.Error(), tt.wantPrefix), "unexpected error: %v", err)
				}
				if tt.wantErr != nil {
					require.ErrorIs(t, err, tt.wantErr)
				}
				require.Equal(t, want, amm)
			})
		}
	})
}

func TestLedgerCurrencyAmount_CoverageGuard(t *testing.T) {
	t.Parallel()

	// Every ledger struct with a types.CurrencyAmount field must be covered.
	registered := []any{
		&AMM{},
		&AuctionSlot{},
		&Bridge{},
		&Check{},
		&Escrow{},
		&NFTokenOffer{},
		&Offer{},
		&XChainClaimProofSig{},
		&XChainCreateAccountProofSig{},
		&XChainOwnedClaimID{},
	}

	discovered := discoverLedgerCurrencyAmountStructs(t, ".")
	registeredNames := make([]string, len(registered))
	for i, proto := range registered {
		registeredNames[i] = reflect.TypeOf(proto).Elem().Name()
	}
	slices.Sort(registeredNames)
	require.Equal(t, discovered, registeredNames, "keep registered list in sync with ledger structs containing types.CurrencyAmount fields")

	amountType := reflect.TypeFor[types.CurrencyAmount]()
	samples := []types.CurrencyAmount{
		types.XRPCurrencyAmount(9007199254740993),
		types.IssuedCurrencyAmount{
			Currency: "USD",
			Issuer:   "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			Value:    "12.5",
		},
		types.MPTCurrencyAmount{
			MPTIssuanceID: "00000001A407AF5856CE97C4D485191ACFDCB37A7DEB3EDC",
			Value:         "42",
		},
	}

	for _, proto := range registered {
		structType := reflect.TypeOf(proto).Elem()
		name := structType.Name()
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, ok := proto.(json.Unmarshaler)
			require.True(t, ok, "%s must implement json.Unmarshaler", name)

			for sampleIdx, sample := range samples {
				wantVal := reflect.New(structType)
				elem := wantVal.Elem()
				var amountFields []string
				for i := range structType.NumField() {
					field := structType.Field(i)
					if !field.IsExported() || field.Type != amountType {
						continue
					}
					elem.Field(i).Set(reflect.ValueOf(sample))
					amountFields = append(amountFields, field.Name)
				}
				require.NotEmpty(t, amountFields, "%s has no types.CurrencyAmount fields", name)

				encoded, err := json.Marshal(wantVal.Interface())
				require.NoError(t, err)

				gotVal := reflect.New(structType)
				require.NoError(t, json.Unmarshal(encoded, gotVal.Interface()))
				require.Equal(t, wantVal.Interface(), gotVal.Interface())

				if sampleIdx == 0 {
					for _, field := range amountFields {
						dst := reflect.New(structType).Interface()
						err := json.Unmarshal([]byte(`{"`+field+`":"bad"}`), dst)
						require.Error(t, err)
						require.True(t, strings.HasPrefix(err.Error(), name+"."+field+": "), "unexpected error: %v", err)
					}
				}
			}
		})
	}
}

func discoverLedgerCurrencyAmountStructs(t *testing.T, dir string) []string {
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
					if _, ok := aliases[ident.Name]; ok {
						names = append(names, structName)
						break
					}
				}
			}
		}
	}
	slices.Sort(names)
	return names
}
