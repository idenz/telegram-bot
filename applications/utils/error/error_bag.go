package errorHandler

import "strings"

type ErrorBag struct {
	errors []error
}

func NewBag() *ErrorBag {
	return &ErrorBag{}
}

func (b *ErrorBag) Add(field string, err error) *ErrorBag {
	if err == nil {
		return b
	}
	b.errors = append(b.errors,
		New(field+": "+err.Error(), err),
	)
	return b
}

func (b *ErrorBag) Err() error {
	if len(b.errors) == 0 {
		return nil
	}

	msgs := []string{}
	for _, err := range b.errors {
		if ae, ok := err.(*AppError); ok {
			msgs = append(msgs, "• "+ae.UserMessage)
		}
	}

	return &AppError{
		UserMessage: strings.Join(msgs, "\n"),
		Errors:      b.errors,
	}
}
