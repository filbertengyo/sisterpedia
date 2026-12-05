//go:build js && wasm

// These tests run the bridge compiled to WebAssembly inside Node, and call it
// the way the browser worker does: through the JS functions on the API object.
//
//	GOOS=js GOARCH=wasm go test -exec "$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./cmd/wasm
package main

import (
	"math"
	"syscall/js"
	"testing"
)

const tolerance = 1e-4

var api = newAPI()

func call(t *testing.T, name string, args ...any) js.Value {
	t.Helper()
	res := api.Call(name, args...)
	if res.Type() != js.TypeObject {
		t.Fatalf("%s returned %s, want object", name, res.Type())
	}
	return res
}

func mustCall(t *testing.T, name string, args ...any) js.Value {
	t.Helper()
	res := call(t, name, args...)
	if !res.Get("ok").Bool() {
		e := res.Get("error")
		t.Fatalf("%s failed: %s: %s", name, e.Get("code").String(), e.Get("message").String())
	}
	return res.Get("value")
}

func wantError(t *testing.T, code string, name string, args ...any) {
	t.Helper()
	res := call(t, name, args...)
	if res.Get("ok").Bool() {
		t.Fatalf("%s succeeded, want error %s", name, code)
	}
	if got := res.Get("error").Get("code").String(); got != code {
		t.Fatalf("%s failed with %s (%s), want %s", name, got, res.Get("error").Get("message").String(), code)
	}
}

func assertClose(t *testing.T, label string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Errorf("%s = %v, want %v (±%v)", label, got, want, tolerance)
	}
}

var testRefs = map[string]string{}

func genKeysRef(t *testing.T, profile string) string {
	t.Helper()
	if ref, ok := testRefs[profile]; ok {
		return ref
	}
	ref := mustCall(t, "genKeys", profile).String()
	testRefs[profile] = ref
	return ref
}

func TestProfiles(t *testing.T) {
	value := mustCall(t, "profiles")
	names := map[string]bool{}
	for i := range value.Length() {
		p := value.Index(i)
		names[p.Get("name").String()] = true
		if p.Get("slots").Int() <= 0 || p.Get("maxLevel").Int() <= 0 {
			t.Errorf("profile %s has invalid slots/maxLevel", p.Get("name").String())
		}
		if got := p.Get("maxCartItems").Int(); got != 16 {
			t.Errorf("profile %s: maxCartItems = %d, want 16 (2^galois_key_count)", p.Get("name").String(), got)
		}
	}
	for _, want := range []string{"p1", "p2"} {
		if !names[want] {
			t.Errorf("profiles() is missing %s", want)
		}
	}
}

func TestScalarRoundtrip(t *testing.T) {
	for _, profile := range []string{"p1", "p2"} {
		t.Run(profile, func(t *testing.T) {
			ref := genKeysRef(t, profile)
			for _, x := range []float64{0, 1, -1, 1234.5, 12345.67, -500000, 500000} {
				ct := mustCall(t, "encryptScalar", ref, x).String()
				got := mustCall(t, "decryptScalar", ref, ct).Float()
				assertClose(t, "decryptScalar", got, x)
			}
		})
	}
}

func TestVectorRoundtrip(t *testing.T) {
	ref := genKeysRef(t, "p1")
	values := []any{1.0, 2.5, -3.25, 0.0, 499999.0}

	ct := mustCall(t, "encryptVector", ref, values).String()
	got := mustCall(t, "decryptVector", ref, ct, len(values))

	if got.Length() != len(values) {
		t.Fatalf("decryptVector returned %d values, want %d", got.Length(), len(values))
	}
	for i, v := range values {
		assertClose(t, "decryptVector", got.Index(i).Float(), v.(float64))
	}
}

func TestTransactionRoundtrip(t *testing.T) {
	ref := genKeysRef(t, "p1")
	tx := map[string]any{"items": []any{
		map[string]any{"pid": "P001", "qty": 3, "dsc": "COMBO"},
		map[string]any{"pid": "P002", "qty": 1, "dsc": "NONE"},
	}}

	ct := mustCall(t, "encryptTransaction", ref, tx).String()
	got := mustCall(t, "decryptTransaction", ref, ct)
	items := got.Get("items")

	if items.Length() != 2 ||
		items.Index(0).Get("productId").String() != "P001" ||
		items.Index(0).Get("quantity").Int() != 3 ||
		items.Index(0).Get("discountId").String() != "COMBO" ||
		items.Index(1).Get("productId").String() != "P002" ||
		items.Index(1).Get("quantity").Int() != 1 ||
		items.Index(1).Get("discountId").String() != "NONE" ||
		!got.Get("warning").IsNull() {
		t.Errorf("decryptTransaction = %v", js.Global().Get("JSON").Call("stringify", got).String())
	}
}

func TestEncryptTransactionRejectsBadItems(t *testing.T) {
	ref := genKeysRef(t, "p1")

	wantError(t, "invalid_payload", "encryptTransaction", ref, map[string]any{"items": []any{}})
	wantError(t, "invalid_payload", "encryptTransaction", ref, map[string]any{})
	wantError(t, "value_out_of_range", "encryptTransaction", ref, map[string]any{"items": []any{
		map[string]any{"pid": "P001", "qty": 1, "dsc": "NONE"},
		map[string]any{"pid": "P002", "qty": -1, "dsc": "NONE"},
	}})
}

func TestKeysetSaveLoadRoundtrip(t *testing.T) {
	ref := genKeysRef(t, "p1")
	ct := mustCall(t, "encryptScalar", ref, 4321.5).String()

	saved := mustCall(t, "saveKeyset", ref)
	for _, field := range []string{"profile", "sk", "pk", "rlk"} {
		if saved.Get(field).Type() != js.TypeString {
			t.Fatalf("saveKeyset value is missing %s", field)
		}
	}
	if gks := saved.Get("gks"); gks.Type() != js.TypeObject || gks.Length() != 4 || gks.Index(0).Type() != js.TypeString {
		t.Fatal("saveKeyset value does not carry 4 galois keys in gks")
	}
	if !mustCall(t, "validateKeyset", saved).Bool() {
		t.Fatal("validateKeyset rejected a freshly saved keyset")
	}

	stripped := js.Global().Get("JSON").Call("parse", js.Global().Get("JSON").Call("stringify", saved))
	stripped.Delete("gks")
	if mustCall(t, "validateKeyset", stripped).Bool() {
		t.Fatal("validateKeyset accepted a keyset without galois keys")
	}
	short := js.Global().Get("JSON").Call("parse", js.Global().Get("JSON").Call("stringify", saved))
	short.Get("gks").Call("pop")
	if mustCall(t, "validateKeyset", short).Bool() {
		t.Fatal("validateKeyset accepted a keyset with 3 galois keys")
	}

	loaded := mustCall(t, "loadKeyset", saved).String()
	if loaded == ref {
		t.Fatal("loadKeyset returned the original ref")
	}
	assertClose(t, "decrypt with loaded keyset", mustCall(t, "decryptScalar", loaded, ct).Float(), 4321.5)
}

func TestExportPublicHasNoSecretKey(t *testing.T) {
	pub := mustCall(t, "exportPublic", genKeysRef(t, "p1"))
	if pub.Get("profile").String() != "p1" || pub.Get("pk").Type() != js.TypeString || pub.Get("rlk").Type() != js.TypeString {
		t.Fatal("exportPublic value is missing profile, pk or rlk")
	}
	if gks := pub.Get("gks"); gks.Type() != js.TypeObject || gks.Length() != 4 {
		t.Fatal("exportPublic value does not carry 4 galois keys in gks")
	}
	if !pub.Get("sk").IsUndefined() {
		t.Fatal("exportPublic value contains sk")
	}
}

func TestCiphertextInfo(t *testing.T) {
	ct := mustCall(t, "encryptScalar", genKeysRef(t, "p1"), 1.0).String()
	info := mustCall(t, "ciphertextInfo", ct)
	if info.Get("level").Int() != 2 || info.Get("log2Scale").Float() != 40 || info.Get("bytes").Int() <= 0 {
		t.Errorf("ciphertextInfo = %v", js.Global().Get("JSON").Call("stringify", info).String())
	}
}

func TestErrors(t *testing.T) {
	p1 := genKeysRef(t, "p1")
	p2 := genKeysRef(t, "p2")
	ct := mustCall(t, "encryptScalar", p1, 1.0).String()

	saved := mustCall(t, "saveKeyset", p1)
	other := mustCall(t, "saveKeyset", mustCall(t, "genKeys", "p1").String())
	mixed := js.Global().Get("Object").Call("assign", js.Global().Get("Object").New(), saved)
	mixed.Set("pk", other.Get("pk"))

	t.Run("unknown profile", func(t *testing.T) { wantError(t, "unknown_profile", "genKeys", "p9") })
	t.Run("unknown ref", func(t *testing.T) { wantError(t, "invalid_payload", "encryptScalar", "nope", 1.0) })
	t.Run("wrong argument type", func(t *testing.T) { wantError(t, "invalid_payload", "encryptScalar", p1, "1") })
	t.Run("missing argument", func(t *testing.T) { wantError(t, "invalid_payload", "encryptScalar", p1) })
	t.Run("not finite", func(t *testing.T) { wantError(t, "value_out_of_range", "encryptScalar", p1, math.NaN()) })
	t.Run("bad base64", func(t *testing.T) { wantError(t, "invalid_payload", "decryptScalar", p1, "!!notb64") })
	t.Run("profile mismatch", func(t *testing.T) { wantError(t, "params_mismatch", "decryptScalar", p2, ct) })
	t.Run("n out of range", func(t *testing.T) { wantError(t, "value_out_of_range", "decryptVector", p1, ct, 1<<30) })
	t.Run("vector not finite", func(t *testing.T) {
		wantError(t, "value_out_of_range", "encryptVector", p1, []any{1.0, math.Inf(1)})
	})
	t.Run("vector NaN", func(t *testing.T) { wantError(t, "value_out_of_range", "encryptVector", p1, []any{math.NaN()}) })
	t.Run("vector hole", func(t *testing.T) { wantError(t, "invalid_payload", "encryptVector", p1, []any{1.0, nil, 2.0}) })
	t.Run("vector too long", func(t *testing.T) {
		long := make([]any, mustCall(t, "profiles").Index(0).Get("slots").Int()+1)
		for i := range long {
			long[i] = 1.0
		}
		wantError(t, "value_out_of_range", "encryptVector", p1, long)
	})
	t.Run("transaction quantity not finite", func(t *testing.T) {
		wantError(t, "value_out_of_range", "encryptTransaction", p1, map[string]any{"items": []any{
			map[string]any{"pid": "P001", "qty": math.Inf(1), "dsc": ""},
		}})
	})
	t.Run("vector not an array", func(t *testing.T) { wantError(t, "invalid_payload", "encryptVector", p1, 1.0) })
	t.Run("not a transaction", func(t *testing.T) { wantError(t, "invalid_payload", "decryptTransaction", p1, ct) })
	t.Run("mismatched keys", func(t *testing.T) { wantError(t, "keys_mismatch", "loadKeyset", mixed) })
	t.Run("mismatched keys validate", func(t *testing.T) {
		if mustCall(t, "validateKeyset", mixed).Bool() {
			t.Fatal("validateKeyset accepted keys that do not belong together")
		}
	})
}
