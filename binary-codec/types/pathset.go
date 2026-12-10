package types

import (
	"bytes"
	"errors"
	"fmt"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/binary-codec/types/interfaces"
	"github.com/XRPLF/xrpl-go/pkg/hexutil"
)

type pathStepFlags byte

const (
	typeAccount  pathStepFlags = 0x01
	typeCurrency pathStepFlags = 0x10
	typeIssuer   pathStepFlags = 0x20
	typeMPT      pathStepFlags = 0x40
	typeAll                    = typeAccount | typeCurrency | typeIssuer | typeMPT

	pathsetEndByte    byte = 0x00
	pathSeparatorByte byte = 0xFF
)

func (f pathStepFlags) has(flag pathStepFlags) bool {
	return f&flag != 0
}

func (f pathStepFlags) isValid() bool {
	return f != 0 && f&^typeAll == 0
}

// serializePathCurrency serializes a currency code for use in path steps.
// Unlike serializeIssuedCurrencyCode, this allows "XRP" which serializes to 20 zero bytes.
func serializePathCurrency(currency string) ([]byte, error) {
	if currency == "XRP" {
		return make([]byte, 20), nil
	}
	return serializeIssuedCurrencyCode(currency)
}

// PathSet type declaration
type PathSet struct{}

// ErrInvalidPathSet is an error that's thrown when an invalid path set is provided.
var ErrInvalidPathSet = errors.New("invalid path set")

// FromJSON attempts to serialize a path set from a JSON representation of a slice of paths to a byte array.
// It returns the byte array representation of the path set, or an error if the provided json does not represent a valid path set.
func (p PathSet) FromJSON(json any) ([]byte, error) {
	rawPaths, ok := json.([]any)
	if !ok {
		return nil, fmt.Errorf("%w: input is not a []any", ErrInvalidPathSet)
	}
	if len(rawPaths) == 0 {
		return nil, fmt.Errorf("%w: empty path set", ErrInvalidPathSet)
	}

	paths := make([][]map[string]any, 0, len(rawPaths))
	for _, rawPath := range rawPaths {
		rawSteps, ok := rawPath.([]any)
		if !ok {
			return nil, fmt.Errorf("%w: path is not a []any", ErrInvalidPathSet)
		}
		if len(rawSteps) == 0 {
			return nil, fmt.Errorf("%w: empty path", ErrInvalidPathSet)
		}

		steps := make([]map[string]any, 0, len(rawSteps))
		for _, rawStep := range rawSteps {
			step, ok := rawStep.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("%w: path step is not a map[string]any", ErrInvalidPathSet)
			}

			if !isPathStep(step) {
				return nil, fmt.Errorf("%w: path step has no account/currency/issuer/mpt_issuance_id", ErrInvalidPathSet)
			}
			steps = append(steps, step)
		}
		paths = append(paths, steps)
	}

	return newPathSet(paths)
}

// isPathStep determines if a map represents a valid path step.
// It checks if any of the keys "account", "currency", "issuer", or "mpt_issuance_id" are present in the map.
func isPathStep(v map[string]any) bool {
	return v["account"] != nil || v["currency"] != nil || v["issuer"] != nil || v["mpt_issuance_id"] != nil
}

// newPathSet constructs a path set from a non-empty slice of paths.
// It generates a byte array representation of the path set, encoding each path and adding path separators as appropriate.
func newPathSet(v [][]map[string]any) ([]byte, error) {
	b := make([]byte, 0)

	for _, path := range v { // for each path in the path set (slice of paths)
		p, err := newPath(path)
		if err != nil {
			return nil, err
		}
		b = append(b, p...)              // append the path to the byte array
		b = append(b, pathSeparatorByte) // between each path, append a path separator byte
	}

	b[len(b)-1] = pathsetEndByte // replace last path separator with path set end byte

	return b, nil
}

// newPath constructs a path from a non-empty slice of path steps.
// It generates a byte array representation of the path, encoding each path step in turn.
func newPath(v []map[string]any) ([]byte, error) {
	b := make([]byte, 0)

	for _, step := range v { // for each step in the path (slice of path steps)
		s, err := newPathStep(step)
		if err != nil {
			return nil, err
		}
		b = append(b, s...) // append the path step to the byte array
	}
	return b, nil
}

// newPathStep creates a path step from a map representation.
// It generates a byte array representation of the path step, encoding account, currency or mpt_issuance_id, and issuer information as appropriate.
func newPathStep(v map[string]any) ([]byte, error) {
	if v["currency"] != nil && v["mpt_issuance_id"] != nil {
		return nil, fmt.Errorf("%w: currency and mpt_issuance_id are mutually exclusive", ErrInvalidPathSet)
	}

	var dataType pathStepFlags
	b := make([]byte, 0)

	if v["account"] != nil {
		accStr, ok := v["account"].(string)
		if !ok {
			return nil, fmt.Errorf("%w: account is not a string", ErrInvalidPathSet)
		}
		_, account, err := addresscodec.DecodeClassicAddressToAccountID(accStr)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid account path step: %w", ErrInvalidPathSet, err)
		}
		b = append(b, account...)
		dataType |= typeAccount
	}

	var mptIssuer []byte
	if v["currency"] != nil {
		curStr, ok := v["currency"].(string)
		if !ok {
			return nil, fmt.Errorf("%w: currency is not a string", ErrInvalidPathSet)
		}
		currency, err := serializePathCurrency(curStr)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid currency path step: %w", ErrInvalidPathSet, err)
		}
		b = append(b, currency...)
		dataType |= typeCurrency
	} else if v["mpt_issuance_id"] != nil {
		mptStr, ok := v["mpt_issuance_id"].(string)
		if !ok {
			return nil, fmt.Errorf("%w: mpt_issuance_id is not a string", ErrInvalidPathSet)
		}
		mptID, err := NewHash192().FromJSON(mptStr)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid mpt_issuance_id path step: %w", ErrInvalidPathSet, err)
		}
		// An MPT issuance ID is a 4-byte sequence followed by the 20-byte issuer AccountID.
		mptIssuer = mptID[4:]
		b = append(b, mptID...)
		dataType |= typeMPT
	}

	if v["issuer"] != nil {
		issStr, ok := v["issuer"].(string)
		if !ok {
			return nil, fmt.Errorf("%w: issuer is not a string", ErrInvalidPathSet)
		}
		_, issuer, err := addresscodec.DecodeClassicAddressToAccountID(issStr)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid issuer path step: %w", ErrInvalidPathSet, err)
		}
		if mptIssuer != nil && !bytes.Equal(issuer, mptIssuer) {
			return nil, fmt.Errorf("%w: path hop issuer must match the issuer in its mpt_issuance_id", ErrInvalidPathSet)
		}
		b = append(b, issuer...)
		dataType |= typeIssuer
	}

	if dataType == 0 {
		return nil, fmt.Errorf("%w: path step has no account/currency/issuer/mpt_issuance_id", ErrInvalidPathSet)
	}

	return append([]byte{byte(dataType)}, b...), nil
}

// ToJSON decodes a path set from a binary representation using a provided binary parser, then translates it to a JSON representation.
// It returns a slice representing the JSON format of the path set, or an error if the path set could not be decoded or if an invalid step is encountered.
func (p PathSet) ToJSON(parser interfaces.BinaryParser, _ DecodeContext) (any, error) {
	var pathSet []any
	expectPath := false
	terminated := false

	for parser.HasMore() {
		peek, err := parser.Peek()
		if err != nil {
			return nil, err
		}

		if peek == pathsetEndByte {
			if expectPath {
				return nil, fmt.Errorf("%w: invalid path hop type byte: 0x0", ErrInvalidPathSet)
			}
			if len(pathSet) == 0 {
				return nil, fmt.Errorf("%w: empty path set", ErrInvalidPathSet)
			}
			_, err := parser.ReadByte()
			if err != nil {
				return nil, err
			}
			terminated = true
			break
		}

		path, hasNextPath, err := parsePathWithSeparator(parser)
		if err != nil {
			return nil, err
		}

		if len(path) == 0 {
			return nil, fmt.Errorf("%w: empty path", ErrInvalidPathSet)
		}

		for i, step := range path {
			stepMap, ok := step.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("%w: step is not of type map[string]any", ErrInvalidPathSet)
			}
			// Calculate type by combining flags
			var stepType pathStepFlags
			if _, ok := stepMap["account"]; ok {
				stepType |= typeAccount
			}
			if _, ok := stepMap["currency"]; ok {
				stepType |= typeCurrency
			}
			if _, ok := stepMap["mpt_issuance_id"]; ok {
				stepType |= typeMPT
			}
			if _, ok := stepMap["issuer"]; ok {
				stepType |= typeIssuer
			}
			stepMap["type"] = int(stepType)
			stepMap["type_hex"] = fmt.Sprintf("%016X", int(stepType))
			path[i] = stepMap
		}
		pathSet = append(pathSet, path)
		expectPath = hasNextPath
	}

	if expectPath {
		return nil, fmt.Errorf("%w: empty path after path separator", ErrInvalidPathSet)
	}
	if !terminated {
		return nil, fmt.Errorf("%w: missing pathset end byte", ErrInvalidPathSet)
	}

	return pathSet, nil
}

func parsePathWithSeparator(parser interfaces.BinaryParser) ([]any, bool, error) {
	var path []any

	for parser.HasMore() {
		peek, err := parser.Peek()
		if err != nil {
			return nil, false, err
		}

		if peek == pathsetEndByte {
			break
		}

		if peek == pathSeparatorByte {
			_, err := parser.ReadByte()
			if err != nil {
				return nil, false, err
			}
			if len(path) == 0 {
				return nil, false, fmt.Errorf("%w: invalid path hop type byte: 0x%x", ErrInvalidPathSet, pathSeparatorByte)
			}
			return path, true, nil
		}

		step, err := parsePathStep(parser)
		if err != nil {
			return nil, false, err
		}
		path = append(path, step)
	}

	return path, false, nil
}

// parsePathStep decodes a path step from a binary representation using a provided binary parser.
// It returns a map representing the path step, or an error if the path step could not be decoded.
func parsePathStep(parser interfaces.BinaryParser) (map[string]any, error) {
	rawType, err := parser.ReadByte()
	if err != nil {
		return nil, err
	}

	flags := pathStepFlags(rawType)
	if !flags.isValid() {
		return nil, fmt.Errorf("%w: invalid path hop type byte: 0x%x", ErrInvalidPathSet, rawType)
	}

	if flags.has(typeCurrency) && flags.has(typeMPT) {
		return nil, fmt.Errorf("%w: currency and mpt_issuance_id are mutually exclusive", ErrInvalidPathSet)
	}

	step := make(map[string]any)

	if flags.has(typeAccount) {
		accountBytes, err := parser.ReadBytes(20)
		if err != nil {
			return nil, err
		}
		value, err := addresscodec.Encode(accountBytes, []byte{addresscodec.AccountAddressPrefix}, addresscodec.AccountAddressLength)
		if err != nil {
			return nil, err
		}
		step["account"] = value
	}

	if flags.has(typeCurrency) {
		currencyBytes, err := parser.ReadBytes(20)
		if err != nil {
			return nil, err
		}
		value, err := deserializeCurrencyCode(currencyBytes)
		if err != nil {
			return nil, err
		}
		step["currency"] = value
	} else if flags.has(typeMPT) {
		mptBytes, err := parser.ReadBytes(MPTIssuanceIDByteLength)
		if err != nil {
			return nil, err
		}
		step["mpt_issuance_id"] = hexutil.EncodeToUpperHex(mptBytes)
	}

	if flags.has(typeIssuer) {
		issuerBytes, err := parser.ReadBytes(20)
		if err != nil {
			return nil, err
		}
		value, err := addresscodec.Encode(issuerBytes, []byte{addresscodec.AccountAddressPrefix}, addresscodec.AccountAddressLength)
		if err != nil {
			return nil, err
		}
		step["issuer"] = value
	}

	return step, nil
}
