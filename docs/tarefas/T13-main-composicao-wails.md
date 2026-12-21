# T13 — main.go: composição Wails v3 e bindings

- **Status:** concluida
- **Depende de:** T10, T12
- **TDD:** não
- **Validação manual:** sim
- **Shell de arquivos:** bloqueado

## Objetivo

Montar o app real: abrir o banco, criar os serviços, recuperar o estado, registrar o `TimerService` no Wails v3, ligar os eventos e o monitor de inatividade e gerar os bindings do frontend.

## Contexto

`docs/arquitetura.md` §3 (composição), §6 (caminho e log), §7.3 (abertura); ADR-0001, ADR-0007 e ADR-0008. Use a API da versão do Wails v3 instalada (confira os exemplos do `wails3 init` e a documentação). `main.go` não tem teste automatizado: **mantenha-o fino**.

## Especificação

Ordem em `main()`:
1. `dbPath := desktop.ResolveDatabasePath(os.Getenv, os.UserConfigDir)`. Logger `slog` gravando em `apontador.log`, no mesmo diretório do banco.
2. `store := storage.Open(ctx, dbPath)`.
3. Crie o app Wails primeiro (ou adie o emissor) para ter o emissor real: um adaptador `wailsEmitter` em `main.go` que implementa `desktop.EventEmitter` usando a API de eventos do app.
4. `svc := tracker.NewService(store, clock.Real{}, desktop.NewNotifier(emitter))` e `svc.Recover(ctx)`, com erro só logado.
5. `timerService := desktop.NewTimerService(svc, time.Local, clock.Real{}, logger)`, registrado como serviço do app.
6. Opções do app: nome "Apontador"; assets do `//go:embed all:frontend/dist`; **instância única** (ID genérico, ex.: `dev.apontador.app`; a segunda instância foca a janela da primeira); janela "Apontador" (cerca de 420×640).
7. Monitor: `idle.NewMonitor(idle.NewSystemDetector(), clock.Real{}, desktop.NewIdleBridge(svc, logger), idle.DefaultConfig())` com `go monitor.Run(ctx)`; o contexto é cancelado no shutdown.
8. No shutdown do app: cancela o monitor, `svc.Shutdown(ctx)` e `store.Close()`.
9. Rode `wails3 generate bindings` e confirme que surgiu o binding de `TimerService` em `frontend/bindings/`.

Como os bindings são gerados e protegidos, eles não aparecem na lista abaixo: o comando os escreve.

## Arquivos permitidos

- `main.go`
- `go.mod`

## Testes obrigatórios

Nenhum (composição). A verificação completa precisa passar (`GOOS=windows go vet .` e build Windows).

## Critérios de aceite

Automáticos:
- [ ] `node .claude/harness/tarefa.mjs concluir` passa a verificação completa.
- [ ] `main.go` só compõe: nenhuma regra de negócio, nenhum SQL, nenhum cálculo de tempo.

Manuais (o usuário, no Windows, com `wails3 dev` ou o executável de `wails3 build`):
- [ ] O app abre a janela "Apontador".
- [ ] `%APPDATA%\Apontador\apontador.db` e `apontador.log` são criados; o banco tem as 4 tabelas e `user_version = 1`.
- [ ] Abrir uma segunda instância não cria outra janela: foca a existente.
- [ ] No DevTools (`wails3 dev`), chamar o binding `Start("proj-1")` retorna `cardKey: "PROJ-1"` e `status: "running"`, e o evento `timer:changed` chega.
- [ ] Fechar o app com o timer rodando e reabrir: `Active()` retorna `paused` com `lastEndReason: "shutdown"`.

O usuário confirma com `node .claude/harness/tarefa.mjs concluir --aprovado-por-humano`.

## Fora de escopo

- UI (T14–T18), bandeja (T19), instalador.

## Registro
- 2026-12-17 14:20 — iniciada (fase verde)
- 2026-12-17 14:24 — verificação automática ok; aguardando validação manual do usuário
- 2026-12-17 16:34 — verificação automática ok; aguardando validação manual do usuário
- 2026-12-17 16:37 — concluída (validação manual aprovada pelo usuário); verificação completa ok
