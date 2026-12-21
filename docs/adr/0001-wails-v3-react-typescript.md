# ADR-0001 — Wails v3 + React/TypeScript

- **Status:** aceito
- **Data:** 2026-12-15

## Contexto
O app é desktop Windows, em Go, com interface rica o bastante para timer, aviso e resumo. A escolha do Wails já estava feita, mas faltava definir a versão (v2.17 madura, ou v3.1 marcada como *Latest* no GitHub desde nov/2026) e a stack do frontend.

## Decisão
- **Wails v3**, porque oferece bandeja do sistema nativa (timer visível e pausa sem abrir a janela), notificações e instância única. São recursos naturais para um app de timer, e a v2 não tem bandeja nativa.
- **React + TypeScript** (template `react-ts`), com **Vitest + Testing Library** para o TDD do frontend.

## Consequências
- A API da v3 é mais nova e tem menos material na internet. Mitigação: todo código Wails fica em `package main` (ver ADR-0008), seguindo o que o `wails3 init` da versão instalada gerar.
- Os bindings TS são gerados (`wails3 generate bindings`) e nunca editados à mão. Só `frontend/src/api/` os importa.
- O build oficial usa `Taskfile.yml` (gerado pela v3).

## Alternativas consideradas
- Wails v2: mais estável e documentado, mas sem bandeja nativa.
- Svelte ou Vanilla TS: menos código, porém o React tem o ecossistema de testes mais conhecido e é a stack que o Claude conhece melhor.
