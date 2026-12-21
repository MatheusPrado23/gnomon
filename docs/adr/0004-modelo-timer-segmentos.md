# ADR-0004 — Modelo Timer + Segmentos

- **Status:** aceito
- **Data:** 2026-12-15

## Contexto
O timer de um card é iniciado, pausado (manualmente ou por inatividade), retomado e finalizado. Também é preciso calcular resumos por período e, no futuro, lançar worklogs no Jira.

## Decisão
- **Card** (código normalizado) → **Timer** (rodada do iniciar ao finalizar; `running | paused | finished`) → **Segment** (trecho contínuo; `end_reason`).
- O tempo do timer é a soma dos segmentos. O resumo por período soma a interseção de cada segmento com o período.
- **Timer finalizado = unidade de worklog futura** (`started`, `timeSpentSeconds`).
- Entidades com campos exportados e métodos que aplicam as transições (`Pause`, `Resume`, `Finish`). Erros sentinela no pacote `domain`.

## Consequências
- Pausas e inatividade ficam auditáveis (motivo por segmento).
- Resumos corretos para períodos que cortam um segmento ao meio (ex.: virada do dia).
- Os campos são exportados para simplificar a persistência. A disciplina de só mudar estado pelos métodos fica nos testes e na revisão.

## Alternativas consideradas
- Uma linha por card com `total_seconds` acumulado: perde a distribuição no tempo e impede resumo por período.
- Só segmentos, sem Timer: não teria a unidade "rodada finalizada" para o worklog.
