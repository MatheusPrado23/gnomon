# T11 — idle: detector Windows e monitor

- **Status:** concluida
- **Depende de:** T02
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Detectar inatividade do usuário no Windows e transformar isso em eventos `OnIdle`/`OnHeartbeat` determinísticos e testáveis (RN-07, RN-09, RN-10).

## Contexto

`docs/arquitetura.md` §5 e §7.2; ADR-0006 e ADR-0007.

## Especificação

```go
package idle

type Detector interface{ IdleDuration() (time.Duration, error) }
func NewSystemDetector() Detector // detector_windows.go / detector_other.go

// detector.go (portável e testável)
func idleFromTicks(now, lastInput uint32) time.Duration // uint32(now − lastInput) em ms

type Handler interface {
    OnIdle(lastActivity time.Time)
    OnHeartbeat(now time.Time)
}

type Config struct {
    Threshold         time.Duration // 5 min
    PollInterval      time.Duration // 5 s
    SuspendGap        time.Duration // 60 s
    HeartbeatInterval time.Duration // 30 s
}
func DefaultConfig() Config

type Monitor struct{ /* ... */ }
func NewMonitor(d Detector, clk clock.Clock, h Handler, cfg Config) *Monitor
func (m *Monitor) Tick()                  // síncrono; lê clk.Now()
func (m *Monitor) Run(ctx context.Context) // time.Ticker(PollInterval) → Tick(); retorna quando ctx termina
```

- **Windows** (`detector_windows.go`, `//go:build windows`): `golang.org/x/sys/windows` → `NewLazySystemDLL("user32.dll").NewProc("GetLastInputInfo")` com struct `{cbSize, dwTime uint32}` e `kernel32` `GetTickCount`. Usa `idleFromTicks`.
- **Outros SOs** (`detector_other.go`, `//go:build !windows`): retorna `0, nil`.
- `Tick()`, em ordem:
  1. **Suspensão**: se houve tick anterior e `now − lastTick > SuspendGap`, chama `OnIdle(lastTick)`, a menos que este período ocioso já tenha sido reportado.
  2. **Inatividade**: `d, err := IdleDuration()`. Com erro, pula este passo. Se `d ≥ Threshold` e ainda não reportado, chama `OnIdle(now − d)` e marca como reportado. Se `d < Threshold`, desmarca (o usuário voltou).
  3. **Heartbeat**: se nunca enviou ou `now − lastHeartbeat ≥ HeartbeatInterval`, chama `OnHeartbeat(now)`.
  4. `lastTick = now`.
- Adicione `golang.org/x/sys` com `go get golang.org/x/sys`.

## Arquivos permitidos

- `internal/idle/detector.go`
- `internal/idle/detector_windows.go`
- `internal/idle/detector_other.go`
- `internal/idle/detector_test.go`
- `internal/idle/monitor.go`
- `internal/idle/monitor_test.go`
- `go.mod`

## Testes obrigatórios

- [go] `internal/idle` `TestIdleFromTicks_HandlesWraparound` — tabela: normal, igual e com volta do contador (`now=1000, last=4294967000`). Use `package idle` (interno) neste arquivo.
- [go] `internal/idle` `TestDefaultConfig_UsesFiveMinuteThreshold` — 5 min / 5 s / 60 s / 30 s
- [go] `internal/idle` `TestMonitor_ReportsIdleOnceWhenThresholdReached` — `OnIdle(now − 5m10s)` uma única vez em vários ticks
- [go] `internal/idle` `TestMonitor_DoesNotReportBelowThreshold` — 4m59s não reporta
- [go] `internal/idle` `TestMonitor_ReportsAgainAfterActivityResumes` — ocioso, ativo, ocioso: dois `OnIdle`
- [go] `internal/idle` `TestMonitor_DetectsSuspensionByClockGap` — avança 2 h entre ticks com detector em 0: `OnIdle(lastTick)`
- [go] `internal/idle` `TestMonitor_SendsHeartbeatAtInterval` — primeiro tick envia; aos 25 s não; aos 30 s sim
- [go] `internal/idle` `TestMonitor_DetectorErrorSkipsIdleButKeepsHeartbeat` — erro do detector: sem `OnIdle`, com heartbeat
- [go] `internal/idle` `TestMonitor_Run_StopsWhenContextCancelled` — `PollInterval` de 1 ms; `Run` retorna em menos de 1 s após `cancel()` e chamou `Tick` pelo menos uma vez

## Critérios de aceite

- [ ] `GOOS=windows go vet ./internal/...` passa (o arquivo Windows compila).
- [ ] Cobertura de `internal/idle` ≥ 80% (medida no Linux, sem o arquivo Windows).
- [ ] `internal/idle` importa só `internal/clock`, `golang.org/x/sys/windows` e a stdlib.

## Fora de escopo

- Pausar o timer (o `Handler` é implementado na T12).
- Configuração pelo usuário.

## Registro
- 2026-12-17 11:24 — iniciada (fase vermelho)
- 2026-12-17 11:28 — vermelho confirmado: 9 teste(s) obrigatório(s) falhando
- 2026-12-17 11:30 — concluída; verificação completa ok
