package queryjson

import "errors"

// ErrTrailingJSONData is returned when a JSON input contains unexpected tokens after the root value.
var ErrTrailingJSONData = errors.New("unexpected trailing JSON data")
