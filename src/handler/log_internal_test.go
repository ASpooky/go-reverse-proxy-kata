package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestConnect(t *testing.T) {
	t.Log("test receive connecting request.")

	// 仮のresponse recorderとrequestを用意する。
	test := httptest.NewRequest(http.MethodConnect, "example.com:433", nil)
	LogHandler(&httptest.ResponseRecorder{}, test)
}
