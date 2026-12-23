package routers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type queue struct {
	task func()
}

func (q *queue) Submit(task func()) error {
	q.task = task
	return nil
}

func TestEnqueueReturnsBeforeTaskRuns(t *testing.T) {
	q := &queue{}
	mux := NewMux(q)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/enqueue", nil))
	if response.Code != http.StatusOK || response.Body.String() != "accepted" {
		t.Fatalf("GET /enqueue = %d %q, want 200 accepted", response.Code, response.Body.String())
	}
	if q.task == nil {
		t.Fatal("no task was submitted")
	}
}
