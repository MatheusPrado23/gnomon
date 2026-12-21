# T08 — tracker: consulta de resumo

- **Status:** concluida
- **Depende de:** T06
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Expor o resumo por período combinando a consulta do repositório com `domain.Summarize` (RN-12).

## Contexto

`docs/arquitetura.md` §5 (RN-12) e §6 (consulta de interseção).

## Especificação

```go
func (s *Service) Summary(ctx context.Context, p domain.Period) (domain.Summary, error)
```

- `refs, err := repo.SegmentsOverlapping(ctx, p)` e depois `domain.Summarize(refs, p, clock.Now())`.
- Erro do repositório envolvido com `%w`.
- Não notifica nada.

## Arquivos permitidos

- `internal/tracker/summary.go`
- `internal/tracker/summary_test.go`
- `internal/tracker/fakes_test.go`

## Testes obrigatórios

- [go] `internal/tracker` `TestService_Summary_AggregatesRepositorySegments` — repo fake devolve segmentos de dois cards; totais corretos
- [go] `internal/tracker` `TestService_Summary_IncludesRunningTimerUpToNow` — timer rodando conta até o instante do relógio fake
- [go] `internal/tracker` `TestService_Summary_PassesPeriodToRepository` — o período recebido pelo repo é o pedido
- [go] `internal/tracker` `TestService_Summary_PropagatesRepositoryError` — `errors.Is` encontra o erro injetado

## Critérios de aceite

- [ ] Cobertura de `internal/tracker` ≥ 85%.

## Fora de escopo

- Converter período de/para texto (é do desktop, T12).

## Registro
- 2026-12-17 08:17 — iniciada (fase vermelho)
- 2026-12-17 08:17 — vermelho confirmado: 4 teste(s) obrigatório(s) falhando
- 2026-12-17 08:17 — concluída; verificação completa ok
