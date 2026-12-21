# T23 — storage e tracker: timers recentes e resumo por dia

- **Status:** concluida
- **Depende de:** T22
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Criar a consulta dos últimos timers finalizados no SQLite e os dois casos de uso de leitura no `tracker`: `RecentTimers` e `DailySummary`.

## Contexto

- `docs/arquitetura.md` §3 (portas no consumidor, ADR-0008), §6 (tabelas `timers` e `segments`) e §8 (`RecentTimers`, `DailySummary`).
- `storage` e `tracker` entram na mesma tarefa porque a porta nova em `tracker.Repository` quebraria a compilação de `storage` (o teste `TestStore_ImplementsTrackerRepository`) e de `main.go` se viesse sozinha.

## Especificação

**`internal/storage`**: `(*Store).FinishedTimers(ctx context.Context, limit int) ([]domain.FinishedTimer, error)`
- Só timers com `status = 'finished'`. `Seconds` é a soma de `duration_seconds` dos segmentos do timer. Timers com total 0 s ficam de fora.
- Ordem: `finished_at` desc, depois `id` desc. No máximo `limit` itens, aplicados no SQL (`LIMIT`).
- `FinishedAt` sai em UTC, como os outros instantes lidos (ADR-0003). O retorno nunca é `nil`.
- Sem migration nova: a consulta usa as tabelas e os índices que já existem.

**`internal/tracker`**
- Porta nova em `Repository` (`ports.go`): `FinishedTimers(ctx context.Context, limit int) ([]domain.FinishedTimer, error)`, com comentário no padrão das outras.
- `(*Service).RecentTimers(ctx context.Context, limit int) ([]domain.FinishedTimer, error)`: com `limit < 1`, devolve vazio sem consultar o repositório. Senão, repassa `limit`. Erro do repositório envolvido com `fmt.Errorf("recent timers: %w", err)`.
- `(*Service).DailySummary(ctx context.Context, p domain.Period, loc *time.Location) ([]domain.DayTotal, error)`: `SegmentsOverlapping(ctx, p)` + `domain.SummarizeByDay(refs, p, s.now(), loc)`. Erro envolvido com `fmt.Errorf("daily summary: load segments: %w", err)`. Em erro, devolve `nil`.
- Os dois são consultas: não notificam (`Notifier`) e não gravam nada.
- O `fakeRepo` de `fakes_test.go` ganha `FinishedTimers`, com a lista configurável, o registro do `limit` recebido e a injeção de erro no padrão dos outros métodos.

## Arquivos permitidos

- `internal/storage/repository.go`
- `internal/storage/repository_test.go`
- `internal/tracker/ports.go`
- `internal/tracker/summary.go`
- `internal/tracker/summary_test.go`
- `internal/tracker/fakes_test.go`

## Testes obrigatórios

- [go] `internal/storage` `TestStore_FinishedTimers_ReturnsMostRecentFirst` — 3 timers finalizados em instantes diferentes saem do mais recente ao mais antigo
- [go] `internal/storage` `TestStore_FinishedTimers_SumsSegmentDurations` — timer com pausa e retomada (2 segmentos) soma as duas durações
- [go] `internal/storage` `TestStore_FinishedTimers_SkipsActiveAndZeroTimers` — timer ativo e timer finalizado com 0 s não aparecem
- [go] `internal/storage` `TestStore_FinishedTimers_RespectsLimit` — 5 finalizados com `limit` 3 → os 3 mais recentes
- [go] `internal/tracker` `TestService_RecentTimers_ReturnsRepositoryTimers` — repassa o `limit` e devolve a lista do repositório
- [go] `internal/tracker` `TestService_RecentTimers_NonPositiveLimitSkipsRepository` — `limit` 0 e -1 → vazio não nil, repositório não chamado
- [go] `internal/tracker` `TestService_RecentTimers_PropagatesRepositoryError` — `errors.Is` com o erro do repositório
- [go] `internal/tracker` `TestService_DailySummary_GroupsRepositorySegmentsByDay` — segmentos em 2 dias do fake → 2 `DayTotal`, sem notificar
- [go] `internal/tracker` `TestService_DailySummary_IncludesRunningTimerUpToNow` — timer rodando conta até o `clock.Fake`
- [go] `internal/tracker` `TestService_DailySummary_PropagatesRepositoryError` — `errors.Is` com o erro do repositório e resultado `nil`

## Critérios de aceite

- [ ] `TestStore_ImplementsTrackerRepository` continua passando com a porta nova.
- [ ] `go test ./internal/...` passa, e `main.go` compila sem mudança.
- [ ] Cobertura: `internal/tracker` ≥ 85% e `internal/storage` ≥ 75%.
- [ ] Etapa arquitetura: `internal/storage` não importa `internal/tracker` fora dos testes.

## Fora de escopo

- DTOs, `TimerService` e bindings (T24). Frontend.
- Paginação, filtro por card, exclusão ou edição de timers.

## Registro
- 2026-12-19 11:41 — iniciada (fase vermelho)
- 2026-12-19 11:44 — vermelho confirmado: 10 teste(s) obrigatório(s) falhando
- 2026-12-19 11:45 — concluída; verificação completa ok
