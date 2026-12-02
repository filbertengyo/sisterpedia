//go:build js && wasm

package main

type decryptVectorArgs struct {
	Ref        string
	Ciphertext string
	N          int
}

func decryptVector(args decryptVectorArgs) (any, error) {
	ks, err := lookupKeyset(args.Ref)
	if err != nil {
		return nil, err
	}

	if args.N < 0 || args.N > ks.keyset.Profile().Slots() {
		return nil, newCodedError(codeValueOutOfRange, "n is out of range")
	}

	ciphertext, err := parseCiphertext(args.Ciphertext, ks.keyset.Profile())
	if err != nil {
		return nil, err
	}

	return ks.crypto.DecryptVector(ciphertext, args.N)
}
