# T22 — domain: resumo por dia e timer finalizado

- **Status:** concluida
- **Depende de:** T21
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Dar ao domínio as duas leituras que o novo visual pede: o tempo por card **separado por dia local** (seção "Apontamentos por dia" do Resumo) e o tipo do **timer finalizado com o seu total** (seção "Últimos apontamentos" da aba Timer).

## Contexto

- `docs/arquitetura.md` §4, §5 (RN-06, RN-12, RN-13) e §8 (`DailySummary`, `RecentTimers`).
- Primeira de uma série (T22 a T28) que troca o visual do app pelo layout novo. As consultas entram no backend antes, de baixo para cima: domain (T22), storage e tracker (T23), desktop e `src/api` (T24).
- `Summarize` (T05) continua igual. Por dia é uma função nova, com as mesmas regras de interseção.

## Especificação

Em `internal/domain/summary.go`:

```go
// DayTotal is the time per card inside one local calendar day.
type DayTotal struct {
    Day          Period      // [00:00, next 00:00) of the day in loc
    TotalSeconds int64
    Cards        []CardTotal // never nil
}

// SummarizeByDay splits the summary of p by local calendar day.
func SummarizeByDay(refs []SegmentRef, p Period, now time.Time, loc *time.Location) []DayTotal

// FinishedTimer is a finished timer with its total time.
type FinishedTimer struct {
    TimerID    int64
    CardKey    CardKey
    FinishedAt time.Time
    Seconds    int64
}
```

Regras de `SummarizeByDay`:
- Cada segmento é recortado por `p` e o segmento aberto termina em `now`, como em `Summarize` (RN-12).
- O pedaço recortado é **dividido nas meias-noites de `loc`**: um segmento de 23:30 a 00:30 dá 30 min a cada dia.
- Os limites do dia são calculados com `time.Date` em `loc`, como `Today` faz. Dias de 23 h ou 25 h (horário de verão) não podem perder nem duplicar tempo.
- `Day` é o dia local inteiro, mesmo quando `p` corta o dia (ex.: `AllTime`). Os segundos contados continuam recortados por `p`.
- Dias com 0 s ficam de fora. Dentro do dia, cards com 0 s ficam de fora.
- Ordem: dia mais recente primeiro. Dentro do dia, os cards seguem a ordem de `Summarize` (tempo desc, depois código asc).
- Retorno nunca é `nil`: sem tempo, `[]DayTotal{}`. `Cards` de cada dia também nunca é `nil`.
- `loc` nil é tratado como `time.Local` (sem `panic`).
- Somando todos os dias, o total e o tempo de cada card são iguais aos de `Summarize(refs, p, now)`.
- Com `AllTime`, só os dias que têm segmentos são visitados, nunca todos os dias desde 1970.

`FinishedTimer` não tem comportamento. Ele só transporta o resultado da consulta da T23 entre `storage` e `tracker`.

## Arquivos permitidos

- `internal/domain/summary.go`
- `internal/domain/summary_test.go`

## Testes obrigatórios

- [go] `internal/domain` `TestSummarizeByDay_GroupsSegmentsPerLocalDay` — segmentos em 3 dias de `FixedZone(-3h)` → 3 `DayTotal` com o `Day` e os totais certos
- [go] `internal/domain` `TestSummarizeByDay_SplitsSegmentAtLocalMidnight` — 23:30 → 00:30 locais dá 1800 s em cada dia
- [go] `internal/domain` `TestSummarizeByDay_ClipsSegmentsToPeriod` — segmento que começa antes de `p.From` e termina depois de `p.To` conta só a parte de dentro
- [go] `internal/domain` `TestSummarizeByDay_OpenSegmentUsesNow` — segmento aberto conta até `now`, inclusive atravessando a meia-noite
- [go] `internal/domain` `TestSummarizeByDay_SortsDaysDescAndCardsBySeconds` — dias do mais recente ao mais antigo; empate de tempo ordenado pelo código
- [go] `internal/domain` `TestSummarizeByDay_EmptyInputReturnsEmptySlice` — `refs` nil, vazio e só fora do período → `[]DayTotal{}` não nil
- [go] `internal/domain` `TestSummarizeByDay_HandlesDaylightSavingDay` — `America/Sao_Paulo` em 2018-11-04 (dia de 23 h): 23:30 do dia 3 → 01:30 do dia 4 dá 1800 s + 1800 s
- [go] `internal/domain` `TestSummarizeByDay_MatchesSummarizeTotals` — para os mesmos `refs` em `AllTime`, a soma dos dias bate com `Summarize` no total e por card

## Critérios de aceite

- [ ] Testes table-driven onde houver variações, só com a stdlib `testing`. Para o fuso com horário de verão, importe `time/tzdata` no arquivo de teste, para não depender do sistema.
- [ ] `Summarize` e os seus testes não mudam.
- [ ] Cobertura de `internal/domain` continua ≥ 90%.

## Fora de escopo

- Consulta no banco e casos de uso (T23), DTOs e bindings (T24), qualquer arquivo do frontend.
- Agrupar por semana ou por mês.

## Registro
- 2026-12-19 11:33 — iniciada (fase vermelho)
- 2026-12-19 11:40 — vermelho confirmado: 8 teste(s) obrigatório(s) falhando
- 2026-12-19 11:41 — concluída; verificação completa ok
