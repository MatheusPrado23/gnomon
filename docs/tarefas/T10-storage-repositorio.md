# T10 — storage: repositório

- **Status:** concluida
- **Depende de:** T08, T09
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Fazer `*storage.Store` implementar `tracker.Repository` sobre o schema v1, com conversões de tempo corretas (segundos Unix UTC) e gravação atômica.

## Contexto

`docs/arquitetura.md` §6; ADR-0003; interface em `internal/tracker/ports.go` (T06).

## Especificação

- Conversões: `time.Time` ↔ `INTEGER` com `t.UTC().Unix()` / `time.Unix(n, 0).UTC()`. `EndedAt` zero ↔ `NULL`. `duration_seconds = ended_at − started_at` ao fechar.
- `EnsureCard`: `INSERT ... ON CONFLICT(key) DO NOTHING`.
- `CreateTimer`: numa transação, insere o timer e os segmentos e atribui os IDs no struct.
- `SaveTimer`: numa transação, atualiza `status`/`finished_at`; segmentos com `ID == 0` → `INSERT` (atribui ID); os demais → `UPDATE` de `ended_at`, `duration_seconds` e `end_reason`. Qualquer erro → rollback, e o banco fica como estava.
- `ActiveTimer`: timer com status `running`/`paused` + segmentos ordenados por `started_at, id`. Sem ativo → `nil, nil`.
- `SegmentsOverlapping`: `JOIN timers` para obter `card_key`; condição `started_at < :to AND (ended_at IS NULL OR ended_at > :from)`.
- `Heartbeat`/`SetHeartbeat`: `app_state` com chave `heartbeat_at` e valor em segundos Unix (texto). Ausente → `(time.Time{}, false, nil)`.
- Todos os métodos recebem `ctx` e usam `ExecContext`/`QueryContext`.
- O pacote **não importa** `internal/tracker`. A conformidade é verificada em teste (o pacote `storage_test` pode importar tracker).

## Arquivos permitidos

- `internal/storage/repository.go`
- `internal/storage/repository_test.go`

## Testes obrigatórios

- [go] `internal/storage` `TestStore_ImplementsTrackerRepository` — `var _ tracker.Repository = (*storage.Store)(nil)`
- [go] `internal/storage` `TestStore_EnsureCard_IsIdempotent` — duas chamadas, uma linha
- [go] `internal/storage` `TestStore_CreateTimer_AssignsIDs` — timer e segmento com ID > 0
- [go] `internal/storage` `TestStore_ActiveTimer_NoneReturnsNil` — banco vazio e só timers finalizados
- [go] `internal/storage` `TestStore_ActiveTimer_LoadsSegmentsInOrder` — 3 segmentos (pausa e retomada) na ordem certa
- [go] `internal/storage` `TestStore_SaveTimer_PersistsPauseResumeFinish` — ida e volta pelas transições do domínio; o recarregado é igual ao original
- [go] `internal/storage` `TestStore_SaveTimer_StoresDurationInSeconds` — `duration_seconds` lido direto do banco = 125
- [go] `internal/storage` `TestStore_SaveTimer_IsAtomic` — segmento inválido (fim antes do início) faz tudo falhar e o estado anterior permanece
- [go] `internal/storage` `TestStore_SegmentsOverlapping_FiltersByPeriodAndIncludesOpen` — antes, cruzando, dentro, depois e aberto
- [go] `internal/storage` `TestStore_Heartbeat_RoundTrip` — ausente → false; após gravar → mesmo instante
- [go] `internal/storage` `TestStore_TimesAreStoredAsUTCUnixSeconds` — instante em `FixedZone(-3h)` gravado como Unix e relido igual (`Equal`)

## Critérios de aceite

- [ ] `go test ./internal/...` passa (tracker com fakes e storage com SQLite real).
- [ ] Cobertura de `internal/storage` ≥ 75%.
- [ ] Etapa arquitetura: `internal/storage` não importa `internal/tracker` fora dos testes.

## Fora de escopo

- Cache, paginação, exclusão de dados.

## Registro
- 2026-12-17 10:13 — iniciada (fase vermelho)
- 2026-12-17 10:15 — vermelho confirmado: 11 teste(s) obrigatório(s) falhando
- 2026-12-17 10:17 — concluída; verificação completa ok
