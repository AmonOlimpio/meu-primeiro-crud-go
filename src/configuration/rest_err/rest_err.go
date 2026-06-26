package rest_err

import "net/http"

type RestErr struct {
	Message string   `	json:"message"`
	Err     string   `json:"error"`
	Code    int64    `json:"code"`
	Causes  []Causes `json:"causes"`
}

type Causes struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func NewRestErr(message, err string, code int64, Causes []Causes) *RestErr {
	return &RestErr{
		Message: message,
		Err:     err,
		Code:    code,
		Causes:  Causes,
	}
}

func NewBadRequestError(message string) *RestErr {
	return &RestErr{
		Message: message,
		Err:     "Bad_Request",
		Code:    http.StatusBadRequest,
	}
}

func NewBadRequestVAlidationError(message string, Causes []Causes) *RestErr {
	return &RestErr{
		Message: message,
		Err:     "Bad_Request",
		Code:    http.StatusBadRequest,
		Causes: Causes,
	}
}
func NewInternalServerError (message string) *RestErr{
	return &RestErr{
		Message: message,
		Err:     "Internal_Server_Error",
		Code:    http.StatusInternalServerError,
	}
}