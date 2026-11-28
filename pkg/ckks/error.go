package ckks

type Error string

func (e *Error) Error() string {
	return string(*e)
}

const (
	ErrInvalidProfile      = Error("invalid profile")
	ErrInvalidSecretKey    = Error("invalid secret key")
	ErrInvalidPublicKey    = Error("invalid public key")
	ErrInvalidRelinKey     = Error("invalid relinearization key")
	ErrInvalidPublicKeyset = Error("invalid public keyset")
	ErrInvalidKeyset       = Error("invalid keyset")
)
