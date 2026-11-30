package handler

import (
	"expvar"
	"strconv"
	"time"
)

var (
	requestsTotal     = expvar.NewInt("http_requests_total")
	responsesByStatus = expvar.NewMap("http_responses_by_status")
	durationTotalUS   = expvar.NewInt("http_request_duration_us_total")
)

func countRequest(status int, duration time.Duration) {
	requestsTotal.Add(1)
	responsesByStatus.Add(strconv.Itoa(status), 1)
	durationTotalUS.Add(duration.Microseconds())
}
