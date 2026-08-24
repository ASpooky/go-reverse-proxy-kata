package handler

import (
	"net/http"
)

type HealthResponse struct {
	status  string
	version string
}

func HealthHandler(w http.ResponseWriter, _ *http.Request) {
	// healthはstatus 200とoptionalでよしななテキストを返せばよい
	// 標準パッケージのResponseWriterはbytes列を受け取るのでjsonをエンコード、でコードしないといけない

	response := []byte(`{
		"status":"200",
		"version":"0.0.1"
	}`)
	w.Write(response)
}
