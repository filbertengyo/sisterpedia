package codec

type Error string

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

func NewEmbeddedError(message string, errors... error) *EmbeddedError {
	return &EmbeddedError{
		message:        message,
		embeddedErrors: errors,
	}
}

const (
	ErrInvalidPayload = Error("invalid payload")
)
