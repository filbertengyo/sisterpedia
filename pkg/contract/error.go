package contract

import "github.com/filbertengyo/sisterpedia/pkg/util"

// Errors returned by EncryptTransactionLog and DecryptTransactionLog. Every
// one of them matches ErrInvalidTransactionLog with errors.Is.
var (
	ErrInvalidTransactionLog = util.NewError("invalid transaction log")
	ErrMagicNumberMismatch   = util.NewEmbeddedError("transaction log magic number does not match", ErrInvalidTransactionLog)
	ErrUnexpectedEndOfVector = util.NewEmbeddedError("unexpected end of vector", ErrInvalidTransactionLog)
	ErrTooNoisy              = util.NewEmbeddedError("ciphertext is too noisy", ErrInvalidTransactionLog)
	ErrTrailingData          = util.NewEmbeddedError("transaction log has data after its last item", ErrInvalidTransactionLog)
	ErrNoItems               = util.NewEmbeddedError("transaction log has no items", ErrInvalidTransactionLog)
)
