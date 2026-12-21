# ADR-0006 — Inatividade: desconto do tempo ocioso, aviso e suspensão

- **Status:** aceito
- **Data:** 2026-12-15

## Contexto
O timer precisa pausar após 5 minutos sem uso do computador. Na hora em que a inatividade é detectada, o usuário já está parado há 5 minutos. O computador também pode suspender ou hibernar.

## Decisão (desconto e aviso escolhidos pelo usuário)
- **Detector** (`idle.Detector`): no Windows, `GetLastInputInfo` + `GetTickCount`, idle = `uint32(agora) − uint32(último input)` (seguro na volta do contador). Fora do Windows, o stub retorna 0.
- **Monitor** (`idle.Monitor`): verifica a cada 5 s. Com idle ≥ 5 min, chama `OnIdle(lastActivity = agora − idle)` uma vez por período ocioso.
- **Desconto**: o segmento fecha em `max(início do segmento, lastActivity)`, com motivo `idle`. Os 5 min ociosos não contam.
- **Suspensão**: se entre duas verificações passar mais que 60 s, o monitor trata como inatividade a partir da última verificação.
- **Aviso**: evento `timer:idle-paused`. O frontend mostra um aviso persistente com horário, minutos descontados e botão **Retomar**. A retomada é sempre manual.

## Consequências
- O tempo registrado reflete o trabalho real.
- A lógica temporal fica em `Monitor.Tick()`, síncrono e testável com `clock.Fake`. Só a chamada à API do Windows fica sem teste automatizado.
- Limiar, intervalo, gap e heartbeat ficam em `idle.Config` (`DefaultConfig()`), prontos para virar configuração do usuário no futuro.
