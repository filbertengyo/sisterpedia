//go:build js && wasm

// Command wasm is the browser-side crypto bridge: Lattigo (CKKS) compiled to
// WebAssembly (GOOS=js GOARCH=wasm). It runs inside a Web Worker and exposes the
// functions listed in docs/CRYPTO_BRIDGE.md on the global "sisterpedia" object.
//
// Every function returns a plain object of the form
// {"ok": true, "value": ...} or {"ok": false, "error": {"code", "message"}}.
package main

import (
	"fmt"
	"syscall/js"
)

func main() {
	api := js.Global().Get("Object").New()

	register(api, "profiles", profiles)
	register(api, "genKeys", genKeys)
	register(api, "saveKeyset", saveKeyset)
	register(api, "loadKeyset", loadKeyset)
	register(api, "validateKeyset", validateKeyset)
	register(api, "exportPublic", exportPublic)
	register(api, "encryptScalar", encryptScalar)
	register(api, "encryptVector", encryptVector)
	register(api, "encryptTransaction", encryptTransaction)
	register(api, "decryptScalar", decryptScalar)
	register(api, "decryptVector", decryptVector)
	register(api, "decryptTransaction", decryptTransaction)
	register(api, "ciphertextInfo", ciphertextInfo)
	register(api, "version", version)
	register(api, "ping", ping)

	js.Global().Set("sisterpedia", api)

	// Keep the Go runtime alive so exported functions stay callable.
	select {}
}

func register[T any](api js.Value, name string, fn gofunc[T]) {
	wrapped, err := wrapFunc(fn)
	if err != nil {
		panic(fmt.Sprintf("could not register %q: %v", name, err))
	}

	api.Set(name, js.FuncOf(wrapped))
}
