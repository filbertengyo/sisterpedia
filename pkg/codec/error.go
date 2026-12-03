package codec

import "github.com/filbertengyo/sisterpedia/pkg/util"

// ErrInvalidPayload is wrapped by every decoding error of this package.
var (
	ErrInvalidPayload = util.NewError("invalid payload")
)
