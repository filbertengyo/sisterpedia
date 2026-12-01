//go:build js && wasm

package main

import "encoding/json"

type loadKeysetArgs struct {
	Keyset json.RawMessage
}

func loadKeyset(args loadKeysetArgs) (any, error) {
	keyset, err := parseKeyset(args.Keyset)
	if err != nil {
		return nil, err
	}

	return storeKeyset(keyset)
}
