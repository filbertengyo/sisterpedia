//go:build js && wasm

package main

import "github.com/filbertengyo/sisterpedia/pkg/ckks"

type profileInfo struct {
	Name     string `json:"name"`
	LogN     int    `json:"logN"`
	MaxLevel int    `json:"maxLevel"`
	Slots    int    `json:"slots"`
}

type profilesArgs struct{}

func profiles(profilesArgs) (any, error) {
	all := ckks.Profiles()

	result := make([]profileInfo, len(all))
	for i, p := range all {
		result[i] = profileInfo{
			Name:     p.Name(),
			LogN:     p.LogN(),
			MaxLevel: p.MaxLevel(),
			Slots:    p.Slots(),
		}
	}

	return result, nil
}
