---
title: Go packages
description: The public Go packages under pkg/ and what each one is for.
---

The module `github.com/filbertengyo/sisterpedia` exposes these packages. The
same code runs natively on the server and as WebAssembly in the browser, so
keys and ciphertexts are byte-compatible across both.

Each exported function and method has a runnable example in the reference.
The examples are ordinary Go `Example` tests, so `go test ./pkg/...` checks
that their output is still correct.

| Package | Use it to |
|---|---|
| [`ckks`](../go/pkg/ckks/) | Pick a profile, generate keys, encrypt, decrypt, and add or multiply ciphertexts. |
| [`codec`](../go/pkg/codec/) | Turn keys and ciphertexts into Base64 or JSON and back, safely for untrusted input. |
| [`contract`](../go/pkg/contract/) | Pack a purchase record into one ciphertext and unpack it again. |
| [`monoclock`](../go/pkg/monoclock/) | Time operations with a high-resolution monotonic clock. |
| [`util`](../go/pkg/util/) | Build sentinel errors and errors that wrap them. |

## Which type do I need?

```text
Profile ──GenKeys──▶ Keyset ──NewClientCrypto──▶ ClientCrypto   (client: encrypt + decrypt)
                       │
                       └─ExportPublic──▶ PublicKeyset ──NewServerCrypto──▶ ServerCrypto (server: encrypt)
                                                                            │
                                                                            └─NewEvaluator──▶ Evaluator (add, sub, mul)
```

`ClientCrypto` embeds `ServerCrypto`, so a client can also encrypt and evaluate.

## Install

```sh
go get github.com/filbertengyo/sisterpedia@latest
```
