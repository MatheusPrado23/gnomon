package desktop

import (
	"errors"
	"log/slog"

	"apontador/internal/domain"
	"apontador/internal/tracker"
)

// errInvalidSummaryRequest reports a SummaryRequest with an unknown period or
// malformed dates.
var errInvalidSummaryRequest = errors.New("invalid summary request")

// msgUnexpected is shown for any error without a message of its own.
const msgUnexpected = "Erro inesperado. Detalhes no log."

// userMessage returns the message for the user of a known error, checked in
// order with errors.Is.
func userMessage(err error) (string, bool) {
	switch {
	case errors.Is(err, domain.ErrInvalidCardKey):
		return "Código de card inválido. Use o formato PROJ-123.", true
	case errors.Is(err, tracker.ErrNoActiveTimer):
		return "Nenhum timer ativo.", true
	case errors.Is(err, tracker.ErrAlreadyRunning):
		return "O timer deste card já está rodando.", true
	case errors.Is(err, domain.ErrNotRunning):
		return "O timer não está rodando.", true
	case errors.Is(err, domain.ErrNotPaused):
		return "O timer não está pausado.", true
	case errors.Is(err, domain.ErrInvalidPeriod), errors.Is(err, errInvalidSummaryRequest):
		return "Período inválido.", true
	}
	return "", false
}

// userFacingError carries a message for the user while keeping the original
// error for errors.Is and errors.As.
type userFacingError struct {
	msg   string
	cause error
}

func (e *userFacingError) Error() string { return e.msg }
func (e *userFacingError) Unwrap() error { return e.cause }

// userError converts err into an error whose message can be shown to the
// user. A known error gets its message; any other gets a generic message and
// is logged at error level, since the user will not see its details. err must
// not be nil.
func userError(log *slog.Logger, err error) error {
	if msg, ok := userMessage(err); ok {
		return &userFacingError{msg: msg, cause: err}
	}
	log.Error("unexpected error", "error", err)
	return &userFacingError{msg: msgUnexpected, cause: err}
}

// orDiscard returns log, or a logger that discards everything if log is nil,
// so a wiring mistake does not become a nil pointer panic.
func orDiscard(log *slog.Logger) *slog.Logger {
	if log == nil {
		return slog.New(slog.DiscardHandler)
	}
	return log
}
