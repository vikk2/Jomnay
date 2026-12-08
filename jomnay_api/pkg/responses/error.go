package responses

import (
	"net/http"
)

type ErrorResponse struct {
	MessageID string
	Status    int
	Err       error
}

// this function creates an error with the default HTTP status 400
func NewErrorResponse(messageID string, err error) *ErrorResponse {
	return &ErrorResponse{MessageID: messageID, Status: http.StatusBadRequest, Err: err}
}

// with status changes the http status
func (e *ErrorResponse) WithStatus(status int) *ErrorResponse {
	e.Status = status;
	return e
}

// error makes *ErrorResponse a go error, useful for logging
func (e *ErrorResponse) Error() string {
	if e.Err != nil {
		return e.MessageID + ": " + e.Err.Error()
	}
	return e.MessageID
}


