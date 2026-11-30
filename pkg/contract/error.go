package contract

import "github.com/filbertengyo/sisterpedia/pkg/util"

var (
	ErrInvalidTransactionLog = util.NewError("invalid transaction log")
	ErrMagicNumberMismatch   = util.NewEmbeddedError("transaction log magic number does not match", ErrInvalidTransactionLog)
	ErrUnexpectedEndOfVector = util.NewEmbeddedError("unexpected end of vector", ErrInvalidTransactionLog)
	ErrTooNoisy              = util.NewEmbeddedError("ciphertext is too noisy", ErrInvalidTransactionLog)
)
