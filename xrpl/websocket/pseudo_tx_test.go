package websocket

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/XRPLF/xrpl-go/xrpl/internal/client/clienttest"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
	"github.com/XRPLF/xrpl-go/xrpl/websocket/testutil"
	wstypes "github.com/XRPLF/xrpl-go/xrpl/websocket/types"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

func newWSPseudoTxHarness(cl *Client, requestCount func() int) clienttest.PseudoTxHarness {
	return clienttest.PseudoTxHarness{
		SubmitTx: func(tx transaction.FlatTransaction, w *wallet.Wallet) error {
			_, err := cl.SubmitTx(tx, &wstypes.SubmitOptions{Autofill: true, Wallet: w})
			return err
		},
		SubmitTxAndWait: func(tx transaction.FlatTransaction, w *wallet.Wallet) error {
			_, err := cl.SubmitTxAndWait(tx, &wstypes.SubmitOptions{Autofill: true, Wallet: w})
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
			cl, seen, cleanup := setupWSSubmitCapture(t)
			t.Cleanup(cleanup)
			return newWSPseudoTxHarness(cl, func() int { return len(seen) })
		},
		func(t *testing.T) clienttest.PseudoTxHarness {
			t.Helper()
			var requestsSeen atomic.Int32
			mock := &testutil.MockWebSocketServer{}
			server := mock.TestWebSocketServer(func(conn *websocket.Conn) {
				for {
					if _, _, err := conn.ReadMessage(); err != nil {
						return
					}
					requestsSeen.Add(1)
				}
			})
			url, err := testutil.ConvertHTTPToWS(server.URL)
			require.NoError(t, err)
			// Cold client with uncached identity (not connected and no setTrustedTestNetworkIdentity).
			cl := NewClient(NewClientConfig().WithHost(url).WithTimeout(time.Second))
			t.Cleanup(server.Close)
			return newWSPseudoTxHarness(cl, func() int { return int(requestsSeen.Load()) })
		},
	)
}
