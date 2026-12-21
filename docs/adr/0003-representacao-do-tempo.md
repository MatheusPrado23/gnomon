# ADR-0003 — Representação do tempo

- **Status:** aceito
- **Data:** 2026-12-15

## Contexto
O requisito diz que o tempo é armazenado em segundos. Timers atravessam a meia-noite, pausas e suspensões, e os testes precisam ser determinísticos.

## Decisão
- **Durações**: `int64` em segundos inteiros, no Go e no banco (`duration_seconds`).
- **Instantes no banco**: `INTEGER` com segundos Unix **UTC**.
- **Instantes no domínio**: `time.Time` truncado para o segundo (`Truncate(time.Second)`) na entrada de cada operação. Duração = `ended − started`, sem arredondamento.
- **Para o frontend**: instantes como segundos Unix (`int64`). A formatação é local, no frontend.
- **Relógio injetado**: interface `clock.Clock` (`Now()`). Só `clock.Real` chama `time.Now()`. Testes usam `clock.Fake`.
- **Períodos** (hoje, semana, mês) são calculados no fuso local (`time.Local`, injetado como `*time.Location`). Testes usam `time.FixedZone` para não depender do tzdata do sistema.

## Consequências
- Somas exatas, sem frações, e compatíveis com `timeSpentSeconds` do worklog do Jira.
- Segmentos de 0 s são possíveis (pausa no mesmo segundo do início) e válidos.
