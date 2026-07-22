package errs

import "strings"

type FieldError struct {
	Field string `json:"field"`
	Error string `json:"error"`
}

type ActionType string

type Action struct {
	Type    ActionType `json:"type"` // e.g "redirect"
	Message string     `json:"message"`
	Value   string     `json:"value"`
}

type HTTPError struct {
	Code     string `json:"code"` // e.g USER_NOT_FOUND, UNAUTHORIZED
	Message  string `json:"message"`
	Status   int    `json:"status"` // e.g  404 , 403
	Override bool   `json:"override"`

	Errors []FieldError `json:"errors"`
	Action *Action      `json:"action"`
}

// this is a helper function used to make custom error normal error
// by implementing error interface using Error() method
func (e *HTTPError) Error() string {
	return e.Message
}

func (e *HTTPError) Is(target error) bool {
	_, ok := target.(*HTTPError)

	return ok
}

func MakeUpperCaseWithUnderscores(str string) string {
	return strings.ToUpper(strings.ReplaceAll(str, " ", "_")) // e.g Unauthorized -> UNAUTHORIZED , Not Found => NOT_FOUND

}
