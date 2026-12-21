# T12 — desktop: serviço do frontend, DTOs, erros e eventos

- **Status:** concluida
- **Depende de:** T07, T08, T11
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Criar a camada que o Wails expõe ao frontend: métodos simples com DTOs JSON, mensagens de erro em pt-BR, emissão de eventos, a ponte do monitor de inatividade e a resolução do caminho do banco. Tudo testável sem Wails.

## Contexto

`docs/arquitetura.md` §8 (contrato Go ↔ frontend: DTOs e eventos, nomes exatos) e §6 (caminho do banco); ADR-0008.

## Especificação

```go
package desktop

// timer_service.go
type Tracker interface {
    Start(ctx context.Context, rawKey string) (tracker.Snapshot, error)
    Pause(ctx context.Context) (tracker.Snapshot, error)
    Resume(ctx context.Context) (tracker.Snapshot, error)
    Finish(ctx context.Context) (tracker.Snapshot, error)
    Active(ctx context.Context) (tracker.Snapshot, error)
    Summary(ctx context.Context, p domain.Period) (domain.Summary, error)
    PauseForIdle(ctx context.Context, lastActivity time.Time) error
    Heartbeat(ctx context.Context) error
}

type TimerService struct{ /* tr Tracker, loc *time.Location, clk clock.Clock, log *slog.Logger */ }
func NewTimerService(tr Tracker, loc *time.Location, clk clock.Clock, log *slog.Logger) *TimerService
func (s *TimerService) Start(cardKey string) (ActiveTimer, error)
func (s *TimerService) Pause() (ActiveTimer, error)
func (s *TimerService) Resume() (ActiveTimer, error)
func (s *TimerService) Finish() (ActiveTimer, error)
func (s *TimerService) Active() (ActiveTimer, error)
func (s *TimerService) Summary(req SummaryRequest) (SummaryView, error)

// dto.go: ActiveTimer, SummaryRequest, CardTotal, SummaryView, IdlePausedEvent
//         exatamente como em docs/arquitetura.md §8 (campos e tags json)
func toActiveTimer(s tracker.Snapshot) ActiveTimer // RunningSince 0 quando zero; Status "" quando inativo

// errors.go
func userError(err error) error // ver tabela abaixo; erro desconhecido → genérico + log do original

// events.go
const (
    EventTimerChanged = "timer:changed"
    EventIdlePaused   = "timer:idle-paused"
)
type EventEmitter interface{ Emit(name string, data any) }
type Notifier struct{ /* em EventEmitter */ }
func NewNotifier(em EventEmitter) *Notifier // implementa tracker.Notifier emitindo os DTOs

// idle_bridge.go
type IdleBridge struct{ /* tr Tracker, log *slog.Logger */ }
func NewIdleBridge(tr Tracker, log *slog.Logger) *IdleBridge // implementa idle.Handler; erros vão para o log

// paths.go
func ResolveDatabasePath(getenv func(string) string, userConfigDir func() (string, error)) (string, error)
// APONTADOR_DB definida → usa; senão <userConfigDir>/Apontador/apontador.db
```

Mensagens (`userError`):

| Erro (`errors.Is`) | Mensagem |
|---|---|
| `domain.ErrInvalidCardKey` | Código de card inválido. Use o formato PROJ-123. |
| `tracker.ErrNoActiveTimer` | Nenhum timer ativo. |
| `tracker.ErrAlreadyRunning` | O timer deste card já está rodando. |
| `domain.ErrNotRunning` | O timer não está rodando. |
| `domain.ErrNotPaused` | O timer não está pausado. |
| `domain.ErrInvalidPeriod` ou requisição de período inválida | Período inválido. |
| qualquer outro | Erro inesperado. Detalhes no log. |

`Summary`: `period` ∈ {`today`, `week`, `month`, `all`, `custom`}. Hoje, semana e mês usam `clk.Now()` e `loc`; `custom` exige `from`/`to` no formato `2006-01-02`, interpretados em `loc`, e usa `domain.DayRange`. Os métodos usam `context.Background()` internamente.

## Arquivos permitidos

- `internal/desktop/timer_service.go`
- `internal/desktop/timer_service_test.go`
- `internal/desktop/dto.go`
- `internal/desktop/errors.go`
- `internal/desktop/errors_test.go`
- `internal/desktop/events.go`
- `internal/desktop/events_test.go`
- `internal/desktop/idle_bridge.go`
- `internal/desktop/idle_bridge_test.go`
- `internal/desktop/paths.go`
- `internal/desktop/paths_test.go`
- `internal/desktop/fakes_test.go`

## Testes obrigatórios

- [go] `internal/desktop` `TestTracker_InterfaceIsSatisfiedByService` — `var _ desktop.Tracker = (*tracker.Service)(nil)`
- [go] `internal/desktop` `TestTimerService_Start_ReturnsActiveTimerDTO` — campos e `runningSince` em segundos Unix
- [go] `internal/desktop` `TestTimerService_Start_InvalidKey_ReturnsFriendlyMessage` — mensagem exata da tabela
- [go] `internal/desktop` `TestTimerService_CommandsMapTrackerErrors` — tabela: Pause, Resume e Finish com cada erro conhecido
- [go] `internal/desktop` `TestTimerService_Active_RunningSinceIsZeroWhenPaused` — paused → `runningSince` 0
- [go] `internal/desktop` `TestTimerService_Summary_PresetPeriods` — today, week, month e all chegam ao tracker com o período certo (relógio fake, `FixedZone`)
- [go] `internal/desktop` `TestTimerService_Summary_CustomRangeIsInclusive` — `2026-12-01`..`2026-12-03` = [01 00:00, 04 00:00)
- [go] `internal/desktop` `TestTimerService_Summary_InvalidRequest_ReturnsFriendlyMessage` — período desconhecido, data malformada e `to < from`
- [go] `internal/desktop` `TestTimerService_Summary_MapsTotals` — `SummaryView` com total, cards e `from`/`to` em Unix
- [go] `internal/desktop` `TestUserError_UnknownErrorIsGenericAndLogged` — mensagem genérica; o log (handler de teste) contém o erro original
- [go] `internal/desktop` `TestDTO_JSONFieldNames` — `json.Marshal` dos DTOs usa exatamente os nomes do §8
- [go] `internal/desktop` `TestNotifier_EmitsTimerChanged` — nome `timer:changed` com `ActiveTimer`
- [go] `internal/desktop` `TestNotifier_EmitsIdlePaused` — nome `timer:idle-paused` com `IdlePausedEvent`
- [go] `internal/desktop` `TestIdleBridge_ForwardsToTracker` — `OnIdle` chama `PauseForIdle(lastActivity)`; `OnHeartbeat` chama `Heartbeat`
- [go] `internal/desktop` `TestIdleBridge_LogsTrackerErrors` — erro do tracker não causa pânico e vai para o log
- [go] `internal/desktop` `TestResolveDatabasePath_DefaultAndOverride` — sem env → `<cfg>/Apontador/apontador.db`; com `APONTADOR_DB` → o valor; erro do `userConfigDir` propaga

## Critérios de aceite

- [ ] `internal/desktop` importa só `internal/domain`, `internal/tracker`, `internal/clock` e a stdlib. **Nada de Wails.**
- [ ] Cobertura de `internal/desktop` ≥ 75%.
- [ ] Textos para o usuário em pt-BR; identificadores em inglês.

## Fora de escopo

- Registrar o serviço no Wails, adaptador real de eventos e bindings (T13).
- Bandeja (T19).

## Registro
- 2026-12-17 12:06 — iniciada (fase vermelho)
- 2026-12-17 12:11 — vermelho confirmado: 16 teste(s) obrigatório(s) falhando
- 2026-12-17 12:14 — concluída; verificação completa ok
