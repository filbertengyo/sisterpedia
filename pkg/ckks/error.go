package ckks

type Error string

func (e *Error) Error() string {
	return string(*e)
}

type EmbeddedError struct {
	message        string
	embeddedErrors []error
}

func (e *EmbeddedError) Error() string {
	return e.message
}

func (e *EmbeddedError) Unwrap() []error {
	return e.embeddedErrors
}

func NewEmbeddedError(message string, errors []error) *EmbeddedError {
	return &EmbeddedError{
		message:        message,
		embeddedErrors: errors,
	}
}

const (
	ErrInvalidProfile      = Error("invalid profile")
	ErrInvalidSecretKey    = Error("invalid secret key")
	ErrInvalidPublicKey    = Error("invalid public key")
	ErrInvalidRelinKey     = Error("invalid relinearization key")
	ErrInvalidPublicKeyset = Error("invalid public keyset")
	ErrInvalidKeyset       = Error("invalid keyset")
	ErrInvalidCiphertext   = Error("invalid ciphertext")
	ErrInvalidArgument     = Error("invalid argument")
	ErrExhausted           = Error("ciphertext is exhausted")
)
