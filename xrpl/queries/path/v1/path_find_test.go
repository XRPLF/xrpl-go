package v1

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/stretchr/testify/require"
)

func TestPathFindCloseRequest(t *testing.T) {
	s := FindCloseRequest{
		Subcommand: Close,
	}

	require.Equal(t, version.RippledAPIV1, s.APIVersion())

	j := `{
	"subcommand": "close"
}`

	if err := testutil.SerializeAndDeserialize(t, s, j); err != nil {
		t.Error(err)
	}
}

func TestPathFindStatusRequest(t *testing.T) {
	s := FindStatusRequest{
		Subcommand: Status,
	}

	require.Equal(t, version.RippledAPIV1, s.APIVersion())

	j := `{
	"subcommand": "status"
}`

	if err := testutil.SerializeAndDeserialize(t, s, j); err != nil {
		t.Error(err)
	}
}

func TestPathFindV1ResponseStatusAndDomain(t *testing.T) {
	payload := `{"alternatives":[],"destination_account":"rDest","destination_amount":"100","domain":"0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF","full_reply":true,"id":1,"source_account":"rSrc","status":"success"}`
	var raw map[string]any
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&raw))

	var got FindResponse
	require.NoError(t, clientinternal.DecodeResultInto(raw, &got))
	require.Equal(t, "success", got.Status)
	require.Equal(t, "0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF", got.Domain)
}
