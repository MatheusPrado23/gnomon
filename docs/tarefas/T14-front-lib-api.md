# T14 — frontend: lib e camada api

- **Status:** concluida
- **Depende de:** T13
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Criar as funções puras de formatação e validação e a camada `src/api/`, única ponte com os bindings do Wails e com `@wailsio/runtime`.

## Contexto

`docs/arquitetura.md` §8 (DTOs, eventos) e §9 (frontend). Os bindings foram gerados na T13 em `frontend/bindings/`. Confira lá o caminho e a forma de importar o `TimerService`.

## Especificação

`src/lib/format.ts`
- `formatClock(seconds: number): string` → `HH:MM:SS`, com horas de no mínimo 2 dígitos (`0` → `00:00:00`, `3661` → `01:01:01`, `360000` → `100:00:00`). Valor negativo ou `NaN` → `00:00:00`.
- `formatHuman(seconds: number): string` → minutos arredondados para baixo: `0m`, `45m`, `1h`, `1h 05m`, `12h 30m` (abaixo de 60 s → `0m`).

`src/lib/cardKey.ts`
- `normalizeCardKey(raw: string): string | null`: trim + maiúsculas, valida com a mesma regex do Go (`^[A-Z][A-Z0-9_]{1,9}-[1-9][0-9]{0,8}$`). Inválido → `null`.

`src/api/types.ts`: interfaces `ActiveTimer`, `SummaryRequest`, `CardTotal`, `SummaryView`, `IdlePausedEvent`, espelhando o §8.

`src/api/timer.ts`
- `startTimer(cardKey)`, `pauseTimer()`, `resumeTimer()`, `finishTimer()`, `getActiveTimer()` → `Promise<ActiveTimer>`.
- `getSummary(req: SummaryRequest)` → `Promise<SummaryView>`.
- `onTimerChanged(cb: (t: ActiveTimer) => void): () => void` e `onIdlePaused(cb: (e: IdlePausedEvent) => void): () => void`, com `Events.On` do `@wailsio/runtime`. Retornam a função que cancela a inscrição. Extraia o payload do evento conforme a API do runtime instalado.
- Erros: toda rejeição do backend vira `Error` com a mensagem em texto (`toErrorMessage(e: unknown): string`, exportada).
- Nos testes, mocke o módulo de bindings e `@wailsio/runtime` com `vi.mock`.

## Arquivos permitidos

- `frontend/src/lib/format.ts`
- `frontend/src/lib/format.test.ts`
- `frontend/src/lib/cardKey.ts`
- `frontend/src/lib/cardKey.test.ts`
- `frontend/src/api/types.ts`
- `frontend/src/api/timer.ts`
- `frontend/src/api/timer.test.ts`

## Testes obrigatórios

- [ts] `frontend/src/lib/format.test.ts` `formatClock formata segundos como HH:MM:SS` — 0, 59, 3661
- [ts] `frontend/src/lib/format.test.ts` `formatClock aceita mais de 99 horas` — 360000 → `100:00:00`
- [ts] `frontend/src/lib/format.test.ts` `formatClock trata negativos e NaN como zero` — `-5` e `NaN`
- [ts] `frontend/src/lib/format.test.ts` `formatHuman arredonda para baixo em minutos` — 59 → `0m`, 2759 → `45m`, 3900 → `1h 05m`
- [ts] `frontend/src/lib/format.test.ts` `formatHuman omite minutos zerados em horas cheias` — 3600 → `1h`, 7200 → `2h`
- [ts] `frontend/src/lib/cardKey.test.ts` `normalizeCardKey normaliza caixa e espaços` — `"  proj-123 "` → `PROJ-123`
- [ts] `frontend/src/lib/cardKey.test.ts` `normalizeCardKey rejeita formatos inválidos` — os mesmos casos inválidos da T03
- [ts] `frontend/src/api/timer.test.ts` `startTimer repassa o código do card ao backend` — o binding é chamado com o argumento
- [ts] `frontend/src/api/timer.test.ts` `erros do backend viram Error com mensagem de texto` — rejeição com string ou objeto → `Error.message`
- [ts] `frontend/src/api/timer.test.ts` `onTimerChanged entrega o payload e devolve função que cancela a inscrição` — callback recebe `ActiveTimer`; unsubscribe é chamado

## Critérios de aceite

- [ ] Nenhum arquivo fora de `src/api/` importa `bindings/` ou `@wailsio/runtime`.
- [ ] `npm --prefix frontend run typecheck` sem erros (TS strict).

## Fora de escopo

- Componentes e hooks.

## Registro
- 2026-12-17 17:00 — iniciada (fase vermelho)
- 2026-12-17 17:01 — vermelho confirmado: 10 teste(s) obrigatório(s) falhando
- 2026-12-17 17:03 — concluída; verificação completa ok
