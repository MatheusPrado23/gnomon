# T05 — domain: períodos e resumo

- **Status:** concluida
- **Depende de:** T04
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Calcular períodos (hoje, semana, mês, intervalo de dias, tudo) e o resumo de tempo por card como funções puras (RN-12, RN-13).

## Contexto

`docs/arquitetura.md` §5 (RN-12, RN-13); ADR-0003 (fuso local injetado; testes com `time.FixedZone`).

## Especificação

```go
type Period struct{ From, To time.Time } // intervalo semiaberto [From, To)

var ErrInvalidPeriod = errors.New("invalid period") // em errors.go

func NewPeriod(from, to time.Time) (Period, error)                     // from < to; senão ErrInvalidPeriod
func Today(now time.Time, loc *time.Location) Period                   // [00:00 de hoje, 00:00 de amanhã)
func ThisWeek(now time.Time, loc *time.Location) Period                // [segunda 00:00, segunda seguinte 00:00)
func ThisMonth(now time.Time, loc *time.Location) Period               // [dia 1 00:00, dia 1 do mês seguinte 00:00)
func DayRange(first, last time.Time, loc *time.Location) (Period, error) // dias inclusivos; last < first → ErrInvalidPeriod
func AllTime() Period                                                  // [Unix 0, 9999-01-01 UTC)

type SegmentRef struct {
    CardKey   CardKey
    StartedAt time.Time
    EndedAt   time.Time // zero = aberto
}
type CardTotal struct {
    CardKey CardKey
    Seconds int64
}
type Summary struct {
    Period       Period
    TotalSeconds int64
    Cards        []CardTotal
}
func Summarize(refs []SegmentRef, p Period, now time.Time) Summary
```

Regras:
- Datas construídas com `time.Date(y, m, d, 0, 0, 0, 0, loc)` e `AddDate`, nunca somando `24*time.Hour`.
- `Summarize`: para cada ref, `fim = EndedAt` (ou `now` se aberto) e `segundos = max(0, min(fim, To) − max(StartedAt, From))`. Soma por card, omite cards com 0 s e ordena por segundos desc, depois `CardKey` asc. `TotalSeconds` é a soma. `Cards` nunca é `nil` (slice vazio).

## Arquivos permitidos

- `internal/domain/period.go`
- `internal/domain/period_test.go`
- `internal/domain/summary.go`
- `internal/domain/summary_test.go`
- `internal/domain/errors.go`

## Testes obrigatórios

- [go] `internal/domain` `TestNewPeriod_RejectsEmptyOrInverted` — `from == to` e `from > to` → `ErrInvalidPeriod`
- [go] `internal/domain` `TestToday_StartsAtLocalMidnight` — com `time.FixedZone("BRT", -3*3600)`
- [go] `internal/domain` `TestThisWeek_StartsOnMonday` — tabela: segunda, quarta e domingo apontam para a mesma segunda
- [go] `internal/domain` `TestThisMonth_CoversWholeMonth` — inclui dezembro → janeiro do ano seguinte
- [go] `internal/domain` `TestDayRange_IsInclusive` — de 01/12 a 03/12 = [01/12 00:00, 04/12 00:00); `last < first` dá erro
- [go] `internal/domain` `TestAllTime_CoversEverything` — `From` = Unix 0, `To` após 9000-01-01
- [go] `internal/domain` `TestSummarize_SumsSegmentsPerCard` — dois cards, vários segmentos
- [go] `internal/domain` `TestSummarize_ClipsSegmentsToPeriod` — segmento 23:00→01:00 conta só a parte dentro do dia
- [go] `internal/domain` `TestSummarize_OpenSegmentUsesNow` — segmento aberto conta até `now`
- [go] `internal/domain` `TestSummarize_IgnoresSegmentsOutsidePeriod` — antes e depois do período não contam
- [go] `internal/domain` `TestSummarize_SortsBySecondsDescThenKey` — empate desempata por código
- [go] `internal/domain` `TestSummarize_EmptyInputReturnsEmptySlice` — `Cards` não nil, total 0

## Critérios de aceite

- [ ] Cobertura de `internal/domain` ≥ 90%.
- [ ] Nenhum teste depende do fuso da máquina (`time.Local`).

## Fora de escopo

- Formatação de horas (é do frontend).
- Consultas ao banco.

## Registro
- 2026-12-16 16:49 — iniciada (fase vermelho)
- 2026-12-16 16:51 — vermelho confirmado: 12 teste(s) obrigatório(s) falhando
- 2026-12-16 16:52 — concluída; verificação completa ok
