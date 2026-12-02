//go:build js && wasm

package main

import "encoding/json"

type validateKeysetArgs struct {
	Keyset json.RawMessage
}

func validateKeyset(args validateKeysetArgs) (any, error) {
	_, err := parseKeyset(args.Keyset)
	return err == nil, nil
}
