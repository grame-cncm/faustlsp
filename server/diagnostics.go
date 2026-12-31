package server

import (
	"context"
	"encoding/json"

	"github.com/carn181/faustlsp/logging"
	"github.com/carn181/faustlsp/transport"
)

func (s *Server) startDiagnostics(ctx context.Context) {
	s.diagCtx, s.cancelDiagnostics = context.WithCancel(ctx)
	s.diagChan = make(chan transport.PublishDiagnosticsParams)
	s.diagnosticsDone = make(chan struct{})
	go s.GenerateDiagnostics()
}

func (s *Server) stopDiagnostics() {
	s.cancelDiagnostics()
	<-s.diagnosticsDone
}

func (s *Server) queueDiagnostics(diag transport.PublishDiagnosticsParams) {
	select {
	case s.diagChan <- diag:
	case <-s.diagCtx.Done():
	}
}

func (s *Server) GenerateDiagnostics() {
	defer close(s.diagnosticsDone)
	for {
		select {
		case <-s.diagCtx.Done():
			return
		case diag := <-s.diagChan:
			content, _ := json.Marshal(diag)
			logging.Logger.Info("Writing Diagnostic", "content", string(content))
			s.Transport.WriteNotif("textDocument/publishDiagnostics", content)
		}
	}
}
