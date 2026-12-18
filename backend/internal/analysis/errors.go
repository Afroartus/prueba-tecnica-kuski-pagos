package analysis

import "errors"

var (
	ErrProvider            = errors.New("image analysis provider failed")
	ErrProviderUnavailable = errors.New("image analysis provider temporarily unavailable")
)
