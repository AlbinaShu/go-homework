package cache

import (
	"expvar"
	"net/http"
)

var metrics = new(expvar.Map).Init()

func init() {
	for _, name := range []string{
		"report_hit",
		"report_miss",
		"report_read_error",
		"report_write_error",
		"budget_hit",
		"budget_miss",
		"budget_read_error",
		"budget_write_error",
	} {
		metrics.Add(name, 0)
	}
}

func MetricsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	_, _ = w.Write([]byte(metrics.String()))
}
