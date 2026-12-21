# T09 — storage: abertura, pragmas e migrations

- **Status:** concluida
- **Depende de:** T05
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Abrir o SQLite local com os pragmas corretos e aplicar o schema v1 por migrations embutidas, garantindo no banco as invariantes RN-02 e RN-06.

## Contexto

`docs/arquitetura.md` §6 (schema v1 completo; copie-o para `0001_initial.sql`); ADR-0002.

## Especificação

```go
package storage

type Store struct{ db *sql.DB }

func Open(ctx context.Context, path string) (*Store, error)
func (s *Store) Close() error
```

- `Open`: `os.MkdirAll` do diretório pai; `sql.Open("sqlite", dsn)` com `import _ "modernc.org/sqlite"`; `SetMaxOpenConns(1)`; pragmas `foreign_keys=ON`, `journal_mode=WAL`, `busy_timeout=5000`, `synchronous=NORMAL` (via DSN `file:...?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&...` ou `PRAGMA` após abrir); aplica as migrations. Em erro, fecha o que abriu.
- Migrations (`migrate.go`): `//go:embed migrations/*.sql`, ordenadas pelo prefixo numérico. Versão atual em `PRAGMA user_version`. Cada migration pendente roda numa transação junto com `PRAGMA user_version = N`. Idempotente.
- Helper interno para os testes de schema consultarem o banco: os testes ficam no pacote `storage` (interno) para acessar `s.db`, **ou** um método `func (s *Store) DB() *sql.DB` documentado como só para diagnóstico. Escolha uma opção e justifique no relato.
- Adicione `modernc.org/sqlite` com `go get modernc.org/sqlite`.

## Arquivos permitidos

- `internal/storage/db.go`
- `internal/storage/db_test.go`
- `internal/storage/migrate.go`
- `internal/storage/migrate_test.go`
- `internal/storage/migrations/0001_initial.sql`
- `go.mod`

## Testes obrigatórios

- [go] `internal/storage` `TestOpen_CreatesDatabaseFileAndParentDir` — caminho em subdiretório inexistente de `t.TempDir()`
- [go] `internal/storage` `TestOpen_EnablesForeignKeysAndWAL` — `PRAGMA foreign_keys` = 1, `PRAGMA journal_mode` = wal
- [go] `internal/storage` `TestMigrate_AppliesSchemaAndSetsUserVersion` — tabelas `cards`, `timers`, `segments` e `app_state` existem; `user_version` = 1
- [go] `internal/storage` `TestMigrate_IsIdempotent` — abrir, fechar e abrir de novo o mesmo arquivo sem erro e sem duplicar nada
- [go] `internal/storage` `TestSchema_AllowsOnlyOneActiveTimer` — segundo timer `running`/`paused` falha; `finished` à vontade
- [go] `internal/storage` `TestSchema_AllowsOnlyOneOpenSegmentPerTimer` — segundo segmento aberto no mesmo timer falha
- [go] `internal/storage` `TestSchema_RejectsSegmentEndingBeforeStart` — `ended_at < started_at` falha
- [go] `internal/storage` `TestSchema_RejectsInconsistentDuration` — `duration_seconds ≠ ended_at − started_at` falha
- [go] `internal/storage` `TestSchema_RejectsUnknownStatusAndReason` — status `foo` e `end_reason` `bar` falham
- [go] `internal/storage` `TestSchema_EnforcesForeignKeys` — timer com `card_key` inexistente falha

## Critérios de aceite

- [ ] O schema é o de `docs/arquitetura.md` §6. Se algo precisar mudar (ex.: sintaxe do índice parcial), pare e pergunte antes.
- [ ] `internal/storage` importa só `internal/domain`, `modernc.org/sqlite` e a stdlib.
- [ ] Testes usam arquivos em `t.TempDir()`, nunca `:memory:` compartilhado entre testes.

## Fora de escopo

- Métodos do repositório (T10).
- Backup e exportação.

## Registro
- 2026-12-17 10:05 — iniciada (fase vermelho)
- 2026-12-17 10:06 — vermelho confirmado: 10 teste(s) obrigatório(s) falhando
- 2026-12-17 10:08 — concluída; verificação completa ok
