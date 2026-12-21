# T06 — tracker: portas e comandos do timer

- **Status:** concluida
- **Depende de:** T02, T05
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Criar o serviço de casos de uso que orquestra iniciar, pausar, retomar e finalizar com a regra de um timer ativo (RN-02 a RN-05), definindo as portas que o storage e o desktop implementam.

## Contexto

`docs/arquitetura.md` §3, §5 e §7.1; ADR-0005 (troca finaliza); ADR-0008 (interfaces no consumidor).

## Especificação

```go
package tracker

// ports.go
type Repository interface {
    ActiveTimer(ctx context.Context) (*domain.Timer, error)            // nil, nil quando não há
    EnsureCard(ctx context.Context, key domain.CardKey, at time.Time) error // idempotente
    CreateTimer(ctx context.Context, t *domain.Timer) error            // atribui t.ID e os IDs dos segmentos
    SaveTimer(ctx context.Context, t *domain.Timer) error              // status, finished_at e segmentos (novos e alterados), atômico
    SegmentsOverlapping(ctx context.Context, p domain.Period) ([]domain.SegmentRef, error)
    Heartbeat(ctx context.Context) (time.Time, bool, error)
    SetHeartbeat(ctx context.Context, at time.Time) error
}

type Notifier interface {
    TimerChanged(s Snapshot)
    IdlePaused(p IdlePause)
}

type Snapshot struct {
    Active         bool // true se running ou paused
    TimerID        int64
    CardKey        domain.CardKey
    Status         domain.TimerStatus
    ElapsedSeconds int64
    RunningSince   time.Time // início do segmento aberto; zero se não está rodando
    LastEndReason  domain.EndReason
}

type IdlePause struct {
    CardKey     domain.CardKey
    PausedAt    time.Time
    IdleSeconds int64
}

// errors.go
var (
    ErrNoActiveTimer  = errors.New("no active timer")
    ErrAlreadyRunning = errors.New("timer already running for this card")
)

// service.go
type Service struct{ /* repo, clock, notifier */ }
func NewService(repo Repository, clk clock.Clock, n Notifier) *Service
func (s *Service) Start(ctx context.Context, rawKey string) (Snapshot, error)
func (s *Service) Pause(ctx context.Context) (Snapshot, error)
func (s *Service) Resume(ctx context.Context) (Snapshot, error)
func (s *Service) Finish(ctx context.Context) (Snapshot, error)
func (s *Service) Active(ctx context.Context) (Snapshot, error)
```

Regras:
- `Start`: `domain.ParseCardKey` (o erro propaga e `errors.Is(err, domain.ErrInvalidCardKey)` continua valendo). Com timer ativo:
  - mesmo card e `running` → `ErrAlreadyRunning`;
  - mesmo card e `paused` → retoma (mesmo efeito de `Resume`);
  - outro card → `Finish(now, EndSwitch)` + `SaveTimer` do ativo, depois cria o novo.

  Sem ativo, ou depois de finalizar o anterior: `EnsureCard` → `domain.StartTimer` → `CreateTimer`.
- `Pause` usa `EndPause`; `Finish` usa `EndFinish`. Sem ativo → `ErrNoActiveTimer`. Erros do domínio propagam, envolvidos com `%w`.
- O retorno de `Finish` é o snapshot do timer finalizado (`Active=false`, `Status=finished`, `ElapsedSeconds` total).
- `Active` sem timer → `Snapshot{}`.
- **Cada comando bem-sucedido chama `Notifier.TimerChanged` exatamente uma vez**, com o snapshot retornado. Em erro, não notifica.
- Erros do repositório são envolvidos com contexto (`fmt.Errorf("start: save timer: %w", err)`).
- Fakes à mão em `fakes_test.go`: repositório em memória (com injeção de erro por método) e notifier que grava as chamadas.

## Arquivos permitidos

- `internal/tracker/ports.go`
- `internal/tracker/errors.go`
- `internal/tracker/service.go`
- `internal/tracker/service_test.go`
- `internal/tracker/fakes_test.go`

## Testes obrigatórios

- [go] `internal/tracker` `TestService_Start_CreatesRunningTimer` — snapshot running, `RunningSince = now`, timer criado no repo
- [go] `internal/tracker` `TestService_Start_InvalidKey_ReturnsErrInvalidCardKey` — nada é gravado nem notificado
- [go] `internal/tracker` `TestService_Start_EnsuresCardExists` — `EnsureCard` chamado com o código normalizado
- [go] `internal/tracker` `TestService_Start_SameCardRunning_ReturnsErrAlreadyRunning` — estado intacto
- [go] `internal/tracker` `TestService_Start_SameCardPaused_Resumes` — mesmo `TimerID`, novo segmento aberto
- [go] `internal/tracker` `TestService_Start_OtherCard_FinishesCurrentWithSwitchReason` — anterior `finished` com motivo `switch`; novo running
- [go] `internal/tracker` `TestService_Pause_ClosesSegmentWithPauseReason` — status paused, motivo `pause`
- [go] `internal/tracker` `TestService_Pause_WithoutActive_ReturnsErrNoActiveTimer` — idem para `Resume` (tabela)
- [go] `internal/tracker` `TestService_Pause_WhenPaused_ReturnsDomainError` — `errors.Is(err, domain.ErrNotRunning)`
- [go] `internal/tracker` `TestService_Resume_ReopensSegment` — status running, `RunningSince` = instante da retomada
- [go] `internal/tracker` `TestService_Finish_FromPaused` — `Active=false`, `Status=finished`, total preservado
- [go] `internal/tracker` `TestService_Finish_WithoutActive_ReturnsErrNoActiveTimer` — erro e nenhuma notificação
- [go] `internal/tracker` `TestService_Active_ReportsElapsedAndRunningSince` — após avançar o relógio fake
- [go] `internal/tracker` `TestService_Active_WithoutTimer_ReturnsInactiveSnapshot` — `Snapshot{}`
- [go] `internal/tracker` `TestService_NotifiesOncePerSuccessfulCommand` — Start, Pause, Resume e Finish geram 4 notificações iguais aos retornos
- [go] `internal/tracker` `TestService_RepositoryError_IsWrappedAndNotNotified` — `errors.Is` encontra o erro injetado; 0 notificações

## Critérios de aceite

- [ ] `internal/tracker` importa só `internal/domain`, `internal/clock` e a stdlib (etapa arquitetura).
- [ ] Nenhum `time.Now()` no pacote.
- [ ] Cobertura de `internal/tracker` ≥ 85%.

## Fora de escopo

- Inatividade, heartbeat, recuperação, encerramento (T07).
- Resumo (T08).
- SQLite (T09/T10).

## Registro
- 2026-12-16 17:20 — iniciada (fase vermelho)
- 2026-12-16 17:22 — vermelho confirmado: 16 teste(s) obrigatório(s) falhando
- 2026-12-16 17:23 — concluída; verificação completa ok
