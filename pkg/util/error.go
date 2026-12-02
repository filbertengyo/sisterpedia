package util

type Error string

func NewError(message string) *Error {
	err := Error(message)
	return &err
}

func (e *Error) Error() string {
	return string(*e)
}

type EmbeddedError struct {
	message        string
	embeddedErrors []error
}

func (e *EmbeddedError) Error() string {
	return e.message
}

func (e *EmbeddedError) Unwrap() []error {
	return e.embeddedErrors
}

func NewEmbeddedError(message string, errors ...error) *EmbeddedError {
	return &EmbeddedError{
		message:        message,
		embeddedErrors: errors,
	}
}
