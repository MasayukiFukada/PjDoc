package watch_changes_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/MasayukiFukada/PjDoc/internal/features/watch_changes"
)

func TestBroadcaster_Spec_UnregisterStopsNotifications(t *testing.T) {
	b := watch_changes.NewBroadcaster()
	ch := make(chan string, 1)

	b.Register(ch)
	b.Unregister(ch)
	b.NotifyReload()

	select {
	case msg := <-ch:
		t.Fatalf("expected no message after Unregister, got %q", msg)
	default:
	}
}

func TestHandler_Spec_MethodNotAllowed(t *testing.T) {
	b := watch_changes.NewBroadcaster()
	handler := watch_changes.NewHandler(b)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	req := httptest.NewRequest(http.MethodPost, "/api/events", nil).WithContext(ctx)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

type flushRecorder struct {
	*httptest.ResponseRecorder
	flushCount atomic.Int64
}

func (f *flushRecorder) Flush() {
	f.flushCount.Add(1)
	f.ResponseRecorder.Flush()
}

func TestHandler_Spec_FlushesImmediatelyOnConnect(t *testing.T) {
	b := watch_changes.NewBroadcaster()
	handler := watch_changes.NewHandler(b)

	ctx, cancel := context.WithCancel(context.Background())
	req := httptest.NewRequest(http.MethodGet, "/api/events", nil).WithContext(ctx)
	rec := &flushRecorder{ResponseRecorder: httptest.NewRecorder()}

	cancel()
	handler.ServeHTTP(rec, req)

	if rec.flushCount.Load() < 1 {
		t.Errorf("Flush() count = %d, want >= 1 on initial connect", rec.flushCount.Load())
	}
}
