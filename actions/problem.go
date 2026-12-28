package actions

import (
	"errors"
	"fmt"
)

// Problem is a mistake the user can fix. Field names the input it belongs to.
type Problem struct {
	Field   string
	Message string
}

func (p *Problem) Error() string {
	return p.Message
}

func problem(field, format string, args ...any) error {
	return &Problem{Field: field, Message: fmt.Sprintf(format, args...)}
}

// AsProblem returns the problem in err, if there is one.
func AsProblem(err error) (*Problem, bool) {
	return errors.AsType[*Problem](err)
}
