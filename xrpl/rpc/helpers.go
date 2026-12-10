package rpc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	account "github.com/XRPLF/xrpl-go/xrpl/queries/account"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/ledger"
	requests "github.com/XRPLF/xrpl-go/xrpl/queries/transactions"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"

	jsoniter "github.com/json-iterator/go"

	commonconstants "github.com/XRPLF/xrpl-go/xrpl/common"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
)

const (
	// RestrictedNetworks is the largest network ID for which transactions omit NetworkID.
	RestrictedNetworks = clientinternal.RestrictedNetworks
	// RequiredNetworkIDVersion is the first rippled version that enforces NetworkID.
	RequiredNetworkIDVersion = clientinternal.RequiredNetworkIDVersion
)

// createRequest formats the parameters and method name ready for sending a request
// without mutating reqParams.
func createRequest(reqParams XRPLRequest) ([]byte, error) {
	return createRequestWithMarker(reqParams, nil)
}

// createRequestWithMarker formats a JSON-RPC request while overlaying api_version
// and (when non-nil) marker on the serialized params without mutating reqParams.
func createRequestWithMarker(reqParams XRPLRequest, marker any) ([]byte, error) {
	rawParams, err := jsoniter.Marshal(reqParams)
	if err != nil {
		return nil, ErrFailedToMarshalJSONRPCRequest{
			Method: reqParams.Method(),
			Params: reqParams,
			Err:    err,
		}
	}

	var paramsMap map[string]any
	dec := json.NewDecoder(bytes.NewReader(rawParams))
	dec.UseNumber()
	if err := dec.Decode(&paramsMap); err != nil {
		return nil, ErrFailedToMarshalJSONRPCRequest{
			Method: reqParams.Method(),
			Params: reqParams,
			Err:    err,
		}
	}

	apiVersion := reqParams.APIVersion()
	if marker == nil {
		present, matches := paramsMapAPIVersionMatches(paramsMap, apiVersion)
		if matches {
			if len(paramsMap) == 0 {
				return marshalJSONRPCRequest(reqParams.Method(), Request{Method: reqParams.Method()}, reqParams)
			}
			return marshalJSONRPCRequest(
				reqParams.Method(),
				Request{Method: reqParams.Method(), Params: [1]any{json.RawMessage(rawParams)}},
				reqParams,
			)
		}
		if !present && apiVersion != 0 {
			trimmed := bytes.TrimSpace(rawParams)
			var withVersion []byte
			if bytes.Equal(trimmed, []byte("{}")) {
				withVersion = fmt.Appendf(nil, `{"api_version":%d}`, apiVersion)
			} else if len(trimmed) > 0 && trimmed[0] == '{' {
				withVersion = fmt.Appendf(nil, `{"api_version":%d,%s`, apiVersion, trimmed[1:])
			}
			if withVersion != nil {
				return marshalJSONRPCRequest(
					reqParams.Method(),
					Request{Method: reqParams.Method(), Params: [1]any{json.RawMessage(withVersion)}},
					reqParams,
				)
			}
		}
	}

	if paramsMap == nil {
		paramsMap = make(map[string]any)
	}
	if apiVersion != 0 {
		paramsMap["api_version"] = apiVersion
	}
	if marker != nil {
		paramsMap["marker"] = marker
	}

	return marshalJSONRPCRequest(
		reqParams.Method(),
		Request{Method: reqParams.Method(), Params: [1]any{paramsMap}},
		paramsMap,
	)
}

func paramsMapAPIVersionMatches(paramsMap map[string]any, want int) (present bool, matches bool) {
	raw, ok := paramsMap["api_version"]
	if !ok {
		return false, want == 0
	}
	if num, ok := raw.(json.Number); ok {
		got, err := num.Int64()
		return true, err == nil && got == int64(want)
	}
	return true, false
}

func marshalJSONRPCRequest(method string, body Request, params any) ([]byte, error) {
	jsonBytes, err := json.Marshal(body)
	if err != nil {
		return nil, ErrFailedToMarshalJSONRPCRequest{
			Method: method,
			Params: params,
			Err:    err,
		}
	}
	return jsonBytes, nil
}

// checkForError reads the http response and formats the error if it exists
func checkForError(res *http.Response, maxResponseSize int64) (Response, error) {
	var jr Response

	b, err := readResponseBody(res.Body, maxResponseSize)
	if err != nil || b == nil {
		return jr, err
	}

	// In case a different error code is returned
	if res.StatusCode != 200 {
		return jr, &ClientError{ErrorString: string(b)}
	}

	var envelope struct {
		Response
		Error json.RawMessage `json:"error"`
	}
	jDec := json.NewDecoder(bytes.NewReader(b))
	jDec.UseNumber()
	err = jDec.Decode(&envelope)
	if err != nil {
		return jr, err
	}

	jr = envelope.Response

	// A present error field must be a string. Treat null and other values as
	// malformed responses instead of accepting proxy-modified success payloads.
	if errorValue, ok := jr.Result["error"]; ok {
		return jr, decodeResultErrorField(errorValue)
	}

	// Some XRPL servers and proxies (for example, rate-limit slowDown or tooBusy
	// replies) return HTTP 200 with a top-level "error" field instead of wrapping
	// it inside "result". JSON-RPC 1.0 proxies may also include "error": null
	// alongside a valid "result" object on success.
	if trimmed := bytes.TrimSpace(envelope.Error); len(trimmed) > 0 {
		if bytes.Equal(trimmed, []byte("null")) {
			if jr.Result != nil {
				return jr, nil
			}
			return jr, decodeResultErrorField(nil)
		}
		var errorString string
		if err := json.Unmarshal(trimmed, &errorString); err != nil {
			return jr, fmt.Errorf("%w: %w", ErrResponseErrorFieldIsNotAString, err)
		}
		return jr, &ClientError{ErrorString: errorString}
	}

	return jr, nil
}

func decodeResultErrorField(errorValue any) error {
	errorString, ok := errorValue.(string)
	if !ok {
		return fmt.Errorf("%w: got %T", ErrResponseErrorFieldIsNotAString, errorValue)
	}
	return &ClientError{ErrorString: errorString}
}

func readResponseBody(body io.Reader, maxResponseSize int64) ([]byte, error) {
	if maxResponseSize == 0 {
		return io.ReadAll(body)
	}
	if maxResponseSize < 0 {
		maxResponseSize = defaultMaxResponseSize
	}

	limit := maxResponseSize
	if maxResponseSize < math.MaxInt64 {
		limit++
	}

	b, err := io.ReadAll(io.LimitReader(body, limit))
	if err != nil {
		return nil, err
	}
	// Deliberately do not drain the remaining body on oversize: closing without
	// draining costs one TCP reconnect, but draining would defeat the memory cap.
	if int64(len(b)) > maxResponseSize {
		return nil, ErrResponseTooLarge
	}

	return b, nil
}

// setValidTransactionAddresses applies the shared X-address and tag policy.
func (c *Client) setValidTransactionAddresses(tx *transaction.FlatTransaction) error {
	return clientinternal.SetValidAddresses(*tx)
}

// Sets the next valid sequence number for a given transaction.
func (c *Client) setTransactionNextValidSequenceNumber(
	ctx context.Context,
	tx *transaction.FlatTransaction,
) error {
	if _, ok := (*tx)["Account"].(string); !ok {
		return ErrMissingAccountInTransaction
	}
	var res account.InfoResponse
	if err := c.requestResult(ctx, &account.InfoRequest{
		Account:     types.Address((*tx)["Account"].(string)),
		LedgerIndex: common.LedgerTitle("current"),
	}, &res); err != nil {
		return err
	}

	(*tx)["Sequence"] = uint32(res.AccountData.Sequence)
	return nil
}

// requestResultFunc adapts the client transport to the shared client helpers.
func (c *Client) requestResultFunc() clientinternal.RequestResultFunc {
	return func(ctx context.Context, req clientinternal.Request, result any) error {
		return c.requestResult(ctx, req, result)
	}
}

func (c *Client) feeSettings() clientinternal.FeeSettings {
	return clientinternal.FeeSettings{Cushion: c.cfg.feeCushion, MaxFeeXRP: c.cfg.maxFeeXRP}
}

// calculateFeePerTransactionType calculates the fee for a transaction,
// including special costs for EscrowFinish, owner-reserve transactions, Batch,
// confidential MPT transactions, LoanSet, multisigning, and multisigned
// sponsor signatures.
func (c *Client) calculateFeePerTransactionType(
	ctx context.Context,
	tx *transaction.FlatTransaction,
	nSigners uint64,
) error {
	_, err := clientinternal.CalculateFee(ctx, c.requestResultFunc(), tx, nSigners, c.feeSettings())
	return err
}

// Sets the latest validated ledger sequence for the transaction.
// Modifies the `LastLedgerSequence` field in the tx.
func (c *Client) setLastLedgerSequence(ctx context.Context, tx *transaction.FlatTransaction) error {
	var response ledger.Response
	if err := c.requestResult(ctx, &ledger.Request{
		LedgerIndex: common.LedgerTitle("validated"),
	}, &response); err != nil {
		return err
	}

	(*tx)["LastLedgerSequence"] = response.LedgerIndex.Uint32() + commonconstants.LedgerOffset
	return nil
}

func (c *Client) checkAccountDeleteBlockers(ctx context.Context, address types.Address, destination string) error {
	return clientinternal.CheckAccountDeleteBlockers(ctx, c.requestResultFunc(), address, destination)
}

func (c *Client) submitMultisignedRequest(req *requests.SubmitMultisignedRequest) (*requests.SubmitMultisignedResponse, error) {
	res, err := c.Request(req)
	if err != nil {
		return nil, err
	}
	var subRes requests.SubmitMultisignedResponse
	err = res.GetResult(&subRes)
	if err != nil {
		return nil, err
	}
	return &subRes, nil
}

func (c *Client) submitRequest(
	ctx context.Context,
	req *requests.SubmitRequest,
) (*requests.SubmitResponse, error) {
	res, err := c.request(ctx, req)
	if err != nil {
		return nil, err
	}
	var subRes requests.SubmitResponse
	if err := res.GetResult(&subRes); err != nil {
		return nil, err
	}
	return &subRes, nil
}

func (c *Client) waitForTransaction(
	ctx context.Context,
	txHash string,
	lastLedgerSequence uint32,
	preliminaryResult string,
) (*requests.TxResponse, error) {
	return clientinternal.WaitForFinality(
		ctx,
		clientinternal.FinalityConfig{
			LastLedgerSequence: lastLedgerSequence,
			PreliminaryResult:  preliminaryResult,
			PollInterval:       c.cfg.retryDelay,
			MaxAttempts:        c.cfg.maxRetries,
		},
		clientinternal.TxFinalityHooks(
			func(ctx context.Context) (clientinternal.ResponseDecoder, error) {
				return c.request(ctx, &requests.TxRequest{Transaction: txHash})
			},
			func(ctx context.Context) (clientinternal.ResponseDecoder, error) {
				return c.request(ctx, &ledger.Request{LedgerIndex: common.Validated})
			},
			isTransactionNotFoundError,
		),
	)
}

func isTransactionNotFoundError(err error) bool {
	var clientErr *ClientError
	return errors.As(err, &clientErr) && clientErr.ErrorString == txnNotFound
}

// getSignedTx ensures the transaction is fully signed and returns the transaction blob.
// Submission works on a deep copy, so autofill, address conversion, NetworkID policy,
// and DeliverMax normalization never mutate the caller-owned transaction map.
//
// Even when autofill is disabled, this client submission path needs a discovered
// network identity, or trusted values from WithNetworkIdentity, before it signs.
// Call wallet.Sign directly when signing must be fully offline.
func (c *Client) getSignedTx(
	ctx context.Context,
	tx transaction.FlatTransaction,
	autofill bool,
	wallet *wallet.Wallet,
) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	working := transaction.FlatTransaction(clientinternal.CloneTransaction(tx))
	if working == nil {
		return "", ErrNilTransaction
	}
	if err := clientinternal.NormalizePaymentDeliverMax(working); err != nil {
		return "", err
	}

	signingType, err := clientinternal.InspectSignedTransaction(working, false)
	if err != nil {
		return "", err
	}
	if signingType != clientinternal.UnsignedTransaction {
		blob, err := binarycodec.Encode(working)
		if err != nil {
			return "", err
		}
		return blob, nil
	}

	if wallet == nil {
		return "", ErrMissingWallet
	}

	if autofill {
		// working is already a private deep copy, so the unexported worker is
		// enough. The public Autofill wrapper would clone it a second time.
		if err := c.autofill(ctx, &working, 0); err != nil {
			return "", err
		}
	} else {
		identity, err := c.ensureNetworkIdentity(ctx)
		if err != nil {
			return "", err
		}
		if err := clientinternal.ApplyNetworkIDPolicy(working, identity); err != nil {
			return "", err
		}
	}

	if err := ctx.Err(); err != nil {
		return "", err
	}
	txBlob, _, err := wallet.Sign(working)
	if err != nil {
		return "", err
	}
	return txBlob, nil
}
