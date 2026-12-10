//revive:disable:var-naming
package common

import (
	"bytes"
	"encoding/json"
)

// UnmarshalMetaOrBlob decodes a JSON "meta" field that may be either a hex string
// (v1 binary mode) or a structured metadata object (JSON mode).
func UnmarshalMetaOrBlob[T any](raw json.RawMessage, obj *T, blob *string) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if trimmed[0] == '"' {
		return json.Unmarshal(trimmed, blob)
	}
	return json.Unmarshal(trimmed, obj)
}
