# T21 — Ajustes pós-MVP: metadados do executável e limpezas

- **Status:** concluida
- **Depende de:** T20
- **TDD:** não
- **Validação manual:** sim
- **Shell de arquivos:** bloqueado

## Objetivo

Trocar os textos de modelo do Wails ("My Company", "My Product") pelos dados do Apontador no executável do Windows e fazer duas limpezas que ficaram pendentes no frontend.

## Contexto

- `build/config.yml` é a fonte dos metadados (`info`). `build/windows/info.json` vira o recurso de versão do `.exe` (o `.syso` gerado pelo `wails3 build`); o Windows mostra esses dados em Propriedades → Detalhes e usa o `FileDescription` como nome do processo no Gerenciador de Tarefas.
- O `cleanup` global do Testing Library está em `frontend/src/test/setup.ts` desde a T17; o `afterEach(cleanup)` local de `TimerPanel.test.tsx` (T16) ficou redundante.
- Desde a T13 o app registra eventos tipados (`application.RegisterEvent` em `main.go`), então o comentário de `frontend/vite.config.ts` está desatualizado.

## Especificação

1. **Metadados do executável**, com os mesmos valores nos arquivos abaixo e editados à mão (não rode `wails3 task common:update:build-assets`: ele regenera vários arquivos de `build/`, inclusive de instalador e de outros SOs):
   - nome do produto: `Apontador`;
   - descrição do arquivo (`FileDescription`): `Apontador`;
   - descrição (`build/config.yml` → `description`, e `Comments` no `info.json`): `Cronômetro de tempo para cards do Jira`;
   - identificador (`productIdentifier` e o `name` do `assemblyIdentity` no manifest): `dev.apontador.app`, igual ao `singleInstanceID` de `main.go`;
   - versão: `0.1.0` em todos (`config.yml` hoje está `0.0.1`);
   - empresa e copyright: `Prado` e `© 2026, Prado`.
2. **`frontend/src/components/TimerPanel.test.tsx`**: remover o `afterEach(cleanup)` local e os imports que ficarem sem uso. Nenhum teste muda de nome nem de intenção.
3. **`frontend/vite.config.ts`**: corrigir o comentário sobre o plugin de eventos tipados. O motivo de não usar o plugin continua válido (o `vite build` e o Vitest falham sem os bindings gerados), mas o app registra eventos tipados e o `src/api` importa nomes e tipos direto de `frontend/bindings/`. Só o comentário muda.

## Arquivos permitidos

- `build/config.yml`
- `build/windows/info.json`
- `build/windows/wails.exe.manifest`
- `frontend/vite.config.ts`
- `frontend/src/components/TimerPanel.test.tsx`

## Testes obrigatórios

Nenhum (metadados, comentário e limpeza de teste). A verificação completa precisa passar, inclusive os testes do frontend.

## Critérios de aceite

Automáticos:
- [ ] `node .claude/harness/tarefa.mjs concluir` passa a verificação completa.
- [ ] `TimerPanel.test.tsx` continua com os mesmos testes, todos passando, sem `cleanup` local.

Manuais (o usuário, no Windows, com o executável de `wails3 build`):
- [ ] Propriedades do `apontador.exe` → Detalhes mostra `Apontador`, versão `0.1.0` e a empresa/copyright definidos.
- [ ] O Gerenciador de Tarefas mostra o processo como `Apontador`.

O usuário confirma com `node .claude/harness/tarefa.mjs concluir --aprovado-por-humano`.

## Fora de escopo

- Instalador (`build/windows/nsis/**`, `build/windows/msix/**`), arquivos de outros SOs (`build/darwin/**`, `build/linux/**`, `build/ios/**`, `build/android/**`), ícones e assinatura de código.
- Mudar o nome do binário, `main.go` ou qualquer código de produção.

## Registro
- 2026-12-18 16:48 — iniciada (fase verde)
- 2026-12-18 16:49 — verificação automática ok; aguardando validação manual do usuário
- 2026-12-18 16:58 — concluída (validação manual aprovada pelo usuário); verificação completa ok
