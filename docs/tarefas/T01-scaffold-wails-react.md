# T01 — Scaffold Wails v3 + React/TS + ferramentas de teste

- **Status:** concluida
- **Depende de:** —
- **TDD:** não
- **Validação manual:** não
- **Shell de arquivos:** liberado

## Objetivo

Criar o esqueleto do app na raiz do repositório a partir do template oficial do Wails v3 (`react-ts`), limpar os exemplos, configurar Vitest + Testing Library e deixar `node .claude/harness/verificar.mjs` passando.

## Contexto

- ADR-0001 (Wails v3 + React/TS), ADR-0008 (Wails só em `package main`), `docs/estrutura.md`.
- **Pré-requisitos (o usuário instala antes; o harness bloqueia `go install`):** Go, Node 20+ e a CLI `wails3` (`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`), no mesmo ambiente onde o Claude Code roda (WSL) e no Windows, onde o app será executado.
- Esta é a única tarefa com **shell de arquivos liberado**: `cp`, `mv`, `rm` e `mkdir` são permitidos para montar o scaffold.

## Especificação

1. Gere o template **fora do repositório**: `cd /tmp && rm -rf apontador-scaffold && mkdir apontador-scaffold && cd apontador-scaffold && wails3 init -n apontador -t react-ts`.
2. Copie para a raiz **somente**: `main.go`, `go.mod`, `Taskfile.yml`, `build/` e `frontend/`, sem `frontend/node_modules`, `frontend/dist` nem `frontend/bindings`. **Não** sobrescreva `README.md`, `CLAUDE.md`, `docs/` nem `.claude/`.
3. `go.mod`: módulo `apontador`. Remova o serviço de exemplo do template (ex.: `greetservice.go`) e qualquer emissão de evento de demonstração. `main.go` fica mínimo: embed de `all:frontend/dist`, `application.New` com nome "Apontador" e uma janela "Apontador" (cerca de 420×640). Sem serviços: eles entram na T13.
4. Frontend: remova exemplos e assets de demonstração. Mantenha só os arquivos da lista abaixo. Os estilos ficam em `src/styles.css`, importado por `main.tsx`. `App.tsx` mostra só um `<h1>Apontador</h1>`.
5. Ferramentas de teste (`npm --prefix frontend install -D vitest jsdom @testing-library/react @testing-library/dom @testing-library/jest-dom @testing-library/user-event`):
   - `vite.config.ts`: bloco `test` com `environment: 'jsdom'` e `setupFiles: ['./src/test/setup.ts']`. Use `defineConfig` de `vitest/config` ou a diretiva `/// <reference types="vitest/config" />`.
   - `src/test/setup.ts`: `import '@testing-library/jest-dom/vitest'`.
   - Scripts em `package.json`: `"test": "vitest run"`, `"typecheck": "tsc --noEmit"`. Mantenha o `build` do template.
   - `tsconfig`: `strict: true`.
6. Remova do `package.json` qualquer dependência fora da lista de `docs/estrutura.md`.
7. `.gitignore`: `bin/`, `build/bin/`, `.task/`, `frontend/node_modules/`, `frontend/dist/`, `*.db*`, `*.log`, `*.exe`.
8. `npm --prefix frontend install` e `go mod tidy`.
9. Smoke test `src/App.test.tsx`: renderiza `<App />` e encontra o heading "Apontador".

## Arquivos permitidos

- `go.mod`
- `main.go`
- `Taskfile.yml`
- `.gitignore`
- `build/**`
- `frontend/index.html`
- `frontend/package.json`
- `frontend/tsconfig*.json`
- `frontend/vite.config.ts`
- `frontend/public/**`
- `frontend/src/main.tsx`
- `frontend/src/App.tsx`
- `frontend/src/App.test.tsx`
- `frontend/src/styles.css`
- `frontend/src/vite-env.d.ts`
- `frontend/src/test/setup.ts`

## Testes obrigatórios

- [ts] `frontend/src/App.test.tsx` `exibe o título Apontador` — smoke test do setup de testes

## Critérios de aceite

- [ ] `node .claude/harness/verificar.mjs` passa completo: estrutura, dependências, gofmt, `GOOS=windows go vet .`, typecheck, testes do frontend e build Windows (`npm run build` + `GOOS=windows go build`).
- [ ] Nenhum arquivo do template fora de `docs/estrutura.md` permanece no repositório.
- [ ] `main.go` não registra nenhum serviço e não tem lógica de negócio.

## Fora de escopo

- Qualquer código em `internal/`.
- Serviços Wails, bindings, bandeja, banco.
- Estilização além do mínimo.

## Registro
- 2026-12-16 14:26 — iniciada (fase verde)
- 2026-12-16 14:34 — concluída; verificação completa ok
