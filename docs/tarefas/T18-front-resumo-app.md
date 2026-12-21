# T18 — frontend: SummaryView e App

- **Status:** concluida
- **Depende de:** T16, T17
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Criar a tela de resumo por período (RN-12, RN-13) e compor o app final: abas Timer/Resumo e o aviso de inatividade.

## Contexto

`docs/arquitetura.md` §5, §8 (`Summary`) e §9.

## Especificação

`src/components/SummaryView.tsx`
- Seletor de período com rótulo **"Período"** e opções **Hoje** (`today`), **Semana** (`week`), **Mês** (`month`), **Tudo** (`all`) e **Personalizado** (`custom`).
- Em Personalizado: dois campos `type="date"` com rótulos **"De"** e **"Até"**, e um botão **"Aplicar"** que envia `{ period: 'custom', from, to }`.
- Carrega `getSummary` ao montar (Hoje), ao trocar o período, ao clicar **"Atualizar"** e quando chega `timer:changed` (via `onTimerChanged`, com cancelamento ao desmontar).
- Tabela com cabeçalhos **Card** e **Tempo** (`formatHuman`), uma linha por card na ordem recebida e rodapé **Total**.
- Estado vazio: "Nenhum tempo registrado no período."
- Erro em `role="alert"`.

`src/App.tsx`
- `<h1>Apontador</h1>`, `IdleBanner` no topo (com `onResume` = `resume` do `useActiveTimer`) e abas (botões com `role="tab"`) **Timer** e **Resumo**.
- Aba Timer: `TimerPanel` ligado a `useActiveTimer()` + `useElapsed(timer)`.
- Aba Resumo: `SummaryView`.

`src/styles.css`: layout simples e legível em 420×640.

## Arquivos permitidos

- `frontend/src/components/SummaryView.tsx`
- `frontend/src/components/SummaryView.test.tsx`
- `frontend/src/App.tsx`
- `frontend/src/App.test.tsx`
- `frontend/src/styles.css`

## Testes obrigatórios

- [ts] `frontend/src/components/SummaryView.test.tsx` `carrega o resumo de hoje ao abrir` — `getSummary({ period: 'today', ... })`
- [ts] `frontend/src/components/SummaryView.test.tsx` `troca o período e recarrega` — Semana → `period: 'week'`
- [ts] `frontend/src/components/SummaryView.test.tsx` `período personalizado envia as datas` — De/Até + Aplicar → `custom` com `from`/`to`
- [ts] `frontend/src/components/SummaryView.test.tsx` `mostra total e linhas por card` — 2 cards formatados e o total
- [ts] `frontend/src/components/SummaryView.test.tsx` `recarrega quando o timer muda` — callback de `onTimerChanged` dispara nova busca
- [ts] `frontend/src/components/SummaryView.test.tsx` `mostra estado vazio` — mensagem do estado vazio
- [ts] `frontend/src/App.test.tsx` `abre na aba Timer com o campo Card do Jira` — `getByLabelText('Card do Jira')` presente ao abrir
- [ts] `frontend/src/App.test.tsx` `alterna entre Timer e Resumo` — clicar na aba Resumo mostra o seletor "Período"

O smoke test `exibe o título Apontador` (T01) continua no arquivo e passando, agora com a api mockada. Ele não está na lista porque já passa antes desta tarefa: o `vermelho` exige que todo teste obrigatório falhe primeiro.

## Critérios de aceite

- [ ] `App.tsx` só compõe hooks e componentes, sem lógica de negócio.
- [ ] `npm --prefix frontend run build` passa (a verificação completa roda o build Windows).

## Fora de escopo

- Gráficos, exportação, edição de tempos registrados.

## Registro
- 2026-12-17 17:26 — iniciada (fase vermelho)
- 2026-12-17 17:28 — vermelho confirmado: 8 teste(s) obrigatório(s) falhando
- 2026-12-17 17:29 — concluída; verificação completa ok
