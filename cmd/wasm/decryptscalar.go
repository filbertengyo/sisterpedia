//go:build js && wasm

package main

type decryptScalarArgs struct {
	Ref        string
	Ciphertext string
}

func decryptScalar(args decryptScalarArgs) (any, error) {
	ks, err := lookupKeyset(args.Ref)
	if err != nil {
		return nil, err
	}

	ciphertext, err := parseCiphertext(args.Ciphertext, ks.keyset.Profile())
	if err != nil {
		return nil, err
	}

	return ks.crypto.DecryptScalar(ciphertext)
}
