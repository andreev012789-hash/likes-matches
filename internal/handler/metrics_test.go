package handler

import (
	"expvar"
	"testing"
	"time"
)

func statusCount(status string) int64 {
	counter, ok := responsesByStatus.Get(status).(*expvar.Int)
	if !ok {
		return 0
	}
	return counter.Value()
}

func TestCountRequest(t *testing.T) {
	totalBefore := requestsTotal.Value()
	durationBefore := durationTotalUS.Value()
	okBefore := statusCount("200")
	notFoundBefore := statusCount("404")

	countRequest(200, 100*time.Microsecond)
	countRequest(200, 200*time.Microsecond)
	countRequest(404, 50*time.Microsecond)

	if got := requestsTotal.Value() - totalBefore; got != 3 {
		t.Errorf("total = %d, want 3", got)
	}
	if got := statusCount("200") - okBefore; got != 2 {
		t.Errorf("status 200 = %d, want 2", got)
	}
	if got := statusCount("404") - notFoundBefore; got != 1 {
		t.Errorf("status 404 = %d, want 1", got)
	}
	if got := durationTotalUS.Value() - durationBefore; got != 350 {
		t.Errorf("duration = %d us, want 350", got)
	}
}
