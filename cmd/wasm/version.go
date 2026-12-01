//go:build js && wasm

package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

var buildVersion = "dev"

const lattigoModule = "github.com/tuneinsight/lattigo/v6"

type versionArgs struct{}

func version(versionArgs) (any, error) {
	lattigo := "unknown"
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range info.Deps {
			if dep.Path == lattigoModule {
				lattigo = dep.Version
				break
			}
		}
	}

	return fmt.Sprintf("sisterpedia-wasm %s (lattigo %s, %s)", buildVersion, lattigo, runtime.Version()), nil
}
