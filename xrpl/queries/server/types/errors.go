//revive:disable:var-naming
package types

import "errors"

// ErrInvalidFeatureVetoed is returned when a feature's vetoed field is neither a boolean nor a string.
var ErrInvalidFeatureVetoed = errors.New("feature: vetoed must be a boolean or string")
