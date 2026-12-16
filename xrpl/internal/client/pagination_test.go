package client

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHasMarker(t *testing.T) {
	emptyStr := ""
	nonEmptyStr := "abc"
	var nilStrPtr *string
	var nilMap map[string]any
	var nilSlice []any

	tests := []struct {
		name   string
		marker any
		want   bool
	}{
		{name: "nil", marker: nil, want: false},
		{name: "empty string", marker: "", want: false},
		{name: "typed nil pointer", marker: nilStrPtr, want: false},
		{name: "pointer to empty string", marker: &emptyStr, want: false},
		{name: "pointer to non-empty string", marker: &nonEmptyStr, want: true},
		{name: "typed nil map", marker: nilMap, want: false},
		{name: "typed nil slice", marker: nilSlice, want: false},
		{name: "non-nil func", marker: func() {}, want: false},
		{name: "non-nil chan", marker: make(chan int), want: false},
		{name: "json null raw message", marker: json.RawMessage("null"), want: false},
		{name: "padded json null raw message", marker: json.RawMessage("  null "), want: false},
		{name: "json empty string raw message", marker: json.RawMessage(`""`), want: false},
		{name: "json non-empty string raw message", marker: json.RawMessage(`"m1"`), want: true},
		{name: "non-empty string", marker: "abc123", want: true},
		{name: "object marker", marker: map[string]any{"ledger": 100, "seq": 1}, want: true},
		{name: "numeric marker", marker: 42, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, HasMarker(tt.marker))
		})
	}
}

func TestRequestNextPage(t *testing.T) {
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()

	fetchErr := errors.New("transport failed")

	tests := []struct {
		name      string
		ctx       context.Context
		marker    any
		fetchErr  error
		wantCalls int
		wantRes   string
		wantErr   error
	}{
		{
			name:      "fetches next page with string marker",
			ctx:       context.Background(),
			marker:    "page-2",
			wantCalls: 1,
			wantRes:   "page-2-result",
		},
		{
			name:      "missing marker returns ErrNoNextPage",
			ctx:       context.Background(),
			marker:    nil,
			wantCalls: 0,
			wantErr:   ErrNoNextPage,
		},
		{
			name:      "empty string marker returns ErrNoNextPage",
			ctx:       context.Background(),
			marker:    "",
			wantCalls: 0,
			wantErr:   ErrNoNextPage,
		},
		{
			name:      "canceled context stops before fetch",
			ctx:       canceledCtx,
			marker:    "page-2",
			wantCalls: 0,
			wantErr:   context.Canceled,
		},
		{
			name:      "propagates fetch error",
			ctx:       context.Background(),
			marker:    "page-2",
			fetchErr:  fetchErr,
			wantCalls: 1,
			wantErr:   fetchErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			res, err := RequestNextPage(tt.ctx, tt.marker, func(_ context.Context, marker any) (string, error) {
				calls++
				require.Equal(t, tt.marker, marker)
				if tt.fetchErr != nil {
					return "", tt.fetchErr
				}
				return "page-2-result", nil
			})
			require.Equal(t, tt.wantCalls, calls)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.wantRes, res)
		})
	}
}

func TestRequestAll(t *testing.T) {
	type page struct {
		id     int
		marker any
	}

	tests := []struct {
		name          string
		opts          *RequestAllOptions
		initialMarker any
		pages         []page
		wantCount     int
		wantFetches   int
		wantErr       error
	}{
		{
			name:      "single page without marker",
			pages:     []page{{id: 1}},
			wantCount: 1,
		},
		{
			name: "multi page with string and object markers",
			pages: []page{
				{id: 1, marker: "m1"},
				{id: 2, marker: map[string]any{"ledger": 100, "seq": 2}},
				{id: 3},
			},
			wantCount: 3,
		},
		{
			name: "exact MaxPages without remaining marker succeeds",
			opts: &RequestAllOptions{MaxPages: 2},
			pages: []page{
				{id: 1, marker: "m1"},
				{id: 2},
			},
			wantCount: 2,
		},
		{
			name: "exceeding MaxPages returns partial pages alongside ErrMaxPagesExceeded",
			opts: &RequestAllOptions{MaxPages: 2},
			pages: []page{
				{id: 1, marker: "m1"},
				{id: 2, marker: "m2"},
				{id: 3},
			},
			wantCount: 2,
			wantErr:   ErrMaxPagesExceeded,
		},
		{
			name: "repeated marker on MaxPages-th page returns partial pages alongside ErrMaxPagesExceeded",
			opts: &RequestAllOptions{MaxPages: 2},
			pages: []page{
				{id: 1, marker: "m1"},
				{id: 2, marker: "m1"},
			},
			wantCount: 2,
			wantErr:   ErrMaxPagesExceeded,
		},
		{
			name:    "negative MaxPages returns ErrInvalidMaxPages",
			opts:    &RequestAllOptions{MaxPages: -1},
			pages:   []page{{id: 1}},
			wantErr: ErrInvalidMaxPages,
		},
		{
			name: "identical consecutive marker returns ErrPaginationLoop",
			pages: []page{
				{id: 1, marker: "same"},
				{id: 2, marker: "same"},
			},
			wantErr: ErrPaginationLoop,
		},
		{
			name: "cyclic marker A->B->A returns ErrPaginationLoop",
			pages: []page{
				{id: 1, marker: map[string]any{"a": 1, "b": 2}},
				{id: 2, marker: map[string]any{"a": 2, "b": 3}},
				{id: 3, marker: map[string]any{"b": 2, "a": 1}},
			},
			wantErr: ErrPaginationLoop,
		},
		{
			name:          "repeated initial marker on page 1 returns ErrPaginationLoop without duplicate fetch",
			initialMarker: "resume-m1",
			pages: []page{
				{id: 1, marker: "resume-m1"},
				{id: 2, marker: "resume-m1"},
			},
			wantFetches: 1,
			wantErr:     ErrPaginationLoop,
		},
		{
			name:          "raw JSON initial marker with different key order matches decoded object marker",
			initialMarker: json.RawMessage(`{"seq":2,"ledger":1}`),
			pages: []page{
				{id: 1, marker: map[string]any{"ledger": json.Number("1"), "seq": json.Number("2")}},
				{id: 2, marker: map[string]any{"ledger": json.Number("1"), "seq": json.Number("2")}},
			},
			wantFetches: 1,
			wantErr:     ErrPaginationLoop,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			idx := 0
			var seenMarkers []any
			got, err := RequestAll(
				context.Background(),
				tt.opts,
				tt.initialMarker,
				func(_ context.Context, marker any) (page, error) {
					seenMarkers = append(seenMarkers, marker)
					p := tt.pages[idx]
					idx++
					return p, nil
				},
				func(p page) any { return p.marker },
			)
			if tt.wantFetches > 0 {
				require.Equal(t, tt.wantFetches, idx)
			}
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				if tt.wantCount > 0 {
					require.Len(t, got, tt.wantCount)
				} else {
					require.Nil(t, got)
				}
				return
			}
			require.NoError(t, err)
			require.Len(t, got, tt.wantCount)
			require.Nil(t, seenMarkers[0])
		})
	}
}

func TestRequestAll_ContextCanceledBetweenPages(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0

	got, err := RequestAll(
		ctx,
		nil,
		nil,
		func(_ context.Context, _ any) (map[string]any, error) {
			calls++
			if calls == 1 {
				cancel()
				return map[string]any{"marker": "next"}, nil
			}
			return map[string]any{}, nil
		},
		func(resp map[string]any) any { return resp["marker"] },
	)
	require.ErrorIs(t, err, context.Canceled)
	require.Nil(t, got)
	require.Equal(t, 1, calls)
}

func TestApplyMarkerOverlay(t *testing.T) {
	t.Run("removes absent serialized markers when override is absent", func(t *testing.T) {
		var nilStr *string
		for _, override := range []any{nil, "", nilStr} {
			for _, absent := range []any{nil, ""} {
				params := map[string]any{"account": "rAcc", "marker": absent}
				ApplyMarkerOverlay(params, override)
				require.NotContains(t, params, "marker")
			}
		}
	})

	t.Run("preserves active initial marker when override is nil", func(t *testing.T) {
		params := map[string]any{"account": "rAcc", "marker": "m1"}
		ApplyMarkerOverlay(params, nil)
		require.Equal(t, "m1", params["marker"])
	})

	t.Run("sets explicit marker override", func(t *testing.T) {
		params := map[string]any{"account": "rAcc"}
		ApplyMarkerOverlay(params, "m2")
		require.Equal(t, "m2", params["marker"])
	})
}
