//go:build js && wasm

package main

type exportPublicArgs struct {
	Ref string
}

func exportPublic(args exportPublicArgs) (any, error) {
	ks, err := lookupKeyset(args.Ref)
	if err != nil {
		return nil, err
	}

	return ks.keyset.ExportPublic(), nil
}
