//go:build js && wasm

package main

type saveKeysetArgs struct {
	Ref string
}

func saveKeyset(args saveKeysetArgs) (any, error) {
	ks, err := lookupKeyset(args.Ref)
	if err != nil {
		return nil, err
	}

	return ks.keyset, nil
}
