# T03 — domain: código do card

- **Status:** concluida
- **Depende de:** T01
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Validar e normalizar o código do card do Jira (RN-01).

## Contexto

`docs/arquitetura.md` §4 e §5 (RN-01).

## Especificação

```go
package domain

type CardKey string

var ErrInvalidCardKey = errors.New("invalid card key") // em errors.go

func ParseCardKey(raw string) (CardKey, error)
func (k CardKey) String() string
func (k CardKey) Project() string // parte antes do hífen: "PROJ-123" → "PROJ"

type Card struct {
    Key       CardKey
    Title     string    // reservado para o Jira; vazio no MVP
    CreatedAt time.Time
}
```

- `ParseCardKey`: aplica `strings.TrimSpace` + `strings.ToUpper` e valida `^[A-Z][A-Z0-9_]{1,9}-[1-9][0-9]{0,8}$`.
- Erro: `fmt.Errorf("%w: %q", ErrInvalidCardKey, raw)`. Os testes usam `errors.Is`.

## Arquivos permitidos

- `internal/domain/card.go`
- `internal/domain/card_test.go`
- `internal/domain/errors.go`

## Testes obrigatórios

- [go] `internal/domain` `TestParseCardKey_ValidKeys` — tabela: `PROJ-1`, `AB-123`, `A1_B-42`, `ABCDEFGHIJ-999999999`
- [go] `internal/domain` `TestParseCardKey_NormalizesCaseAndSpaces` — `"  proj-123 \t"` → `PROJ-123`
- [go] `internal/domain` `TestParseCardKey_InvalidKeys` — tabela: `""`, `"   "`, `PROJ`, `PROJ-`, `-123`, `123-45`, `P-1`, `PROJ-0`, `PROJ-01`, `PROJ 123`, `PROJ-12a`, `ABCDEFGHIJK-1`, `PRÓJ-1`, `PROJ-1234567890`; todos com `errors.Is(err, ErrInvalidCardKey)`
- [go] `internal/domain` `TestCardKey_Project` — `PROJ-123` → `PROJ`

## Critérios de aceite

- [ ] A regex é compilada uma vez (variável de pacote não mutável).
- [ ] Nenhuma dependência além da stdlib.

## Fora de escopo

- Verificar se o card existe no Jira.
- Títulos de card.

## Registro
- 2026-12-16 16:40 — iniciada (fase vermelho)
- 2026-12-16 16:40 — vermelho confirmado: 4 teste(s) obrigatório(s) falhando
- 2026-12-16 16:41 — concluída; verificação completa ok
