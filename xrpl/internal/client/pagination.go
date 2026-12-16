package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/XRPLF/xrpl-go/pkg/typecheck"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
)

// RequestAllOptions configures multi-page collection in RequestAll.
// A nil *RequestAllOptions fetches all pages until the server stops returning a marker.
type RequestAllOptions struct {
	// MaxPages limits the maximum number of pages fetched. Zero means no page cap.
	// Negative values return ErrInvalidMaxPages. If the server still returns a
	// marker after MaxPages pages have been fetched, RequestAll returns the
	// partial pages collected so far alongside ErrMaxPagesExceeded.
	MaxPages int
}

// HasMarker reports whether marker represents an active XRPL pagination marker.
// Nil, empty strings, JSON null/empty-string raw messages, and nil maps/slices
// are treated as absent.
func HasMarker(marker any) bool {
	switch v := marker.(type) {
	case nil:
		return false
	case string:
		return v != ""
	case json.RawMessage:
		trimmed := bytes.TrimSpace(v)
		return len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) && !bytes.Equal(trimmed, []byte(`""`))
	case map[string]any:
		return v != nil
	case []any:
		return v != nil
	default:
		return true
	}
}

// ApplyMarkerOverlay sets marker on params when active (HasMarker), or deletes
// an absent/empty marker carried over from the serialized request.
func ApplyMarkerOverlay(params map[string]any, marker any) {
	if HasMarker(marker) {
		params["marker"] = marker
		return
	}
	if rawMarker, ok := params["marker"]; ok && !HasMarker(rawMarker) {
		delete(params, "marker")
	}
}

// ApplyLedgerIndexOverlay pins ledger_index on params to pinnedLedger when
// pinnedLedger is non-zero and params does not already specify a ledger_hash
// or a concrete numeric ledger_index.
func ApplyLedgerIndexOverlay(params map[string]any, pinnedLedger common.LedgerIndex) {
	if pinnedLedger == 0 {
		return
	}
	if hash, ok := params["ledger_hash"].(string); ok && hash != "" {
		return
	}
	existing, ok := params["ledger_index"]
	if !ok || existing == nil {
		params["ledger_index"] = pinnedLedger
		return
	}
	if named, isString := existing.(string); isString {
		switch named {
		case "", common.Validated.Ledger(), common.Closed.Ledger(), common.Current.Ledger():
			params["ledger_index"] = pinnedLedger
		}
	}
}

// ExtractResponseLedgerIndex extracts a positive numeric ledger_index from a
// decoded response result map, or returns 0 when absent or non-numeric.
func ExtractResponseLedgerIndex(result map[string]any) common.LedgerIndex {
	if len(result) == 0 {
		return 0
	}
	raw, ok := result["ledger_index"]
	if !ok || raw == nil {
		return 0
	}
	if idx, ok := raw.(common.LedgerIndex); ok {
		return idx
	}
	n, ok := typecheck.ToUint32(raw)
	if !ok {
		return 0
	}
	return common.LedgerIndex(n)
}

// ExtractRequestMarker extracts the JSON "marker" field from req when present
// and active, or returns nil otherwise.
func ExtractRequestMarker(req any) any {
	params, err := MarshalRequestObject(req)
	if err != nil {
		return nil
	}
	marker := params["marker"]
	if !HasMarker(marker) {
		return nil
	}
	return marker
}

// RequestNextPage fetches the next page using marker. It returns ErrNoNextPage
// when marker is absent and respects ctx cancellation before issuing the call.
func RequestNextPage[Res any](
	ctx context.Context,
	marker any,
	fetch func(ctx context.Context, marker any) (Res, error),
) (Res, error) {
	var zero Res
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	if !HasMarker(marker) {
		return zero, ErrNoNextPage
	}
	return fetch(ctx, marker)
}

// RequestAll fetches pages sequentially starting from the request's initial state
// until the server omits marker. Any Limit field on the request is forwarded on
// each page as rippled's per-page limit, while opts.MaxPages bounds total pages.
// After the first page, if the response includes a numeric ledger_index, later
// pages pin that ledger_index unless the request already specifies ledger_hash
// or a numeric ledger_index. RequestAll checks ctx cancellation before every page,
// guards against repeated markers (including initialMarker when resuming
// pagination) with ErrPaginationLoop, and returns any pages collected so far
// alongside any error (context cancellation, fetch error, ErrMaxPagesExceeded,
// ErrPaginationLoop, or ErrInvalidMarker).
func RequestAll[Res any](
	ctx context.Context,
	opts *RequestAllOptions,
	initialMarker any,
	fetch func(ctx context.Context, marker any, pinnedLedger common.LedgerIndex) (Res, error),
	extractMarker func(Res) any,
	extractLedgerIndex func(Res) common.LedgerIndex,
) ([]Res, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	maxPages := 0
	if opts != nil {
		if opts.MaxPages < 0 {
			return nil, ErrInvalidMaxPages
		}
		maxPages = opts.MaxPages
	}

	var (
		pages        []Res
		pinnedLedger common.LedgerIndex
	)

	err := paginate(
		ctx,
		initialMarker,
		func(ctx context.Context, marker any) (Res, error) {
			return fetch(ctx, marker, pinnedLedger)
		},
		extractMarker,
		func(page Res, hasMore bool) (bool, error) {
			pages = append(pages, page)
			if len(pages) == 1 && extractLedgerIndex != nil {
				pinnedLedger = extractLedgerIndex(page)
			}
			if hasMore && maxPages > 0 && len(pages) >= maxPages {
				return false, ErrMaxPagesExceeded
			}
			return true, nil
		},
	)
	return pages, err
}

func paginate[Res any](
	ctx context.Context,
	initialMarker any,
	fetch func(ctx context.Context, marker any) (Res, error),
	extractMarker func(Res) any,
	onPage func(page Res, hasMore bool) (keepGoing bool, err error),
) error {
	var (
		nextMarker any
		tracker    markerTracker
	)
	if err := tracker.seed(initialMarker); err != nil {
		return err
	}

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		page, err := fetch(ctx, nextMarker)
		if err != nil {
			return err
		}

		marker := extractMarker(page)
		hasMore := HasMarker(marker)

		keepGoing, err := onPage(page, hasMore)
		if err != nil {
			return err
		}
		if !hasMore || !keepGoing {
			return nil
		}

		more, err := tracker.next(marker)
		if err != nil {
			return err
		}
		if !more {
			return nil
		}

		nextMarker = marker
	}
}

type markerTracker struct {
	seen map[string]struct{}
}

func (t *markerTracker) seed(marker any) error {
	if !HasMarker(marker) {
		return nil
	}
	key, err := canonicalMarkerKey(marker)
	if err != nil {
		return err
	}
	if t.seen == nil {
		t.seen = make(map[string]struct{})
	}
	t.seen[key] = struct{}{}
	return nil
}

// next validates marker and records it. It returns (false, nil) when pagination
// is finished, (false, ErrPaginationLoop) on a repeated marker, or
// (false, ErrInvalidMarker) when the marker cannot be canonicalized.
func (t *markerTracker) next(marker any) (bool, error) {
	if !HasMarker(marker) {
		return false, nil
	}
	key, err := canonicalMarkerKey(marker)
	if err != nil {
		return false, err
	}
	if t.seen == nil {
		t.seen = make(map[string]struct{})
	}
	if _, seen := t.seen[key]; seen {
		return false, ErrPaginationLoop
	}
	t.seen[key] = struct{}{}
	return true, nil
}

func canonicalMarkerKey(marker any) (string, error) {
	encoded, err := json.Marshal(marker)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidMarker, err)
	}
	var normalized any
	dec := json.NewDecoder(bytes.NewReader(encoded))
	dec.UseNumber()
	if err := dec.Decode(&normalized); err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidMarker, err)
	}
	canonical, err := json.Marshal(normalized)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidMarker, err)
	}
	return string(canonical), nil
}
