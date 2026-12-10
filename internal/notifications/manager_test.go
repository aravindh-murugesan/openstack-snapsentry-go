package notifications

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestDispatchSendsAfterWorkflowContextExpired(t *testing.T) {
	var received atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received.Add(1)
	}))
	defer srv.Close()

	nm := NewNotificationManager([]NotificationTarget{
		{URL: srv.URL, NotifySuccess: false},
		{URL: srv.URL, NotifySuccess: true},
	}, slog.New(slog.DiscardHandler))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	nm.Dispatch(ctx, StatusFailure, "subject", "message")

	if got := received.Load(); got != 2 {
		t.Errorf("webhooks received = %d, want 2", got)
	}
}

func TestDispatchDoesNotBlockOnUnresponsiveWebhook(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
	}))
	defer srv.Close()
	defer close(release)

	nm := NewNotificationManager([]NotificationTarget{
		{URL: srv.URL, NotifySuccess: true},
	}, slog.New(slog.DiscardHandler))
	if nm.SendTimeout != 30*time.Second {
		t.Errorf("default SendTimeout = %s, want 30s", nm.SendTimeout)
	}
	nm.SendTimeout = 50 * time.Millisecond

	done := make(chan struct{})
	go func() {
		nm.Dispatch(context.Background(), StatusSuccess, "subject", "message")
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Dispatch blocked on an unresponsive webhook")
	}
}
