# ADR-0010 — Documentos editáveis pelo Claude com ordem do usuário

- **Status:** aceito
- **Data:** 2026-12-19

## Contexto
No ADR-0009, `CLAUDE.md` e `docs/**` eram protegidos, e o `README.md` só podia ser editado por uma tarefa que o listasse. Com o MVP pronto, ajustes de documentação e tarefas novas passaram a ser frequentes. Editar tudo à mão virou trabalho repetitivo para o usuário, quando o Claude poderia fazer a edição depois de combinada na conversa.

## Decisão
- `CLAUDE.md`, `README.md` e `docs/**` (tarefas, READMEs, arquitetura, estrutura e ADRs) passam a ser **documentos**: chave `documentos` em `.claude/harness/estrutura.json`.
- O hook `guarda-edicao` libera documentos **sem exigir tarefa ativa**. A condição de que o usuário tenha mandado a edição é regra do CLAUDE.md §3.1, porque o hook não vê a conversa.
- Em arquivos de tarefa (`docs/tarefas/Tnn-*.md`), o hook simula a edição e recusa:
  - mudança no **Status** ou no **Registro**, que continuam exclusivos do CLI `tarefa.mjs`;
  - tarefa nova que não nasça `pendente` e com o Registro vazio;
  - resultado fora do formato de `docs/tarefas/README.md`.
- Continuam protegidos (só o usuário edita): `.claude/**` (harness, `settings.json` e `estrutura.json`), `frontend/bindings/**`, `go.sum` e `frontend/package-lock.json`.
- O `deny` do `.claude/settings.json` deixa de listar `CLAUDE.md` e `docs/**`.

## Consequências
- O usuário dá a ordem na conversa e o Claude executa, sem precisar de tarefa.
- A exigência da ordem depende do Claude seguir o CLAUDE.md (trilho, não cofre). As guardas técnicas cobrem o que dá para verificar: o ciclo de status, o Registro e o formato.
- O ciclo TDD não muda: Status só avança pelo CLI, e `reabrir` e `--aprovado-por-humano` seguem exclusivos do usuário.
- Mudar a estrutura ou as dependências ainda exige que o usuário edite `estrutura.json`.
