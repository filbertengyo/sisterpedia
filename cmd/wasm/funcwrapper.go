//go:build js && wasm

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"syscall/js"
)

type jsfunc func(js.Value, []js.Value) any
type gofunc[T any] func(T) (any, error)

func wrapFunc[T any](fn gofunc[T]) (jsfunc, error) {
	jsonType := reflect.TypeFor[json.Unmarshaler]()

	fnType := reflect.TypeOf(fn)
	argsType := fnType.In(0)

	if argsType.Kind() != reflect.Struct {
		return nil, errors.New("golang handler does not have struct as args type")
	}

	argsMap := make([]func(js.Value) (reflect.Value, error), argsType.NumField())
	for i := range argsType.NumField() {
		argType := argsType.Field(i).Type

		if reflect.PointerTo(argType).Implements(jsonType) {
			argsMap[i] = func(v js.Value) (_ reflect.Value, err error) {
				data, err := jsonStringify(v)
				if err != nil {
					return reflect.Value{}, err
				}

				ptr := reflect.New(argType)
				err = json.Unmarshal([]byte(data), ptr.Interface())
				if err != nil {
					err = fmt.Errorf("could not unpack json: %w", err)
					return reflect.Value{}, err
				}

				return ptr.Elem(), err
			}
		} else {
			switch argType.Kind() {
			case reflect.Bool:
				argsMap[i] = func(v js.Value) (_ reflect.Value, err error) {
					defer recoverJSError(&err)

					if v.Type() != js.TypeBoolean {
						err = errors.New("type is not boolean")
						return reflect.Value{}, err
					}

					return reflect.ValueOf(v.Bool()), err
				}
			case reflect.Int:
				argsMap[i] = func(v js.Value) (_ reflect.Value, err error) {
					defer recoverJSError(&err)

					if v.Type() != js.TypeNumber || !isInteger(v.Float()) {
						err = errors.New("type is not integer")
						return reflect.Value{}, err
					}

					return reflect.ValueOf(v.Int()), err
				}
			case reflect.Uint:
				argsMap[i] = func(v js.Value) (_ reflect.Value, err error) {
					defer recoverJSError(&err)

					if v.Type() != js.TypeNumber || !isInteger(v.Float()) {
						err = errors.New("type is not integer")
						return reflect.Value{}, err
					}

					if v.Int() < 0 {
						err = errors.New("type is not unsigned")
						return reflect.Value{}, err
					}

					return reflect.ValueOf(uint(v.Int())), err
				}
			case reflect.Float64:
				argsMap[i] = func(v js.Value) (_ reflect.Value, err error) {
					defer recoverJSError(&err)

					if v.Type() != js.TypeNumber {
						err = errors.New("type is not float")
						return reflect.Value{}, err
					}

					return reflect.ValueOf(v.Float()), err
				}
			case reflect.String:
				argsMap[i] = func(v js.Value) (_ reflect.Value, err error) {
					defer recoverJSError(&err)

					if v.Type() != js.TypeString {
						err = errors.New("type is not string")
						return reflect.Value{}, err
					}

					return reflect.ValueOf(v.String()), err
				}
			case reflect.Slice:
				argsMap[i] = func(v js.Value) (_ reflect.Value, err error) {
					data, err := jsArrayStringify(v)
					if err != nil {
						return reflect.Value{}, err
					}

					ptr := reflect.New(argType)
					err = json.Unmarshal([]byte(data), ptr.Interface())
					if err != nil {
						return reflect.Value{}, fmt.Errorf("could not unpack json: %w", err)
					}

					return ptr.Elem(), err
				}
			case reflect.Struct:
				argsMap[i] = func(v js.Value) (_ reflect.Value, err error) {
					if v.Type() != js.TypeObject {
						return reflect.Value{}, errors.New("type is not object")
					}

					data, err := jsonStringify(v)
					if err != nil {
						return reflect.Value{}, err
					}

					ptr := reflect.New(argType)
					err = json.Unmarshal([]byte(data), ptr.Interface())
					if err != nil {
						return reflect.Value{}, fmt.Errorf("could not unpack json: %w", err)
					}

					return ptr.Elem(), err
				}
			}
		}
	}

	for i, conv := range argsMap {
		field := argsType.Field(i)
		if !field.IsExported() {
			return nil, fmt.Errorf("golang handler args field %q is not exported", field.Name)
		}
		if conv == nil {
			return nil, fmt.Errorf("golang handler args field %q has unsupported type %s", field.Name, field.Type)
		}
	}

	return func(_ js.Value, args []js.Value) any {
		res := callWrapped(fn, argsType, argsMap, args)

		data, err := json.Marshal(res)
		if err != nil {
			data, _ = json.Marshal(errorResponse(codeInternalError, "could not marshal response"))
		}

		// Hand JS a plain object rather than JSON text. Handler values are
		// only serialisable through their MarshalJSON methods, so the
		// response goes through JSON either way.
		return js.Global().Get("JSON").Call("parse", string(data))
	}, nil
}

func callWrapped[T any](
	fn gofunc[T],
	argsType reflect.Type,
	argsMap []func(js.Value) (reflect.Value, error),
	args []js.Value,
) (res response) {
	defer func() {
		if r := recover(); r != nil {
			res = errorResponse(codeInternalError, "internal error")
		}
	}()

	argsPtr := reflect.New(argsType)
	argsVal := argsPtr.Elem()
	for i, conv := range argsMap {
		v := js.Undefined()
		if i < len(args) {
			v = args[i]
		}

		fieldVal, err := conv(v)
		if err != nil {
			field := argsType.Field(i)
			code := codeInvalidPayload

			var ce codedError
			if errors.As(err, &ce) {
				code = ce.Code()
			}

			return errorResponse(code, fmt.Sprintf("argument %d (%s): %v", i, field.Name, err))
		}

		argsVal.Field(i).Set(fieldVal.Convert(argsType.Field(i).Type))
	}

	value, err := fn(argsPtr.Elem().Interface().(T))
	if err != nil {
		return errorResponseFrom(err)
	}

	return response{Ok: true, Value: value}
}

func isInteger(f float64) bool {
	return !math.IsInf(f, 0) && f == math.Trunc(f)
}

func recoverJSError(err *error) {
	if r := recover(); r != nil {
		if jsErr, ok := r.(js.Error); ok {
			*err = fmt.Errorf("javascript error: %w", jsErr)
		} else {
			*err = fmt.Errorf("unexpected error: %v", r)
		}
	}
}

func jsonStringify(v js.Value) (data string, err error) {
	return strictStringify(v, "could not pack argument into json")
}

func strictStringify(v js.Value, failure string) (data string, err error) {
	defer recoverJSError(&err)

	isArray := js.Global().Get("Array").Get("isArray")
	number := js.Global().Get("Number")

	var problem error

	replacer := js.FuncOf(func(this js.Value, args []js.Value) any {
		key, value := args[0], args[1]

		switch {
		case problem != nil:
		case value.Type() == js.TypeNumber && !number.Call("isFinite", value).Bool():
			problem = newCodedError(codeValueOutOfRange, fmt.Sprintf("%s is not a finite number", describeKey(key)))
		case (value.IsNull() || value.IsUndefined()) && isArray.Invoke(this).Bool():
			problem = fmt.Errorf("%s is missing", describeKey(key))
		}

		return value
	})
	defer replacer.Release()

	res := js.Global().Get("JSON").Call("stringify", v, replacer)
	if problem != nil {
		return "", problem
	}

	if res.Type() != js.TypeString {
		return "", errors.New(failure)
	}

	return res.String(), nil
}

func describeKey(key js.Value) string {
	if key.String() == "" {
		return "value"
	}

	return fmt.Sprintf("element %q", key.String())
}

func jsArrayStringify(v js.Value) (data string, err error) {
	defer recoverJSError(&err)

	isArray := js.Global().Get("Array").Call("isArray", v).Bool()
	if !isArray {
		return "", errors.New("type is not array")
	}

	return strictStringify(v, "could not pack array into json")
}
