# ADR-0009 — Harness: tarefas travadas, TDD em fases e hooks

- **Status:** aceito
- **Data:** 2026-12-15

## Contexto
O desenvolvimento será conduzido pelo Claude Code. Queremos escopo previsível, TDD real (teste antes da implementação), estrutura fechada e pontos de revisão humana.

## Decisão
- **Tarefas em `docs/tarefas/Tnn-*.md`** com formato fixo: status, dependências, arquivos permitidos, testes obrigatórios (nomes exatos), critérios de aceite e fora de escopo.
- **Ciclo** controlado por `node .claude/harness/tarefa.mjs`:
  `pendente → vermelho → verde → concluida`.
  - *vermelho*: só arquivos de teste são editáveis. `tarefa.mjs vermelho` exige que todos os testes obrigatórios existam e **falhem**.
  - *verde*: implementação liberada nos arquivos da tarefa. `tarefa.mjs concluir` exige que os testes obrigatórios passem e que a verificação completa passe.
  - Tarefas com validação manual só concluem com `--aprovado-por-humano`, flag que o Claude não consegue usar.
- **Hooks** (`.claude/settings.json`):
  - `PreToolUse` Write/Edit: estrutura travada + arquivos da tarefa + fase TDD;
  - `PreToolUse` Bash: bloqueia contornos por shell, dependências fora da lista, git destrutivo e comandos exclusivos do usuário;
  - `Stop`: na fase verde, não deixa o turno terminar com a verificação rápida quebrada (uma vez por parada);
  - `SessionStart`: injeta o estado da tarefa ativa.
- **Verificação** (`verificar.mjs`): autoteste do harness, estrutura, dependências, gofmt, vet (linux + windows), arquitetura, testes + cobertura, typecheck e testes do frontend, build Windows.
- O harness é escrito em Node (sem dependências), porque o Node já é pré-requisito do Wails, é multiplataforma e lê JSON nativamente.

## Consequências
- O Claude não escolhe escopo nem estrutura: se precisar de algo fora da tarefa, para e pergunta.
- As guardas de Bash são heurísticas (trilho, não cofre). O CLAUDE.md continua sendo a regra, e as guardas pegam os desvios comuns.
- Mudar tarefas e estrutura é tarefa do usuário (edição direta dos arquivos protegidos). *Revisto pelo [ADR-0010](0010-documentos-com-ordem-do-usuario.md): tarefas e documentos o Claude edita quando o usuário manda; a estrutura (`estrutura.json`) continua só do usuário.*
