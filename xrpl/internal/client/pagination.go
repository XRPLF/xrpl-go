package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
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
// Untyped nil, typed nil pointers/maps/slices, empty strings, and JSON null
// values are treated as absent.
func HasMarker(marker any) bool {
	if marker == nil {
		return false
	}
	switch v := marker.(type) {
	case string:
		return v != ""
	case json.RawMessage:
		trimmed := bytes.TrimSpace(v)
		return len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) && !bytes.Equal(trimmed, []byte(`""`))
	}

	rv := reflect.ValueOf(marker)
	kind := rv.Kind()
	if kind == reflect.Pointer {
		if rv.IsNil() {
			return false
		}
		return HasMarker(rv.Elem().Interface())
	}
	if kind == reflect.Map || kind == reflect.Slice || kind == reflect.Interface || kind == reflect.Func || kind == reflect.Chan {
		return !rv.IsNil()
	}
	return true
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
// until the server omits marker. Any Limit field on the request applies per page
// (matching XRPL wire semantics), while opts.MaxPages bounds total pages. It
// checks ctx cancellation before every page, guards against repeated markers
// with ErrPaginationLoop, and returns the partial pages alongside
// ErrMaxPagesExceeded when opts.MaxPages is exceeded.
func RequestAll[Res any](
	ctx context.Context,
	opts *RequestAllOptions,
	fetch func(ctx context.Context, marker any) (Res, error),
	extractMarker func(Res) any,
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
		pages       []Res
		nextMarker  any
		seenMarkers = make(map[string]struct{})
	)

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		page, err := fetch(ctx, nextMarker)
		if err != nil {
			return nil, err
		}
		pages = append(pages, page)

		marker := extractMarker(page)
		if !HasMarker(marker) {
			return pages, nil
		}

		if maxPages > 0 && len(pages) >= maxPages {
			return pages, ErrMaxPagesExceeded
		}

		key, err := canonicalMarkerKey(marker)
		if err != nil {
			return nil, err
		}
		if _, seen := seenMarkers[key]; seen {
			return nil, ErrPaginationLoop
		}
		seenMarkers[key] = struct{}{}

		nextMarker = marker
	}
}

func canonicalMarkerKey(marker any) (string, error) {
	encoded, err := json.Marshal(marker)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrPaginationLoop, err)
	}
	return string(encoded), nil
}
