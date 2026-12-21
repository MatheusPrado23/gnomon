# T20 — Aceite do MVP no Windows + README

- **Status:** concluida
- **Depende de:** T18
- **TDD:** não
- **Validação manual:** sim
- **Shell de arquivos:** bloqueado

## Objetivo

Validar o MVP de ponta a ponta no Windows contra as regras de negócio e documentar no README como instalar, rodar e desenvolver.

## Contexto

`docs/arquitetura.md` §1 e §5 (RN-01 a RN-13). Se a T19 foi pulada, ignore os itens de bandeja.

## Especificação

1. `README.md`: o que é o app; pré-requisitos (Go, Node, `wails3`); como rodar em desenvolvimento (`wails3 dev`, no Windows); como gerar o executável (`wails3 build` ou a task Windows do `Taskfile.yml`); como gerar um executável de teste a partir do WSL (`npm --prefix frontend run build` + `GOOS=windows CGO_ENABLED=0 go build -tags production …`), que roda sem instalação, sai sem ícone na janela e na barra de tarefas e não suja o git (`frontend/dist` e `*.exe` estão no `.gitignore`); onde ficam os dados (`%APPDATA%\Apontador`, variável `APONTADOR_DB`); como trabalhar com o harness (link para `CLAUDE.md` e `docs/tarefas/README.md`).
2. Claude: rode `node .claude/harness/tarefa.mjs concluir` (verificação completa) e prepare o relato.
3. Usuário: execute o checklist abaixo no Windows.

## Arquivos permitidos

- `README.md`

## Testes obrigatórios

Nenhum. Os testes automatizados já cobrem as regras, e esta tarefa é o aceite humano.

## Critérios de aceite

Automáticos:
- [ ] Verificação completa passa (cobertura, build Windows).

Manuais (o usuário, no Windows, com o executável de `wails3 build`):
- [ ] RN-01: `proj-12` vira `PROJ-12`; `PROJ` mostra erro e o botão fica desabilitado.
- [ ] RN-03: com PROJ-1 rodando, iniciar PROJ-2 pede confirmação; após confirmar, PROJ-1 aparece finalizado no resumo.
- [ ] RN-04: pausar PROJ-2 e iniciar PROJ-2 de novo retoma o mesmo timer.
- [ ] RN-07/RN-08: sem tocar no computador por 5+ min com timer rodando, aparece o aviso com horário e minutos descontados; o resumo não conta o tempo ocioso; "Retomar" volta a contar.
- [ ] RN-09: suspender o Windows com timer rodando e voltar: o timer está pausado (motivo inatividade) no horário da suspensão.
- [ ] RN-10: matar o processo pelo Gerenciador de Tarefas com timer rodando e reabrir: o timer está pausado com a mensagem de encerramento inesperado e no máximo cerca de 30 s de diferença.
- [ ] RN-11: fechar o app (ou Sair pela bandeja) com timer rodando e reabrir: pausado, motivo "o app foi fechado".
- [ ] RN-12/RN-13: resumo de Hoje, Semana, Mês, Tudo e Personalizado batem com o trabalhado; um timer que cruza a meia-noite divide o tempo entre os dias.
- [ ] Os dados persistem entre execuções e o app não faz nenhuma conexão de rede.
- [ ] README revisado.

O usuário confirma com `node .claude/harness/tarefa.mjs concluir --aprovado-por-humano`.

## Fora de escopo

- Instalador, assinatura de código, atualização automática, integração com o Jira.

## Registro
- 2026-12-18 11:54 — iniciada (fase verde)
- 2026-12-18 11:56 — verificação automática ok; aguardando validação manual do usuário
- 2026-12-18 16:48 — concluída (validação manual aprovada pelo usuário); verificação completa ok
