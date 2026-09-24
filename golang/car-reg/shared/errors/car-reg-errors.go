package carRegErrors

type CarRegError struct {
	text string
	err  error
}

func New(text string, err error) CarRegError {
	return CarRegError{text, err}
}

func (err *CarRegError) Is(target *CarRegError) bool {
	if target.err == nil && err.err != nil {
		return false
	}

	if target.err != nil && err.err != nil {
		return err.text == target.text && err.err.Error() == target.err.Error()
	}

	return err.text == target.text
}
