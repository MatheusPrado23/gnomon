# T04 — domain: Timer e Segmentos

- **Status:** concluida
- **Depende de:** T03
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Implementar a máquina de estados do Timer e o cálculo de tempo em segundos (RN-05, RN-06).

## Contexto

`docs/arquitetura.md` §4 (modelo e diagrama de estados) e §5; ADR-0003 e ADR-0004.

## Especificação

```go
type TimerStatus string
const (
    StatusRunning  TimerStatus = "running"
    StatusPaused   TimerStatus = "paused"
    StatusFinished TimerStatus = "finished"
)

type EndReason string
const (
    EndPause    EndReason = "pause"
    EndIdle     EndReason = "idle"
    EndFinish   EndReason = "finish"
    EndSwitch   EndReason = "switch"
    EndRecovery EndReason = "recovery"
    EndShutdown EndReason = "shutdown"
)

type Segment struct {
    ID        int64
    StartedAt time.Time
    EndedAt   time.Time // zero = aberto
    EndReason EndReason // "" enquanto aberto
}
func (s Segment) IsOpen() bool
func (s Segment) DurationSeconds(now time.Time) int64 // aberto: now − start (nunca negativo)

type Timer struct {
    ID         int64
    CardKey    CardKey
    Status     TimerStatus
    StartedAt  time.Time
    FinishedAt time.Time // zero se não finalizado
    Segments   []Segment
}
func StartTimer(key CardKey, at time.Time) *Timer
func (t *Timer) Pause(at time.Time, reason EndReason) error  // reason ∈ {pause, idle, recovery, shutdown}
func (t *Timer) Resume(at time.Time) error
func (t *Timer) Finish(at time.Time, reason EndReason) error // reason ∈ {finish, switch}
func (t *Timer) ElapsedSeconds(now time.Time) int64
func (t *Timer) OpenSegment() (Segment, bool)
func (t *Timer) LastEndReason() EndReason // motivo do último segmento fechado; "" se nenhum
```

Regras:
- Todo `at`/`now` recebido é truncado para o segundo (`Truncate(time.Second)`).
- `Pause`: exige `running` (`ErrNotRunning`); motivo válido (`ErrInvalidReason`); `at` ≥ início do segmento aberto (`ErrTimeOutOfOrder`). Fecha o segmento e muda para `paused`.
- `Resume`: exige `paused` (`ErrNotPaused`); `at` ≥ fim do último segmento (`ErrTimeOutOfOrder`). Abre um segmento novo e muda para `running`.
- `Finish`: `finished` → `ErrAlreadyFinished`; motivo válido (`ErrInvalidReason`). Se `running`, fecha o segmento aberto em `at` com o motivo. Se `paused`, mantém os segmentos (`at` ≥ fim do último). Define `FinishedAt = at` e muda para `finished`.
- Em erro, o timer **não muda** (nenhum campo alterado).
- Erros novos em `errors.go`: `ErrNotRunning`, `ErrNotPaused`, `ErrAlreadyFinished`, `ErrInvalidReason`, `ErrTimeOutOfOrder`.

## Arquivos permitidos

- `internal/domain/timer.go`
- `internal/domain/timer_test.go`
- `internal/domain/errors.go`

## Testes obrigatórios

- [go] `internal/domain` `TestStartTimer_IsRunningWithOneOpenSegment` — status running, 1 segmento aberto, `StartedAt` igual ao início do segmento
- [go] `internal/domain` `TestStartTimer_TruncatesToSecond` — `10:00:00.900` vira `10:00:00`
- [go] `internal/domain` `TestTimer_Pause_ClosesOpenSegment` — fim, motivo e status paused
- [go] `internal/domain` `TestTimer_Pause_WhenNotRunning_ReturnsErrNotRunning` — tabela: paused e finished
- [go] `internal/domain` `TestTimer_Pause_BeforeSegmentStart_ReturnsErrTimeOutOfOrder` — e o timer não muda
- [go] `internal/domain` `TestTimer_Pause_RejectsFinishReasons` — `finish` e `switch` → `ErrInvalidReason`
- [go] `internal/domain` `TestTimer_Resume_OpensNewSegment` — 2 segmentos, o último aberto, status running
- [go] `internal/domain` `TestTimer_Resume_WhenNotPaused_ReturnsErrNotPaused` — tabela: running e finished
- [go] `internal/domain` `TestTimer_Resume_BeforeLastEnd_ReturnsErrTimeOutOfOrder` — instante anterior ao fim do último segmento
- [go] `internal/domain` `TestTimer_Finish_FromRunning_ClosesSegment` — motivo `finish`, `FinishedAt` definido
- [go] `internal/domain` `TestTimer_Finish_FromPaused_KeepsSegments` — nenhum segmento novo; `FinishedAt` definido
- [go] `internal/domain` `TestTimer_Finish_Twice_ReturnsErrAlreadyFinished` — segunda chamada falha
- [go] `internal/domain` `TestTimer_Finish_RejectsPauseReasons` — `pause`, `idle`, `recovery`, `shutdown` → `ErrInvalidReason`
- [go] `internal/domain` `TestTimer_ElapsedSeconds_SumsClosedAndOpenSegments` — 60 s + 30 s fechados + 15 s abertos = 105
- [go] `internal/domain` `TestTimer_ElapsedSeconds_AllowsZeroLengthSegments` — pausa no mesmo segundo do início = 0 s
- [go] `internal/domain` `TestTimer_LastEndReason` — "" sem segmento fechado; depois o motivo do último fechado
- [go] `internal/domain` `TestSegment_DurationSeconds` — fechado, aberto e aberto com `now` anterior ao início (0)

## Critérios de aceite

- [ ] Cobertura de `internal/domain` ≥ 90%.
- [ ] Nenhuma transição inválida altera o estado (coberto pelos testes de erro).

## Fora de escopo

- Persistência, IDs (ficam 0 até o storage atribuir).
- Regras de "um timer ativo" (tracker, T06).

## Registro
- 2026-12-16 16:44 — iniciada (fase vermelho)
- 2026-12-16 16:45 — vermelho confirmado: 17 teste(s) obrigatório(s) falhando
- 2026-12-16 16:46 — concluída; verificação completa ok
