package client

import (
	"context"

	"github.com/XRPLF/xrpl-go/xrpl/currency"
	"github.com/XRPLF/xrpl-go/xrpl/queries/account"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

const (
	minAccountLinesLimit = 10
	maxAccountLinesLimit = 400
)

// Balance represents an XRP or issued currency balance held by an account.
type Balance struct {
	Value    string `json:"value"`
	Currency string `json:"currency"`
	Issuer   string `json:"issuer,omitempty"`
}

// GetBalancesOptions configures account balance retrieval in GetBalances.
// A nil *GetBalancesOptions queries the validated ledger with no peer filter or limit.
type GetBalancesOptions struct {
	LedgerHash  common.LedgerHash
	LedgerIndex common.LedgerSpecifier
	Peer        types.Address
	Limit       int
}

// GetBalances fetches an account's XRP balance (unless Peer is set) and paginates
// all issued currency trustlines via account_lines.
func GetBalances(
	ctx context.Context,
	requestResult RequestResultFunc,
	address types.Address,
	opts *GetBalancesOptions,
) ([]Balance, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var cfg GetBalancesOptions
	if opts != nil {
		cfg = *opts
	}
	if cfg.Limit < 0 {
		return nil, ErrInvalidLimit
	}

	ledgerIndex := cfg.LedgerIndex
	if ledgerIndex == nil && cfg.LedgerHash == "" {
		ledgerIndex = common.Validated
	}

	balances := make([]Balance, 0)

	if cfg.Peer == "" {
		var info account.InfoResponse
		if err := requestResult(ctx, &account.InfoRequest{
			Account:     address,
			LedgerHash:  cfg.LedgerHash,
			LedgerIndex: ledgerIndex,
		}, &info); err != nil {
			return nil, err
		}
		if info.AccountData.Balance > 0 {
			xrp, err := currency.DropsToXrp(info.AccountData.Balance.String())
			if err != nil {
				return nil, err
			}
			balances = append(balances, Balance{
				Currency: "XRP",
				Value:    xrp,
			})
		}
	}

	var (
		marker      any
		seenMarkers = make(map[string]struct{})
	)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if cfg.Limit > 0 && len(balances) >= cfg.Limit {
			break
		}

		req := &account.LinesRequest{
			Account:     address,
			LedgerHash:  cfg.LedgerHash,
			LedgerIndex: ledgerIndex,
			Peer:        cfg.Peer,
			Marker:      marker,
		}
		if cfg.Limit > 0 {
			remaining := cfg.Limit - len(balances)
			req.Limit = clampInt(remaining, minAccountLinesLimit, maxAccountLinesLimit)
		}

		var linesResp account.LinesResponse
		if err := requestResult(ctx, req, &linesResp); err != nil {
			return nil, err
		}

		for _, line := range linesResp.Lines {
			balances = append(balances, Balance{
				Value:    line.Balance,
				Currency: line.Currency,
				Issuer:   line.Account.String(),
			})
		}

		if !HasMarker(linesResp.Marker) {
			break
		}
		if cfg.Limit > 0 && len(balances) >= cfg.Limit {
			break
		}

		key, err := canonicalMarkerKey(linesResp.Marker)
		if err != nil {
			return nil, err
		}
		if _, seen := seenMarkers[key]; seen {
			return nil, ErrPaginationLoop
		}
		seenMarkers[key] = struct{}{}
		marker = linesResp.Marker
	}

	if cfg.Limit > 0 && len(balances) > cfg.Limit {
		balances = balances[:cfg.Limit]
	}

	return balances, nil
}

func clampInt(v, minVal, maxVal int) int {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}
