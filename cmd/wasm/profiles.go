//go:build js && wasm

package main

import (
	"math"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
)

type profileInfo struct {
	Name            string  `json:"name"`
	LogN            int     `json:"logN"`
	MaxLevel        int     `json:"maxLevel"`
	Slots           int     `json:"slots"`
	LogDefaultScale int     `json:"logDefaultScale"`
	LogQP           int     `json:"logQP"`
	MaxValue        float64 `json:"maxValue"`
	MaxCartItems    int     `json:"maxCartItems"`
}

type profilesArgs struct{}

func profiles(profilesArgs) (any, error) {
	all := ckks.Profiles()

	result := make([]profileInfo, len(all))
	for i, p := range all {
		logQP := 0
		for _, bits := range p.LogQ() {
			logQP += bits
		}

		for _, bits := range p.LogP() {
			logQP += bits
		}

		result[i] = profileInfo{
			Name:            p.Name(),
			LogN:            p.LogN(),
			MaxLevel:        p.MaxLevel(),
			Slots:           p.Slots(),
			LogDefaultScale: p.LogDefaultScale(),
			LogQP:           logQP,
			MaxValue:        math.Exp2(float64(p.LogQ()[0] - 1 - p.LogDefaultScale())),
			MaxCartItems:    1 << p.GaloisKeyCount(),
		}
	}

	return result, nil
}
