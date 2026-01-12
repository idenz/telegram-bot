package errorHandler

type AppError struct {
	UserMessage string
	Err         error
	Errors      []error // bag
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	if len(e.Errors) > 0 {
		return e.Errors[0].Error()
	}
	return ""
}

func New(userMsg string, err error) *AppError {
	return &AppError{
		UserMessage: userMsg,
		Err:         err,
	}
}
