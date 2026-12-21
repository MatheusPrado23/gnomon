# T07 — tracker: inatividade, heartbeat, recuperação e encerramento

- **Status:** concluida
- **Depende de:** T06
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Implementar os casos de uso disparados pelo sistema e não pelo usuário: pausa por inatividade com desconto (RN-07, RN-08), heartbeat e recuperação após queda (RN-10) e pausa ao fechar o app (RN-11).

## Contexto

`docs/arquitetura.md` §5 e §7.2/§7.3; ADR-0006 e ADR-0007.

## Especificação

```go
func (s *Service) PauseForIdle(ctx context.Context, lastActivity time.Time) error
func (s *Service) Heartbeat(ctx context.Context) error
func (s *Service) Recover(ctx context.Context) error
func (s *Service) Shutdown(ctx context.Context) error
```

- `PauseForIdle`: só age com timer `running`; caso contrário retorna `nil` sem efeito. Calcula `pausedAt = lastActivity` truncado, limitado a `[início do segmento aberto, now]`. Pausa com `EndIdle` e salva. Notifica `TimerChanged(snapshot)` e depois `IdlePaused{CardKey, PausedAt, IdleSeconds: now − pausedAt}`.
- `Heartbeat`: `SetHeartbeat(now)`.
- `Recover`: só age com timer `running` (segmento órfão). `fim = heartbeat` (ou o início do segmento, se não houver heartbeat), limitado a `[início do segmento, now]`. Pausa com `EndRecovery`, salva e notifica `TimerChanged`. Paused ou sem timer: `nil` sem efeito.
- `Shutdown`: com timer `running`, pausa em `now` com `EndShutdown` e salva. Em todos os casos, grava `SetHeartbeat(now)`. Não notifica (o app está fechando).
- Pode estender os fakes de `fakes_test.go`.

## Arquivos permitidos

- `internal/tracker/resilience.go`
- `internal/tracker/resilience_test.go`
- `internal/tracker/fakes_test.go`
- `internal/tracker/service.go`

## Testes obrigatórios

- [go] `internal/tracker` `TestService_PauseForIdle_DiscountsIdleTime` — início 10:00, última atividade 10:20, agora 10:25: segmento fecha às 10:20 com motivo `idle`
- [go] `internal/tracker` `TestService_PauseForIdle_ClampsToSegmentStart` — última atividade anterior ao início do segmento: fecha no início (0 s)
- [go] `internal/tracker` `TestService_PauseForIdle_FutureActivityUsesNow` — `lastActivity` > now: fecha em now
- [go] `internal/tracker` `TestService_PauseForIdle_NotifiesIdlePaused` — `TimerChanged` e depois `IdlePaused` com `IdleSeconds = 300`
- [go] `internal/tracker` `TestService_PauseForIdle_WhenNotRunning_DoesNothing` — tabela: sem timer e pausado; nada salvo nem notificado
- [go] `internal/tracker` `TestService_Heartbeat_StoresNow` — repo guarda o instante do relógio fake
- [go] `internal/tracker` `TestService_Recover_ClosesOpenSegmentAtHeartbeat` — motivo `recovery`, fim = heartbeat, status paused
- [go] `internal/tracker` `TestService_Recover_ClampsEndToSegmentAndNow` — tabela: heartbeat antes do segmento, depois de now e ausente
- [go] `internal/tracker` `TestService_Recover_WhenPausedOrNone_DoesNothing` — nada salvo nem notificado
- [go] `internal/tracker` `TestService_Shutdown_PausesRunningTimer` — motivo `shutdown`, heartbeat gravado, sem notificação
- [go] `internal/tracker` `TestService_Shutdown_WithoutRunningTimer_OnlyStoresHeartbeat` — sem timer: só heartbeat

## Critérios de aceite

- [ ] Cobertura de `internal/tracker` ≥ 85%.
- [ ] Os testes da T06 continuam passando sem alteração de nome ou intenção.

## Fora de escopo

- Detectar inatividade (T11). Aqui só se recebe `lastActivity`.
- Configurar limiar ou intervalos.

## Registro
- 2026-12-16 17:44 — iniciada (fase vermelho)
- 2026-12-16 17:45 — vermelho confirmado: 11 teste(s) obrigatório(s) falhando
- 2026-12-16 17:46 — concluída; verificação completa ok
