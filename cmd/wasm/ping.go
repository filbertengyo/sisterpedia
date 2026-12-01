//go:build js && wasm

package main

type pingArgs struct{}

func ping(pingArgs) (any, error) {
	return "pong", nil
}
