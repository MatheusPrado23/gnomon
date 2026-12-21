# T15 — frontend: hooks useElapsed e useActiveTimer

- **Status:** concluida
- **Depende de:** T14
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Concentrar o estado do timer e o cronômetro ao vivo em hooks testáveis, deixando os componentes como apresentação pura.

## Contexto

`docs/arquitetura.md` §9 (cronômetro sem tick do backend).

## Especificação

`src/hooks/useElapsed.ts`
- `useElapsed(timer: ActiveTimer | null): number`.
- Rodando (`status === 'running'`): `timer.elapsedSeconds + floor((Date.now() − momento em que este timer chegou) / 1000)`, atualizado a cada 1 s por `setInterval`. O intervalo é limpo ao desmontar ou quando o timer muda.
- Pausado, finalizado ou `null`: `timer?.elapsedSeconds ?? 0`, sem intervalo.

`src/hooks/useActiveTimer.ts`
- `useActiveTimer()` → `{ timer, error, busy, start(cardKey), pause(), resume(), finish(), refresh() }`.
- Ao montar: `getActiveTimer()` e inscrição em `onTimerChanged` (atualiza `timer`). Ao desmontar, cancela a inscrição.
- Comandos: `busy = true` durante a chamada. Sucesso → `timer = retorno` e `error = null`. Falha → `error = mensagem` e `timer` mantido.
- `finish()` guarda o timer finalizado (`active=false`) para a UI mostrar o total final.

Testes com `vi.mock('../api/timer')`, `renderHook`/`act` do Testing Library e `vi.useFakeTimers()`.

## Arquivos permitidos

- `frontend/src/hooks/useElapsed.ts`
- `frontend/src/hooks/useElapsed.test.ts`
- `frontend/src/hooks/useActiveTimer.ts`
- `frontend/src/hooks/useActiveTimer.test.ts`

## Testes obrigatórios

- [ts] `frontend/src/hooks/useElapsed.test.ts` `conta segundos enquanto o timer está rodando` — base 100 s, avança 3 s → 103
- [ts] `frontend/src/hooks/useElapsed.test.ts` `fica parado quando o timer está pausado` — avança 10 s → valor inalterado
- [ts] `frontend/src/hooks/useElapsed.test.ts` `reinicia a base quando o timer muda` — novo objeto de timer → volta a contar da nova base
- [ts] `frontend/src/hooks/useActiveTimer.test.ts` `carrega o timer ativo ao montar` — `getActiveTimer` chamado; `timer` preenchido
- [ts] `frontend/src/hooks/useActiveTimer.test.ts` `atualiza quando chega o evento timer:changed` — o callback inscrito atualiza o estado
- [ts] `frontend/src/hooks/useActiveTimer.test.ts` `expõe a mensagem de erro de um comando` — `startTimer` rejeita → `error` com a mensagem; `timer` mantido
- [ts] `frontend/src/hooks/useActiveTimer.test.ts` `limpa o erro após um comando bem-sucedido` — erro e depois sucesso → `error` null
- [ts] `frontend/src/hooks/useActiveTimer.test.ts` `cancela a inscrição ao desmontar` — a função devolvida por `onTimerChanged` é chamada

## Critérios de aceite

- [ ] Hooks importam só de `../api/*` e `react`.
- [ ] Nenhum teste depende de tempo real (fake timers).

## Fora de escopo

- Componentes visuais.

## Registro
- 2026-12-17 17:06 — iniciada (fase vermelho)
- 2026-12-17 17:08 — vermelho confirmado: 8 teste(s) obrigatório(s) falhando
- 2026-12-17 17:08 — concluída; verificação completa ok
