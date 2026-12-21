# T02 — clock: relógio real e fake

- **Status:** concluida
- **Depende de:** T01
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Criar a abstração de relógio usada por todo código que lida com tempo, para que os testes sejam determinísticos.

## Contexto

ADR-0003. Regra: `time.Now()` só aparece em `clock.Real`.

## Especificação

```go
package clock

type Clock interface{ Now() time.Time }

type Real struct{}
func (Real) Now() time.Time

type Fake struct{ /* mutex + instante */ }
func NewFake(t time.Time) *Fake
func (f *Fake) Now() time.Time
func (f *Fake) Set(t time.Time)
func (f *Fake) Advance(d time.Duration)
```

- `Fake` é seguro para uso concorrente (`sync.Mutex`), porque o monitor de inatividade roda em goroutine.
- `*Fake` e `Real` satisfazem `Clock`.

## Arquivos permitidos

- `internal/clock/clock.go`
- `internal/clock/clock_test.go`

## Testes obrigatórios

- [go] `internal/clock` `TestReal_Now_IsCloseToSystemTime` — diferença para `time.Now()` menor que 1 s
- [go] `internal/clock` `TestFake_Now_ReturnsInitialTime` — devolve o instante passado a `NewFake`
- [go] `internal/clock` `TestFake_Advance_MovesTimeForward` — `Advance(90*time.Second)` soma 90 s
- [go] `internal/clock` `TestFake_Set_ReplacesTime` — `Set` substitui o instante
- [go] `internal/clock` `TestFake_IsSafeForConcurrentUse` — 100 goroutines com `Advance(time.Second)`; o resultado final é início + 100 s
- [go] `internal/clock` `TestClock_ImplementationsSatisfyInterface` — `var _ clock.Clock = clock.Real{}` e `(*clock.Fake)(nil)`

## Critérios de aceite

- [ ] Cobertura de `internal/clock` ≥ 80%.
- [ ] Nenhuma dependência além da stdlib.

## Fora de escopo

- Timers e tickers falsos (o `Monitor` usa `Tick()` síncrono; ver T11).

## Registro
- 2026-12-16 14:54 — iniciada (fase vermelho)
- 2026-12-16 14:54 — vermelho confirmado: 6 teste(s) obrigatório(s) falhando
- 2026-12-16 14:55 — concluída; verificação completa ok
