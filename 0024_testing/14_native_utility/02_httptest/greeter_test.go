package greeter

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGreetHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/greet?name=John", nil)
	rr := httptest.NewRecorder()

	GreetHandler(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)
	require.Equal(t, "Hello, John!", rr.Body.String())
}

func TestGreetHandlerMissingName(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/greet", nil)
	rr := httptest.NewRecorder()

	GreetHandler(rr, req)

	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
	}

	expected := "Name is required\n"
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v", rr.Body.String(), expected)
	}
}
