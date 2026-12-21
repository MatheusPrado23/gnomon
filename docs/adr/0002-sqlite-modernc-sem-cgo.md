# ADR-0002 — SQLite via modernc.org/sqlite (sem CGO)

- **Status:** aceito
- **Data:** 2026-12-15

## Contexto
O banco é local, de um só usuário e de baixo volume. O desenvolvimento acontece em WSL/Linux e o alvo é Windows. O driver `mattn/go-sqlite3` exige CGO e um compilador C para cada alvo, o que complica a compilação cruzada e a configuração no Windows.

## Decisão
Usar `modernc.org/sqlite` (Go puro, driver `sqlite`) com:
- `SetMaxOpenConns(1)`: um processo, uma conexão, sem disputa;
- pragmas `journal_mode=WAL`, `foreign_keys=ON`, `busy_timeout=5000`, `synchronous=NORMAL`;
- migrations SQL embutidas (`embed`), versionadas por `PRAGMA user_version`.

## Consequências
- `GOOS=windows CGO_ENABLED=0 go build` funciona a partir do Linux/WSL.
- Os testes de `storage` rodam contra SQLite real em `t.TempDir()`, sem mocks de banco.
- O desempenho é um pouco menor que o do driver CGO, irrelevante para este volume.

## Alternativas consideradas
- `mattn/go-sqlite3`: exige CGO.
- Arquivo JSON: sem transações e sem consultas por período.
