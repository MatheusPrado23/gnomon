package desktop_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"apontador/internal/domain"
)

// User-facing messages, exactly as in the table of docs/tarefas/T12.
const (
	msgInvalidCardKey = "Código de card inválido. Use o formato PROJ-123."
	msgNoActiveTimer  = "Nenhum timer ativo."
	msgAlreadyRunning = "O timer deste card já está rodando."
	msgNotRunning     = "O timer não está rodando."
	msgNotPaused      = "O timer não está pausado."
	msgInvalidPeriod  = "Período inválido."
	msgUnexpected     = "Erro inesperado. Detalhes no log."
)

func TestUserError_UnknownErrorIsGenericAndLogged(t *testing.T) {
	f := newFixture()
	f.tracker.failOn(opPause, fmt.Errorf("pause: save timer: %w", errors.New("database is locked")))

	_, err := f.svc.Pause()
	if err == nil || err.Error() != msgUnexpected {
		t.Fatalf("Pause() error = %v, want %q", err, msgUnexpected)
	}
	out := f.log.String()
	if !strings.Contains(out, "level=ERROR") {
		t.Errorf("log = %q, want an ERROR record", out)
	}
	if !strings.Contains(out, "pause: save timer: database is locked") {
		t.Errorf("log = %q, want the original error", out)
	}
	// The details stay in the log; the message shown to the user has none.
	if strings.Contains(err.Error(), "database") {
		t.Errorf("Pause() error = %q leaks the original error", err)
	}
}

// Wails v3 sends a bound method's error to the frontend as its message plus
// json.Marshal(&err) as the cause. The cause must not carry the details the
// message hides.
func TestUserError_JSONDoesNotLeakTheOriginalError(t *testing.T) {
	f := newFixture()
	f.tracker.failOn(opPause, fmt.Errorf("pause: save timer: %w", errors.New("database is locked")))

	_, err := f.svc.Pause()
	if err == nil {
		t.Fatal("Pause() error = nil")
	}
	data, jsonErr := json.Marshal(&err)
	if jsonErr != nil {
		t.Fatalf("json.Marshal() error = %v", jsonErr)
	}
	if strings.Contains(string(data), "database") {
		t.Errorf("JSON of the error = %s, leaks the original error", data)
	}
}

// Known errors are the user's (or the UI's) doing: they get their message and
// stay out of the log.
func TestUserError_KnownErrorsAreNotLogged(t *testing.T) {
	f := newFixture()
	f.tracker.failOn(opPause, fmt.Errorf("pause: %w", domain.ErrNotRunning))

	if _, err := f.svc.Pause(); err == nil || err.Error() != msgNotRunning {
		t.Fatalf("Pause() error = %v, want %q", err, msgNotRunning)
	}
	assertNoLog(t, f)
}
