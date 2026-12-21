# T19 — Bandeja do sistema (opcional)

- **Status:** concluida
- **Depende de:** T18
- **TDD:** não
- **Validação manual:** sim
- **Shell de arquivos:** bloqueado

## Objetivo

Mostrar o estado do timer na bandeja do Windows e permitir pausar, retomar e finalizar sem abrir a janela. Este é um dos motivos da escolha do Wails v3 (ADR-0001).

## Contexto

ADR-0001 e ADR-0008 (código Wails só em `package main`); RN-11 (fechar a janela esconde; sair pelo menu pausa). Use a API de system tray da versão do Wails v3 instalada.

## Especificação

- `tray.go` (`package main`): cria a bandeja com ícone (reaproveite o de `build/`) e:
  - tooltip/label: "Apontador: PROJ-1 01:02 (rodando)", "Apontador: PROJ-1 (pausado)" ou "Apontador: sem timer";
  - menu: item de status desabilitado, **Pausar**/**Retomar** (conforme o estado), **Finalizar**, **Abrir janela** e **Sair**.
- As ações chamam os métodos do `desktop.TimerService`, o mesmo usado pelo frontend, então eventos e regras são os mesmos.
- Atualização: ao receber o evento `timer:changed` (escute no lado Go) e a cada 60 s para o tempo do tooltip.
- Fechar a janela **esconde** (o app continua na bandeja). **Sair** encerra o app, e o shutdown já pausa o timer (T13).
- Clique no ícone abre ou foca a janela.
- `tray.go` só traduz entre o menu e o serviço: formatação simples de `HH:MM` e nenhuma regra de negócio.

## Arquivos permitidos

- `tray.go`
- `main.go`

## Testes obrigatórios

Nenhum (adaptador de UI nativa). A verificação completa precisa passar.

## Critérios de aceite

Automáticos:
- [ ] `node .claude/harness/tarefa.mjs concluir` passa a verificação completa.

Manuais (o usuário, no Windows):
- [ ] O ícone aparece na bandeja com o tooltip correto nos três estados.
- [ ] Pausar, Retomar e Finalizar pelo menu refletem na janela na hora (evento `timer:changed`).
- [ ] Fechar a janela mantém o app na bandeja e o timer continua contando.
- [ ] Sair pelo menu com o timer rodando: ao reabrir, o timer está pausado com motivo `shutdown`.

O usuário confirma com `node .claude/harness/tarefa.mjs concluir --aprovado-por-humano`.

## Fora de escopo

- Atalhos globais de teclado, iniciar com o Windows, notificações nativas.

## Registro
- 2026-12-17 17:32 — iniciada (fase verde)
- 2026-12-17 17:36 — verificação automática ok; aguardando validação manual do usuário
- 2026-12-18 11:35 — concluída (validação manual aprovada pelo usuário); verificação completa ok
