//go:build js && wasm

package main

import "github.com/filbertengyo/sisterpedia/pkg/ckks"

type genKeysArgs struct {
	Profile string
}

func genKeys(args genKeysArgs) (any, error) {
	profile, err := ckks.GetProfile(args.Profile)
	if err != nil {
		return nil, withCode(codeUnknownProfile, err)
	}

	keyset, err := profile.GenKeys()
	if err != nil {
		return nil, err
	}

	return storeKeyset(keyset)
}
