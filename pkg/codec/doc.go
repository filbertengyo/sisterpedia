// Package codec converts the types of package ckks to and from text: standard
// Base64 (RFC 4648, padded) of their binary form, or JSON.
//
// The Base64 form of a ckks.Ciphertext is what every enc_* field of the REST
// API carries. Every From* function validates what it decodes and turns any
// failure, including a panic inside the library, into an error wrapping
// ErrInvalidPayload, so it is safe to call on untrusted input.
package codec
