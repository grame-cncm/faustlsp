package server

import (
	"context"
	"testing"
	"time"

	"github.com/carn181/faustlsp/transport"
)

func TestDiagnosticsLifecycle(t *testing.T) {
	for _, cause := range []string{"shutdown", "parent cancellation"} {
		t.Run(cause, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var s Server
			s.startDiagnostics(ctx)
			done := make(chan struct{})
			go func() {
				if cause == "shutdown" {
					_, _ = ShutdownEnd(ctx, &s, nil)
				} else {
					cancel()
				}
				<-s.diagnosticsDone
				s.queueDiagnostics(transport.PublishDiagnosticsParams{})
				s.stopDiagnostics()
				close(done)
			}()
			select {
			case <-done:
			case <-time.After(3 * time.Second):
				t.Fatal("diagnostics worker or producer did not return")
			}
		})
	}
}
