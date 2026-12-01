//go:build js && wasm

package main

import "errors"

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

type codederror interface {
	error
	Code() string
}

func errorResponse(code, message string) response {
	return response{Ok: false, Error: &reserror{Code: code, Message: message}}
}

func errorResponseFrom(err error) response {
	if ce, ok := errors.AsType[codederror](err); ok {
		return errorResponse(ce.Code(), err.Error())
	}
	return errorResponse(codeInternalError, err.Error())
}
