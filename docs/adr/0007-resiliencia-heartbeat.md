# ADR-0007 — Heartbeat, recuperação após queda e pausa ao fechar

- **Status:** aceito
- **Data:** 2026-12-15

## Contexto
Se o app cair, for morto ou faltar energia com o timer rodando, o segmento fica aberto no banco. Ao reabrir, contar até "agora" inventaria horas.

## Decisão
- **Heartbeat**: o monitor grava `app_state.heartbeat_at` a cada 30 s.
- **Recuperação** (`tracker.Recover`, na abertura): timer `running` com segmento aberto é pausado com motivo `recovery` em `heartbeat`, limitado a `[início do segmento, agora]`. Sem heartbeat, fecha no início do segmento.
- **Encerramento** (`tracker.Shutdown`, no fechamento do app): timer rodando é pausado com motivo `shutdown`.
- O frontend mostra o motivo da última pausa (`lastEndReason`).

## Consequências
- A perda máxima numa queda é de cerca de 30 s de tempo real trabalhado.
- Nenhuma hora é inventada após uma queda.
