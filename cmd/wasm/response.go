//go:build js && wasm

package main

import (
	"errors"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
	"github.com/filbertengyo/sisterpedia/pkg/codec"
	"github.com/filbertengyo/sisterpedia/pkg/contract"
)

const (
	codeInvalidPayload  = "invalid_payload"
	codeParamsMismatch  = "params_mismatch"
	codeKeysMismatch    = "keys_mismatch"
	codeValueOutOfRange = "value_out_of_range"
	codeUnknownProfile  = "unknown_profile"
	codeInternalError   = "internal_error"
)

type reserror struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type response struct {
	Ok    bool      `json:"ok"`
	Value any       `json:"value,omitempty"`
	Error *reserror `json:"error,omitempty"`
}

type codedError interface {
	error
	Code() string
}

type bridgeError struct {
	code string
	err  error
}

func (e *bridgeError) Error() string { return e.err.Error() }
func (e *bridgeError) Code() string  { return e.code }
func (e *bridgeError) Unwrap() error { return e.err }

func withCode(code string, err error) error {
	return &bridgeError{code: code, err: err}
}

func newCodedError(code, message string) error {
	return &bridgeError{code: code, err: errors.New(message)}
}

func errorResponse(code, message string) response {
	return response{Ok: false, Error: &reserror{Code: code, Message: message}}
}

func errorResponseFrom(err error) response {
	return errorResponse(errorCode(err), err.Error())
}

func errorCode(err error) string {
	var ce codedError
	switch {
	case errors.As(err, &ce):
		return ce.Code()
	case errors.Is(err, codec.ErrInvalidPayload),
		errors.Is(err, contract.ErrInvalidTransactionLog),
		errors.Is(err, ckks.ErrInvalidCiphertext),
		errors.Is(err, ckks.ErrInvalidKeyset):
		return codeInvalidPayload
	case errors.Is(err, ckks.ErrInvalidProfile):
		return codeUnknownProfile
	case errors.Is(err, ckks.ErrInvalidArgument):
		return codeValueOutOfRange
	default:
		return codeInternalError
	}
}
