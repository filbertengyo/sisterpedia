package util_test

import (
	"errors"
	"fmt"

	"github.com/filbertengyo/sisterpedia/pkg/util"
)

func ExampleNewError() {
	ErrNotFound := util.NewError("not found")

	err := fmt.Errorf("loading user: %w", ErrNotFound)
	fmt.Println(err)
	fmt.Println(errors.Is(err, ErrNotFound))
	// Output:
	// loading user: not found
	// true
}

func ExampleError_Error() {
	ErrNotFound := util.NewError("not found")

	fmt.Println(ErrNotFound.Error())
	// Output: not found
}

func ExampleNewEmbeddedError() {
	ErrNotFound := util.NewError("not found")

	err := util.NewEmbeddedError(`product "P009" does not exist`, ErrNotFound)
	fmt.Println(err)
	fmt.Println(errors.Is(err, ErrNotFound))
	// Output:
	// product "P009" does not exist
	// true
}

func ExampleEmbeddedError_Error() {
	ErrNotFound := util.NewError("not found")

	err := util.NewEmbeddedError("bad request", ErrNotFound)
	// Only the outer message is printed.
	fmt.Println(err.Error())
	// Output: bad request
}

func ExampleEmbeddedError_Unwrap() {
	errA := util.NewError("a")
	errB := util.NewError("b")
	err := util.NewEmbeddedError("both", errA, errB)
	fmt.Println(err.Unwrap())
	// Output: [a b]
}
