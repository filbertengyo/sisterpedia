package util

// Error is a constant-like error value whose text is the string itself. Use
// a *Error as a sentinel and compare with errors.Is.
type Error string

// NewError returns a new sentinel error with the given message. Two calls with
// the same message give distinct errors.
func NewError(message string) *Error {
	err := Error(message)
	return &err
}

// Error returns the message.
func (e *Error) Error() string {
	return string(*e)
}

// EmbeddedError is an error with its own message that also matches every
// error it embeds under errors.Is and errors.As. Packages use it to attach
// detail to a sentinel without changing what callers test for.
type EmbeddedError struct {
	message        string
	embeddedErrors []error
}

// Error returns the message only; the embedded errors are not included.
func (e *EmbeddedError) Error() string {
	return e.message
}

// Unwrap returns the embedded errors, so errors.Is and errors.As see them.
func (e *EmbeddedError) Unwrap() []error {
	return e.embeddedErrors
}

// NewEmbeddedError returns an error whose text is message and which wraps
// errors (any number, possibly none).
func NewEmbeddedError(message string, errors ...error) *EmbeddedError {
	return &EmbeddedError{
		message:        message,
		embeddedErrors: errors,
	}
}
