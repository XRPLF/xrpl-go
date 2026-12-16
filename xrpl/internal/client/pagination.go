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
// Untyped nil, typed nil pointers/maps/slices, empty strings, JSON null values,
// and non-JSON-serializable funcs/chans are treated as absent.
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
	if kind == reflect.Map || kind == reflect.Slice {
		return !rv.IsNil()
	}
	if kind == reflect.Func || kind == reflect.Chan {
		return false
	}
	return true
}

// ApplyMarkerOverlay sets marker on params when active (HasMarker), or deletes
// an absent/empty marker carried over from the serialized request (such as
// typed-nil pointers, empty strings, or JSON null).
func ApplyMarkerOverlay(params map[string]any, marker any) {
	if HasMarker(marker) {
		params["marker"] = marker
		return
	}
	if rawMarker, ok := params["marker"]; ok && !HasMarker(rawMarker) {
		delete(params, "marker")
	}
}

// ExtractRequestMarker inspects req for an exported Marker field and returns its
// value when present, or nil otherwise.
func ExtractRequestMarker(req any) any {
	if isNilPointer(req) {
		return nil
	}
	rv := reflect.ValueOf(req)
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return nil
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return nil
	}
	field := rv.FieldByName("Marker")
	if !field.IsValid() || !field.CanInterface() {
		return nil
	}
	return field.Interface()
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
// (including initialMarker when resuming pagination) with ErrPaginationLoop, and
// returns the partial pages alongside ErrMaxPagesExceeded when opts.MaxPages is
// exceeded.
func RequestAll[Res any](
	ctx context.Context,
	opts *RequestAllOptions,
	initialMarker any,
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
		pages      []Res
		nextMarker any
		tracker    markerTracker
	)
	if err := tracker.seed(initialMarker); err != nil {
		return nil, err
	}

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

		more, err := tracker.next(marker)
		if err != nil {
			return nil, err
		}
		if !more {
			return pages, nil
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
// is finished, or (false, ErrPaginationLoop) on a repeated or unmarshalable marker.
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
		return "", fmt.Errorf("%w: %w", ErrPaginationLoop, err)
	}
	var normalized any
	dec := json.NewDecoder(bytes.NewReader(encoded))
	dec.UseNumber()
	if err := dec.Decode(&normalized); err != nil {
		return "", fmt.Errorf("%w: %w", ErrPaginationLoop, err)
	}
	canonical, err := json.Marshal(normalized)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrPaginationLoop, err)
	}
	return string(canonical), nil
}
