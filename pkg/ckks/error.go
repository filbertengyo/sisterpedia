package ckks

import "github.com/filbertengyo/sisterpedia/pkg/util"

// Errors returned by this package. Test for them with errors.Is: most
// functions wrap one of these with more detail.
var (
	ErrInvalidProfile      = util.NewError("invalid profile")
	ErrInvalidSecretKey    = util.NewError("invalid secret key")
	ErrInvalidPublicKey    = util.NewError("invalid public key")
	ErrInvalidRelinKey     = util.NewError("invalid relinearization key")
	ErrInvalidGaloisKey    = util.NewError("invalid galois key")
	ErrInvalidPublicKeyset = util.NewError("invalid public keyset")
	ErrInvalidKeyset       = util.NewError("invalid keyset")
	ErrInvalidCiphertext   = util.NewError("invalid ciphertext")
	ErrInvalidArgument     = util.NewError("invalid argument")
	ErrExhausted           = util.NewError("ciphertext is exhausted")
	ErrInvalidPolynomial   = util.NewError("invalid polynomial")
	ErrSerialization       = util.NewError("serialization failed")
	ErrEncryption          = util.NewError("encryption failed")
	ErrDecryption          = util.NewError("decryption failed")
	ErrEvaluation          = util.NewError("homomorphic evaluation failed")
	ErrPrivateKeyMaterial  = util.NewError("payload contains private key material")
)
