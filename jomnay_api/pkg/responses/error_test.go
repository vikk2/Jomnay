package responses

import (
	"errors"
	"net/http"
	"testing"
)

func TestNewErrorResponse_DefaultStatus(t *testing.T) {
	e := NewErrorResponse("get_user_failed", errors.New("db down"))

	if e.Status != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", e.Status, http.StatusBadRequest)
	}

	if got, want := e.Error(), "get_user_failed: db down"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestWithStatus(t *testing.T) {
	e := NewErrorResponse("expense_not_found", errors.New("db down")).WithStatus(http.StatusNotFound)

	if e.Status != http.StatusNotFound {
		t.Errorf("status = %d, want %d", e.Status, http.StatusNotFound)
	}
}

func TestError_NilErr(t *testing.T) {
	e := NewErrorResponse("expense_not_found", nil)

	if got, want := e.Error(), "expense_not_found"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}


