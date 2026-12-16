package rpc

import (
	"net/http"
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/internal/client/clienttest"
	"github.com/XRPLF/xrpl-go/xrpl/rpc/testutil"
	rpctypes "github.com/XRPLF/xrpl-go/xrpl/rpc/types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
	"github.com/stretchr/testify/require"
)

func newRPCPseudoTxHarness(cl *Client, requestCount func() int) clienttest.PseudoTxHarness {
	return clienttest.PseudoTxHarness{
		SubmitTx: func(tx transaction.FlatTransaction, w *wallet.Wallet) error {
			_, err := cl.SubmitTx(tx, &rpctypes.SubmitOptions{Autofill: true, Wallet: w})
			return err
		},
		SubmitTxAndWait: func(tx transaction.FlatTransaction, w *wallet.Wallet) error {
			_, err := cl.SubmitTxAndWait(tx, &rpctypes.SubmitOptions{Autofill: true, Wallet: w})
			return err
		},
		SubmitTxBlob: func(blob string) error {
			_, err := cl.SubmitTxBlob(blob, false)
			return err
		},
		SubmitTxBlobAndWait: func(blob string) error {
			_, err := cl.SubmitTxBlobAndWait(blob, false)
			return err
		},
		SubmitMultisigned: func(blob string) error {
			_, err := cl.SubmitMultisigned(blob, false)
			return err
		},
		Autofill:            cl.Autofill,
		AutofillMultisigned: cl.AutofillMultisigned,
		RequestCount:        requestCount,
	}
}

func TestClientSubmitRejectsPseudoTransactions(t *testing.T) {
	clienttest.RunPseudoTransactionRejectionTests(
		t,
		func(t *testing.T) clienttest.PseudoTxHarness {
			t.Helper()
			cl, requestsSeen := setupRPCSubmitCapture(t)
			return newRPCPseudoTxHarness(cl, func() int { return len(*requestsSeen) })
		},
		func(t *testing.T) clienttest.PseudoTxHarness {
			t.Helper()
			var requestsSeen int
			mock := &testutil.JSONRPCMockClient{}
			mock.DoFunc = func(req *http.Request) (*http.Response, error) {
				requestsSeen++
				return testutil.MockResponse(rpcSubmitSuccess, http.StatusOK, mock)(req)
			}
			cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mock))
			require.NoError(t, err)
			return newRPCPseudoTxHarness(NewClient(cfg), func() int { return requestsSeen })
		},
	)
}
