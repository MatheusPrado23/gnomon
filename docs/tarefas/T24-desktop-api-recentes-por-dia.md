# T24 — desktop e api: contrato de recentes e resumo por dia

- **Status:** concluida
- **Depende de:** T23
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Expor ao frontend as consultas da T23, com os DTOs, os métodos do `TimerService`, os bindings regenerados e as funções de `src/api`, para que as telas novas (T27 e T28) só consumam a camada `api`.

## Contexto

`docs/arquitetura.md` §8 (métodos `RecentTimers` e `DailySummary` e DTOs `RecentTimer`, `DayTotal` e `DailySummaryView`) e §9. Memória do projeto: bindings sempre com `-clean=true -ts -i`, iguais ao `build/Taskfile.yml`.

## Especificação

**`internal/desktop`**
- `Tracker` (interface em `timer_service.go`) ganha `RecentTimers(ctx, limit int) ([]domain.FinishedTimer, error)` e `DailySummary(ctx, p domain.Period, loc *time.Location) ([]domain.DayTotal, error)`. `tracker.Service` já cumpre os dois desde a T23 (`TestTracker_InterfaceIsSatisfiedByService`).
- DTOs em `dto.go`, exatamente como o §8:
  ```go
  type RecentTimer struct {
      TimerID    int64  `json:"timerId"`
      CardKey    string `json:"cardKey"`
      FinishedAt int64  `json:"finishedAt"` // Unix s
      Seconds    int64  `json:"seconds"`
  }
  type DayTotal struct {
      Date         string      `json:"date"` // YYYY-MM-DD, dia local
      TotalSeconds int64       `json:"totalSeconds"`
      Cards        []CardTotal `json:"cards"`
  }
  type DailySummaryView struct {
      From int64      `json:"from"`
      To   int64      `json:"to"`
      Days []DayTotal `json:"days"`
  }
  ```
- `(*TimerService).RecentTimers(limit int) ([]RecentTimer, error)`: `limit` acima de 50 vira 50 (`maxRecentTimers`). Abaixo de 1 vai como está, e o tracker devolve vazio. O retorno nunca é `nil` (`[]` no JSON).
- `(*TimerService).DailySummary(req SummaryRequest) (DailySummaryView, error)`: resolve o período com o mesmo `period(req)` do `Summary` (mesmos presets, personalizado inclusivo e as mesmas mensagens de erro) e chama o tracker com `s.loc`. `Date` = `Day.From` formatado em `s.loc` como `2006-01-02`. `Days` e os `Cards` de cada dia nunca são `nil`. Em erro, devolve o valor zero e a mensagem pt-BR de `userError`.
- O `fakeTracker` de `fakes_test.go` ganha os dois métodos (`opRecentTimers`, `opDailySummary`), registrando os argumentos e com `failOn`.
- Depois do Go verde: `wails3 generate bindings -clean=true -ts -i` (os bindings são gerados e protegidos, por isso não estão na lista abaixo: o comando os escreve). Confirme que `TimerService.RecentTimers` e `TimerService.DailySummary` aparecem em `frontend/bindings/apontador/internal/desktop/`.

**`frontend/src/api`**
- `types.ts`: `RecentTimer`, `DayTotal` e `DailySummaryView`, espelhando os DTOs.
- `timer.ts`:
  - `getRecentTimers(limit: number): Promise<RecentTimer[]>`, com lista nula virando `[]`;
  - `getDailySummary(req: SummaryRequest): Promise<DailySummaryView>`, com `days` nulo e `cards` nulo de cada dia virando `[]`;
  - as duas usam `call()`, então rejeitam com `Error` de mensagem em texto, como os outros comandos.
- O mock de `TimerService` em `timer.test.ts` ganha `RecentTimers` e `DailySummary`.

## Arquivos permitidos

- `internal/desktop/dto.go`
- `internal/desktop/timer_service.go`
- `internal/desktop/timer_service_test.go`
- `internal/desktop/fakes_test.go`
- `frontend/src/api/types.ts`
- `frontend/src/api/timer.ts`
- `frontend/src/api/timer.test.ts`

## Testes obrigatórios

- [go] `internal/desktop` `TestTimerService_RecentTimers_MapsFinishedTimers` — `FinishedAt` em Unix s, card como texto, ordem preservada
- [go] `internal/desktop` `TestTimerService_RecentTimers_CapsLimit` — 3 vai como 3; 500 vai como 50
- [go] `internal/desktop` `TestTimerService_RecentTimers_NoTimersIsEmptyArray` — `json.Marshal` dá `[]`, não `null`
- [go] `internal/desktop` `TestTimerService_RecentTimers_MapsTrackerErrors` — erro desconhecido → "Erro inesperado. Detalhes no log." e log gravado
- [go] `internal/desktop` `TestTimerService_DailySummary_UsesSamePeriodAsSummary` — `today`, `week`, `month`, `all` e `custom` chegam ao tracker com o mesmo período que `Summary` usaria, e com `loc` do serviço
- [go] `internal/desktop` `TestTimerService_DailySummary_MapsDays` — `Date` local (`FixedZone(-3h)`) em `YYYY-MM-DD`, totais e cards na ordem recebida
- [go] `internal/desktop` `TestTimerService_DailySummary_InvalidRequest_ReturnsFriendlyMessage` — mesmos casos inválidos do `Summary` → "Período inválido." e valor zero
- [go] `internal/desktop` `TestTimerService_DailySummary_NoDaysIsEmptyArray` — `days` é `[]` no JSON
- [ts] `frontend/src/api/timer.test.ts` `getRecentTimers repassa o limite e devolve os timers` — o binding recebe `3` e a lista volta igual
- [ts] `frontend/src/api/timer.test.ts` `getRecentTimers troca lista nula por vazia` — `null` do backend → `[]`
- [ts] `frontend/src/api/timer.test.ts` `getDailySummary repassa o pedido e devolve os dias` — o binding recebe o `SummaryRequest` e os dias voltam iguais
- [ts] `frontend/src/api/timer.test.ts` `getDailySummary troca listas nulas por vazias` — `days: null` → `[]`; `cards: null` num dia → `[]`

## Critérios de aceite

- [ ] Nenhum teste existente de `desktop` ou de `src/api` muda de nome ou de intenção. Só os fakes e os mocks ganham os métodos novos.
- [ ] Bindings regenerados com `-clean=true -ts -i`, e `npm --prefix frontend run typecheck` passa.
- [ ] Só `src/api` importa os bindings (etapa arquitetura).
- [ ] Cobertura de `internal/desktop` ≥ 75%.

## Fora de escopo

- Componentes e estilos (T25 a T28). `main.go`: o `TimerService` já está registrado, e os métodos novos entram no binding sozinhos.
- Eventos novos: as telas recarregam com o `timer:changed` que já existe.

## Registro
- 2026-12-19 11:46 — iniciada (fase vermelho)
- 2026-12-19 11:48 — vermelho confirmado: 12 teste(s) obrigatório(s) falhando
- 2026-12-19 11:49 — concluída; verificação completa ok
